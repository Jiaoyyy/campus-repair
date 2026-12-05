"""Run the work-order regression in a fresh Compose project on a loopback port."""
import os
from pathlib import Path
import secrets
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]


def main():
    project = f"repair-{secrets.token_hex(8)}-check"
    with tempfile.TemporaryDirectory() as directory:
        envfile = Path(directory) / "check.env"
        settings = {}
        for line in (ROOT / ".env.example").read_text().splitlines():
            if line and not line.startswith("#") and "=" in line:
                key, value = line.split("=", 1)
                if key.endswith(("_PASSWORD", "_SECRET")):
                    value = secrets.token_hex(32)
                settings[key] = value
        settings.update(COMPOSE_PROJECT_NAME=project, BACKEND_IMAGE=f"{project}:test")
        envfile.write_text("".join(f"{key}={value}\n" for key, value in settings.items()))
        override = Path(directory) / "ports.yaml"
        override.write_text('services:\n  api:\n    ports: ["127.0.0.1::8080"]\n')
        # Compose gives exported variables priority over an explicit env file.
        env = {k: v for k, v in os.environ.items() if k not in settings and not k.startswith("COMPOSE_")}
        compose = ["docker", "compose", "-p", project, "--env-file", str(envfile),
                   "-f", "compose.yaml", "-f", str(override)]

        def run(*args, capture=False):
            return subprocess.run(args, cwd=ROOT, env=env, check=True, text=True,
                                  stdout=subprocess.PIPE if capture else None).stdout

        try:
            run(*compose, "up", "--build", "--wait", "--wait-timeout", "180", "api")
            binding = run(*compose, "port", "api", "8080", capture=True).strip()
            host, port = binding.rsplit(":", 1)
            if host != "127.0.0.1" or not port.isdigit():
                raise RuntimeError("Unexpected isolated API binding")
            settings["WEB_PORT"] = port
            envfile.write_text("".join(f"{key}={value}\n" for key, value in settings.items()))
            run(sys.executable, "-I", "apitest/verify_manual.py", "--env-file", str(envfile),
                "--project", project)
        finally:
            run(*compose, "down", "--volumes")
            # Only this run owns the uniquely tagged API image.
            if subprocess.run(["docker", "image", "inspect", settings["BACKEND_IMAGE"]],
                              stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL).returncode == 0:
                run("docker", "image", "rm", settings["BACKEND_IMAGE"])


if __name__ == "__main__":
    main()
