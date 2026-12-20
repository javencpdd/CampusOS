#!/usr/bin/env python3
"""Run the required PostgreSQL tests against independent owned databases."""

import argparse
from collections import Counter
import json
import os
from pathlib import Path
import re
import secrets
import subprocess
import tempfile
import time

ROOT = Path(__file__).resolve().parents[1]
IMAGE = "postgres:16-alpine"
LABEL = "campusos.required-postgres.owner"
STYLE_TESTS = (
    "TestSpaceStyleCatalogPostgreSQLActualDefaultExistingCurrentReadOnly",
    "TestSpaceStyleCatalogPostgreSQLActualCommittedFactsSessionGuardAndEmptyChangesClose",
    "TestSpaceStyleReadPostgreSQLActualAllPathsDefaultExistingDisabledAndNoWrites",
    "TestSpaceStyleReadPostgreSQLActualCurrentFactsABAEmptyAndInputChangesClose",
    "TestSpaceStyleOwnerPostgreSQLActualSpaceHistoryLocksAndRequiredRollback",
    "TestSpaceStyleOwnerPostgreSQLHeldABAAndActualExtraWritesClose",
    "TestSpaceStyleVariantsPostgreSQLActualCommandsLocksAndRequiredRollback",
    "TestSpaceStyleVariantsPostgreSQLActualInputSourceAndExtraFactsChangesClose",
)


def require_execution(raw, package, tests, minimum_children=None):
    runs, passed, children = Counter(), Counter(), Counter()
    expected_package = "github.com/campusos/CampusOS/" + package.removeprefix("./")
    terminal_package_passes = 0
    for line in raw.splitlines():
        event = json.loads(line)
        action, name = event["Action"], event.get("Test")
        if action in {"fail", "skip"}:
            raise RuntimeError(f"{package}: {action} {name or '<package>'}")
        if event.get("Package") != expected_package:
            raise RuntimeError(f"{package}: unexpected package in Go JSON output")
        if not name:
            terminal_package_passes += action == "pass"
        elif action == "run":
            runs[name] += 1
        elif action == "pass":
            passed[name] += 1
            if "/" in name:
                children[name.split("/", 1)[0]] += 1
    top = Counter({name: count for name, count in passed.items() if "/" not in name})
    if terminal_package_passes != 1 or top != Counter(tests) or runs != passed:
        raise RuntimeError(f"{package}: required test execution mismatch")
    for test, minimum in (minimum_children or {}).items():
        if children[test] < minimum:
            raise RuntimeError(f"{package}: missing nested cases for {test}")
    return sum(passed.values())


def main(plugin_runtime):
    cache = ROOT / ".cache" / "required-postgres"
    cache.mkdir(parents=True, exist_ok=True)
    work = Path(tempfile.mkdtemp(dir=cache, prefix="run-"))
    nonce, password = secrets.token_hex(8), secrets.token_hex(24)
    container = "campusos-required-postgres-" + nonce
    base = {key: os.environ[key] for key in ("PATH", "HOME", "LANG", "GOCACHE") if key in os.environ}
    base.setdefault("GOCACHE", str(ROOT / ".cache" / "go-build"))
    base.update(CAMPUSOS_SKIP_DOTENV="true", CAMPUSOS_ENV="test", DOCKER_CONTEXT="default",
                CAMPUSOSCTL=str(work / "campusosctl"))
    report = {"groups": {}, "container_removed": False}
    images = []
    owned = None

    def run(name, argv, extra=None, timeout=240):
        result = subprocess.run(argv, cwd=ROOT, env=base | (extra or {}), capture_output=True, timeout=timeout)
        (work / (name + ".log")).write_bytes((result.stdout + result.stderr).replace(password.encode(), b"[fixture-password]"))
        if result.returncode:
            raise RuntimeError(f"{name} exited {result.returncode}; see {work / (name + '.log')}")
        return result.stdout.decode()

    def sql(name, database, statement):
        return run(name, ["docker", "exec", owned, "psql", "-XAt", "-U", "postgres", "-d", database,
                          "-v", "ON_ERROR_STOP=1", "-c", statement]).strip()

    try:
        run("cli-build", ["go", "build", "-o", base["CAMPUSOSCTL"], "./cmd/campusosctl"])
        image_id = run("image", ["docker", "image", "inspect", "--format", "{{.Id}}", IMAGE]).strip()
        owned = run("start", ["docker", "run", "-d", "--pull=never", "--name", container,
                             "--label", f"{LABEL}={nonce}", "--tmpfs", "/var/lib/postgresql/data:rw,nosuid,size=512m",
                             "-p", "127.0.0.1::5432", "-e", "POSTGRES_PASSWORD", image_id],
                    {"POSTGRES_PASSWORD": password}).strip()
        # Inspect only the public port binding and our ownership label.
        owner = run("owner", ["docker", "inspect", "--format", '{{index .Config.Labels "' + LABEL + '"}}', owned]).strip()
        if owner != nonce:
            raise RuntimeError("temporary database ownership mismatch")
        binding = run("binding", ["docker", "port", owned, "5432/tcp"]).strip()
        if not re.fullmatch(r"127\.0\.0\.1:[0-9]+", binding):
            raise RuntimeError("temporary database needs a single loopback binding")
        port = binding.split(":")[1]
        for _ in range(100):
            ready = subprocess.run(["docker", "exec", owned, "pg_isready", "-U", "postgres", "-h", "127.0.0.1"],
                                   env=base, capture_output=True, timeout=5)
            if ready.returncode == 0:
                break
            time.sleep(.25)
        else:
            raise RuntimeError("temporary PostgreSQL did not become ready")
        if int(sql("version", "postgres", "SHOW server_version_num")) // 10000 != 16:
            raise RuntimeError("required checks use PostgreSQL 16")

        dbs = {
            "styles": "campusos_v12_02b_space_files",
            "outbox": "campusos_required_outbox",
            "recovery": "campusos_v12_08b_recovery",
            "dump": "campusos_dbbackup_test_required",
            "empty": "campusos_dbbackup_test_empty",
            "plugin-state": "campusos_v12_03b_exit",
            "plugin-lifecycle": "campusos_v12_07_upgrade",
            "plugin-inventory": "campusos_v5_inventory_exit_required",
        }
        if plugin_runtime:
            dbs.update(wasm="campusos_v12_05_wasm", container="campusos_v12_06_container")
        connection = dict(DB_HOST="127.0.0.1", DB_PORT=port, DB_USER="postgres", DB_PASSWORD=password,
                          DB_NAME="postgres", POSTGRES_CONTAINER=owned, PSQL_MODE="docker")
        run("migrate-template", ["bash", "scripts/migrate.sh", "up"], connection)
        run("audit-template", ["bash", "scripts/database-check.sh", "all"], connection)
        for role, db in dbs.items():
            if role != "empty":
                # Clone the checked schema and reference rows, then keep the
                # side effects of each group in its own database.
                sql("clone-" + role, "postgres", 'CREATE DATABASE "' + db + '" TEMPLATE postgres')
            else:
                sql("create-empty", "postgres", 'CREATE DATABASE "' + db + '"')

        clients = work / "client"
        clients.mkdir()
        for tool in ("pg_dump", "pg_restore"):
            wrapper = clients / tool
            wrapper.write_text(
                "#!/usr/bin/env bash\n"
                f'exec docker run --rm -i --pull=never --network host --label {LABEL}={nonce} '
                f'-e PGPASSWORD --entrypoint {tool} {image_id} "$@"\n'
            )
            wrapper.chmod(0o700)
        def dsn(role):
            return f"postgres://postgres:{password}@127.0.0.1:{port}/{dbs[role]}?sslmode=disable"

        def tests(name, package, names, environment, minimum_children=None, race=False):
            flags = ["-race"] if race else []
            raw = run(name, ["go", "test", *flags, "-json", "-count=1", "-p", "1", "-run",
                             "^(" + "|".join(names) + ")$", package],
                      {"PATH": str(clients) + os.pathsep + base["PATH"]} | environment, timeout=360)
            report["groups"][name] = {"top_level": len(names), "pass_events": require_execution(raw, package, names, minimum_children)}

        tests("styles", "./internal/modules/features/personalspace", STYLE_TESTS,
              {"CAMPUSOS_SPACE_FILES_TEST_DATABASE_URL": dsn("styles")},
              {STYLE_TESTS[-2]: 30})
        tests("outbox", "./internal/platform/reliability", ("TestPostgreSQLClaimNeverExceedsMaxAttempts",),
              {"CAMPUSOS_RELIABILITY_TEST_DATABASE_URL": dsn("outbox")})
        tests("recovery", "./internal/operations/recovery", ("TestRecoveryPostgresCurrentCredentialsAndBarrier",),
              {"CAMPUSOS_RECOVERY_TEST_DSN": dsn("recovery")})
        tests("scheduled-backup", "./internal/operations/dbbackup", ("TestScheduledBackupPostgresDumpLeaseAndSystemAudit",),
              {"CAMPUSOS_DATABASE_BACKUP_TEST_DSN": dsn("dump")})
        tests("snapshot-restore", "./internal/operations/recovery", ("TestDatabaseSnapshotPostgresEmptyTargetAndQuarantine",),
              {"CAMPUSOS_DATABASE_BACKUP_TEST_DSN": dsn("dump"), "CAMPUSOS_DATABASE_BACKUP_TARGET_DSN": dsn("empty")})
        tests("plugin-state", "./internal/plugin", ("TestPostgresV5LifecycleAtomicityAndRecovery",),
              {"CAMPUSOS_V5_DATABASE_URL": dsn("plugin-state"), "CAMPUSOS_V5_OUTPUT": str(work / "plugin-state")})
        tests("plugin-ui-lifecycle", "./internal/plugin", ("TestV5UIOnlyLifecycleActualPostgres",),
              {"CAMPUSOS_V5_LIFECYCLE_DATABASE_URL": dsn("plugin-lifecycle")},
              {"TestV5UIOnlyLifecycleActualPostgres": 4})
        tests("plugin-inventory", "./internal/plugin", ("TestPostgresV5InventoryFamilyPagination",),
              {"CAMPUSOS_V5_INVENTORY_DATABASE_URL": dsn("plugin-inventory")})
        if plugin_runtime:
            def build_image(name, repository, package, binary, dockerfile):
                context = work / name
                context.mkdir()
                (context / "Dockerfile").write_text(dockerfile)
                run(name + "-binary", ["go", "build", "-o", str(context / binary), package], {"CGO_ENABLED": "0"})
                tag = f"localhost/{repository}:{nonce}"
                images.append(tag)
                run(name + "-image", ["docker", "build", "--network=none", "--label", f"{LABEL}={nonce}", "-t", tag, str(context)])
                return tag

            wasm = build_image("wasm-worker", "campusos-required-wasm", "./cmd/campusos-wasm-worker", "campusos-wasm-worker",
                               (ROOT / "deploy/docker/Dockerfile.wasm-worker").read_text())
            image = build_image("container-worker", "campusos-owned-v12-06-runtime", "./internal/plugin/containerfixture", "fixture",
                                'FROM scratch\nCOPY fixture /fixture\nUSER 65534:65534\nENTRYPOINT ["/fixture"]\n')
            refs = json.loads(run("container-digests", ["docker", "image", "inspect", "--format", "{{json .RepoDigests}}", image])) or []
            ref = next((r for r in refs if r.startswith("localhost/campusos-owned-v12-06-runtime@sha256:")), None)
            if not ref:
                raise RuntimeError("local Docker image store must expose RepoDigests for built images")
            server = str(work / "server")
            run("server-build", ["go", "build", "-race", "-o", server, "./cmd/server"])
            worker_id = run("wasm-image-id", ["docker", "image", "inspect", "--format", "{{.Id}}", wasm]).strip()
            tests("plugin-wasm", "./internal/plugin", ("TestV5WasmRuntimeActualPostgres", "TestV5WasmActualServer"),
                  {"CAMPUSOS_V5_WASM_DATABASE_URL": dsn("wasm"), "CAMPUSOS_WASM_WORKER_TEST_IMAGE": worker_id,
                   "CAMPUSOS_V5_WASM_SERVER_BINARY": server},
                  {"TestV5WasmRuntimeActualPostgres": 13, "TestV5WasmActualServer": 4}, race=True)
            tests("plugin-container", "./internal/plugin", ("TestV5ContainerNativeIsolation", "TestV5ContainerRuntimeActualPostgres", "TestV5ContainerActualServer"),
                  {"CAMPUSOS_V5_CONTAINER_DATABASE_URL": dsn("container"), "CAMPUSOS_V5_CONTAINER_RUNTIME_REFERENCE": ref,
                   "CAMPUSOS_V5_CONTAINER_SERVER_BINARY": server},
                  {"TestV5ContainerNativeIsolation": 16, "TestV5ContainerRuntimeActualPostgres": 26, "TestV5ContainerActualServer": 4}, race=True)
    finally:
        try:
            if owned:
                owner = run("clean-owner", ["docker", "inspect", "--format", '{{index .Config.Labels "' + LABEL + '"}}', owned]).strip()
                if owner != nonce:
                    raise RuntimeError("refusing to clean up a database without our ownership label")
                run("remove", ["docker", "rm", "-f", owned])
                report["container_removed"] = True
        finally:
            try:
                for image in images:
                    result = subprocess.run(["docker", "image", "inspect", "--format", '{{index .Config.Labels "' + LABEL + '"}}', image],
                                            env=base, capture_output=True, timeout=20)
                    if result.returncode == 0:
                        if result.stdout.decode().strip() != nonce:
                            raise RuntimeError("refusing to clean up an image without our ownership label")
                        run("remove-" + image.split("/")[-1].split(":")[0], ["docker", "image", "rm", image])
            finally:
                (work / "report.json").write_text(json.dumps(report, indent=2) + "\n")
    print(json.dumps(report))
    print("Required PostgreSQL evidence:", work.relative_to(ROOT))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--plugin-runtime", action="store_true", help="also run the actual Wasm and Container workers on Linux")
    main(parser.parse_args().plugin_runtime)
