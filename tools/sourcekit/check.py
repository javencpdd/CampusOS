"""Exercise a locally generated archive, including verification as each wrong audience."""
from hashlib import sha256
from pathlib import Path
import re
from zipfile import ZipFile

from .verify import MANIFEST, REQUIRED, name_valid, require, verify


def unpack(export, output, folder, kind):
    """Use only with a reviewed local exporter, never an external archive."""
    info = export(output)
    require(export(output) == info, "Non-repeatable source archive")
    zipped = output / info["file"]
    data = zipped.read_bytes()
    require(len(data) == info["bytes"] and sha256(data).hexdigest() == info["sha256"], "Unexpected kit digest")
    project = (output / folder).resolve()
    require(not project.exists() and project.parent == Path(output).resolve(), "Expected clean extraction path")
    with ZipFile(zipped) as package:
        names = package.namelist()
        require(names == sorted(set(names)) and all(name_valid(n) for n in names), "Unexpected archive entries")
        require(MANIFEST in names and len(names) == info["checkedFiles"] + 1, "Incorrect source count")
        require(not any(b"PRIVATE KEY-----" in package.read(n) for n in names), "Possible private key")
        package.extractall(project)
    require(verify(project, kind=kind) == info["checkedFiles"], "Incorrect verified file count")
    for other in REQUIRED.keys() - {kind}:
        try:
            verify(project, kind=other)
        except ValueError:
            pass
        else:
            raise AssertionError(f"{kind} sources accepted as {other}")
    for doc in project.rglob("*.md"):
        for link in re.findall(r"\]\((?![a-z]+:|#)([^ )]+)\)", doc.read_text(encoding="utf-8")):
            target = (doc.parent / link.split("#")[0]).resolve()
            require(target.is_relative_to(project) and target.exists(), f"Broken internal reference {link}")
    return info, project
