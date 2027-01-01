"""Loopback-only development gateway for the single, public trial example."""

import argparse
import json
import re
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path
from uuid import UUID

EXAMPLES = Path(__file__).resolve().parent
ROUTE = "/v1/chat/completions"
MAX_BODY = 4096


def unique(pairs):
    value = dict(pairs)
    if len(value) != len(pairs):
        raise ValueError("duplicate JSON member")
    return value


def example(name):
    return json.loads((EXAMPLES / (name + ".example.json")).read_text(encoding="utf-8"), object_pairs_hook=unique)


def catalog(port):
    base = example("catalog")
    [provider], [model] = base["providers"], base["models"]
    # Explicitly construct the demo connection without a credential reference.
    return json.dumps({
        "version": base["version"],
        "providers": [{"id": "local-demo", "label": "本机演练", "protocol": provider["protocol"],
                       "url": f"http://127.0.0.1:{port}{ROUTE}"}],
        "models": [{"id": "local-draft", "label": "固定示例", "providerId": "local-demo",
                    "remoteModel": model["remoteModel"], "capability": model["capability"],
                    "maxOutputTokens": model["maxOutputTokens"]}],
    }, ensure_ascii=False, separators=(",", ":"))


class Gateway(HTTPServer):
    def __init__(self, port):
        self.expected = json.dumps(example("request"), sort_keys=True)
        self.answer = json.dumps(example("response"), ensure_ascii=False).encode()
        super().__init__(("127.0.0.1", port), Trial)

    def get_request(self):
        conn, address = super().get_request()
        conn.settimeout(4)
        return conn, address

    def handle_error(self, request, client_address):
        # Never print the request line, headers or body, even on a broken socket.
        print("Connection closed", flush=True)


class Trial(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def send_error(self, code, message=None, explain=None):
        self.reply(code)

    def reply(self, code):
        data = self.server.answer if code == 200 else b'{"error":"expected_public_example"}'
        self.close_connection = True
        print(f"HTTP {code}", flush=True)
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.send_header("Cache-Control", "no-store")
        self.send_header("Connection", "close")
        self.end_headers()
        if self.command != "HEAD":
            self.wfile.write(data)

    def do_POST(self):
        try:
            result = self.check()
        except (ValueError, RecursionError, TimeoutError):
            result = 400
        self.reply(result)

    def check(self):
        h = self.headers
        if self.path != ROUTE:
            return 404
        allowed = {"host", "content-length", "content-type", "accept", "x-request-id",
                   "idempotency-key", "user-agent", "accept-encoding", "connection"}
        if any(key.lower() not in allowed or len(h.get_all(key)) != 1 for key in h.keys()):
            return 400
        if h.get("Host") != f"127.0.0.1:{self.server.server_port}":
            return 400
        if h.get("Content-Type") != "application/json" or h.get("Accept") != "application/json":
            return 415
        request_id = h.get("X-Request-ID", "")
        if not request_id or request_id != h.get("Idempotency-Key") or str(UUID(request_id)) != request_id:
            return 400
        length = h.get("Content-Length", "")
        if not re.fullmatch("[1-9][0-9]{0,3}", length) or int(length) > MAX_BODY:
            return 413
        data = self.rfile.read(int(length))
        if len(data) != int(length):
            return 400
        payload = json.loads(data.decode("utf-8"), object_pairs_hook=unique)
        # JSON encoding distinguishes false from 0 and 512 from 512.0.
        return 200 if json.dumps(payload, sort_keys=True) == self.server.expected else 422


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--port", type=int, default=18423, help="local port, 0 chooses a free port")
    parser.add_argument("--catalog", action="store_true", help="print the single-line catalog and exit")
    args = parser.parse_args()
    if not 0 <= args.port <= 65535 or args.port == 0 and args.catalog:
        parser.error("choose a valid port, --catalog requires a fixed port")
    if args.catalog:
        print(catalog(args.port))
        return
    try:
        with Gateway(args.port) as server:
            print("CAMPUSOS_MODEL_CATALOG=" + catalog(server.server_port), flush=True)
            server.serve_forever()
    except KeyboardInterrupt:
        pass
    except OSError:
        parser.exit(1, "Local gateway unavailable. Check the port and example files.\n")


if __name__ == "__main__":
    main()
