"""Deploy Campus Repair locally using the checked-out sources and Docker Compose."""
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import time
import urllib.request

ROOT = Path(__file__).resolve().parents[1]
BASE = ["docker", "compose", "-f", "compose.yaml"]


def run(*args, capture=False, env=None):
    return subprocess.run(args, cwd=ROOT, env=env, check=True, text=True,
                          stdout=subprocess.PIPE if capture else None).stdout


def deploy():
    version = run("docker", "compose", "version", "--short", capture=True).strip()
    parts = re.match(r"v?(\d+)\.(\d+)\.(\d+)", version)
    if not parts or tuple(map(int, parts.groups())) < (2, 24, 4):
        raise SystemExit("请安装 Docker Compose 2.24.4 或以上版本。")
    run("docker", "info", "--format", "{{.ServerVersion}}", capture=True)
    if not (ROOT / ".env").exists():
        run(sys.executable, "apitest/setup_local.py")

    files = ["compose.yaml"]
    if (ROOT / "compose.override.yaml").exists():
        files.append("compose.override.yaml")
    files.append("compose.secure.yaml")
    secure = dict(os.environ, COMPOSE_FILE=os.pathsep.join(files), COMPOSE_PATH_SEPARATOR=os.pathsep)
    name = json.loads(run(*BASE, "config", "--format", "json", capture=True))["name"]
    secure["COMPOSE_PROJECT_NAME"] = name

    run(*BASE, "build", "api", "web")
    run(*BASE, "up", "-d", "--wait", "db", "qdrant")
    run(*BASE, "run", "--rm", "--no-deps", "api", "/app/api", "migrate")
    run(sys.executable, "deploy/provision_db_roles.py", "--project", name)
    run(*BASE, "run", "--rm", "--no-deps", "uploads-init")
    run("docker", "compose", "up", "-d", "--no-build", "--no-deps", "--force-recreate",
        "--wait", "api", "worker", "mcp", "web", env=secure)
    run(sys.executable, "apitest/verify_backend_deployment.py", env=secure)

    binding = run("docker", "compose", "port", "web", "80", capture=True, env=secure).strip()
    port = int(binding.splitlines()[0].rsplit(":", 1)[1])
    url = f"http://127.0.0.1:{port}"
    for attempt in range(15):
        try:
            with urllib.request.urlopen(url + "/health/ready", timeout=3) as response:
                if json.load(response).get("status") == "ready":
                    print(f"部署完成，打开 {url}/ 。登录账号及密码变量见 README，本机密码在 .env。")
                    return
        except (OSError, ValueError):
            pass
        time.sleep(1)
    raise SystemExit(f"Web 入口 {url}/health/ready 未就绪。修复后重新运行本命令。")


if __name__ == "__main__":
    try:
        # Both migration and provisioning share credentials in this checkout.
        lock_dir = ROOT / "tmp"
        lock_dir.mkdir(exist_ok=True)
        with (lock_dir / "deploy.lock").open("a+b") as lock:
            try:
                if os.name == "nt":
                    import msvcrt
                    lock.seek(0)
                    msvcrt.locking(lock.fileno(), msvcrt.LK_NBLCK, 1)
                else:
                    import fcntl
                    fcntl.flock(lock.fileno(), fcntl.LOCK_EX | fcntl.LOCK_NB)
            except OSError:
                sys.exit("当前目录已有部署正在运行，请等待完成后再试。")
            deploy()
    except FileNotFoundError:
        sys.exit("找不到部署所需的命令或文件，请确认已安装 Docker 并使用完整的项目目录。")
    except subprocess.CalledProcessError as error:
        sys.exit(f"部署中止（退出码 {error.returncode}）。请检查上方错误，修复后重新运行。")
