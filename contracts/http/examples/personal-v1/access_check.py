"""Exercise grants, replay and file ownership on a disposable loopback fixture only."""
from hashlib import sha256
from http.client import HTTPConnection
import json
import sys
from urllib.parse import urlsplit
from uuid import uuid4


def new_id():
    return str(uuid4())


def check(ok):
    if not ok:
        raise RuntimeError("Unexpected result in personal access scenario")


def resources(board=None, create=False):
    return {"boards": {"all": False, "ids": [board] if board else []},
            "files": {"all": False, "ids": []}, "documents": {"all": False, "ids": []},
            "createPosts": False, "createFiles": False, "createDocuments": create}


class Scenario:
    def __init__(self, fixture):
        origin = urlsplit(fixture["origin"])
        check(fixture["scenario"] == "disposable-personal-v1" and origin.scheme == "http"
              and origin.hostname == "127.0.0.1" and origin.port and not origin.username
              and not origin.password and not origin.path and not origin.query and not origin.fragment)
        self.port = origin.port
        self.key = fixture["key"]
        self.calls = self.denied = 0

    def request(self, key, method, path, body=None, status=200, binary=False):
        connection = HTTPConnection("127.0.0.1", self.port, timeout=10)
        headers = {"Authorization": "Bearer " + key}
        if isinstance(body, bytes):
            headers["Content-Type"] = "application/octet-stream"
        elif body is not None:
            headers["Content-Type"] = "application/json"
            body = json.dumps(body).encode()
        try:
            self.calls += 1
            connection.request(method, "/api/personal/v1" + path, body, headers)
            result = connection.getresponse()
            if result.status != status:
                raise RuntimeError(f"Request {self.calls} expected {status}, received {result.status}")
            data = result.read(1 << 20)
            if status >= 400:
                self.denied += 1
                problem = json.loads(data)
                check(bool(problem["code"] and problem["requestId"]))
            elif status != 204:
                return data if binary else json.loads(data)
        finally:
            connection.close()

    def exchange(self, request):
        return self.request(self.key, "POST", "/tokens", request, 201)["accessToken"]

    def boards(self):
        board = self.request(self.key, "GET", "/device")["resources"]["boards"]["ids"][0]
        grant = new_id()
        request = dict(commandId=new_id(), grantId=grant, scopes=["posts.campus.read"], resources=resources())
        token = self.exchange(request)
        self.request(self.key, "POST", "/tokens", request, 409)
        same = self.exchange(dict(request, commandId=new_id()))
        check(self.request(same, "GET", "/session")["grantId"] == grant)
        self.request(self.key, "POST", "/tokens", dict(request, commandId=new_id(), scopes=["posts.mine.read"]), 409)
        visible = dict(request, commandId=new_id(), resources=resources(board))
        self.request(self.key, "POST", "/tokens", visible, 409)
        for route in ("/boards", "/tags", "/campus/posts"):
            check(not self.request(token, "GET", route)["items"])
        self.request(token, "GET", "/campus/posts?boardId=" + board, status=404)
        allowed = self.exchange(dict(visible, grantId=new_id(), commandId=new_id()))
        post = self.request(allowed, "GET", "/campus/posts?boardId=" + board)["items"][0]
        self.request(token, "GET", "/campus/posts/" + post["id"], status=404)
        self.request(allowed, "GET", "/me/posts/" + post["id"], status=403)
        self.request(self.key, "DELETE", "/grants/" + grant, status=204)
        self.request(token, "GET", "/session", status=401)
        self.request(same, "GET", "/session", status=401)
        self.request(self.key, "POST", "/tokens", dict(request, commandId=new_id()), 409)
        return allowed

    def upload(self, token, other, text, document=None):
        slot = dict(commandId=new_id(), name="workshop.txt", size=len(text), sha256=sha256(text).hexdigest(),
                    purpose="version" if document else "new-document")
        if document:
            slot["documentId"] = document
        ref = self.request(token, "POST", "/me/uploads", slot, 201)
        check(self.request(token, "POST", "/me/uploads", slot, 201) == ref)
        self.request(token, "POST", "/me/uploads", dict(slot, name="other.txt"), 409)
        path = "/me/uploads/" + ref["id"]
        self.request(other, "DELETE", path, status=404)
        self.request(other, "PUT", path + "/content", text, 404)
        uploaded = self.request(token, "PUT", path + "/content", text)
        check(self.request(token, "PUT", path + "/content", text) == uploaded)
        self.request(token, "DELETE", path, status=409)
        self.request(token, "GET", "/me/files/" + ref["id"], status=404)
        return uploaded

    def documents(self):
        def issue():
            return self.exchange(dict(commandId=new_id(), grantId=new_id(), resources=resources(create=True),
                                      scopes=["files.write", "files.list", "files.download"]))
        owner, other = issue(), issue()
        original = "初稿\n".encode()
        upload = self.upload(owner, other, original)
        create = dict(commandId=new_id(), file=upload, title="个人接口校验")
        self.request(other, "POST", "/me/documents", create, 404)
        doc = self.request(owner, "POST", "/me/documents", create, 201)
        check(self.request(owner, "POST", "/me/documents", create, 201) == doc)
        self.request(owner, "POST", "/me/documents", dict(create, commandId=new_id()), 409)
        check(not self.request(other, "GET", "/me/documents")["items"])
        check(not self.request(owner, "GET", "/me/files")["items"])
        path = "/me/documents/" + doc["id"]
        self.request(other, "GET", path, status=404)
        check(self.request(owner, "GET", path + "/content?revision=1", binary=True) == original)
        revised = "修改后\n".encode()
        upload = self.upload(owner, other, revised, doc["id"])
        change = dict(commandId=new_id(), file=upload, expectedRevision=1)
        self.request(other, "POST", path + "/versions", change, 404)
        updated = self.request(owner, "POST", path + "/versions", change)
        check(updated["revision"] == 2)
        self.request(owner, "POST", path + "/versions", dict(change, commandId=new_id()), 409)
        self.request(owner, "GET", path + "/content?revision=1", status=409)
        check(self.request(owner, "GET", path + "/content?revision=2", binary=True) == revised)

    def run(self):
        live = self.boards()
        self.documents()
        self.request(self.key, "DELETE", "/device", status=204)
        self.request(live, "GET", "/session", status=401)
        print(f"PERSONAL_SCOPE_OK calls={self.calls} rejected={self.denied}")


if __name__ == "__main__":
    Scenario(json.load(sys.stdin)).run()
