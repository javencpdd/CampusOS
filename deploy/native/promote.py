"""Roll out a verified, same-schema release on a provisioned native site.

This helper never initializes a site or migrates a database. The operator runs
an explicit, separately rehearsed migration when the chain differs.
"""
import argparse
import json
from pathlib import Path
import shlex
import subprocess
from time import monotonic, sleep
from urllib.parse import urlsplit
import http.client

from modular import releases


def migrations(site):
    found = {p.name: releases.checksum(p) for p in (site / "migrations").glob("*.sql")}
    count = json.loads((site / "release.json").read_bytes()).get("migration")
    releases.check(found and len(found) == count, "incomplete migration chain")
    return found


def promote(prefix, source, expected, restart):
    link = prefix / "current"
    releases.check(link.is_symlink(), "requires an installed native site")
    prior = link.resolve(strict=True)
    releases.check(prior.parent == prefix / "releases", "unknown current program")
    before = releases.checksum(prior / "MANIFEST.sha256")
    old, _ = releases.validate(prior, before, True)
    releases.check(old == prior.name, "wrong previous revision")
    new, _ = releases.validate(source, expected)
    releases.check(migrations(prior) == migrations(source), "requires offline migration and verification")
    if new == old:
        releases.check(expected == before, "different manifest for current revision")
        return old
    releases.install(prefix, source, expected)
    releases.select(prefix, new, old, expected)
    try:
        restart()
    except BaseException:
        # If someone else selected a different revision, do not replace it.
        releases.select(prefix, old, new, before)
        restart()
        raise
    return new


def service(command, ready):
    endpoint = urlsplit(ready)
    releases.check(endpoint.scheme == "http" and endpoint.hostname in ("127.0.0.1", "::1", "localhost")
                   and endpoint.port and endpoint.path == "/readyz" and not endpoint.username
                   and not endpoint.password and not endpoint.query and not endpoint.fragment, "use a loopback readyz URL")
    argv = shlex.split(command)
    releases.check(argv and argv[0].startswith("/"), "restart command requires an absolute executable")

    def restart():
        subprocess.run(argv, check=True, timeout=60, stdin=subprocess.DEVNULL)
        deadline = monotonic() + 45
        while monotonic() < deadline:
            connection = http.client.HTTPConnection(endpoint.hostname, endpoint.port, timeout=2)
            try:
                connection.request("GET", endpoint.path)
                if connection.getresponse().status == 204:
                    return
            except (OSError, http.client.HTTPException):
                pass
            finally:
                connection.close()
            sleep(1)
        raise RuntimeError("new instance did not become ready")

    return restart


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--prefix", type=Path, required=True)
    parser.add_argument("--manifest", required=True)
    parser.add_argument("--restart", required=True)
    parser.add_argument("--ready", required=True)
    parser.add_argument("runtime", type=Path)
    args = parser.parse_args()
    print(promote(args.prefix.absolute(), args.runtime.absolute(), args.manifest, service(args.restart, args.ready)))
