"""Disposable Compose projects. Never operate on a provided project or volume."""
import argparse
import contextlib
import json
import os
from pathlib import Path
import re
import secrets
import sys
import tempfile
from urllib.request import build_opener, ProxyHandler

from support import Candidate, invoke, require


def image_name(candidate):
    return "campusos-modular:" + candidate.revision


def inspect_image(candidate):
    raw = invoke(["docker", "image", "inspect", image_name(candidate)])
    image = json.loads(raw)[0]
    config = image["Config"]
    labels = config["Labels"]
    require(config["User"] == "10001:10001", "unexpected runtime user")
    require(labels["org.opencontainers.image.revision"] == candidate.revision, "different image revision")
    require(labels["org.campusos.runtime.manifest"] == candidate.manifest, "different image manifest")
    require(not any(item.startswith(("CAMPUSOS_DATABASE_URL=", "POSTGRES_PASSWORD="))
                    for item in config["Env"]), "image contains instance settings")
    return image["Id"]


class Compose:
    def __init__(self, root, candidate):
        self.candidate = candidate
        self.project = "campusos-rehearsal-" + secrets.token_hex(7)
        self.directory = root / self.project
        self.env = {k: v for k, v in os.environ.items() if not k.startswith(("COMPOSE_", "CAMPUSOS_", "POSTGRES_"))}
        prepare = candidate.runtime / "deploy/docker/modular/prepare.py"
        invoke([sys.executable, "-I", prepare, self.directory, "--project", self.project, "--port", "0"])
        self.configure("CAMPUSOS_SECURE_COOKIES", "false")
        self.secrets = [(self.directory / "secrets" / name).read_text().strip() for name in ("database", "application")]
        require(len(set(self.secrets)) == 2 and all(len(s) == 64 for s in self.secrets), "bad local credentials")

    def configure(self, key, value):
        file = self.directory / "instance.env"
        content, count = re.subn("^" + key + "=.*$", key + "=" + value, file.read_text(), flags=re.MULTILINE)
        require(count == 1, "setting not in template")
        file.write_text(content)

    def compose(self, *args, source=None, **kwargs):
        options = ["docker", "compose", "--env-file", "stack.env", "--project-name", self.project,
                   "--profile", "maintenance", "--file", "compose.yaml"]
        env = self.env.copy()
        if source:
            options.extend(["--file", "handoff.yaml"])
            env.update(CAMPUSOS_SOURCE_PROJECT=source.project, CAMPUSOS_SOURCE_DIRECTORY=str(source.directory))
        return invoke([*options, *args], cwd=self.directory, env=env, **kwargs)

    def config(self, source=None):
        text = self.compose("config", "--format", "json", source=source)
        require(all(secret not in text for secret in self.secrets), "configuration exposes secrets")
        services = json.loads(text)["services"]
        site, db, ctl = services["site"], services["database"], services["ctl"]
        require(not db.get("ports") and not ctl.get("ports"), "unexpected public database or CLI")
        require(len(site["ports"]) == 1 and site["ports"][0]["host_ip"] == "127.0.0.1", "unexpected binding")
        require(site["read_only"] and site["user"] == "10001:10001", "writable site image or unexpected user")
        require({v["target"] for v in site["volumes"]} == {"/var/lib/campusos"}, "extra site mount")
        require([s["source"] for s in site["secrets"]] == ["application_password"], "unexpected site secret")
        mounts = {v["target"]: v.get("read_only", False) for v in ctl["volumes"]}
        expected = {"/var/lib/campusos": False, "/mnt/campusos-backups": bool(source)}
        if source:
            expected["/mnt/campusos-source"] = True
            require(set(ctl["networks"]) == {"backend", "source"}, "missing offline network")
        require(mounts == expected, "incorrect maintenance mounts")

    @contextlib.contextmanager
    def available(self):
        self.config()
        for command in (["ps", "-a"], ["network", "ls"], ["volume", "ls"]):
            found = invoke(["docker", *command, "-q", "--filter", "label=com.docker.compose.project=" + self.project])
            require(not found.strip(), "test project already exists")
        try:
            self.compose("up", "-d", "--wait", "--wait-timeout", "60", "database")
            yield self
        finally:
            # Only our random test project, never a caller-selected name.
            self.compose("down", "--volumes", "--remove-orphans", "--timeout", "15")

    def ctl(self, *args, good=True, stdin="", source=None):
        return self.compose("run", "--rm", "-T", "--no-deps", "ctl", "instance", *args,
                            good=good, stdin=stdin, source=source)

    def rejects_start(self):
        return self.compose("run", "--rm", "-T", "--no-deps", "site", "server", good=False, timeout=25)

    def query(self, sql):
        return self.compose("exec", "-T", "database", "psql", "-XqtA", "-v", "ON_ERROR_STOP=1",
                            "-U", "postgres", "-d", "campusos", stdin=sql + "\n").strip()

    @contextlib.contextmanager
    def serving(self):
        try:
            self.compose("up", "-d", "--wait", "--wait-timeout", "60", "site")
            addr = self.compose("port", "site", "18100").strip()
            require(re.fullmatch(r"127[.]0[.]0[.]1:[0-9]+", addr), "non-loopback service")
            yield "http://" + addr
        finally:
            self.compose("stop", "site")

    def pause_database(self, paused):
        self.compose("pause" if paused else "unpause", "database")


def smoke(candidate):
    print("validated image", inspect_image(candidate))
    with tempfile.TemporaryDirectory(prefix="campusos-container-") as tmp:
        root = Path(tmp).resolve()
        with Compose(root, candidate).available() as app:
            require(app.query("SELECT rolsuper FROM pg_roles WHERE rolname='campusos'") == "f", "privileged login")
            require("not initialized" in app.rejects_start(), "expected an empty database")
            require(f"{candidate.migration:06d}" in app.ctl("init"), "unexpected migration")
            app.ctl("admin-init", "--login", "operator", "--name", "本地验收", "--password-stdin",
                    stdin=secrets.token_hex(16) + "\n")
            with app.serving() as root_url:
                client = build_opener(ProxyHandler({}))
                for path, status in [("/", 200), ("/admin/", 200), ("/readyz", 204), ("/livez", 204)]:
                    with client.open(root_url + path, timeout=5) as res:
                        require(res.status == status, "unexpected service status")
                uid = app.compose("exec", "-T", "site", "id", "-u").strip()
                require(uid == "10001", "unexpected service UID")
                app.ctl("init", good=False)
            app.ctl("assets", "check")
            Compose(root, candidate).config(source=app)
            print("isolated Docker smoke passed", candidate.revision)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory")
    parser.add_argument("--checksum", required=True)
    args = parser.parse_args()
    smoke(Candidate(args.directory, args.checksum))
