"""Check the developer CLI from an empty directory, with disposable credentials."""
import hashlib
import json
import os
from pathlib import Path
import secrets
import subprocess
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parents[2]


def require(ok, message):
    if not ok:
        raise AssertionError(message)


def module_checks(base, run):
    source = base / "custom/plugin.wat"
    original = source.read_bytes()
    memory = '(memory (export "memory") 4 1024)'
    step = '(func (export "campusos_step") (param i32) (result i32) (i32.const 1))'
    bad_inputs = (
        ("wasm-memory", "(module)"),
        ("wasm-imports", '(module (import "io" "call" (func)))'),
        ("wasm-memory", f'(module (memory (export "memory") 4) {step})'),
        ("wasm-memory", f'(module (memory (export "memory") 3 4) {step})'),
        ("wasm-memory", f'(module (memory (export "memory") 4 1025) {step})'),
        ("wasm-memory", f'(module (memory (export "private") 4 4) {step})'),
        ("wasm-entry", f'(module {memory})'),
        ("wasm-entry", f'(module {memory} (func (export "campusos_step") (param i64) (result i32) i32.const 1))'),
        ("wasm-entry", f'(module {memory} (func (export "campusos_step") (param i32)))'),
        ("wasm-format", f'(module {memory} {step} (func (param v128)))'),
        ("wasm-format", "(module"),
    )
    for code, text in bad_inputs:
        source.write_text(text, encoding="ascii")
        run("check", "custom", fail=True, reason=code)
    source.write_text("(module)", encoding="ascii")
    run("pack", "custom", "invalid.cosuser", "--sign", "missing.coskey", fail=True, reason="wasm-memory")
    require(not (base / "invalid.cosuser").exists(), "Invalid module was packed")
    # More than 127 functions exercise multiple-byte indices. A start function
    # that always traps makes any accidental execution observable.
    body = "(func (param i64)) " * 130
    source.write_text(f'(module {body} (func $init unreachable) (start $init) {memory} {step})', encoding="ascii")
    run("check", "custom")
    binary = source.with_suffix(".wasm")
    binary.write_bytes(b"\0asm\1\0\0\0")
    run("check", "custom", fail=True, reason="module-file")
    source.unlink()
    run("check", "custom", fail=True, reason="wasm-memory")
    binary.unlink()
    source.write_bytes(original)
    print("Static checks rejected 11 invalid modules, ambiguous inputs and invalid signing input.")


def author_check(on_signed=None):
    tool = ROOT / "tools/clientpack/bin/Release/net10.0/clientpack.dll"
    metadata = json.loads(tool.with_name("clientpack.deps.json").read_bytes())
    require({key.split("/")[0] for key in metadata["libraries"]} ==
            {"clientpack", "CampusOS.PluginPackages", "Wasmtime"}, "Unexpected authoring dependency")
    require({path.name for path in tool.parent.glob("CampusOS.*.dll")} == {"CampusOS.PluginPackages.dll"},
            "Desktop application library in the authoring directory")
    password = secrets.token_urlsafe(24).encode() + b"\n"
    with tempfile.TemporaryDirectory(prefix="campusos-template-") as temp:
        base = Path(temp)

        def run(*args, fail=False, stdin=b"", reason=None):
            result = subprocess.run(["dotnet", tool, *args], cwd=base, input=stdin, capture_output=True, timeout=30)
            output = result.stdout + result.stderr
            require(password.strip() not in output, "Passphrase leaked")
            require((result.returncode != 0) == fail, f"Unexpected clientpack result for {args[0]}")
            require(not fail or not result.stdout, "Success report on failure")
            if reason:
                require(f"[{reason}]".encode() in result.stderr and b"passphrase" not in result.stderr,
                        f"Expected safe diagnostic {reason} before credential access")
            return result.stdout.decode()

        run("init", "custom")
        run("init", "custom", fail=True)
        run("check", "custom")
        module_checks(base, run)
        edited = base / "custom/manifest.json"
        descriptor = json.loads(edited.read_bytes())
        edited.write_bytes(b'{"format":1,"format":1}')
        run("check", "custom", fail=True, reason="manifest")
        descriptor.update(id="workshop.topic-search", version="1.2.3")
        edited.write_text(json.dumps(descriptor, ensure_ascii=False), encoding="utf-8")
        require("workshop.topic-search 1.2.3" in run("check", "custom"), "Did not read edited manifest")
        run("pack", "custom", "personal.cosuser")
        original = (base / "personal.cosuser").read_bytes()
        run("pack", "custom", "personal.cosuser", fail=True)
        require((base / "personal.cosuser").read_bytes() == original, "Existing package replaced")
        unsigned = run("check", "personal.cosuser")
        require("unsigned" in unsigned and "workshop.topic-search" in unsigned, "Unexpected development package")
        key = "local.coskey"
        fingerprint = run("keygen", key, stdin=password).strip()
        if os.name != "nt":
            require(not ((base / key).stat().st_mode & 0o077), "Key can be read by others")
        run("pack", "custom", "wrong.cosuser", "--sign", key, stdin=b"an-incorrect-password\n", fail=True)
        require(not (base / "wrong.cosuser").exists(), "Fell back to unsigned")
        sample = ROOT / "plugins/windows/tag-digest"
        report = run("pack", sample, "example.cosuser", "--sign", key, stdin=password)
        require(fingerprint.startswith("publisher=") and fingerprint in report and
                run("check", "example.cosuser") == report, "Wrong signing identity")
        signed = base / "example.cosuser"
        require(hashlib.sha256(signed.read_bytes()).hexdigest() in report, "Wrong package digest")
        with zipfile.ZipFile(signed) as archive:
            require(archive.namelist() == ["manifest.json", "plugin.wasm", "signature.json"], "Wrong package layout")
            require(archive.read("manifest.json") == (sample / "manifest.json").read_bytes(), "Manifest changed")
            require(archive.read("plugin.wasm").startswith(b"\0asm"), "Wrong module")
            require(json.loads(archive.read("signature.json"))["algorithm"] == "ES256", "Signature missing")
        raw = signed.read_bytes()
        (base / "tampered.cosuser").write_bytes(raw.replace(b"tag-digest", b"bad-digest"))
        run("check", "tampered.cosuser", fail=True)
        (base / "wrong.cosadmin").write_bytes(raw)
        run("check", "wrong.cosadmin", fail=True)
        (base / "bad.cosuser").write_bytes(b'{"keyId":"admin"}')
        run("check", "bad.cosuser", fail=True)
        if on_signed is not None:
            on_signed(signed)
        print("Developer template, offline signing and personal package verification passed")
        return raw


if __name__ == "__main__":
    author_check()
