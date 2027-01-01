"""Package only caller-selected files. No input directory discovery."""
from hashlib import sha256
from io import BytesIO
from zipfile import ZipFile, ZipInfo

from .verify import LIMIT, MANIFEST, check_names, plain, require


def archive(sources, *, kind):
    files = dict(sources)
    check_names(files.keys(), kind)
    require(len({n.casefold() for n in [*files, MANIFEST]}) == len(files) + 1, "Ambiguous source names")
    require(all(0 < len(data) <= LIMIT for data in files.values()), "Unexpected source size")
    sums = "".join(f"{sha256(files[key]).hexdigest()}  {key}\n" for key in sorted(files))
    files[MANIFEST] = sums.encode("ascii")
    buffer = BytesIO()
    # Stored entries, fixed timestamps and attributes keep the archive
    # independent of compressor versions, paths, permissions and local time.
    with ZipFile(buffer, "w") as package:
        for name in sorted(files):
            entry = ZipInfo(name)
            entry.create_system = 3
            entry.external_attr = 0o100644 << 16
            package.writestr(entry, files[name])
    return buffer.getvalue(), len(files) - 1


def export(output, name, contents):
    data, count = contents
    digest = sha256(data).hexdigest()
    output.mkdir(exist_ok=True, parents=True)
    plain(output, True)
    target = output / f"{name}-{digest[:12]}.zip"
    try:
        with target.open("xb") as stream:
            stream.write(data)
    except FileExistsError:
        plain(target)
    require(target.read_bytes() == data, "A different file already occupies this output path")
    return {"file": target.name, "sha256": digest, "bytes": len(data), "checkedFiles": count}
