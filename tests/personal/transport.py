"""Negative tests for the SDK wire client. All data and credentials are invented."""
from http.server import BaseHTTPRequestHandler, HTTPServer
import json
from pathlib import Path
import subprocess
import sys
from threading import Thread
from urllib.parse import urlsplit

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "contracts/http/examples/personal-v1"))
from fixture import Forum, identifier, now
from mock_site import WALKTHROUGH


class Probe(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        site = self.server
        uri = urlsplit(self.path)
        if self.headers.get_all("Authorization") != ["Bearer cosa1_" + site.forum.key[6:]] or "Cookie" in self.headers:
            site.invalid = True
        selector = uri.query if uri.path != "/api/personal/v1/session" else "session"
        site.accepted.append(selector)
        if selector == "q=redirect":
            self.answer(302, b"", {"Location": "/redirected", "Set-Cookie": "sample=private; Path=/"})
        elif selector == "q=throttle":
            self.answer(429, json.dumps({"code": "busy", "requestId": identifier()}).encode(), {"Retry-After": "12"})
        elif selector == "q=untrusted":
            self.answer(403, b'{"code":"confidential","requestId":"confidential"}')
        elif selector == "q=large":
            self.answer(200, b"", size=(2 << 20) + 1)
        elif selector == "q=invalid":
            self.answer(200, b'{"items":null}')
        elif selector == "session":
            data = dict(site.forum.rights, siteId=identifier(), deviceId=identifier(), accountId=identifier(),
                        expiresAt=now(1), grantId=identifier(), version="v3")
            self.answer(200, json.dumps(data).encode())
        elif selector in {"revision=1", "revision=2"}:
            self.answer(200, b"partial", size=(8 << 20) + 1 if selector.endswith("1") else 200, binary=True)
        else:
            site.invalid = True
            self.answer(500, b"{}")

    def answer(self, code, data, extra=None, size=None, binary=False):
        self.send_response(code)
        for header, value in (extra or {}).items():
            self.send_header(header, value)
        self.send_header("Content-Type", "application/octet-stream" if binary else "application/json")
        self.send_header("Content-Length", str(size or len(data)))
        self.end_headers()
        self.wfile.write(data)


def main():
    with HTTPServer(("127.0.0.1", 0), Probe) as server:
        server.forum, server.invalid, server.accepted = Forum(), False, []
        thread = Thread(target=server.serve_forever, kwargs={"poll_interval": .05}, daemon=True)
        thread.start()
        try:
            fixture = {"origin": f"http://127.0.0.1:{server.server_port}", "key": server.forum.key}
            subprocess.run(["dotnet", str(WALKTHROUGH), "--transport"], check=True, timeout=60,
                           input=json.dumps(fixture).encode())
        finally:
            server.shutdown()
            thread.join()
        if server.invalid or server.accepted != ["q=redirect", "q=throttle", "q=untrusted", "q=large", "q=invalid",
                                                  "session", "revision=1", "revision=2"]:
            raise SystemExit("Unexpected SDK request")


if __name__ == "__main__":
    main()
