"""Exercise the diagnostic without contacting Docker, the network or a user site."""
from contextlib import redirect_stdout
from io import StringIO
import json
import subprocess
import unittest
from unittest.mock import MagicMock, call, patch

import check_dev as check


class CheckDev(unittest.TestCase):
    def setUp(self):
        self.env = dict(CAMPUSOS_DEV_PROJECT="campusos-site-test", CAMPUSOS_DEV_API_PORT="19600",
                        CAMPUSOS_DEV_WEB_PORT="19601", CAMPUSOS_DEV_WEB_BIND="127.0.0.1")
        self.rows = {
            name: {"Project": self.env["CAMPUSOS_DEV_PROJECT"], "Service": name, "Health": "healthy",
                   "State": "running", "Labels": "private-fixture"}
            for name in check.dev.SERVICES
        }
        for i, name in enumerate(("api", "web")):
            self.rows[name]["Publishers"] = [{"URL": "127.0.0.1", "Protocol": "tcp",
                                              "PublishedPort": 19600 + i, "TargetPort": 18100 + i}]
        self.cmd = ["docker", "compose", "-p", self.env["CAMPUSOS_DEV_PROJECT"]]
        self.config = self.replace(check.dev, "config", return_value=(self.cmd, self.env))
        self.run = self.replace(check.subprocess, "run")
        self.http = self.replace(check, "HTTPConnection")
        self.ready, self.forum = MagicMock(status=204), MagicMock(status=200)
        self.ready.read.return_value = b""
        self.forum.read.return_value = b'{"open":false,"emailRequired":true,"recovery":false}'

    def replace(self, obj, attr, **kwargs):
        target = patch.object(obj, attr, **kwargs)
        self.addCleanup(target.stop)
        return target.start()

    def execute(self, *args, array=False):
        data = (json.dumps(list(self.rows.values())) if array else
                "\n".join(json.dumps(row) for row in self.rows.values()))
        self.run.side_effect = [MagicMock(stdout=b"unix:///var/run/docker.sock"),
                                MagicMock(stdout=b""), MagicMock(stdout=data.encode())]
        self.http.return_value.getresponse.side_effect = [self.ready, self.forum]
        with redirect_stdout(StringIO()) as output:
            result = check.main(list(args))
        self.assertNotIn("private-fixture", output.getvalue())
        return result, output.getvalue()

    def test_real_ports_and_read_only_commands(self):
        code, text = self.execute()
        self.assertEqual(code, 0)
        self.assertIn("暂时无法注册", text)
        self.assertEqual([item.args[0] for item in self.run.call_args_list][1:],
                         [(*self.cmd, "config", "--quiet"), (*self.cmd, "ps", "--format", "json")])
        self.assertEqual(self.http.call_args_list, [call("127.0.0.1", 19600, timeout=4),
                                                   call("127.0.0.1", 19601, timeout=4)])
        self.assertEqual(self.http.return_value.request.call_args_list,
                         [call("GET", "/readyz"), call("GET", "/api/registration")])
        self.assertEqual(self.http.return_value.close.call_count, 2)

    def test_explicit_expectation_and_array_output(self):
        self.assertEqual(self.execute("--expect-registration", "email", array=True)[0], 1)
        self.forum.read.return_value = b'{"open":true,"emailRequired":true,"recovery":true}'
        self.assertEqual(self.execute("--expect-registration", "email", array=True)[0], 0)

    def test_lan_bind_still_uses_loopback_only(self):
        self.env["CAMPUSOS_DEV_WEB_BIND"] = "0.0.0.0"
        self.rows["web"]["Publishers"][0]["URL"] = "0.0.0.0"
        self.assertEqual(self.execute("--expect-registration", "unavailable")[0], 0)
        self.http.assert_called_with("127.0.0.1", 19601, timeout=4)

    def test_missing_admin_reports_partial_result(self):
        self.rows.pop("admin")
        code, text = self.execute()
        self.assertEqual(code, 1)
        self.assertIn("admin", text)
        self.assertIn("unavailable", text)

    def test_closed_and_opt_out_are_independent_of_mail(self):
        for recovery in (True, False):
            for opened in (True, False):
                data = json.dumps(dict(open=opened, emailRequired=False, recovery=recovery))
                self.assertEqual(check.registration(data), "open" if opened else "closed")

    def test_not_ready_or_redirect_stops_at_first_request(self):
        for status in (302, 503):
            self.http.reset_mock()
            self.ready.status = status
            code, text = self.execute()
            self.assertEqual(code, 1)
            self.assertIn("/readyz", text)
            self.http.return_value.request.assert_called_once_with("GET", "/readyz")

    def test_no_false_success_or_body_leak(self):
        for bad in (b"private-fixture", b"[" + b" " * 4096 + b"]", b'{"open":true}',
                    b'{"open":1,"emailRequired":true,"recovery":true}',
                    b'{"open":true,"emailRequired":true,"recovery":false}'):
            self.forum.read.return_value = bad
            self.assertEqual(self.execute()[0], 1)

    def test_wrong_port_project_or_missing_service_never_probed(self):
        for field, value in [("Publishers", [{"URL": "127.0.0.1", "Protocol": "tcp",
                                              "PublishedPort": 19602, "TargetPort": 18101}]),
                             ("Project", "other"), ("Health", "starting")]:
            with patch.dict(self.rows["web"], {field: value}):
                self.assertEqual(self.execute()[0], 1)
        self.rows.pop("web")
        self.assertEqual(self.execute()[0], 1)
        self.http.assert_not_called()

    def test_remote_engine_and_invalid_configuration(self):
        self.env["DOCKER_HOST"] = "ssh://private-fixture"
        self.assertEqual(self.execute()[0], 1)
        self.config.side_effect = ValueError("private-fixture")
        self.assertEqual(self.execute()[0], 1)
        self.run.assert_not_called()
        self.http.assert_not_called()

    def test_docker_timeout_does_not_disclose_cli_arguments(self):
        with patch.object(check, "docker", side_effect=subprocess.TimeoutExpired("private-fixture", 15)):
            self.assertEqual(self.execute()[0], 1)
        self.http.assert_not_called()
