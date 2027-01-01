"""The demo accepts one public payload. All rejected content stays private."""

from contextlib import redirect_stderr, redirect_stdout
from http.client import HTTPConnection
from io import StringIO
import json
from pathlib import Path
import subprocess
import sys
from threading import Thread
import unittest
from uuid import uuid4

DEMO = Path(__file__).resolve().parents[2] / "contracts/inference/admin"
sys.path.insert(0, str(DEMO))
import mock_provider as mock  # noqa: E402


class ExampleTrial(unittest.TestCase):
    def setUp(self):
        self.log = StringIO()
        for redirect in (redirect_stderr, redirect_stdout):
            stream = redirect(self.log)
            stream.__enter__()
            self.addCleanup(stream.__exit__, None, None, None)
        self.gateway = mock.Gateway(0)
        self.addCleanup(self.gateway.server_close)
        worker = Thread(target=self.gateway.serve_forever, args=(0.01,))
        worker.start()
        self.addCleanup(worker.join)
        self.addCleanup(self.gateway.shutdown)
        self.payload = json.dumps(mock.example("request")).encode()
        identifier = str(uuid4())
        self.headers = {"Accept": "application/json", "Content-Type": "application/json",
                        "X-Request-ID": identifier, "Idempotency-Key": identifier}

    def request(self, status, body=None, path=mock.ROUTE, method="POST", **headers):
        connection = HTTPConnection(*self.gateway.server_address, timeout=3)
        try:
            connection.request(method, path, self.payload if body is None else body, {**self.headers, **headers})
            response = connection.getresponse()
            self.assertEqual(response.status, status)
            self.assertEqual(response.getheader("Content-Type"), "application/json")
            self.assertEqual(response.getheader("Cache-Control"), "no-store")
            result = json.loads(response.read())
            if status == 200:
                self.assertEqual(result, mock.example("response"))
            else:
                self.assertEqual(result, {"error": "expected_public_example"})
        finally:
            connection.close()

    def test_local_catalog_and_example(self):
        port = self.gateway.server_port
        cmd = [sys.executable, "-I", "-B", str(DEMO / "mock_provider.py"), "--catalog", "--port"]
        output = subprocess.check_output([*cmd, str(port)]).decode("utf-8")
        self.assertEqual(output.splitlines(), [mock.catalog(port)])
        self.assertNotEqual(subprocess.run([*cmd, "0"], capture_output=True).returncode, 0)
        config = json.loads(output)
        [provider], [model] = config["providers"], config["models"]
        self.assertNotIn("credential", provider)
        self.assertEqual(provider["url"], f"http://127.0.0.1:{port}{mock.ROUTE}")
        self.assertEqual(model["providerId"], provider["id"])
        self.assertEqual(model["remoteModel"], mock.example("request")["model"])
        self.request(200)
        self.request(200, (DEMO / "request.example.json").read_bytes())
        self.assertEqual(self.log.getvalue().splitlines(), ["HTTP 200"] * 2)

    def test_reject_nonexample_without_logging(self):
        for header in ("Authorization", "Cookie", "Origin", "X-Api-Key", "Host", "X-Request-ID", "Idempotency-Key"):
            with self.subTest(header=header):
                self.request(400, **{header: "private-test"})
        self.request(400, **{"Idempotency-Key": "private-test", "X-Request-ID": "private-test"})
        self.request(415, **{"Content-Type": "text/plain"})
        self.request(404, path=mock.ROUTE + "?private-test")
        self.request(501, method="GET", path="/private-test")
        self.request(413, b"x" * (mock.MAX_BODY + 1))
        self.request(400, b"\xff")
        self.request(400, b'{"stream":false,' + self.payload[1:])
        self.request(422, self.payload.replace(b"false", b"0"))
        self.request(422, self.payload.replace(b"512", b"512.0"))
        self.request(422, b'{"tool":"private-test",' + self.payload[1:])
        self.request(422, json.dumps({**mock.example("request"), "messages": [
            {"role": "user", "content": "private-test"}]}).encode())
        self.request(200)
        self.assertRegex(self.log.getvalue(), r"^(HTTP [245]\d\d\n)+$")


if __name__ == "__main__":
    unittest.main()
