"""Create a reproducible ZIP, including mode bits for the standalone CLI."""
import os
import pathlib
import sys
import zipfile

source = pathlib.Path(sys.argv[1])
output = pathlib.Path(sys.argv[2])
with zipfile.ZipFile(output, "x") as archive:
    for path in sorted(source.rglob("*")):
        if path.is_symlink():
            raise ValueError("symlink in kit")
        if not path.is_file():
            continue
        name = path.relative_to(source).as_posix()
        info = zipfile.ZipInfo(name, (2020, 1, 1, 0, 0, 0))
        info.create_system = 3
        info.external_attr = (0o100755 if name in ("campusos-theme", "campusos-theme.exe") else 0o100644) << 16
        archive.writestr(info, path.read_bytes(), compress_type=zipfile.ZIP_DEFLATED, compresslevel=9)
# The verifier uses only the extracted artifact, never the build workspace.
if len(sys.argv) > 3:
    target = pathlib.Path(sys.argv[3])
    with zipfile.ZipFile(output) as archive:
        archive.extractall(target)
    for binary in ("campusos-theme", "campusos-theme.exe"):
        if (target / binary).exists():
            os.chmod(target / binary, 0o755)
