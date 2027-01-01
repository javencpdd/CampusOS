"""只读检查已运行的本机 CampusOS Docker 开发站、API 和论坛注册状态。"""
import argparse
from http.client import HTTPConnection, HTTPException
import json
from pathlib import Path
import subprocess
import sys

# Use the same settings validation and Compose project as both launchers.
sys.path.insert(0, str(Path(__file__).resolve().parents[4] / "scripts"))
try:
    import docker_dev as dev
finally:
    sys.path.pop(0)


MODES = {
    "email": "已开放，注册必须验证邮箱。尚未验证实际收信。",
    "open": "已开放，允许免邮箱注册。",
    "closed": "本站已暂停注册。",
    "unavailable": "暂时无法注册。要求验证邮箱，邮件服务未就绪。请在后台核对网关及投递任务。",
}


def docker(env, *args):
    # Never forward raw CLI output, labels or errors to the terminal.
    result = subprocess.run(args, cwd=dev.ROOT, env=env, check=True, timeout=15,
                            stdin=subprocess.DEVNULL, capture_output=True)
    return result.stdout.strip()


def local_engine(env):
    host = env.get("DOCKER_HOST")
    if not host or env.get("DOCKER_CONTEXT"):
        host = docker(env, "docker", "context", "inspect", "--format",
                      "{{.Endpoints.docker.Host}}").decode()
    return host.startswith(("unix:///", "npipe:////./pipe/"))


def services(data, project):
    # Compose v2 emits either a JSON array or one JSON object per line.
    rows = json.loads(data) if data.startswith(b"[") else [json.loads(line) for line in data.splitlines()]
    items = {}
    for row in rows:
        if not isinstance(row, dict) or row.get("Project") != project:
            raise ValueError
        name = row.get("Service")
        if name in dev.SERVICES:
            if name in items:
                raise ValueError
            items[name] = row
    return items


def published(row, bind, port, target):
    return any(isinstance(item, dict) and item.get("Protocol") == "tcp"
               and item.get("URL") == bind and item.get("PublishedPort") == port
               and item.get("TargetPort") == target for item in row.get("Publishers") or [])


def get(port, path, expected):
    # Direct loopback request. No cookies, proxy environment, or redirects.
    connection = HTTPConnection("127.0.0.1", port, timeout=4)
    try:
        connection.request("GET", path)
        response = connection.getresponse()
        if response.status != expected:
            raise ValueError
        data = response.read(4097)
        if len(data) > 4096:
            raise ValueError
        return data
    finally:
        connection.close()


def registration(data):
    status = json.loads(data)
    fields = ("open", "emailRequired", "recovery")
    if not isinstance(status, dict) or any(not isinstance(status.get(k), bool) for k in fields):
        raise ValueError
    if status["emailRequired"]:
        if status["open"] != status["recovery"]:
            raise ValueError
        return "email" if status["open"] else "unavailable"
    return "open" if status["open"] else "closed"


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--expect-registration", choices=MODES, help="同时核对指定的注册状态")
    args = parser.parse_args(argv)
    step = "开发站设置"
    try:
        cmd, env = dev.config(dev.HOME)
        step = "Docker 上下文"
        if not local_engine(env):
            print("只检查使用本机套接字的开发站，已跳过远程或未知 Docker 上下文。")
            return 1
        step = "Compose 配置"
        docker(env, *cmd, "config", "--quiet")
        step = "Compose 服务列表"
        rows = services(docker(env, *cmd, "ps", "--format", "json"), env["CAMPUSOS_DEV_PROJECT"])
        problems = [
            name for name in dev.SERVICES
            if name not in rows or rows[name].get("State") != "running" or rows[name].get("Health") != "healthy"
        ]
        print("未运行或未确认健康的服务：" + "、".join(problems) if problems else "全部开发服务健康。")
        if {"api", "web"} & set(problems):
            return 1
        step = "端口绑定"
        api, web = int(env["CAMPUSOS_DEV_API_PORT"]), int(env["CAMPUSOS_DEV_WEB_PORT"])
        if not (published(rows["api"], "127.0.0.1", api, 18100)
                and published(rows["web"], env["CAMPUSOS_DEV_WEB_BIND"], web, 18101)):
            print("API 或论坛的实际端口与开发站设置不符，已跳过 HTTP 检查。")
            return 1
        step = f"API 127.0.0.1:{api}/readyz"
        get(api, "/readyz", 204)
        print(f"{step} 就绪。")
        step = f"论坛 127.0.0.1:{web}/api/registration"
        mode = registration(get(web, "/api/registration", 200))
        print(f"{step} [{mode}] {MODES[mode]}")
    except (OSError, subprocess.SubprocessError, HTTPException, ValueError, TypeError, RecursionError):
        print(f"{step} 检查失败，请核对该步骤。")
        return 1
    if args.expect_registration and mode != args.expect_registration:
        print(f"注册状态与预期 {args.expect_registration} 不符。")
        return 1
    return int(bool(problems))


if __name__ == "__main__":
    raise SystemExit(main())
