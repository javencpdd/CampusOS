# Windows 11 x64 安装与验收

[用户指南](../../apps/windows/README.md) · [开发个人插件](../../sdk/windows-plugins/README.md) · [实施计划](../../docs/plan/04-实施路线与验收.md)

**当前为开发版本。尚无完成签名与真机验收的正式包。** 本目录只维护安装和验证工具。站点服务器、管理员插件和示例用户插件都不随客户端安装。安装与回退不改变站点版本、数据库或设备权限。

## 将验收源码带到 Windows

在完整仓库执行 `make windows-kit`，输出位于 `build/windows/acceptance-kit/`。将命令打印的 ZIP 摘要单独交给验收人员，按[源码包说明](../../tools/windowskit/README.md)先校验再构建。只需 Python、PowerShell、.NET SDK 和可用的还原源。无需启动站点、复制运行环境或导入签名身份。正式打包和安装另需 Windows SDK 及发布凭据。

### 核对两份构建

在完整仓库执行 `make windows-kit-check`。需能在仓库以外创建临时目录，并有约 2 GiB 可用空间。该命令将本地工作树和当次导出的源码包分别编译，检查模型、插件和论坛场景，核对安装清单、版本及所有文件。打印的 `sourceSha256` 对应 `make windows-kit` 导出的 ZIP，`inventoryDigest` 对应排序后的安装清单。临时程序和测试数据在退出时移除。

发布构建核对自有程序集的版本、调试目录及确定性编译标志，不把开发机路径和 Git 修订号写入它们。独立 SDK 使用自己的版本。外部运行库和启动器使用上游版本。工具生成的未签名 MSIX 可能因时间和文件排列顺序而不同。分别保留每份包的摘要，只按路径和分块比对安装内容。正式签名仍要核验实际分发文件的完整摘要。

## 安装和维护

只使用可信发布渠道提供的 MSIX 和配套的已签名 `Desktop.ps1`。从独立可信渠道取得签名证书 SHA-256 指纹和包文件 SHA-256，避免仅凭与下载文件放在一起的 `release.json` 决定信任。没有可靠指纹或 Windows 提示签名无效时停止。不要放宽执行策略、导入未知根证书或以管理员身份运行安装脚本。

关闭客户端，在普通用户的 Windows PowerShell 中进入已核验的发布目录。用真实校验信息替换下例变量。先核验脚本，再让它核验 MSIX。

```powershell
$pin = Read-Host "发布者签名证书 SHA-256"
$hash = Read-Host "安装包 SHA-256"
$file = (Get-Item -LiteralPath (Read-Host "本机 MSIX 路径")).FullName
$signature = Get-AuthenticodeSignature -LiteralPath .\Desktop.ps1
if ($signature.Status -ne 'Valid') { throw '脚本签名无效' }
$sha = [Security.Cryptography.SHA256]::Create()
try { $actual = [BitConverter]::ToString($sha.ComputeHash($signature.SignerCertificate.RawData)).Replace('-', '') }
finally { $sha.Dispose() }
if ($actual -ne $pin) { throw '发布者不匹配' }
.\Desktop.ps1 -Action Install -Package $file -Sha256 $hash -SignerSha256 $pin
```

- 从开始菜单启动，展开「检查本机插件环境」进行诊断。无需论坛密钥。隔离失败时保留论坛基础功能，不会启动普通权限的替代执行器。
- 更新使用 `-Action Upgrade` 和新版文件及其摘要。仅允许同一发布者、同一包、严格递增版本。
- 回退使用 `-Action Rollback` 和独立核验过的旧包及其摘要。仅此操作使用 Windows 的 [ForceUpdateFromAnyVersion](https://learn.microsoft.com/en-us/powershell/module/appx/add-appxpackage?view=windowsserver2025-ps) 允许降低版本。回退不覆盖本机凭据和草稿。两版必须支持相同的本机数据格式。切换签名证书需要重新审核身份，本工具不自动接受新签名者。
- `.\Desktop.ps1 -Action Uninstall -SignerSha256 $pin` 卸载并保留本机资料。要同时删除本 Windows 用户所有站点和账号的本机数据，**在此次卸载命令中**加 `-ClearLocalData`。该操作不可恢复。脚本拒绝链接、未知文件或其他应用的安装。清理失败时先检查目录，勿盲目递归删除。
- 直接从 Windows 设置卸载时也保留资料。应用清单只对 `%LOCALAPPDATA%\CampusOS\profiles` 使用 [Windows 11 目录排除](https://learn.microsoft.com/en-us/windows/msix/desktop/flexible-virtualization)。卸载前请自行解除设备和撤销不再需要的服务商密钥。删除本机凭据不会收回站点或模型提供方的授权。

## 构建与签名

准备锁定版本的 .NET SDK、Python 3.10+、PowerShell 7.4+ 和 Windows 11 SDK x64。先在仓库根执行 `pwsh -NoProfile -File tests/windows/pack.ps1`。它检查程序集、模板、运行库逐文件比对、维护策略以及 [MakeAppx](https://learn.microsoft.com/en-us/windows/msix/package/create-app-package-with-makeappx-tool) 打包的未签名测试容器。该测试可用于 Windows CI，禁止分发其产物。

在 Linux 已安装微软开源 [MSIX SDK](https://github.com/microsoft/msix-packaging) 的 `makemsix` 时，可在仓库根用下列命令复核未签名容器。输出目录必须尚不存在。脚本会交叉构建、校验逐文件摘要与全部分块、验证拒绝缺签和被改动的可执行文件，生成 `portable.json`。此步骤不能替代 Windows SDK 和真机验收。

```bash
python3 -B tests/windows/msix.py --tool "$(command -v makemsix)" --out build/windows/unsigned-check
pwsh -NoProfile -NonInteractive -File tests/windows/maintenance.ps1
```

正式候选构建需要 Windows 11 x64 交互式标准用户、当前用户证书存储中受信任的代码签名身份、对应私钥和批准的 HTTPS 时间戳服务。私钥不作为文件参数传递。下例只展示命令格式，版本由客户端独立分配。

```powershell
$cert = Read-Host "CurrentUser\My 证书指纹"
$tsa = Read-Host "已批准的 RFC 3161 时间戳 HTTPS 地址"
$sdk = Read-Host "Windows 11 SDK 的 x64 工具目录"
.\deploy\windows\release.ps1 -DesktopVersion 1.0.0.0 -CertificateThumbprint $cert -TimestampServer $tsa -SdkBin $sdk
```

1. 用同一版本构建桌面应用、执行器和两套验收程序。[依赖校验](../../tests/windows/staged.py)逐项比对窗口与桌面应用、隔离程序与执行器共享的文件。保留原有未签名目录，在 Windows 11 x64 的普通用户会话运行[原生验收](../../tests/windows/accept.ps1)，按下表复核结果。私钥、个人账号和用户文件均不作为测试输入。
2. 另建 `signing-copy/`，核对与验收程序目录的应用文件完全一致。用 [SignTool](https://learn.microsoft.com/en-us/windows/msix/package/sign-app-package-using-signtool) 选择当前用户存储中的证书。选择器 `/sha1` 只标识证书，签名摘要、时间戳摘要及用户核验的证书指纹均为 SHA-256。签名时联系指定的时间戳服务。构建工具不创建证书、不安装根、不上传发行物。
3. 签名后比对安装内容与原始验收目录。仅允许两个经过独立验签的启动器改变，其他应用文件都须匹配。只接受 `Desktop`、`PluginWorker` 和各自匹配的依赖。框架和 Wasmtime 与还原后的运行库逐个比对。生成清单、图标、许可和包外的摘要目录。内容校验检查所有文件和 64 KiB 分块。签名后重复内容校验，信任结论由 Windows 签名校验给出。
4. 成功后 `build/windows/candidate-*/candidate/` 仅含 MSIX、签名的维护脚本与 `release.json`。同时保留包外的 `inventory.json`、`staged/tested-inputs.json`、`staged/native-summary.json` 和 `staged/evidence/`。签名流程结束前逐一复核原生验收文件，将 `native-summary.json` 的摘要写入 `release.json` 的 `nativeSummarySha256`。失败时不得发布 `pending/` 或其他中间目录。

### 原生验收证据

[验收脚本](../../tests/windows/accept.ps1)生成单次运行编号。两套原生程序返回对应编号、场景和测量值。[结果检查](../../tests/windows/native_report.py)核对四份报告、插件样例摘要与 21 张 PNG，普通配色下要求浅色与深色图像不同。每份报告须使用正确类型，受限执行器还须给出有效的进程提交量。跨平台演练不生成原生记录。复核命令见[独立验收说明](../../tools/windowskit/README.md)。核验输入一致性不能代替可信来源、签名、原生运行和人工审阅。

| 项目 | 证据 | 核对重点 |
| --- | --- | --- |
| 进程与凭据 | `isolation.json` | 当前用户保护、文件与网络拒绝、禁止派生进程、管道、燃料、超时和宿主意外退出后的回收 |
| [签名插件](../../tests/windows/plugin_flow.py) | `plugin-flow.json` | 临时个人插件密钥签出 `tag-digest`。实际受限进程验证单版块授权、拒绝收藏、重新读取与撤销。安装器独立签名 |
| 导入与副本 | `device-review.png`、`copy-post.png`、`copy-document.png` | 确认目的地、创建权限和对象编号。默认焦点在取消。另存后继续编辑只修改副本 |
| [阅读与模型](../../tests/windows/reading.py) | `reading.json`、`reading.png`、`model-confirm.png`、`summary.png` | 临时论坛与模型分端口运行。取消零请求，确认只发选区和提示。编辑后的回答只存本机 |
| 解绑与损坏记录 | `offline.png`、`plugin-recovery.png` | 重新打开保留草稿，确认提交和模型入口隐藏。异常插件记录计数准确，暂停新增授权 |
| 桌面外观 | `appearance.json`、`desktop-*`、`plugins-*`、`models-*` | 860 与 1180 两档宽度、深浅两色、账号偏好、锁定恢复和高对比度状态 |

截图使用合成内容。在受控桌面切换系统应用深浅模式与高对比度，核对窗口、列表选中项、输入焦点和确认对话框。结束后恢复原系统设置。

## 发布前独立复验

使用同一签名者的两个不同候选，在**没有既有安装和资料的专用标准用户**中运行。首次发行先制作两个受控候选验证升级和回退。需要 Windows 11 x64 交互式桌面。请从可信记录传入两份文件摘要与同一证书的 SHA-256 指纹。

```powershell
.\tests\windows\lifecycle.ps1 -Previous $old -PreviousSha256 $oldHash -Candidate $new -CandidateSha256 $newHash -SignerSha256 $pin
```

脚本拒绝已有用户数据，破坏新包的临时副本以验证拒绝行为，安装旧版、升级、回退、保留资料卸载、重装再清理。每次启动都通过 Windows UI Automation 在已安装应用内触发隔离检查。升级、回退、卸载保留和重装后分别检查本地标记，并核对四次实际安装的版本顺序、工作集和耗时。失败时中止并保留现场。检查 `build/windows/lifecycle-*/lifecycle.json` 中的版本、系统、提交量或工作集、耗时、完整性与清理结果。另用临时站点走通双账号、文本编辑、上传下载、插件权限及模型确认后再考虑发布。
