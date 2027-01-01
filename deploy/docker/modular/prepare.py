"""Prepare a new private Compose project without starting containers."""
import argparse
import json
import os
from pathlib import Path
import re
import secrets
import shutil
import tempfile


def prepare(destination, project, port):
    if not re.fullmatch(r"[a-z][a-z0-9-]{2,34}", project) or not 0 <= port <= 65535:
        raise ValueError("use a new 3..35 character lowercase project name and a valid port")
    if not destination.is_absolute() or destination.exists() or destination.resolve() != destination:
        raise ValueError("choose a new absolute directory outside the release")
    templates = Path(__file__).resolve().parent
    runtime = templates.parents[2]
    if destination.is_relative_to(runtime):
        raise ValueError("instance configuration must be outside the release")
    meta = json.loads((runtime / "release.json").read_bytes())
    revision = meta["revision"]
    if meta["format"] != 1 or not re.fullmatch("[a-f0-9]{64}", revision):
        raise ValueError("expected a verified modular release")
    with tempfile.TemporaryDirectory(prefix=".compose-", dir=destination.parent) as tmp:
        folder = Path(tmp) / project
        folder.mkdir(mode=0o700)
        for file in ("compose.yaml", "handoff.yaml", "init-db.sh"):
            shutil.copyfile(templates / file, folder / file)
        # Secret file mounts retain host mode bits. Only this private
        # directory is traversable by the operator on the host.
        (folder / "init-db.sh").chmod(0o444)
        private = folder / "secrets"
        private.mkdir(mode=0o700)
        for name in ("database", "application"):
            path = private / name
            path.write_text(secrets.token_hex(32) + "\n", encoding="ascii")
            path.chmod(0o444)
        shutil.copyfile(templates / "instance.env.example", folder / "instance.env")
        settings = [f"COMPOSE_PROJECT_NAME={project}", f"CAMPUSOS_PORT={port}",
                    f"CAMPUSOS_IMAGE=campusos-modular:{revision}", f"CAMPUSOS_EXPECTED_REVISION={revision}"]
        (folder / "stack.env").write_text("\n".join(settings) + "\n", encoding="ascii")
        folder.rename(destination)


if __name__ == "__main__":
    os.umask(0o077)
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("--project", required=True)
    parser.add_argument("--port", type=int, default=18100)
    args = parser.parse_args()
    prepare(args.directory, args.project, args.port)
    print("Created private Compose settings. No containers started.")
