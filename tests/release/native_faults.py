"""Exercise packaged native releases with a disposable PostgreSQL instance."""
import argparse
import hashlib
from http.cookiejar import CookieJar
import json
from pathlib import Path
import secrets
import sys
import tempfile
from time import monotonic
from urllib.error import HTTPError
from urllib.request import HTTPCookieProcessor, ProxyHandler, Request, build_opener
from uuid import uuid4

from native import Cluster, Installation, Native
from support import Candidate, digest, invoke, require, wait_for


class Client:
    def __init__(self):
        self.http = build_opener(ProxyHandler({}), HTTPCookieProcessor(CookieJar()))

    def request(self, root_url, path, expected, method="GET", body=None):
        headers = {}
        if isinstance(body, bytes):
            headers["Content-Type"] = "application/octet-stream"
        elif body is not None:
            body = json.dumps(body).encode("utf-8")
            headers["Content-Type"] = "application/json"
        request = Request(root_url + path, data=body, headers=headers, method=method)
        try:
            response = self.http.open(request, timeout=5)
        except HTTPError as error:
            response = error
        with response:
            require(response.code == expected, f"{method} {path} returned {response.code}, expected {expected}")
            return response.read()

    def json(self, root_url, path, expected=200, method="GET", body=None):
        return json.loads(self.request(root_url, path, expected, method, body))


def migration_set(candidate):
    return {p.name: digest(p) for p in (candidate.runtime / "migrations").glob("*.sql")}


def reject_damaged_install(root, candidate):
    damaged = candidate.unpack(root / "damaged")
    (damaged / "web/index.html").write_bytes(b"damaged rehearsal input\n")
    prefix = root / "rejected"
    script = candidate.runtime / "deploy/native/modular/releases.py"
    error = invoke([sys.executable, "-B", script, "--prefix", prefix, "install", damaged,
                    "--manifest", candidate.manifest], good=False)
    require("file differs from manifest: web/index.html" in error, "wrong installation failure")
    require(not prefix.exists(), "first failed install left an installation")


def seed(app, root_url, owner, member, password):
    owner.json(root_url, "/api/admin/session", method="POST",
               body={"login": "operator", "password": password})
    board = owner.json(root_url, "/api/admin/boards", 201, "POST",
                       {"commandId": str(uuid4()), "name": "回切演练"})
    member.json(root_url, "/api/accounts", 201, "POST",
                {"displayName": "演练用户", "login": "trialuser", "password": secrets.token_hex(16)})
    body = "程序切换前写入的帖子。"
    thread = member.json(root_url, "/api/threads", 201, "POST",
                         {"commandId": str(uuid4()), "boardId": board["id"], "title": "程序回切",
                          "body": body, "visibility": "members"})
    original = "程序切换前保存的原件。\n".encode("utf-8")
    checksum = hashlib.sha256(original).hexdigest()
    file = member.json(root_url, "/api/assets/reservations", 201, "POST",
                       {"commandId": str(uuid4()), "name": "rollback.txt", "size": len(original),
                        "sha256": checksum})
    file_url = f"/api/assets/{file['id']}/bytes"
    member.json(root_url, file_url, 200, "PUT", original)
    return f"/api/threads/{thread['id']}", body, file_url, checksum, digest(app.data / "objects/.volume-id")


def check_instance(app, root_url, owner, member, seed_state, candidate):
    owner.request(root_url, "/livez", 204)
    owner.request(root_url, "/readyz", 204)
    owner.request(root_url, "/admin/operations", 200)
    overview = owner.json(root_url, "/api/admin/operations")
    require(overview["revision"] == candidate.revision, "HTTP served an unexpected release")
    require(overview["instance"]["migration"] == candidate.migration, "schema changed")
    thread_url, body, file_url, checksum, volume = seed_state
    require(member.json(root_url, thread_url)["body"] == body, "thread changed during switch")
    actual = hashlib.sha256(member.request(root_url, file_url, 200)).hexdigest()
    require(actual == checksum, "original changed during switch")
    require(digest(app.data / "objects/.volume-id") == volume, "original volume marker changed")
    return overview["instance"]


def probe_outage(app, root_url, owner):
    app.pause_database(True)
    try:
        owner.request(root_url, "/livez", 204)
        started = monotonic()
        owner.request(root_url, "/readyz", 503)
        unavailable = round((monotonic() - started) * 1000)
        owner.request(root_url, "/livez", 204)
    finally:
        app.pause_database(False)
    started = monotonic()

    def ready():
        try:
            with owner.http.open(root_url + "/readyz", timeout=2) as response:
                return response.code == 204
        except HTTPError as err:
            if err.code != 503:
                raise
            err.close()
            return False

    wait_for(ready, "PostgreSQL readiness after unpause", seconds=20)
    return unavailable, round((monotonic() - started) * 1000)


def rehearse(candidate, previous):
    require(candidate.revision != previous.revision, "use two distinct releases")
    migrations = migration_set(candidate)
    require(bool(migrations) and migrations == migration_set(previous), "use identical migration chains")
    with tempfile.TemporaryDirectory(prefix="campusos-native-faults-") as directory:
        root = Path(directory).resolve()
        reject_damaged_install(root, candidate)
        install = Installation(root, previous)
        app = Native(root, install, Cluster())
        app.env.update(CAMPUSOS_REGISTRATION="open", CAMPUSOS_LOCAL_WORKERS="off")
        failure = app.rejects_start()
        require("not initialized" in failure, "did not reject a fresh database at startup")
        require(not any(app.data.iterdir()), "failed startup wrote originals")
        require(f"{previous.migration:06d}" in app.ctl("init"), "unexpected migration")
        password = secrets.token_hex(16)
        app.ctl("admin-init", "--login", "operator", "--name", "演练管理员", "--password-stdin",
                stdin=password + "\n")

        owner, member = Client(), Client()
        with app.serving() as root_url:
            seed_state = seed(app, root_url, owner, member, password)
            first_instance = check_instance(app, root_url, owner, member, seed_state, previous)

        install.install(candidate, candidate.unpack(root / "candidate"))
        transition = monotonic()
        install.choose(candidate, previous.revision)
        install.choose(previous, previous.revision, good=False)
        with app.serving() as root_url:
            require(check_instance(app, root_url, owner, member, seed_state, candidate) == first_instance,
                    "instance changed during program switch")
            switch_ms = round((monotonic() - transition) * 1000)
            not_ready_ms, ready_again_ms = probe_outage(app, root_url, owner)

        transition = monotonic()
        install.choose(previous, candidate.revision)
        with app.serving() as root_url:
            require(check_instance(app, root_url, owner, member, seed_state, previous) == first_instance,
                    "instance changed during program rollback")
            rollback_ms = round((monotonic() - transition) * 1000)
        app.ctl("assets", "check")

        print(json.dumps({
            "platform": "linux-amd64", "migration": candidate.migration,
            "candidate": candidate.revision, "baseline": previous.revision,
            "damagedInstallRejected": True, "uninitializedStartupRejected": True,
            "staleSwitchRejected": True, "outageLiveStatus": 204, "outageReadyStatus": 503,
            "recoveredReadyStatus": 204, "outageReadyResponseMs": not_ready_ms,
            "readyAfterDatabaseUnpauseMs": ready_again_ms, "switchAndVerifyMs": switch_ms,
            "rollbackAndVerifyMs": rollback_ms, "instancePreserved": True,
            "sessionsPreserved": True, "threadPreserved": True, "originalPreserved": True,
        }, sort_keys=True))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory")
    parser.add_argument("--checksum", required=True)
    parser.add_argument("--previous", required=True)
    parser.add_argument("--previous-checksum", required=True)
    args = parser.parse_args()
    rehearse(Candidate(args.directory, args.checksum), Candidate(args.previous, args.previous_checksum))
