"""Run visual and operator scenarios against the actual isolated Linux delivery."""
import argparse
from contextlib import ExitStack
import json
import os
from pathlib import Path
import secrets
import subprocess
from tempfile import TemporaryDirectory
from uuid import uuid4

from containers import Compose, inspect_image
from native import Cluster, Installation, Native
from recovery import Browser, add_post
from support import Candidate, require


def fixture(url, owner, candidate):
    admin = Browser(url)
    admin.json("POST", "/api/admin/session", 200, login=owner["login"], password=owner["password"])
    overview = admin.json("GET", "/api/admin/operations", 200)
    require(overview["revision"] == candidate.revision, "wrong release")
    board = admin.json("POST", "/api/admin/boards", 201, commandId=str(uuid4()), name="校园生活")
    values = {"root": url, "admin": owner, "board": board["id"]}
    for role, name in [("author", "林同学"), ("reader", "陈同学")]:
        user = Browser(url)
        password = secrets.token_hex(18)
        user.json("POST", "/api/accounts", 201, login=role, displayName=name, password=password)
        values[role] = {"login": role, "password": password, "name": name}
        if role == "author":
            sample = Path(__file__).resolve().parents[1] / "fixtures/reading.txt"
            title, body = sample.read_text(encoding="utf-8").strip().split("\n", 1)
            values["shared"] = add_post(user, board["id"], title, body)["id"]
    return values


def exercise(app, candidate):
    app.ctl("init")
    owner = {"login": "operator", "name": "校园管理员", "password": secrets.token_hex(18)}
    app.ctl("admin-init", "--login", owner["login"], "--name", owner["name"], "--password-stdin",
            stdin=owner["password"] + "\n")
    with app.serving() as url:
        # Keep database credentials out of browser subprocesses. Test accounts
        # exist only in our private temporary database for this exercise.
        allowed = ("PATH", "HOME", "DISPLAY", "LANG", "TMPDIR", "XAUTHORITY", "CAMPUSOS_BROWSER",
                   "CAMPUSOS_SCREENSHOTS", "PLAYWRIGHT_BROWSERS_PATH")
        env = {k: os.environ[k] for k in allowed if k in os.environ}
        env["CAMPUSOS_BROWSER_DATA"] = json.dumps(fixture(url, owner, candidate))
        for case in ("admin/operations", "visual/operations", "visual/matrix"):
            subprocess.run(["node", "--experimental-strip-types", "--test", case + ".spec.ts"],
                           cwd=Path(__file__).resolve().parents[1] / "browser", env=env, check=True, timeout=180)
    print("Packaged application checks passed", candidate.revision)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("platform", choices=("native", "docker"))
    parser.add_argument("directory")
    parser.add_argument("--checksum", required=True)
    args = parser.parse_args()
    candidate = Candidate(args.directory, args.checksum)
    with TemporaryDirectory(prefix="campusos-visual-") as tmp, ExitStack() as stack:
        root = Path(tmp).resolve()
        if args.platform == "native":
            app = Native(root, Installation(root, candidate), Cluster())
            app.env["CAMPUSOS_REGISTRATION"] = "open"
        else:
            print("validated image", inspect_image(candidate))
            project = Compose(root, candidate)
            project.configure("CAMPUSOS_REGISTRATION", "open")
            app = stack.enter_context(project.available())
        exercise(app, candidate)


if __name__ == "__main__":
    main()
