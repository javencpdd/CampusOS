"""Select fixed, repository-owned checks for the current task's changed paths."""
from dataclasses import dataclass
from pathlib import Path
import re


@dataclass
class Plan:
    level: str
    steps: dict[str, list[str]]
    notes: list[str]


def focused_packages(files, admin_plugin, full_go):
    """Select package roots once. The full suite already covers integration packages."""
    roots = {Path("tools/adminpack")} if admin_plugin else set()
    for path in files:
        if not path.startswith(("internal/", "cmd/", "sdk/", "tools/", "contracts/", "tests/integration/")):
            continue
        if full_go and path.startswith("tests/integration/"):
            continue
        parent = Path(path).parent
        if path.startswith(("internal/domains/", "internal/flows/")):
            parent = Path(*parent.parts[:3])
        if (re.fullmatch(r"[A-Za-z0-9_/-]+", parent.as_posix()) and parent.is_dir()
                and parent.resolve() == parent.absolute()):
            roots.add(parent)
    return sorted(f"./{p.as_posix()}/..." for p in roots if not roots.intersection(p.parents))


def plan_checks(paths: set[str], requested="auto", run_go="auto") -> Plan:
    if run_go not in ("true", "1", "yes", "auto", "false", "0", "no"):
        raise ValueError("CAMPUSOS_SKILL_RUN_GO must be auto, true or false")
    force = run_go in ("true", "1", "yes")
    if requested == "L0" or (not paths and requested == "auto" and not force):
        return Plan("L0", {}, [])

    def touched(*prefixes):
        return any(p.startswith(prefixes) for p in code)

    docs = {p for p in paths if p.endswith((".md", ".mdx")) or p.startswith("docs/")}
    code = paths - docs
    skills = any(p.startswith(("skills/", ".agents/skills/")) for p in paths)
    public = any(p.startswith("docs-site/") for p in paths)
    web = touched("apps/web/")
    admin = touched("apps/admin/")
    theme = touched("resources/themes/", "packages/theme-", "packages/design-tokens/", "sdk/theme/", "tools/theme/")
    shared = theme or touched("packages/", "apps/package.json", "apps/pnpm-", "tests/browser/")
    frontend = web or admin or shared
    docker = touched("compose.dev.yml", "deploy/docker/", "scripts/docker", "scripts/test_docker")
    release = touched("deploy/docker/modular/", "deploy/native/", "tests/release/", "tools/release/")
    migration = touched("migrations/")
    personal = touched("sdk/personal-api/", "tests/personal/", "contracts/http/personal-", "tools/personalapi/")
    windows = touched("apps/windows/", "deploy/windows/", "tests/windows/", "plugins/windows/",
                      "sdk/windows-plugins/", "tools/windowskit/", "tools/clientpack/")
    go_files = {p for p in code if p.endswith(".go")}
    admin_plugin = touched("plugins/admin/", "sdk/admin-plugins/", "tools/adminpack/")
    server = bool(go_files) or migration or admin_plugin or touched("go.mod", "go.sum", "internal/", "cmd/", "contracts/")
    domains = {p.split("/")[2] for p in go_files if p.startswith("internal/domains/") and p.count("/") >= 3}
    sensitive = touched("internal/domains/identity/", "internal/domains/inference/", "internal/extensions/",
                        "internal/operations/", "internal/app/", "internal/flows/", "internal/platform/",
                        "internal/connectors/", "internal/transport/", "contracts/", "plugins/admin/",
                        "sdk/admin-plugins/", "packages/session/", "go.mod", "go.sum")
    sensitive |= any(re.search(r"/(identity|auth|permissions|grants|roles|sessions?)(/|\.)", p) for p in code)
    heavy = (migration or release or sensitive or admin_plugin or touched("tests/fixtures/") or len(domains) > 1 or (web and admin)
             or (frontend and server) or windows or personal)
    light = not code or all(p.endswith((".css", ".scss")) and p.startswith(("apps/web/", "apps/admin/"))
                            for p in code)
    auto = "L3" if heavy else "L1" if light else "L2"
    level = auto if requested == "auto" else max(auto, requested)
    full = level == "L3"
    want_go = force or (full and (server or requested == "L3"))
    full_go = want_go and run_go not in ("false", "0", "no")
    steps, notes = {}, []
    if requested not in ("auto", level):
        notes.append(f"按改动风险提升至 {level}。")
    bot = touched("integrations/napcat-campusos/", "scripts/test_napcat", "scripts/check-napcat")
    if code and not (server or frontend or docker or release or windows or personal or skills or public or bot):
        notes.append("包含未自动匹配的文件，请人工补充专项检查。")

    # Only generate relative, existing packages. Never run integration tests
    # against a developer-provided database, or run them without their fixture.
    packages = focused_packages(go_files, admin_plugin, full_go)
    if packages:
        isolated = any(pkg.startswith(("./tests/integration/", "./cmd/campusosctl/", "./internal/operations/",
                                       "./internal/domains/community/", "./internal/domains/knowledge/",
                                       "./tools/performance/")) for pkg in packages)
        prefix = ["bash", "scripts/with-test-postgres.sh"] if isolated else []
        steps["focused-go"] = [*prefix, "go", "test", "-count=1", "-timeout", "25m", "-parallel", "3", *packages]
    elif go_files and not full_go:
        notes.append("未找到可单独测试的 Go 包，请核对删除、移动或特殊测试入口。")
    if full_go:
        steps["full-go"] = ["make", "test"]
    elif want_go:
        notes.append("CAMPUSOS_SKILL_RUN_GO 已跳过全量 make test，相关验收仍待完成。")

    # One make invocation shares prerequisites, including contracts-check and
    # both UI builds. Keep independent, expensive Go regression resumable.
    targets = []
    if server:
        targets.append("architecture-check")
    if migration:
        targets.extend(["database-check", "lineages"])
        notes.append("补充隔离升级、恢复及数据架构核对。")
    if frontend or (full and server):
        targets.append("ui-test")
        if full or theme or touched("tests/browser/"):
            targets.append("browser")
        else:
            if web or shared:
                targets.append("web-build")
            if admin or shared:
                targets.append("admin-build")
        if theme:
            targets.extend(["theme-test", "visual"])
        notes.append("核对实际用户入口与失败路径，交互改动补定向浏览器测试。")
    if windows:
        targets.extend(["windows-check", "desktop-integration"])
        notes.append("Windows 交互式真机验收单独记录。")
    if personal:
        targets.append("personal-check")
    if admin_plugin:
        targets.append("admin-kit-check")
    if docker:
        targets.append("docker-dev-test")
        notes.append("按 Docker 技能核对实际端口、配置和业务行为。")
    if release or touched("deploy/docker/modular/init-db.sh", "scripts/docker-storage"):
        targets.append("docker-deploy-check")
    if targets:
        steps["project"] = ["make", *targets]
    if skills:
        steps["skills"] = ["make", "skill-check"]
        notes.append("同步桥接并用 quick_validate.py 检查规范目录和桥接目录。")
    targets = []
    if docs or public or skills or touched("config/project-status.json"):
        targets.extend(["docs-links", "readme-check", "version-check"])
    if public:
        targets.append("docs-browser")
    if public or bot:
        targets.append("qqbot-check")
    if targets:
        steps["docs"] = ["make", *targets]
    if touched(".github/workflows/"):
        notes.append("核对工作流 YAML、触发分支、权限和实际命令。")
    return Plan(level, steps, notes)
