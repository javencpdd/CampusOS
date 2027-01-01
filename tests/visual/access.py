"""Build a standalone guide from successful management and device browser journeys."""
from base64 import b64encode
from hashlib import sha256
import os
from pathlib import Path
import re
import subprocess
from tempfile import TemporaryDirectory

from report import checked_png, compose


# Explicit names keep failure diagnostics, passwords and the one-time key out
# of the gallery. Each capture is made with a fresh, disposable test account.
PLUGINS = (
    ("admin-package-live-1366", "查看安装实例", "管理包与安装实例分开列出。先核对启用状态和版块范围。"),
    ("admin-package-preview-320", "核验发布者", "导入后核对发布者、签名、清单摘要和规则。新实例默认停用。"),
    ("admin-rule-rehearsal-320", "试算积压提示", "选择待处理、1 次举报和建案超过 24 小时，第二条规则首先命中。试算不读取真实举报。"),
    ("admin-rule-rehearsal-390", "检查匹配顺序", "示例只显示第一条匹配的提示。63 组示例中有 29 组会提示，组合数不代表实际案件数。"),
    ("admin-package-approve-390", "批准版块", "只批准实际负责的版块。批准后仍需单独启用。"),
    ("admin-review-hints-390", "检查当前队列", "审核员可主动检查当前页。提示只供参考，案件仍由审核员决定。"),
    ("admin-package-change-390", "查找提示差异", "示例新版本有 9 组提示变化，第 4 条始终被覆盖。点击页面中的「查看有变化的条件」逐项核对。"),
    ("admin-package-change-1366", "核对升级规则", "申诉中的提示由「建议独立复核」改成「积压待办」。请与目标版本的规则改动逐条核对。"),
    ("admin-package-upgrade-1920", "复核目标版本", "升级或回退会清除旧授权。核对版本与摘要后，再决定是否重新批准。"),
    ("admin-package-offline-320-dark", "缺少管理公钥", "信任目录未配置时不能安装管理插件。人工审核仍可使用。"),
)
MODELS = (
    ("admin-model-ready-1366", "查看管理场景", "运维配置模型连接。所有者选择管理场景并设定使用预算。本例使用本机测试网关。"),
    ("admin-model-approve-320", "核对配置", "核对接收方、模型和每日次数，确认配置后才可试用。"),
    ("admin-model-confirm-390", "逐次确认发送", "仅发送预览中的手工文本。返回或取消不会发送。示例中的回环地址仅用于本机模拟。"),
    ("admin-model-review-320", "核对计费", "如外发结果不明，按网关凭据登记核对结论。核对不会重发原文。"),
    ("admin-model-records-1920", "查阅运行记录", "检查用量与核对结果。记录中没有试用输入和输出正文。"),
    ("admin-model-missing-320-dark", "缺少连接凭据", "配置缺失时试用暂停。常规论坛功能仍可使用。"),
)
DEVICES = (
    ("devices-policy-1366", "管理个人 API", "站点所有者配置开关、调用和流量上限。设备密钥由成员自行签发。"),
    ("devices-board-390", "只选一个版块", "成员按用途选择读取校园帖子。筛选已加载的版块时，页面会保留已选范围。"),
    ("devices-grant-320", "确认授权范围", "选择全部版块会包括以后新增的版块。签发前核对本次授权，设备密钥仅显示一次。"),
    ("devices-list-390", "轮换或撤销", "按名称和编号末尾识别设备。轮换后旧密钥失效，撤销会同时停用该设备的授权。"),
    ("devices-list-1920", "查看所有设备", "可在网页管理自己的设备。列表不显示完整密钥，也不能代替首次保存。"),
    ("devices-emergency-320", "紧急撤销", "后台核实成员编号、原因和管理员身份后可撤销该成员的全部设备。"),
    ("devices-close-390", "关闭个人 API", "关闭将作废现有授权。重新开启后，成员需要重新签发设备密钥。"),
)
GROUPS = (("plugins", "管理插件", PLUGINS), ("models", "管理模型", MODELS), ("devices", "设备授权", DEVICES))
SUITES = r"^TestBrowser$/^(extensions|inference|identity)$/^(management|unconfigured|missing|personal)\.spec\.ts$"


def collect(root):
    operations, frames, guides = [], {}, []
    for target, label, steps in GROUPS:
        guides.append(dict(id=target, name=label))
        for key, name, description in steps:
            data, (width, height) = checked_png(root, key, prefix=("admin-", "devices-"))
            if key in frames or not re.search(fr"-{width}(-dark)?$", key) or not 700 <= height <= 4000:
                raise ValueError(f"unexpected screenshot {key}")
            item = dict(target=target, key=key, name=name, description=description, width=width, height=height,
                        sha256=sha256(data).hexdigest())
            operations.append(item)
            frames[key] = b64encode(data).decode("ascii")
    if {p.name for p in root.iterdir()} != {key + ".png" for key in frames}:
        raise ValueError("unexpected output, review screenshot selection")
    return dict(guides=guides, operations=operations), frames


if __name__ == "__main__":
    with TemporaryDirectory(prefix="campusos-guide-") as folder:
        env = dict(os.environ, CAMPUSOS_RUN_BROWSER="1", CAMPUSOS_SCREENSHOTS=folder)
        subprocess.run(["./scripts/with-test-postgres.sh", "go", "test", "-count=1", "-timeout", "9m",
                        "-run", SUITES, "./tests/browser"], check=True, env=env)
        compose(*collect(Path(folder)), Path("build/access-review.html"))
