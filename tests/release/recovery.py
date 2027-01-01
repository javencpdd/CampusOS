"""Rehearse a one-writer handoff with real HTTP data and packaged operations."""
import argparse
from concurrent.futures import ThreadPoolExecutor
from contextlib import ExitStack
from hashlib import sha256
from http.cookiejar import CookieJar
import json
from pathlib import Path
import secrets
from tempfile import TemporaryDirectory
from time import monotonic
from urllib.error import HTTPError
from urllib.request import HTTPCookieProcessor, ProxyHandler, Request, build_opener
from uuid import uuid4

from containers import Compose, inspect_image
from native import Cluster, Installation, Native
from support import Candidate, require


class Browser:
    def __init__(self, root, cookies=None):
        self.root = root
        self.cookies = cookies if cookies is not None else CookieJar()
        self.http = build_opener(ProxyHandler({}), HTTPCookieProcessor(self.cookies))

    def request(self, method, path, status, body=None):
        headers = {}
        if isinstance(body, dict):
            headers["Content-Type"] = "application/json"
            body = json.dumps(body).encode()
        elif body is not None:
            headers["Content-Type"] = "application/octet-stream"
        req = Request(self.root + path, body, headers, method=method)
        try:
            result = self.http.open(req, timeout=10)
        except HTTPError as response:
            result = response
        with result:
            require(result.code == status, f"{method} {path} returned {result.code}, expected {status}")
            return result.read()

    def json(self, method, path, status, **body):
        return json.loads(self.request(method, path, status, body or None))


def create_data(root, admin_password, member_password, release):
    admin = Browser(root)
    admin.json("POST", "/api/admin/session", 200, login="operator", password=admin_password)
    overview = admin.json("GET", "/api/admin/operations", 200)
    require(overview["revision"] == release.revision, "running source release differs")
    board = admin.json("POST", "/api/admin/boards", 201, commandId=str(uuid4()), name="恢复演练")
    member = Browser(root)
    member.json("POST", "/api/accounts", 201, login="member", displayName="演练成员", password=member_password)
    thread = add_post(member, board["id"], "停写前保存")
    original = "隔离演练文件\n".encode()
    checksum = sha256(original).hexdigest()
    file = member.json("POST", "/api/assets/reservations", 201, commandId=str(uuid4()),
                       name="复核.txt", size=len(original), sha256=checksum)
    uploaded = json.loads(member.request("PUT", "/api/assets/" + file["id"] + "/bytes", 200, original))
    doc = member.json("POST", "/api/documents", 201, commandId=str(uuid4()),
                      title="带原件的个人文档", file=uploaded)
    return board["id"], thread["id"], file["id"], doc, checksum, member.cookies, admin.cookies, overview["instance"]


def add_post(member, board, title, body="隔离实例交付验证"):
    return member.json("POST", "/api/threads", 201, commandId=str(uuid4()), boardId=board,
                       title=title, body=body, visibility="members")


def timed(function, *args, **kwargs):
    start = monotonic()
    result = function(*args, **kwargs)
    return result, round((monotonic() - start) * 1000)


def restore_instance(runner, app, candidate, source, snapshot, proof=None, action="restore", good=True):
    args = [action, "--snapshot", str(snapshot), "--sha256", candidate]
    if proof is not None:
        flag = "--confirm-epoch" if action == "activate" else "--epoch"
        args += ["--review", proof["review"], flag, proof["epoch"]]
    if runner == "docker":
        return app.ctl(*args, source=source, good=good)
    additional = {"CAMPUSOS_HANDOFF_SOURCE_URL": source.url, "CAMPUSOS_HANDOFF_SOURCE_DATA_DIR": str(source.data)}
    return app.ctl(*args, additional=additional, good=good)


def rehearse(platform, release, source, targets, snapshot):
    admin_password, member_password = secrets.token_hex(16), secrets.token_hex(16)
    source.ctl("init")
    source.ctl("admin-init", "--login", "operator", "--name", "演练管理员",
               "--password-stdin", stdin=admin_password + "\n")
    with source.serving() as url:
        data = create_data(url, admin_password, member_password, release)
        online = source.ctl("backup", "--output", str(snapshot), good=False)
        require("instance in use" in online, "backup against a live source was not refused as busy")

    board, thread, file, doc, file_hash, member_cookie, admin_cookie, original_instance = data
    stopped_at = monotonic()
    output, backup_ms = timed(source.ctl, "backup", "--output", str(snapshot))
    saved = json.loads(output)
    require(saved["objects"] == 1 and saved["epoch"] == original_instance["epoch"], "incorrect recovery point")
    pin = saved["sha256"]
    source.ctl("verify", "--snapshot", str(snapshot), "--sha256", pin)
    source.ctl("verify", "--snapshot", str(snapshot), "--sha256", "0" * 64, good=False)
    restore_instance(platform, targets[0], "0" * 64, source, snapshot, good=False)

    proofs, restore_ms = [], []
    for target in targets:
        output, elapsed = timed(restore_instance, platform, target, pin, source, snapshot)
        proof = json.loads(output)
        require(proof["state"] == "quarantined" and proof["objects"] == 1, "incorrect isolated restore")
        require(proof["instance"] == saved["instance"] and proof["sourceEpoch"] == saved["epoch"]
                and proof["epoch"] != saved["epoch"], "incorrect restored identity")
        require("quarantined" in target.rejects_start(), "isolated target started")
        proofs.append(proof)
        restore_ms.append(elapsed)
    require(proofs[0]["epoch"] != proofs[1]["epoch"], "restores reused the same epoch")

    # A live connection pool prevents both sealing the source and activating
    # the target. Only read the probes while holding the old writer open.
    with source.serving() as url:
        Browser(url).request("GET", "/readyz", 204)
        error = restore_instance(platform, targets[0], pin, source, snapshot, proofs[0], "activate", good=False)
        require("instance in use" in error, "handoff did not respect the source writer lock")
    require("quarantined" in targets[0].rejects_start(), "failed handoff opened its target")

    review_ms = []
    for target, proof in zip(targets, proofs):
        check, elapsed = timed(restore_instance, platform, target, pin, source, snapshot, proof, "review")
        states = json.loads(check)
        require(states["sourceState"] == "active" and states["targetState"] == "quarantined",
                "review changed writer state")
        review_ms.append(elapsed)

    def compete(index):
        try:
            output, elapsed = timed(restore_instance, platform, targets[index], pin, source,
                                    snapshot, proofs[index], "activate")
            result = json.loads(output)
            require(result["sourceState"] == "sealed" and result["targetState"] == "active",
                    "invalid activation result")
            return elapsed
        except RuntimeError as error:
            if "gave unexpected exit 1" not in str(error):
                raise
            return None

    with ThreadPoolExecutor(max_workers=2) as workers:
        times = list(workers.map(compete, (0, 1)))
    winners = [i for i, elapsed in enumerate(times) if elapsed is not None]
    require(len(winners) == 1, "expected exactly one active target")
    index = winners[0]
    require("sealed" in source.rejects_start(), "sealed source reopened")
    require("quarantined" in targets[1 - index].rejects_start(), "competing target started")

    with targets[index].serving() as url:
        Browser(url).request("GET", "/readyz", 204)
        ready_ms = round((monotonic() - stopped_at) * 1000)
        Browser(url, member_cookie).request("GET", "/api/session", 401)
        Browser(url, admin_cookie).request("GET", "/api/admin/session", 401)
        member = Browser(url)
        member.json("POST", "/api/session", 200, login="member", password=member_password)
        subject = member.json("GET", "/api/threads/" + thread, 200)
        require(subject["title"] == "停写前保存", "restored post differs")
        paths = ["/api/assets/" + file + "/bytes",
                 "/api/documents/" + doc["id"] + "/original?revision=" + str(doc["revision"])]
        for path in paths:
            require(sha256(member.request("GET", path, 200)).hexdigest() == file_hash,
                    "restored original differs")
        admin = Browser(url)
        admin.json("POST", "/api/admin/session", 200, login="operator", password=admin_password)
        overview = admin.json("GET", "/api/admin/operations", 200)
        new = overview["instance"]
        require(overview["revision"] == release.revision and new["id"] == saved["instance"]
                and new["epoch"] == proofs[index]["epoch"] and new["restored"],
                "owner overview points at the wrong instance or release")
        new_post = add_post(member, board, "放行后写入")
        require(new_post["id"] != thread, "target did not accept a new write")
    require("sealed" in source.rejects_start(), "source reopened after target writes")
    report = {
        "platform": platform, "revision": release.revision, "schema": saved["schema"],
        "recovery_point_utc": saved["created"], "backup_manifest_sha256": pin,
        "tables": saved["tables"], "objects": saved["objects"], "object_bytes": saved["objectBytes"],
        "original_sha256": file_hash, "backup_ms": backup_ms, "restore_ms": restore_ms,
        "review_ms": review_ms, "activate_ms": times[index], "exercise_to_ready_ms": ready_ms,
        "retained": ["post", "document binding", "original file", "owner login"],
        "verified": ["online backup refusal", "wrong snapshot checksum refusal", "quarantine",
                     "live source lock", "two-candidate race", "source seal",
                     "revoked user and admin sessions", "new target write"],
    }
    print(json.dumps(report, ensure_ascii=False), flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("platform", choices=("native", "docker"))
    parser.add_argument("directory")
    parser.add_argument("--checksum", required=True)
    args = parser.parse_args()
    candidate = Candidate(args.directory, args.checksum)
    with TemporaryDirectory(prefix="campusos-handoff-") as tmp, ExitStack() as stack:
        root = Path(tmp).resolve()
        if args.platform == "native":
            cluster = Cluster()
            install = Installation(root, candidate)
            source, *targets = [Native(root, install, cluster) for _ in range(3)]
            source.env.update(CAMPUSOS_REGISTRATION="open", CAMPUSOS_LOCAL_WORKERS="off")
            snapshot = root / "snapshot"
        else:
            print("validated image", inspect_image(candidate))
            projects = [Compose(root, candidate) for _ in range(3)]
            projects[0].configure("CAMPUSOS_REGISTRATION", "open")
            for project in projects:
                project.configure("CAMPUSOS_LOCAL_WORKERS", "off")
            source, *targets = [stack.enter_context(project.available()) for project in projects]
            for target in targets:
                target.config(source=source)
            snapshot = Path("/mnt/campusos-backups/trial")
        rehearse(args.platform, candidate, source, targets, snapshot)


if __name__ == "__main__":
    main()
