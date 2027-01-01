"""Ephemeral mock for local clients. Only consumes invented, per-run data."""
from http.server import HTTPServer, BaseHTTPRequestHandler
from pathlib import Path
from threading import Thread
from urllib.parse import parse_qs, urlsplit
import json
import re
import subprocess
import sys
import uuid

from fixture import Denied, Forum, identifier, require

ROOT = Path(__file__).resolve().parents[4]
SPEC = json.loads((ROOT / "contracts/http/personal-v1.openapi.json").read_text(encoding="utf-8"))
ROUTES = [(method.upper(), re.compile(re.sub(r"\{(\w+)\}", r"(?P<\1>[0-9a-f-]{36})", path)), op)
          for path, ops in SPEC["paths"].items() for method, op in ops.items()]
WALKTHROUGH = ROOT / "sdk/personal-api/dotnet/Walkthrough/bin/Release/net10.0/Walkthrough.dll"


def validate(schema, value):
    kind = schema["type"]
    if kind == "object":
        require(type(value) is dict and set(schema.get("required", [])) <= value.keys())
        props = schema["properties"]
        require(value.keys() <= props.keys())
        for field, item in value.items():
            validate(props[field], item)
    elif kind == "array":
        require(type(value) is list)
        for item in value:
            validate(schema["items"], item)
    else:
        require(type(value) is {"string": str, "integer": int, "boolean": bool}[kind])
        if schema.get("format") == "uuid":
            require(str(uuid.UUID(value)) == value)
    if "enum" in schema:
        require(value in schema["enum"])


def unique(pairs):
    result = dict(pairs)
    require(len(result) == len(pairs))
    return result


class Site(HTTPServer):
    def __init__(self):
        super().__init__(("127.0.0.1", 0), Handler)
        self.origin = "http://127.0.0.1:" + str(self.server_port)
        self.forum = Forum()
        self.seen = set()
        self.failed = False

    def get_request(self):
        conn, peer = super().get_request()
        conn.settimeout(5)
        return conn, peer

    def handle_error(self, request, client_address):
        self.failed = True
        print("Mock request failed", file=sys.stderr)


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def request_data(self, op):
        length = int(self.headers.get("Content-Length", "0"))
        require(0 <= length <= op["x-max-bytes"] and not self.headers.get("Transfer-Encoding"))
        if "requestBody" not in op:
            require(length == 0)
            return None
        media = self.headers.get_content_type()
        accepted = op["requestBody"]["content"]
        require(length and media in accepted)
        data = self.rfile.read(length)
        require(len(data) == length)
        if media == "application/octet-stream":
            return data
        value = json.loads(data, object_pairs_hook=unique)
        validate(accepted[media]["schema"], value)
        return value

    def dispatch(self):
        require(self.headers.get_all("Host") == [self.server.origin[7:]])
        require("Cookie" not in self.headers and "Origin" not in self.headers)
        auth = self.headers.get_all("Authorization", [])
        require(len(auth) == 1 and auth[0].startswith("Bearer "), 401)
        url = urlsplit(self.path)
        require(not url.scheme and not url.netloc and not url.fragment)
        for method, pattern, op in ROUTES:
            match = pattern.fullmatch(url.path)
            if method == self.command and match:
                break
        else:
            raise Denied(404)
        require(len(url.query) <= op.get("x-query-max-bytes", 0))
        raw = parse_qs(url.query, keep_blank_values=True, strict_parsing=True, errors="strict") if url.query else {}
        query = {key: value[0] for key, value in raw.items() if len(value) == 1}
        require(len(raw) == len(query))
        params = op.get("parameters", [])
        require(query.keys() <= {p["name"] for p in params if p["in"] == "query"})
        for param in params:
            source = query if param["in"] == "query" else match.groupdict()
            key = param["name"]
            if key in source:
                validate(param["schema"], source[key])
            else:
                require(not param["required"])
        data = self.request_data(op)
        result = self.server.forum.apply(op, auth[0][7:], match.groupdict(), query, data)
        code, response = next((status, spec) for status, spec in op["responses"].items() if status.startswith("2"))
        try:
            if code == "204":
                require(result is None)
            else:
                media = "application/octet-stream" if type(result) is bytes else "application/json"
                content = response["content"][media]
                if type(result) is not bytes:
                    validate(content["schema"], result)
        except (Denied, KeyError, ValueError):
            print("Mock contract mismatch", op["operationId"], file=sys.stderr)
            self.server.failed = True
            raise Denied(500)
        self.server.seen.add(op["operationId"])
        return int(code), result

    def serve(self):
        try:
            code, result = self.dispatch()
        except (Denied, KeyError, ValueError, RecursionError) as error:
            code = error.args[0] if isinstance(error, Denied) else 404 if isinstance(error, KeyError) else 400
            name = {400: "invalid_input", 401: "authentication_required", 403: "forbidden",
                    404: "not_found", 409: "conflict"}.get(code, "internal_error")
            result = {"code": name, "requestId": identifier()}
            validate(SPEC["components"]["schemas"]["Problem"], result)
        self.send_response(code)
        self.send_header("Cache-Control", "no-store")
        if code == 204:
            self.end_headers()
            return
        binary = isinstance(result, bytes)
        body = result if binary else json.dumps(result, ensure_ascii=False).encode()
        self.send_header("Content-Type", "application/octet-stream" if binary else "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    do_GET = do_DELETE = do_PATCH = do_POST = do_PUT = serve


def main(args):
    check = args == ["--check"]
    access = args == ["--check-access"]
    if not check and not access and (len(args) < 2 or args[0] != "--"):
        raise SystemExit("Usage: mock_site.py --check | --check-access | -- program [arguments...]")
    if check and not WALKTHROUGH.is_file():
        raise SystemExit("Build the .NET Walkthrough first or use --check-access for the Python scenario")
    with Site() as site:
        thread = Thread(target=site.serve_forever, kwargs={"poll_interval": .05}, daemon=True)
        thread.start()
        try:
            command = ["dotnet", str(WALKTHROUGH), "--fixture"] if check else args[1:]
            options = {"origin": site.origin, "key": site.forum.key}
            if access:
                command = [sys.executable, "-I", "-B", str(Path(__file__).with_name("access_check.py"))]
                options["scenario"] = "disposable-personal-v1"
            fixture = json.dumps(options).encode()
            result = subprocess.run(command, input=fixture, timeout=90 if check or access else None, check=False)
        finally:
            site.shutdown()
            thread.join()
        if result.returncode or site.failed:
            raise SystemExit("Mock client or site failed")
        if check:
            expected = {op["operationId"] for _, _, op in ROUTES}
            if site.seen != expected:
                raise SystemExit(f"Missing successful operations {sorted(expected - site.seen)}")
            print(f"Verified all {len(expected)} personal operations against the mock contract")


if __name__ == "__main__":
    main(sys.argv[1:])
