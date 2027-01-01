"""Generate the C# personal client from the checked-in personal OpenAPI only."""
import argparse
import hashlib
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SOURCE = ROOT / "contracts/http/personal-v1.openapi.json"
DEST = ROOT / "sdk/personal-api/dotnet/CampusOS.Personal/Generated.cs"
PREFIX = "/api/personal/v1/"
# The wire contract defines all fields, credentials and paths. This vocabulary
# keeps public type and method names stable across server implementation moves.
OPERATIONS = {
    "identity.deviceAccess": ("Describe", "", "Authorization"),
    "identity.exchangeToken": ("Exchange", "TokenRequest", "TokenGrant"),
    "identity.forgetDevice": ("Disconnect", "", ""),
    "identity.revokeGrant": ("RevokeGrant", "", ""),
    "identity.personalSession": ("Session", "", "SessionInfo"),
    "community.personalBoards": ("Boards", "", "BoardPage"),
    "community.personalTags": ("Tags", "", "TagPage"),
    "knowledge.personalSearch": ("Search", "", "PostPage"),
    "community.personalCampusPost": ("CampusPost", "", "PostDetail"),
    "community.personalMine": ("MyPosts", "", "PostPage"),
    "community.personalOwnPost": ("MyPost", "", "PostDetail"),
    "community.personalPublish": ("Publish", "NewPost", "ResourceVersion"),
    "community.personalEdit": ("EditPost", "PostPatch", "ResourceVersion"),
    "assets.personalFiles": ("Files", "", "FilePage"),
    "assets.personalFile": ("File", "", "Original"),
    "assets.personalDownload": ("DownloadFile", "", "binary"),
    "assets.personalReserve": ("ReserveUpload", "UploadRequest", "ResourceVersion"),
    "assets.personalCancel": ("CancelUpload", "", ""),
    "assets.personalUpload": ("Upload", "binary", "ResourceVersion"),
    "documents.personalList": ("Documents", "", "DocumentPage"),
    "documents.personalDetail": ("Document", "", "DocumentInfo"),
    "documents.personalContent": ("DownloadDocument", "", "binary"),
    "documents.personalCreate": ("CreateDocument", "NewDocument", "ResourceVersion"),
    "documents.personalRename": ("RenameDocument", "RenameRequest", "ResourceVersion"),
    "documents.personalReplace": ("AppendVersion", "VersionRequest", "ResourceVersion"),
    "space.personalProfile": ("Profile", "", "ProfileInfo"),
    "space.patchProfile": ("EditProfile", "ProfilePatch", "ResourceVersion"),
}
CHILDREN = {
    "resources": "Resources", "files": "ResourceSet", "documents": "ResourceSet",
    "boards": "ResourceSet", "board": "Board", "file": "ResourceVersion", "current": "DocumentVersion",
    "BoardPage.items": "Board", "PostPage.items": "PostSummary", "FilePage.items": "Original",
    "DocumentPage.items": "DocumentInfo",
}
CLASSES = {}


def pascal(value):
    return value[:1].upper() + value[1:]


def model(name, spec):
    if spec["type"] == "array":
        return model(name, spec["items"]) + "[]"
    if spec["type"] != "object":
        return {"string": "string", "boolean": "bool", "integer": "long", "uuid": "Guid",
                "date-time": "DateTimeOffset"}[spec.get("format", spec["type"])]
    if not name:
        raise ValueError(f"unnamed object {spec}")
    fields = []
    for key, prop in sorted(spec["properties"].items()):
        kind = model(CHILDREN.get(name + "." + key, CHILDREN.get(key)), prop)
        kind = "required " + kind if key in spec.get("required", []) else kind + "?"
        fields.append(f'    [JsonPropertyName("{key}")] public {kind} {pascal(key)} {{ get; init; }}')
    result = f"public sealed class {name}\n{{\n" + "\n".join(fields) + "\n}"
    if CLASSES.setdefault(name, result) != result:
        raise ValueError(f"inconsistent schemas for {name}")
    return name


def body(name, content):
    if "application/json" in content:
        return model(name, content["application/json"]["schema"])
    if "application/octet-stream" in content and name == "binary":
        return name
    if name or content:
        raise ValueError(f"unexpected payload {name}")
    return ""


def method(path, verb, op):
    name, req, res = OPERATIONS[op["operationId"]]
    if not path.startswith(PREFIX) or op["x-audience"] != "personal" or op.get("security") != [{"personal": []}]:
        raise ValueError(f"incorrect isolation for {path}")
    sender = {"device-key": "DeviceClient", "access-token": "AccessClient"}[op["x-credential"]]
    body(req, op.get("requestBody", {}).get("content", {}))
    (status,) = [k for k in op["responses"] if k.startswith("2")]
    body(res, op["responses"][status].get("content", {}))
    args, query = [], []
    route = "/" + path[len(PREFIX):]
    for par in op.get("parameters", []):
        key = par["name"]
        place = par["in"]
        if place == "path":
            if par["schema"].get("format") != "uuid":
                raise ValueError("path IDs must be UUIDs")
            args.append(f"Guid {key}")
            route = route.replace("{" + key + "}", "{" + key + ":D}")
        elif place == "query":
            typ = {"revision": "long", "limit": "int", "boardId": "Guid"}.get(key, "string")
            optional = not par.get("required")
            param = "keyword" if key == "q" else key
            query.append(f'("{key}", {param})')
            args.append(f"{typ}? {param} = null" if optional else f"{typ} {param}")
        else:
            raise ValueError("unexpected parameter")
    uri = ('$"' if "{" in route else '"') + route + '"'
    if query:
        uri = "Wire.Query(" + uri + ", " + ", ".join(query) + ")"
    data = "null"
    if req == "binary":
        args.extend(["Stream source", "long length"])
        data = f'Wire.Binary(source, length, {op["x-max-bytes"]})'
    elif req:
        args.append(req + " input")
        data = f'Wire.Json(input, {op["x-max-bytes"]})'
    if res == "binary":
        args.append("Stream destination")
    args.append("CancellationToken cancellationToken = default")
    action = f"HttpMethod.{pascal(verb)}, {uri}, {data}, {status}"
    if res == "binary":
        call, result = f"_wire.DownloadAsync({action}, destination, cancellationToken)", "Task"
    elif res:
        call, result = f"_wire.ReadAsync<{res}>({action}, cancellationToken)", f"Task<{res}>"
    else:
        call, result = f"_wire.EmptyAsync({action}, cancellationToken)", "Task"
    return sender, f'''    /// <summary>{op["summary"]} ({op["x-permission"]}).</summary>
    public {result} {name}Async({", ".join(args)}) =>
        {call};'''


def generate():
    raw = SOURCE.read_bytes()
    spec = json.loads(raw)
    groups = {"DeviceClient": [], "AccessClient": []}
    seen = set()
    for path, actions in sorted(spec["paths"].items()):
        for verb, op in sorted(actions.items()):
            if op["operationId"] in seen:
                raise ValueError("duplicate operation")
            seen.add(op["operationId"])
            client, line = method(path, verb, op)
            groups[client].append(line)
    if seen != set(OPERATIONS):
        raise ValueError("missing operations " + str(set(OPERATIONS) - seen))
    code = ["// <auto-generated />\n// personal-v1 " + hashlib.sha256(raw).hexdigest() +
            "\n#nullable enable\nusing System.Text.Json.Serialization;\n\nnamespace CampusOS.Personal;"]
    code.extend(value for _, value in sorted(CLASSES.items()))
    for group, methods in groups.items():
        code.append(f"public sealed partial class {group}\n{{\n" + "\n\n".join(methods) + "\n}")
    return "\n\n".join(code) + "\n"


if __name__ == "__main__":
    cli = argparse.ArgumentParser()
    cli.add_argument("--write", action="store_true")
    desired = generate()
    if cli.parse_args().write:
        DEST.parent.mkdir(parents=True, exist_ok=True)
        DEST.write_text(desired, encoding="utf-8")
    elif not DEST.exists() or DEST.read_text(encoding="utf-8") != desired:
        raise SystemExit("Outdated personal SDK. Run python3 tools/personalapi/generate.py --write")
    print(f"personal-v1: {len(OPERATIONS)} operations, {len(CLASSES)} DTOs")
