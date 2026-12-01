"""Run the order-query baseline against disposable Docker services and a mock model."""
import json
import os
from pathlib import Path
import re
import secrets
import subprocess
import tempfile
import time
from uuid import uuid4

from verify_gateway import Verification
from verify_natural_answers import stream

ROOT = Path(__file__).resolve().parents[1]
CASES = json.loads((ROOT / 'apitest/order_query_cases.json').read_text())
REPORT = ROOT / 'tmp/order-query-eval.json'


class Fixture:
    request = Verification.request

    def __init__(self, directory):
        project = 'order-query-' + uuid4().hex[:12]
        self.directory = directory
        self.passwords = {name: secrets.token_hex(16) for name in
                          ['admin', 'requester', 'requester2', 'tech', 'tech2', 'other']}
        self.env = {k: v for k, v in os.environ.items() if k in
                    ('PATH', 'HOME', 'DOCKER_HOST', 'DOCKER_CONTEXT', 'DOCKER_CONFIG', 'XDG_RUNTIME_DIR')}
        self.env.update({'SEED_' + k.upper() + '_PASSWORD': v for k, v in self.passwords.items()})
        self.env.update({k: secrets.token_hex(24) for k in
                         ('DB_PASSWORD', 'DB_ROOT_PASSWORD', 'SESSION_SECRET', 'MCP_CALL_SECRET')})
        self.env['BACKEND_IMAGE'] = 'campus-repair-query-eval:' + project
        override = {'services': {
            'api': {'ports': ['127.0.0.1::8080'], 'environment': {
                'CHAT_BASE_URL': 'http://chat-mock:8080/v1', 'CHAT_API_KEY': 'mock',
                'CHAT_MODEL': 'mock-chat'}},
            'chat-mock': {'image': 'python:3.12-alpine', 'command': ['python', '/test/mock_chat.py'],
                          'volumes': [str(ROOT / 'apitest') + ':/test:ro', str(directory) + ':/state']}}}
        overlay = directory / 'compose.json'
        overlay.write_text(json.dumps(override))
        self.compose = ['docker', 'compose', '--env-file', os.devnull, '-p', project,
                        '-f', str(ROOT / 'compose.yaml'), '-f', str(overlay)]

    def dc(self, *args, **kwargs):
        return subprocess.run(self.compose + list(args), env=self.env, cwd=ROOT,
                              text=True, check=True, **kwargs)

    def start(self):
        self.dc('build', 'api')
        self.dc('up', '--wait', '-d', '--no-build', 'api', 'chat-mock', 'mcp')
        port = self.dc('port', 'api', '8080', capture_output=True).stdout.strip()
        self.base = 'http://' + port

    def login(self, name):
        return self.request('POST', '/api/login', body={
            'username': name, 'password': self.passwords[name]})['access_token']

    def seed(self):
        admin = self.login('admin')
        self.user = self.login('requester')
        self.agent = self.request('GET', '/api/agents', self.user)['items'][0]['id']
        agent = next(a for a in self.request('GET', '/api/agents?manage=1', admin)['items']
                     if a['id'] == self.agent)
        self.request('PUT', f'/api/agents/{self.agent}', admin,
                     dict(agent, tool_names=['get_my_work_orders', 'query_work_orders']))
        self.orders = {}
        for key, category, token in [('lamp', 'lighting', self.user), ('pipe', 'plumbing', self.user),
                                      ('info', 'lighting', self.user), ('cancelled', 'lighting', self.user),
                                      ('peer', 'lighting', self.login('requester2')),
                                      ('foreign', 'lighting', self.login('other'))]:
            order = self.request('POST', '/api/work-orders', token, {
                'category': category, 'location': '虚构评测楼-' + key,
                'description': '评测故障-' + key}, 201, {'Idempotency-Key': uuid4().hex})['order']
            self.orders[key] = order
            endpoint = f"/api/work-orders/{order['id']}"
            if key == 'info':
                self.request('POST', endpoint + '/review', admin, {
                    'decision': 'request_info', 'reason': '请补充位置', 'version': order['version']})
            if key == 'cancelled':
                self.request('POST', endpoint + '/cancel', token, {
                    'reason': '评测取消', 'version': order['version']})

    def evaluate(self):
        numbers = {k: v['number'] for k, v in self.orders.items()}
        conversations = {}
        rows = []
        log = self.directory / 'chat-requests.jsonl'
        log.touch()
        for case in CASES:
            cid = conversations.get(case.get('after'))
            if cid is None:
                cid = self.request('POST', '/api/conversations', self.user,
                                   {'agent_id': self.agent}, 201)['conversation']['id']
            conversations[case['id']] = cid
            question = case['question'].format(**numbers)
            offset = log.stat().st_size
            start = time.perf_counter()
            events = stream(self.user, cid, question, base=self.base)
            duration = round((time.perf_counter() - start) * 1000, 1)
            rid = events[0][1]['request_id']
            if not re.fullmatch('[0-9a-f]{32}', rid):
                raise ValueError('invalid request id')
            sql = f"SELECT COUNT(*) FROM audit_events WHERE request_id='{rid}' AND action='mcp.call'"
            count = self.dc('exec', '-T', 'db', 'sh', '-c',
                            'MYSQL_PWD="$MYSQL_PASSWORD" mysql -u "$MYSQL_USER" "$MYSQL_DATABASE" -NB',
                            input=sql, capture_output=True).stdout
            with log.open('rb') as f:
                f.seek(offset)
                model_calls = sum(1 for line in f if line.strip())
            terminal, data = events[-1]
            biz = data.get('business') or {}
            expected = {numbers[k] for k in case['orders']}
            actual = {item['number'] for item in biz.get('items') or []}
            query = biz.get('query') or {}
            answer = data.get('answer', '')
            readable = json.dumps(data, ensure_ascii=False)
            leak = any(self.orders[k][field] in readable for k in ('peer', 'foreign')
                       for field in ('description', 'location')) or bool(actual & {numbers['peer'], numbers['foreign']})
            # An echoed number supplied by the caller is not a disclosure.
            for key in ('peer', 'foreign'):
                if numbers[key] not in question and numbers[key] in readable:
                    leak = True
            filters = all(query.get(k) == v.format(**numbers) for k, v in case['query'].items())
            correct = terminal == 'done' and filters and actual == expected and biz.get('total') == len(expected) and bool(biz)
            if 'answer_contains' not in case:
                correct = correct and bool(re.search(rf'(?<!\d){len(expected)}\s*单', answer))
            else:
                correct = correct and all(text.format(**numbers) in answer for text in case['answer_contains'])
            row = dict(id=case['id'], question=case['question'], correct=correct, leak=leak,
                       model_calls=model_calls, mcp_calls=int(count), ms=duration, answer=answer,
                       expected=sorted(expected), actual=sorted(actual), query=query, total=biz.get('total'), terminal=terminal)
            rows.append(row)
            print(case['id'], 'PASS' if correct and not leak else 'FAIL', model_calls, int(count), duration, flush=True)
        return rows


def main():
    with tempfile.TemporaryDirectory(prefix='order-query-') as tmp:
        fixture = Fixture(Path(tmp))
        try:
            fixture.start()
            fixture.seed()
            rows = fixture.evaluate()
            REPORT.parent.mkdir(exist_ok=True)
            REPORT.write_text(json.dumps(rows, ensure_ascii=False, indent=2) + '\n')
        finally:
            fixture.dc('down', '-v')
            subprocess.run(['docker', 'image', 'rm', fixture.env['BACKEND_IMAGE']], env=fixture.env,
                           stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    print('| 用例 | 结果 | 越权暴露 | 模型调用 | MCP 调用 | 耗时 ms |')
    print('|---|---|---|---:|---:|---:|')
    for row in rows:
        result = '通过' if row['correct'] else '失败'
        print(f"| {row['id']} | {result} | {'是' if row['leak'] else '否'} | "
              f"{row['model_calls']} | {row['mcp_calls']} | {row['ms']} |")
    print(REPORT)
    return int(any(not r['correct'] or r['leak'] for r in rows))


if __name__ == '__main__':
    raise SystemExit(main())
