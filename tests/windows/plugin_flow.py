"""Verify the signed sample as a separate read-only consumer of the personal API."""
from hashlib import sha256
from pathlib import Path
import json
import sys

from layout import require
from native_report import decode, program, read, validate_plugin
from site_session import verify_session
from fixture import Denied, Forum

STEPS = ["deviceAccess", "exchangeToken", "personalSession", "exchangeToken", "personalSession",
         "personalSearch", "personalSearch", "personalCampusPost", "personalCampusPost", "revokeGrant",
         "forgetDevice"]


class PluginForum(Forum):
    def __init__(self):
        super().__init__()
        self.calls = []
        self.child = None

    def apply(self, op, key, path, query, data):
        name = op["operationId"].split(".")[1]
        self.calls.append(name)
        if self.calls != STEPS[:len(self.calls)]:
            raise Denied(403)
        if name == "exchangeToken" and self.tokens:
            empty = {"all": False, "ids": []}
            narrow = {"boards": self.rights["resources"]["boards"], "documents": empty, "files": empty,
                      "createPosts": False, "createDocuments": False, "createFiles": False}
            if data["scopes"] != ["posts.campus.read"] or data["resources"] != narrow:
                raise Denied(403)
            self.child = data["grantId"]
            if self.child in {entry["grantId"] for entry in self.tokens.values()}:
                raise Denied(403)
        if name in {"personalSearch", "personalCampusPost"}:
            grant = self.session(key, op)
            if not self.child or grant["grantId"] != self.child:
                raise Denied(403)
            if name == "personalSearch":
                if query != {"boardId": self.board["id"], "tag": "校园", "q": "自习室", "limit": "15"}:
                    raise Denied(400)
            elif path["id"] not in self.posts:
                raise Denied(400)
            elif self.calls.count(name) == 2:
                raise Denied(404)
        if name == "revokeGrant" and path["grantId"] != self.child:
            raise Denied(403)
        return super().apply(op, key, path, query, data)


def plugin_check(command, *, native=False):
    forum = PluginForum()
    result = verify_session(command, STEPS, forum, errors=[404], capture=native)
    require(forum.calls == STEPS and len(forum.tokens) == 2 and forum.revoked == {forum.child},
            "Unexpected grant or invocation count")
    print("Signed tag-digest passed: separate grant, two searches, withdrawal and revocation.", flush=True)
    return result


if __name__ == "__main__":
    if len(sys.argv) != 4:
        raise SystemExit("usage: plugin_flow.py path-to-Isolation evidence-directory run-id")
    exe = program(sys.argv[1], "CampusOS.Isolation.exe")
    evidence = Path(sys.argv[2]).resolve(strict=True)
    run = sys.argv[3]
    signed = exe.parent / "sample.cosuser"
    digest = sha256(read(signed)).hexdigest()
    proof = decode(plugin_check([str(exe), "--native-plugin-flow", str(signed), run], native=True))
    validate_plugin(proof, run, digest)
    with (evidence / "plugin-flow.json").open("x", encoding="utf-8") as output:
        json.dump(dict(**proof, operations=STEPS, signed=True, separateScope=True,
                       revoked=True, withdrawnHidden=True, forumUnchanged=True), output, indent=2)
        output.write("\n")
