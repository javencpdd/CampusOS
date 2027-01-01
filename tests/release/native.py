"""Run a packaged Linux candidate in a disposable, non-system prefix."""
import argparse
import contextlib
import os
from pathlib import Path
import re
import secrets
import shutil
import subprocess
import sys
import tempfile
from urllib.parse import urlparse
from urllib.request import build_opener, ProxyHandler

from support import Candidate, invoke, require, wait_for


class Cluster:
    """Only the PostgreSQL supplied by with-test-postgres.sh is eligible."""

    def __init__(self):
        self.container = os.environ["CAMPUSOS_TEST_POSTGRES_CONTAINER"]
        require(re.fullmatch(r"[a-f0-9]{64}", self.container), "expected a disposable container")
        purpose = invoke(["docker", "inspect", "--format",
                          '{{index .Config.Labels "campusos.purpose"}}', self.container]).strip()
        require(purpose == "isolated-test", "database is not an isolated fixture")
        url = urlparse(os.environ["CAMPUSOS_TEST_DATABASE_URL"])
        self.host = invoke(["docker", "port", self.container, "5432/tcp"]).strip()
        require(url.hostname == "127.0.0.1" and self.host == f"127.0.0.1:{url.port}"
                and re.fullmatch(r"/campusos_test_[0-9a-f]+", url.path), "unexpected test endpoint")
        self.user = "owner_" + secrets.token_hex(6)
        self.password = secrets.token_hex(24)
        self.query("postgres", f"CREATE ROLE {self.user} LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE "
                               f"PASSWORD '{self.password}'")

    def query(self, db, sql):
        return invoke(["docker", "exec", "-i", self.container, "psql", "-XqtA", "-v", "ON_ERROR_STOP=1",
                       "-U", "postgres", "-d", db], stdin=sql + "\n").strip()

    def database(self):
        name = "trial_" + secrets.token_hex(6)
        self.query("postgres", f"CREATE DATABASE {name} OWNER {self.user} TEMPLATE template0 ENCODING 'UTF8'")
        return f"postgres://{self.user}:{self.password}@{self.host}/{name}?sslmode=disable"


class Installation:
    def __init__(self, root, candidate):
        self.prefix = root / "opt/campusos"
        self.current = self.prefix / "current"
        self.candidate = candidate
        self.extracted = candidate.unpack(root / "unpacked")
        config = self.extracted / "deploy/native/modular"
        self.tool = [sys.executable, "-B", config / "releases.py", "--prefix", self.prefix]
        lines = (config / "instance.env.example").read_text().splitlines()
        self.defaults = dict(line.split("=", 1) for line in lines if line.startswith("CAMPUSOS_"))
        require(not self.defaults["CAMPUSOS_DATABASE_URL"], "template must not contain access credentials")
        self.install(candidate, self.extracted)
        self.choose(candidate, "none")
        if shutil.which("systemd-analyze"):
            unit = root / "campusos.service"
            body = (config / unit.name).read_text().replace("/opt/campusos/current", str(self.current))
            unit.write_text(body)
            invoke(["systemd-analyze", "--man=no", "verify", unit])
            print("systemd unit validated with temporary program path")

    def install(self, candidate, source):
        revision = invoke([*self.tool, "install", source, "--manifest", candidate.manifest]).strip()
        require(revision == candidate.revision, "wrong installed version")

    def choose(self, candidate, previous, good=True):
        invoke([*self.tool, "select", candidate.revision, "--from", previous, "--manifest",
                candidate.manifest], good=good)
        if good:
            actual = invoke([self.current / "bin/campusosctl", "version", "--revision"]).strip()
            require(actual == candidate.revision, "unexpected selected program")


class Native:
    def __init__(self, root, install, cluster):
        self.install = install
        self.cluster = cluster
        self.data = root / ("private-" + secrets.token_hex(4))
        self.data.mkdir(mode=0o700)
        self.url = cluster.database()
        self.env = dict(install.defaults, CAMPUSOS_DATABASE_URL=self.url, CAMPUSOS_DATA_DIR=str(self.data),
                        CAMPUSOS_HTTP_ADDR="127.0.0.1:0", CAMPUSOS_SECURE_COOKIES="false")

    def ctl(self, *args, good=True, stdin="", additional=None):
        return invoke(["./bin/campusosctl", "instance", *args], cwd=self.install.current, stdin=stdin,
                      env={**self.env, **(additional or {})}, good=good)

    def rejects_start(self):
        return invoke(["./bin/server"], cwd=self.install.current, env=self.env, good=False, timeout=18)

    @contextlib.contextmanager
    def serving(self):
        with tempfile.TemporaryFile() as log:
            server = subprocess.Popen(["./bin/server"], cwd=self.install.current, env=self.env,
                                      stdin=subprocess.DEVNULL, stderr=log, stdout=log)
            try:
                def started():
                    require(server.poll() is None, "service exited before readiness")
                    match = re.search(rb"listening on (127[.]0[.]0[.]1:[0-9]+)", os.pread(log.fileno(), 8192, 0))
                    return match and "http://" + match[1].decode()
                root = wait_for(started, "native listener")
                yield root
            finally:
                if server.poll() is None:
                    server.terminate()
                try:
                    code = server.wait(timeout=15)
                except subprocess.TimeoutExpired:
                    server.kill()
                    server.wait()
                    raise
                require(code == 0, "unclean shutdown")

    def pause_database(self, paused):
        invoke(["docker", "pause" if paused else "unpause", self.cluster.container])


def smoke(candidate):
    with tempfile.TemporaryDirectory(prefix="campusos-native-") as directory:
        root = Path(directory).resolve()
        app = Native(root, Installation(root, candidate), Cluster())
        require("not initialized" in app.rejects_start(), "missing empty-database rejection")
        require(f"{candidate.migration:06d}" in app.ctl("init"), "unexpected migration")
        require("applied 0" in app.ctl("init"), "migration repeated")
        app.ctl("admin-init", "--login", "operator", "--name", "本地验收", "--password-stdin",
                stdin=secrets.token_hex(16) + "\n")
        with app.serving() as url:
            client = build_opener(ProxyHandler({}))
            for path, code in [("/livez", 204), ("/readyz", 204), ("/", 200), ("/admin/operations", 200)]:
                with client.open(url + path, timeout=5) as result:
                    require(result.status == code, f"incorrect status for {path}")
                    if code == 200:
                        target = b'"/admin/assets/' if path.startswith("/admin") else b'"/assets/'
                        require(target in result.read(), f"incorrect SPA for {path}")
            app.ctl("init", good=False)
        require((app.data / "objects/.volume-id").is_file(), "missing volume marker")
        app.ctl("assets", "check")
        print("native smoke passed with PostgreSQL database owner", candidate.revision)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory")
    parser.add_argument("--checksum", required=True)
    args = parser.parse_args()
    smoke(Candidate(args.directory, args.checksum))
