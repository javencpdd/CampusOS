"""A read-only search with a narrowly scoped token on mock_site.py only."""
from http.client import HTTPConnection
from ipaddress import ip_address
import json
import sys
from urllib.parse import urlsplit, urlencode
from uuid import uuid4


def call(origin, key, method, path, data=None):
    url = urlsplit(origin)
    if url.scheme != "http" or not ip_address(url.hostname).is_loopback:
        raise ValueError("Only use the loopback fixture")
    conn = HTTPConnection(url.hostname, url.port, timeout=5)
    try:
        headers = {"Authorization": "Bearer " + key}
        body = None
        if data is not None:
            headers["Content-Type"] = "application/json"
            body = json.dumps(data).encode()
        conn.request(method, "/api/personal/v1" + path, body, headers)
        response = conn.getresponse()
        if response.status == 204:
            return None
        if response.status not in (200, 201):
            raise RuntimeError(f"Local fixture returned {response.status}")
        return json.loads(response.read(2 << 20))
    finally:
        conn.close()


def main():
    fixture = json.load(sys.stdin)
    origin, device = fixture["origin"], fixture["key"]
    parent = call(origin, device, "GET", "/device")
    board = parent["resources"]["boards"]["ids"][0]
    grant = str(uuid4())
    token = call(origin, device, "POST", "/tokens", {
        "grantId": grant, "commandId": str(uuid4()), "scopes": ["posts.campus.read"],
        "resources": {"boards": {"all": False, "ids": [board]},
                      "files": {"all": False, "ids": []}, "documents": {"all": False, "ids": []},
                      "createFiles": False, "createDocuments": False, "createPosts": False},
    })["accessToken"]
    try:
        session = call(origin, token, "GET", "/session")
        if session["version"] != "v1" or session["grantId"] != grant:
            raise RuntimeError("Unexpected session")
        query = urlencode({"boardId": board, "tag": "校园", "q": "自习室"})
        posts = call(origin, token, "GET", "/campus/posts?" + query)
        if len(posts["items"]) != 1:
            raise RuntimeError("Expected one fixture post")
        print("Found one matching post")
    finally:
        call(origin, device, "DELETE", "/grants/" + grant)


if __name__ == "__main__":
    main()
