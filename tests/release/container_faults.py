"""Exercise first install, a database outage, and program rollback in Compose."""
import argparse
import hashlib
from http.cookiejar import CookieJar
import json
from pathlib import Path
import re
import secrets
import tempfile
from time import monotonic
from urllib.error import HTTPError
from urllib.request import HTTPCookieProcessor, ProxyHandler, Request, build_opener
from uuid import UUID, uuid4

from containers import Compose, image_name, inspect_image
from support import Candidate, invoke, require, wait_for


def request(client, root, path, expected=None, *, method="GET", payload=None):
    if isinstance(payload, dict):
        data = json.dumps(payload).encode()
        headers = {"Content-Type": "application/json"}
    else:
        data = payload
        headers = {"Content-Type": "application/octet-stream"} if payload else {}
    req = Request(root + path, data=data, headers=headers, method=method)
    try:
        response = client.open(req, timeout=4)
    except HTTPError as error:
        response = error
    with response:
        if expected is not None:
            require(response.code == expected, f"{method} {path} returned {response.code}, expected {expected}")
        return response.code, response.read()


def browser():
    return build_opener(ProxyHandler({}), HTTPCookieProcessor(CookieJar()))


def select_program(compose, candidate, expected_revision=None):
    config = compose.directory / "stack.env"
    lines = config.read_text().splitlines()
    values = {"CAMPUSOS_IMAGE": image_name(candidate),
              "CAMPUSOS_EXPECTED_REVISION": expected_revision or candidate.revision}
    require(all(sum(line.startswith(key + "=") for line in lines) == 1 for key in values),
            "missing or repeated release setting")
    updated = [f"{key}={values[key]}" if (key := line.partition("=")[0]) in values else line
               for line in lines]
    config.write_text("\n".join(updated) + "\n")
    compose.config()


def details(compose, service):
    identifier = compose.compose("ps", "-q", service).strip()
    require(re.fullmatch(r"[a-f0-9]{64}", identifier), f"missing {service} container")
    return json.loads(invoke(["docker", "inspect", identifier]))[0]


def mounted_volumes(container):
    return {item["Destination"]: item["Name"] for item in container["Mounts"] if item["Type"] == "volume"}


def state(compose, previous, selected):
    site, database = details(compose, "site"), details(compose, "database")
    require(site["Config"]["Labels"]["org.opencontainers.image.revision"] == selected.revision,
            "unexpected active image")
    require(mounted_volumes(site) == {"/var/lib/campusos": compose.project + "_originals"},
            "online container can see a maintenance volume")
    require(mounted_volumes(database) == {"/var/lib/postgresql/data": compose.project + "_postgres"},
            "unexpected database volume")
    if previous:
        require(site["Id"] != previous[0] and database["Id"] == previous[1],
                "image selection did not replace just the site")
    return site["Id"], database["Id"], site["State"]["StartedAt"]


def outage(compose, client, root, site_id, started_at):
    def health():
        info = invoke(["docker", "inspect", "--format", "{{.State.StartedAt}} {{.State.Health.Status}}",
                       site_id]).split()
        require(len(info) == 2 and info[0] == started_at, "site restarted during dependency outage")
        return info[1]

    compose.pause_database(True)
    try:
        started = monotonic()
        wait_for(lambda: request(client, root, "/readyz")[0] == 503, "readiness rejection", seconds=10)
        rejected_ms = round((monotonic() - started) * 1000)
        request(client, root, "/livez", 204)
        wait_for(lambda: health() == "unhealthy", "container to become unhealthy", seconds=50)
        unhealthy_ms = round((monotonic() - started) * 1000)
        request(client, root, "/livez", 204)
    finally:
        compose.pause_database(False)
    started = monotonic()
    wait_for(lambda: request(client, root, "/readyz")[0] == 204, "readiness recovery", seconds=25)
    restored_ms = round((monotonic() - started) * 1000)
    wait_for(lambda: health() == "healthy", "container health recovery", seconds=20)
    return {"rejected_ms": rejected_ms, "container_unhealthy_ms": unhealthy_ms, "restored_ms": restored_ms}


def inspect_instance(admin, root, candidate, original=None):
    summary = json.loads(request(admin, root, "/api/admin/operations", 200)[1])
    instance = summary["instance"]
    require(summary["revision"] == candidate.revision and instance["migration"] == candidate.migration,
            "the running server or database does not match the candidate")
    require(instance["state"] == "active" and not instance["restored"], "unexpected instance state")
    if original:
        require(instance == original, "the program switch changed the instance or writer epoch")
    return instance


def seed(root, admin_password):
    user, admin = browser(), browser()
    request(admin, root, "/api/admin/session", 200, method="POST",
            payload={"login": "operator", "password": admin_password})
    request(user, root, "/api/accounts", 201, method="POST",
            payload={"login": "rollback.reader", "displayName": "回切演练读者", "password": secrets.token_hex(16)})
    content = "CampusOS 容器程序回切验收\n".encode()
    reservation = {"commandId": str(uuid4()), "name": "program-switch.txt", "size": len(content),
                   "sha256": hashlib.sha256(content).hexdigest()}
    _, body = request(user, root, "/api/assets/reservations", 201, method="POST", payload=reservation)
    asset = str(UUID(json.loads(body)["id"]))
    path = f"/api/assets/{asset}/bytes"
    request(user, root, path, 200, method="PUT", payload=content)
    return admin, user, path, content


def rehearse(candidate, previous):
    require(candidate.revision != previous.revision and candidate.migration == previous.migration,
            "choose two distinct releases with a compatible migration level")
    require(inspect_image(candidate) != inspect_image(previous), "candidate images are identical")
    with tempfile.TemporaryDirectory(prefix="campusos-container-faults-") as temp:
        with Compose(Path(temp).resolve(), candidate).available() as compose:
            compose.configure("CAMPUSOS_REGISTRATION", "open")
            compose.configure("CAMPUSOS_LOCAL_WORKERS", "off")
            require("not initialized" in compose.rejects_start(), "service started before initialization")
            compose.query("ALTER DATABASE campusos OWNER TO postgres; GRANT CONNECT ON DATABASE campusos TO campusos")
            try:
                failure = compose.ctl("init", good=False)
                require("schema check or migration failed" in failure, "installer did not reach the schema check")
                empty = compose.query("SELECT NOT EXISTS (SELECT FROM pg_namespace WHERE nspname = 'operations')")
                require(empty == "t", "failed installer left a partial schema")
            finally:
                compose.query("ALTER DATABASE campusos OWNER TO campusos")

            select_program(compose, previous)
            require(f"applied {previous.migration}" in compose.ctl("init"), "initial schema was not installed")
            admin_password = secrets.token_hex(16)
            compose.ctl("admin-init", "--login", "operator", "--name", "容器回切验收", "--password-stdin",
                        stdin=admin_password + "\n")
            snapshot = "/mnt/campusos-backups/before-program-switch"
            with compose.serving() as root:
                containers = state(compose, None, previous)
                admin, user, path, content = seed(root, admin_password)
                instance = inspect_instance(admin, root, previous)
                compose.ctl("backup", "--output", snapshot, good=False)
            backup = json.loads(compose.ctl("backup", "--output", snapshot))
            require(backup["objects"] == 1 and backup["objectBytes"] == len(content), "backup missed the original")

            select_program(compose, candidate, expected_revision=previous.revision)
            require("unexpected CampusOS image revision" in compose.rejects_start(), "mismatched image started")
            select_program(compose, candidate)
            require(f"{candidate.migration:06d}" in compose.ctl("status"), "candidate schema incompatible")
            with compose.serving() as root:
                containers = state(compose, containers, candidate)
                inspect_instance(admin, root, candidate, instance)
                require(request(user, root, path, 200)[1] == content, "candidate changed the original")
                timing = outage(compose, user, root, containers[0], containers[2])
                require(request(user, root, path, 200)[1] == content, "database recovery changed the original")

            select_program(compose, previous)
            require(f"{previous.migration:06d}" in compose.ctl("status"), "rollback schema incompatible")
            with compose.serving() as root:
                state(compose, containers, previous)
                inspect_instance(admin, root, previous, instance)
                require(request(user, root, path, 200)[1] == content, "rollback changed the original")
            require(json.loads(compose.ctl("verify", "--snapshot", snapshot, "--sha256", backup["sha256"])) == backup,
                    "backup changed during program switch")
            compose.ctl("assets", "check")

    print(json.dumps({"result": "passed", "candidate": candidate.revision, "previous": previous.revision,
                      "migration": candidate.migration, "original_bytes": len(content),
                      "original_sha256": hashlib.sha256(content).hexdigest(), "outage": timing}, sort_keys=True))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory")
    parser.add_argument("--checksum", required=True)
    parser.add_argument("--previous", required=True)
    parser.add_argument("--previous-checksum", required=True)
    args = parser.parse_args()
    rehearse(Candidate(args.directory, args.checksum), Candidate(args.previous, args.previous_checksum))
