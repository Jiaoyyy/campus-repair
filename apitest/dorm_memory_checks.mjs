import assert from 'node:assert/strict';
import { dormCandidate, isImplicitDormReport } from '../frontend/src/dorm-memory.ts';
const user = content => ({ role: 'user', content });
const reply = (content = '') => ({ role: 'assistant', content });
for (const [text,expected] of [
 ['我住梅园 3 栋 402，洗手池漏水了','梅园 3 栋 402'],
 ['我的寝室在梅园12栋402','梅园12栋402'],
 ['我现在住在竹园2栋305。','竹园2栋305'],
 ['我宿舍漏水了，地址是梅园3栋402','梅园3栋402'],
 ['同学说我住梅园3栋402',undefined], ['我之前住梅园3栋402',undefined],
 ['我在梅园3栋402帮同学报修',undefined], ['梅园3栋402水管漏水',undefined],
 ['我住梅园3栋402隔壁',undefined], ['如果我住梅园3栋402',undefined],
 ['我住梅园3栋402，楼上漏水了','梅园3栋402'],
 ['我住梅园3栋402对面',undefined], ['我住梅园3栋402楼上',undefined],
 ['我住梅园3栋402楼下',undefined], ['我宿舍漏水了',undefined],
]) assert.equal(dormCandidate([user(text),reply()],1),expected,text);
const follow = (first,last) => dormCandidate([user(first),reply('在哪栋楼、哪个房间？'),user(last),reply()],3);
assert.equal(follow('我宿舍漏水了','梅园3栋402'),'梅园3栋402');
assert.equal(follow('同学宿舍漏水了','梅园3栋402'),undefined);
console.log('PASS current declaration, multi-turn location and third-party exclusions');

for (const text of ['宿舍灯坏了，帮我报修','寝室漏水了','帮我报修，宿舍空调不制冷']) assert.ok(isImplicitDormReport(text), text);
for (const text of ['同学宿舍灯坏了','宿舍走廊灯坏了','宿舍三号楼502漏水了','宿舍灯坏了，在同学那里']) assert.ok(!isImplicitDormReport(text), text);
