"""Exercise a cold migration from an independently verified earlier modular release.

Only the isolated database container created by with-test-postgres.sh is eligible.
The two releases never write at the same time. Secrets and row IDs stay in memory.
"""
import argparse
import json
from hashlib import sha256
from pathlib import Path
from secrets import token_hex
from tempfile import TemporaryDirectory
from urllib.parse import urlparse
from uuid import uuid4

from native import Cluster, Installation, Native
from recovery import Browser, create_data, restore_instance
from support import Candidate, require


def upgrade(current, previous):
    require(previous.migration < current.migration, "expected an earlier migration level")
    with TemporaryDirectory(prefix="campusos-upgrade-") as temp:
        root = Path(temp).resolve()
        cluster = Cluster()
        prior, next_dir = root / "prior", root / "next"
        prior.mkdir()
        next_dir.mkdir()
        old, new = Installation(prior, previous), Installation(next_dir, current)
        source = Native(prior, old, cluster)
        target = Native(next_dir, old, cluster)
        source.env.update(CAMPUSOS_REGISTRATION="open", CAMPUSOS_LOCAL_WORKERS="off")
        target.env.update(CAMPUSOS_LOCAL_WORKERS="off")
        operator, password = token_hex(16), token_hex(16)
        source.ctl("init")
        source.ctl("admin-init", "--login", "operator", "--name", "独立演练管理员",
                   "--password-stdin", stdin=operator + "\n")
        with source.serving() as url:
            board, thread, file, doc, digest, member_cookie, admin_cookie, before = create_data(
                url, operator, password, previous)
            private = Browser(url, member_cookie).json(
                "POST", "/api/threads", 201, commandId=str(uuid4()), boardId=board,
                title="仅本人可见", body="不得公开", visibility="owner")
            owner = Browser(url, admin_cookie)
            owner.request("GET", "/api/admin/scope", 200)

        snapshot = root / "snapshot"
        saved = json.loads(source.ctl("backup", "--output", str(snapshot)))
        checksum = saved["sha256"]
        source.ctl("verify", "--snapshot", str(snapshot), "--sha256", checksum)
        proof = json.loads(restore_instance("native", target, checksum, source, snapshot))
        restore_instance("native", target, checksum, source, snapshot, proof, "review")
        restore_instance("native", target, checksum, source, snapshot, proof, "activate")
        require("sealed" in source.rejects_start(), "source could reopen")
        target.install = new
        target.rejects_start()
        require(f"{current.migration:06d}" in target.ctl("init"), "migration did not finish")
        require("applied 0" in target.ctl("init"), "migration repeated")
        target.env["CAMPUSOS_REGISTRATION"] = "open"
        with target.serving() as url:
            member, owner, stranger = Browser(url), Browser(url), Browser(url)
            Browser(url, member_cookie).request("GET", "/api/session", 401)
            Browser(url, admin_cookie).request("GET", "/api/admin/session", 401)
            member.json("POST", "/api/session", 200, login="member", password=password)
            owner.json("POST", "/api/admin/session", 200, login="operator", password=operator)
            require(owner.json("GET", "/api/admin/scope", 200)["owner"], "owner binding lost")
            require(owner.json("GET", "/api/admin/operations", 200)["instance"]["id"] == before["id"],
                    "instance identity changed")
            require(not owner.json("GET", "/api/admin/inference", 200)["scene"]["enabled"], "model enabled")
            require(not owner.json("GET", "/api/admin/extensions", 200)["installations"], "plugin enabled")
            require(member.json("GET", "/api/threads/" + thread, 200)["title"] == "停写前保存", "post changed")
            own = "/api/threads/" + private["id"]
            require(member.json("GET", own, 200)["visibility"] == "owner", "private visibility changed")
            stranger.json("POST", "/api/accounts", 201, login="unrelated", displayName="独立账号",
                          password=token_hex(16))
            stranger.request("GET", own, 404)
            for path in [f"/api/assets/{file}/bytes",
                         f"/api/documents/{doc['id']}/original?revision={doc['revision']}"]:
                require(sha256(member.request("GET", path, 200)).hexdigest() == digest, "original differs")
                stranger.request("GET", path, 404)
            member.request("GET", "/api/extensions", 404)
            member.request("GET", "/api/inference", 404)
        target.ctl("assets", "check")
        db = urlparse(target.url).path[1:]
        require(cluster.query(db, "SELECT count(*)>0 FROM audit.entries WHERE action='instance.quarantine'") == "t",
                "missing restored audit trail")
        print(json.dumps(dict(source=previous.revision, target=current.revision,
                              migration=[previous.migration, current.migration],
                              sourceSealed=True, originalAndDocumentChecked=True,
                              sessionsRevoked=True, ownerVerified=True, privacyVerified=True,
                              auditPreserved=True, freshAccessRequired=True), sort_keys=True))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory")
    parser.add_argument("--checksum", required=True)
    parser.add_argument("--previous", required=True)
    parser.add_argument("--previous-checksum", required=True)
    args = parser.parse_args()
    upgrade(Candidate(args.directory, args.checksum), Candidate(args.previous, args.previous_checksum))
