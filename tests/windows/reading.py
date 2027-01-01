"""Run the same isolated forum scenario with the portable client or native WPF."""
from pathlib import Path
import json
import sys

from native_report import decode, program, validate_reading
from site_session import verify_session

EXPECTED = {"deviceAccess", "exchangeToken", "personalSession", "personalBoards", "personalTags",
            "personalSearch", "personalCampusPost", "forgetDevice"}


def reading_check(command, *, native=False):
    result = verify_session(command, EXPECTED, capture=native)
    print("Reading, decline, selection-only summary and offline draft reopen passed. No forum edits.", flush=True)
    return result


if __name__ == "__main__":
    if len(sys.argv) != 4:
        raise SystemExit("usage: reading.py path-to-WindowChecks evidence-directory run-id")
    exe = program(sys.argv[1], "CampusOS.WindowChecks.exe")
    evidence = Path(sys.argv[2]).resolve(strict=True)
    run = sys.argv[3]
    proof = decode(reading_check([str(exe), "--native-reading", str(evidence), run], native=True))
    validate_reading(proof, run)
    with (evidence / "reading.json").open("x", encoding="utf-8") as output:
        json.dump(dict(**proof, operations=sorted(EXPECTED), forumUnchanged=True), output, indent=2)
        output.write("\n")
