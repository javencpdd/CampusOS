import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import sys
import unittest
from unittest.mock import patch

from scripts import docker_dev as dev


class DevelopmentSettings(unittest.TestCase):
    def setUp(self):
        base = tempfile.TemporaryDirectory()
        self.addCleanup(base.cleanup)
        self.home = Path(base.name).resolve() / "new"
        dev.setup(self.home)
        self.defaults = dev.read_settings(dev.TEMPLATE)

    def test_no_overwrite_or_inherited_database_settings(self):
        original = (self.home / "application").read_text()
        self.assertNotEqual((self.home / "database").read_text(), original)
        self.assertRegex(original.strip(), r"^[a-f0-9]{64}$")
        with self.assertRaises(ValueError):
            dev.setup(self.home)
        with patch.dict(os.environ, {"COMPOSE_FILE": "other", "CAMPUSOS_DATABASE_URL": "external",
                                     "CAMPUSOS_DEV_ADMIN_BIND": "0.0.0.0", "POSTGRES_PASSWORD": "unused"}):
            _, env = dev.config(self.home)
        self.assertTrue({"COMPOSE_FILE", "CAMPUSOS_DATABASE_URL", "POSTGRES_PASSWORD"}.isdisjoint(env))
        self.assertEqual("127.0.0.1", env["CAMPUSOS_DEV_ADMIN_BIND"])
        self.assertNotIn(original.strip(), str(env))
        self.assertEqual(original, (self.home / "application").read_text())

    def test_manual_model_gateway_runs_only_inside_api(self):
        with patch.object(dev, "HOME", self.home), patch.object(sys, "argv", ["docker-dev", "model-mock"]), \
                patch.object(dev.subprocess, "run") as run:
            dev.main()
            run.assert_called_once()
            args = run.call_args.args[0]
            self.assertEqual(args[args.index("exec"):], ["exec", "--user", "65534:65534", "api", "python3",
                                                         "-I", "-B", "/src/contracts/inference/admin/mock_provider.py"])
            self.assertNotIn("CAMPUSOS_MODEL_TOKEN_CHAT", run.call_args.kwargs["env"])

    def test_explicit_network_settings(self):
        for key, value in [("WEB_BIND", "0.0.0.0"), ("API_BIND", "0.0.0.0"), ("ALLOW_LAN", "yes"),
                           ("ADMIN_PORT", "3000"), ("DOCS_PORT", "0"), ("WEB_PORT", "127.0.0.1:3333"),
                           ("PROJECT", "campusos-dev"), ("GO_STAGE", "other")]:
            with self.subTest(key=key), self.assertRaises(ValueError):
                dev.validate({**self.defaults, "CAMPUSOS_DEV_" + key: value})
        dev.validate(dict(self.defaults, CAMPUSOS_DEV_ALLOW_LAN="true", CAMPUSOS_DEV_WEB_BIND="0.0.0.0"))

    def test_permissions_and_completeness(self):
        (self.home / "application").unlink()
        with self.assertRaises(ValueError):
            dev.config(self.home)

    def test_management_optional_private_and_closed(self):
        path = self.home / "management.env"
        template = path.read_bytes()
        self.assertEqual(template, dev.MANAGEMENT_TEMPLATE.read_bytes())
        path.unlink()
        _, env = dev.config(self.home)
        self.assertEqual(env["CAMPUSOS_DEV_MANAGEMENT_VERSION"], "unset")
        self.assertFalse(path.exists())
        for invalid in (b"CAMPUSOS_DATABASE_URL=other", b"COMPOSE_FILE=other", b"PATH=/tmp",
                        b"CAMPUSOS_MODEL_TOKEN_lower=weak", b"CAMPUSOS_MODEL_CATALOG",
                        b"CAMPUSOS_MAIL_TOKEN_lower=weak", b"CAMPUSOS_MAIL_SEAL_=empty",
                        b"CAMPUSOS_MAIL_RELAY_EXTRA=other", b"CAMPUSOS_REGISTRATION_EXTRA=email",
                        b"CAMPUSOS_MODEL_CATALOG=1\nCAMPUSOS_MODEL_CATALOG=2",
                        b"CAMPUSOS_MAIL_TOKEN_SCHOOL=1\nCAMPUSOS_MAIL_TOKEN_SCHOOL=2",
                        b"CAMPUSOS_ADMIN_EXTENSION_KEYS=secret\x00data", b"x" * 131073):
            path.write_bytes(invalid)
            with self.assertRaisesRegex(ValueError, "management.env"):
                dev.config(self.home)
            # Stopping the project and reading status logs remain possible.
            dev.config(self.home, control_only=True)
        path.write_text("CAMPUSOS_MODEL_TOKEN_CHAT=private-fixture\n")
        with patch.dict(os.environ, {"CAMPUSOS_MODEL_TOKEN_CHAT": "do-not-inherit"}):
            _, env = dev.config(self.home)
        self.assertNotIn("CAMPUSOS_MODEL_TOKEN_CHAT", env)
        self.assertNotIn("private-fixture", str(env))
        self.assertEqual(env["CAMPUSOS_DEV_MANAGEMENT_FILE"], path.as_posix())
        if os.name == "posix":
            path.unlink()
            path.symlink_to(self.home / "application")
            with self.assertRaises(ValueError):
                dev.config(self.home)

    @unittest.skipUnless(os.name == "posix" and shutil.which("bash"), "Linux container entrypoint")
    def test_management_is_literal_and_server_only(self):
        path = self.home / "management.env"
        settings = {
            "CAMPUSOS_MODEL_CATALOG": '{"value":"$HOME $(printf ignored) = 单行"}',
            "CAMPUSOS_ADMIN_EXTENSION_KEYS": "campus=abc==",
            "CAMPUSOS_MODEL_TOKEN_CHAT": "fixture",
            "CAMPUSOS_REGISTRATION": "email",
            "CAMPUSOS_MAIL_RELAY": '{"url":"http://127.0.0.1:19251/messages","credential":"SCHOOL","key":"QUEUE","idempotent":true}',
            "CAMPUSOS_MAIL_TOKEN_SCHOOL": "mail-token-fixture",
            "CAMPUSOS_MAIL_SEAL_QUEUE": "mail-seal-fixture",
        }
        path.write_bytes("\r\n".join(["# local", *(f"{key}={value}" for key, value in settings.items())]).encode())
        with patch.dict(os.environ, {"CAMPUSOS_MAIL_TOKEN_SCHOOL": "do-not-inherit"}):
            _, env = dev.config(self.home)
        self.assertTrue(settings.keys().isdisjoint(env))
        self.assertNotIn("mail-token-fixture", str(env))
        self.assertNotIn("mail-seal-fixture", str(env))
        runner = dev.BASE / "dev-management.sh"
        probe = f"import os,json;print(json.dumps({{name: os.environ[name] for name in {list(settings)!r}}}))"
        result = subprocess.run(["bash", runner, path, sys.executable, "-c", probe],
                                capture_output=True, check=True)
        self.assertEqual(json.loads(result.stdout), settings)
        self.assertFalse(result.stderr)
        for bad in ("PATH=private-fixture", "CAMPUSOS_MODEL_TOKEN_CHAT=private-fixture\nCAMPUSOS_MODEL_TOKEN_CHAT=another",
                    "CAMPUSOS_MAIL_TOKEN_lower=private-fixture", "CAMPUSOS_MAIL_SEAL_=private-fixture",
                    "CAMPUSOS_MAIL_RELAY_EXTRA=private-fixture", "CAMPUSOS_REGISTRATION_EXTRA=private-fixture",
                    "export CAMPUSOS_MODEL_CATALOG=private-fixture"):
            path.write_text(bad)
            result = subprocess.run(["bash", runner, path, "true"], capture_output=True)
            self.assertEqual(result.returncode, 2)
            self.assertNotIn(b"private-fixture", result.stderr + result.stdout)

    @unittest.skipUnless(shutil.which("docker"), "Compose CLI needed to check the effective graph")
    def test_no_legacy_services_or_private_mounts(self):
        (self.home / "management.env").write_text("CAMPUSOS_MODEL_TOKEN_CHAT=private-fixture")
        cmd, env = dev.config(self.home)
        view = json.loads(subprocess.check_output([*cmd, "config", "--format", "json"], env=env, cwd=dev.ROOT))
        services = view["services"]
        self.assertEqual(set(dev.SERVICES), set(services))
        self.assertEqual(services["api"]["environment"]["CAMPUSOS_REGISTRATION"], "managed")
        self.assertFalse(services["database"].get("ports"))
        for service in services.values():
            self.assertTrue(service.get("healthcheck", {}).get("test"))
        for name in ("web", "admin"):
            self.assertIn("src/app/main.ts", str(services[name]["healthcheck"]["test"]))
        self.assertEqual(set(view["volumes"]), {"postgres", "originals", "gocache"})
        for name in ("api", "web", "admin", "docs"):
            self.assertEqual(services[name]["ports"][0]["host_ip"], "127.0.0.1")
            if name != "api":
                self.assertFalse(services[name].get("secrets"))
            for volume in services[name].get("volumes", []):
                if volume.get("type") == "bind":
                    self.assertTrue(volume.get("read_only"))
                    self.assertNotEqual(volume["source"], str(dev.ROOT))
        self.assertFalse(services["docs"].get("environment"), "Docs must work from the read-only sources alone")
        self.assertNotIn(str((self.home / "application").read_text().strip()), str(view))
        self.assertNotIn("private-fixture", str(view))
        self.assertIn("management", [s["source"] for s in services["api"]["secrets"]])
        docs = services["docs"]
        self.assertFalse(docs.get("secrets"))
        shared = {v["target"] for v in docs["volumes"] if not v["target"].startswith("/src/docs-site/")}
        expected = {"/src/docs/help/" + name + ".md" for name in
                    ["模块化实例开发", "模块化部署", "模块化备份与恢复", "模块化风格包"]}
        expected.add("/src/plugins/admin/review-hints/manifest.json")
        self.assertEqual(shared, expected)
        for v in docs["volumes"]:
            self.assertTrue(Path(v["source"]).exists(), v["source"])
