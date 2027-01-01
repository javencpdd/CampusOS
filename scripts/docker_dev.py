"""Shared launcher for an isolated development site. No ambient dotenv."""
import argparse
import os
from pathlib import Path
import re
import secrets
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
BASE = ROOT / "deploy/docker"
TEMPLATE = BASE / ".env.dev.example"
MANAGEMENT_TEMPLATE = BASE / "management.env.example"
MANAGEMENT_KEY = re.compile(
    r"CAMPUSOS_(ADMIN_EXTENSION_KEYS|MODEL_CATALOG|MAIL_RELAY|REGISTRATION|"
    r"(MODEL_TOKEN|MAIL_TOKEN|MAIL_SEAL)_[A-Z0-9_]{1,48})"
)
HOME = Path(os.environ.get("CAMPUSOS_DEV_HOME", BASE / ".site-dev")).absolute()
SERVICES = ("api", "web", "admin", "docs", "database")


def read_settings(path):
    values = {}
    for line in path.read_text(encoding="utf-8-sig").splitlines():
        if not line or line.startswith("#"):
            continue
        key, _, value = line.partition("=")
        if key in values or not re.fullmatch(r"CAMPUSOS_DEV_[A-Z_]+", key) or not value:
            raise ValueError(f"invalid or repeated setting in {path.name}")
        values[key] = value
    return values


def validate(settings):
    if settings.keys() != read_settings(TEMPLATE).keys():
        raise ValueError("use a complete site settings file from setup")
    project = settings["CAMPUSOS_DEV_PROJECT"]
    if not re.fullmatch(r"campusos-site-[a-z0-9][a-z0-9-]{0,24}", project):
        raise ValueError("choose a new campusos-site-<name> project")
    if settings["CAMPUSOS_DEV_GO_STAGE"] not in ("api", "api-local"):
        raise ValueError("select api or api-local")
    allow = settings["CAMPUSOS_DEV_ALLOW_LAN"]
    if allow not in ("true", "false"):
        raise ValueError("LAN switch must be true or false")
    ports = set()
    for key, value in settings.items():
        if key.endswith("_PORT"):
            if not re.fullmatch(r"[1-9][0-9]{3,4}", value) or not 1024 <= int(value) <= 65535 or value in ports:
                raise ValueError(f"invalid or duplicate port for {key}")
            ports.add(value)
        elif key.endswith("_BIND") and value != "127.0.0.1":
            if allow != "true" or value != "0.0.0.0":
                raise ValueError(f"{key} requires an explicit LAN opt-in")
    return project


def setup(folder):
    if folder.exists() or folder.is_symlink():
        raise ValueError("refusing to replace an existing development directory")
    with tempfile.TemporaryDirectory(dir=folder.parent) as base:
        draft = Path(base) / "site"
        draft.mkdir(mode=0o700)
        (draft / "settings.env").write_bytes(TEMPLATE.read_bytes())
        management = draft / "management.env"
        management.write_bytes(MANAGEMENT_TEMPLATE.read_bytes())
        management.chmod(0o600)
        for name in ("database", "application"):
            path = draft / name
            path.write_text(secrets.token_hex(32) + "\n", encoding="ascii")
            # Individual secret files are mounted into containers with different UIDs.
            path.chmod(0o444)
        draft.rename(folder)


def management_settings(folder):
    path = folder / "management.env"
    if path.is_symlink():
        raise ValueError("management.env must be a regular file")
    if not path.exists():
        # Pre-existing dev projects keep their original settings and secrets.
        return MANAGEMENT_TEMPLATE, "unset"
    if not path.is_file() or path.stat().st_size > 128 * 1024:
        raise ValueError("invalid management.env file or size")
    seen = set()
    for line in path.read_bytes().decode("utf-8").split("\n"):
        line = line.removesuffix("\r")
        if not line or line.startswith("#"):
            continue
        key, separator, value = line.partition("=")
        if (not separator or key in seen or not MANAGEMENT_KEY.fullmatch(key)
                or "\x00" in value or "\r" in value):
            raise ValueError("invalid or duplicate setting in management.env")
        seen.add(key)
    # Recreate the API container on edits, including editors using rename().
    return path, str(path.stat().st_mtime_ns)


def config(folder, *, control_only=False):
    if folder.resolve() != folder or not folder.is_dir():
        raise ValueError("run docker-dev setup once in a fresh private directory")
    for name in ("settings.env", "database", "application"):
        file = folder / name
        if file.is_symlink() or not file.is_file():
            raise ValueError("incomplete development directory")
    if os.name == "posix" and folder.stat().st_mode & 0o077:
        raise ValueError("development directory requires mode 0700")
    settings = read_settings(folder / "settings.env")
    project = validate(settings)
    env = {k: v for k, v in os.environ.items() if not k.startswith(("COMPOSE_", "CAMPUSOS_", "POSTGRES_"))}
    management, revision = (MANAGEMENT_TEMPLATE, "control") if control_only else management_settings(folder)
    env.update(settings, CAMPUSOS_DEV_HOME=folder.as_posix(), COMPOSE_DISABLE_ENV_FILE="true",
               CAMPUSOS_DEV_MANAGEMENT_FILE=management.as_posix(), CAMPUSOS_DEV_MANAGEMENT_VERSION=revision)
    return ["docker", "compose", "-p", project, "--env-file", str(folder / "settings.env"),
            "-f", str(ROOT / "compose.dev.yml")], env


def build(command, env):
    if env["CAMPUSOS_DEV_GO_STAGE"] == "api-local":
        # Use a fresh directory and the host's verified module cache. No bind
        # mount of GOPATH or host build caches into the container.
        parent = ROOT / "build/dev-cache"
        parent.mkdir(parents=True, exist_ok=True)
        with tempfile.TemporaryDirectory(dir=parent) as folder:
            scratch = Path(folder) / "vendor"
            subprocess.run(["go", "mod", "vendor", "-o", str(scratch)], cwd=ROOT,
                           env=dict(env, GOWORK="off", GOPROXY="off"), check=True)
            shared = parent / "vendor"
            if shared.exists() or shared.is_symlink():
                raise ValueError("build/dev-cache/vendor already in use")
            scratch.rename(shared)
            try:
                subprocess.run([*command, "build", "api"], env=env, cwd=ROOT, check=True)
            finally:
                shared.rename(scratch)
        subprocess.run([*command, "build", "web"], env=env, cwd=ROOT, check=True)
    else:
        subprocess.run([*command, "build", "api", "web"], cwd=ROOT, env=env, check=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", nargs="?", default="up", choices=(
        "setup", "config", "ps", "logs", "lan-check", "build", "rebuild", "up", "down", "status", "admin-init", "model-mock"))
    parser.add_argument("args", nargs="*")
    parser.add_argument("--start", action="store_true")
    args = parser.parse_args()
    action = args.action
    if args.start and action != "setup":
        parser.error("--start only applies to setup")
    if action == "setup" and not HOME.exists():
        setup(HOME)
    command, env = config(HOME, control_only=action in ("down", "ps", "logs"))
    if action == "setup":
        print(f"Development settings in {HOME / 'settings.env'}")
        if not args.start:
            return
        action = "rebuild"

    def compose(*params):
        subprocess.run([*command, *params], cwd=ROOT, env=env, check=True)

    if action == "logs":
        if not set(args.args) <= set(SERVICES):
            parser.error("invalid service")
        return compose("logs", "--tail=150", *args.args)
    if action in ("status", "admin-init"):
        extra = []
        if action == "admin-init":
            if len(args.args) != 2:
                parser.error("admin-init LOGIN DISPLAY_NAME")
            extra = ["--login", args.args[0], "--name", args.args[1]]
        return compose("exec", "api", "/usr/local/bin/dev-api", "instance", action, *extra)
    if args.args:
        parser.error("unexpected arguments")
    if action == "model-mock":
        return compose("exec", "--user", "65534:65534", "api", "python3", "-I", "-B",
                       "/src/contracts/inference/admin/mock_provider.py")
    if action in ("config", "lan-check"):
        compose("config", "--quiet")
        for service in SERVICES[1:4]:
            prefix = "CAMPUSOS_DEV_" + service.upper()
            print(service, env[prefix + "_BIND"], env[prefix + "_PORT"])
        return
    if action in ("build", "rebuild"):
        build(command, env)
        if action == "build":
            return
        action = "up"
    if action == "up":
        return compose("up", "-d", "--no-build", "--wait", "--wait-timeout", "240")
    compose(action)


if __name__ == "__main__":
    try:
        main()
    except (ValueError, OSError, subprocess.CalledProcessError) as exc:
        print(f"Development stack error: {exc}", file=sys.stderr)
        sys.exit(1)
