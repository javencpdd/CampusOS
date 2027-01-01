# CampusOS Windows 客户端验收源码

这份源码用于 Windows 11 x64 真机验收。它包含桌面程序、个人 API SDK、插件打包工具、临时论坛和模型、测试脚本。没有预编译客户端、正式安装器或签名身份。无需运行论坛服务端，也不需要真实的设备或模型密钥。

## 核对输入

在有写入权限的短路径下操作，最好使用专门的普通用户。需要 Python 3.10 或以上版本、PowerShell 7.4 或以上版本、.NET 10 x64 SDK。版本选择见 `apps/windows/global.json`。首次还原需要可用的 NuGet 源或完整的包缓存。

先用 `Get-FileHash` 核对 ZIP 与交付时单独提供的 SHA-256 摘要。摘要不同就停止，重新取得一致的副本。例如将文件保存在当前目录，将文件名替换成实际值。

```powershell
$zip = ".\CampusOS-Windows-checks-xxxxxxxxxxxx.zip"
Get-FileHash -LiteralPath $zip -Algorithm SHA256
```

确认一致后，解压到尚不存在的目录。`verify.py` 检查文件清单、路径和内容，须在首次构建前运行。它不能代替对来源与压缩包摘要的核对。

```powershell
Expand-Archive -LiteralPath $zip -DestinationPath .\cos-check
Set-Location .\cos-check
python -I -B verify.py
if ($LASTEXITCODE -ne 0) { throw "Source verification failed" }
```

## 真机验收

在交互式 Windows 桌面运行，保持窗口可见。使用普通用户，避免在测试期间操作弹出的窗口。

```powershell
pwsh -NoProfile -File .\tests\windows\accept.ps1
```

脚本从锁定依赖还原、编译并运行测试。设备密钥和个人插件签名身份在测试中临时生成。网络测试使用本机回环地址。结果写入 `build/windows/acceptance-*/evidence/`。若中途退出，保留这次的结果，查明错误并重新运行。

| 文件 | 应核对的内容 |
| --- | --- |
| `isolation.json` | 系统版本、用户保护、AppContainer、网络和文件拒绝、超时、进程回收与资源占用 |
| `plugin-flow.json` | 签名示例单独授权、收藏和重新打开、失去访问权限后隐藏、撤销 |
| `reading.json` | 阅读选区、拒绝与确认、本机保存、解绑后离线重开 |
| `appearance.json`、PNG | 账号切换、两档宽度、浅深色、设备确认、草稿副本、模型确认、损坏记录提示 |

`tested-inputs.json` 保存本次程序、测试宿主和插件样例的文件集合摘要。窗口和隔离程序使用待验应用的版本参数。构建时逐项核对共享依赖，原生执行前后再次比对，并核对复制到隔离测试目录的执行器。保留整个验收目录，以便随后重新检查。

`native-summary.json` 与 `evidence/` 同级，记录 `tested-inputs.json` 的摘要。原生程序为本次测试返回运行编号。核对四份 JSON 与 21 张 PNG 的完整性、插件样例摘要、受限进程内存、模型请求计数和截图尺寸后才生成清单。普通配色时，同一页面的浅深两张图须不同。高对比度模式单独标明。

在已核对来源的验收目录中，可再次检查报告和图片是否改变。以下命令在源码根目录执行。

```powershell
$stage = Read-Host "本次 acceptance 目录的完整路径"
$index = Join-Path $stage "native-summary.json"
$id = (Get-Content -Raw -LiteralPath $index | ConvertFrom-Json).run
python -B tests/windows/staged.py $stage
if ($LASTEXITCODE -ne 0) { throw "Tested inputs changed" }
python -B tests/windows/native_report.py (Join-Path $stage "evidence") $id (Join-Path $stage "isolation/sample.cosuser") --against $index
if ($LASTEXITCODE -ne 0) { throw "Native evidence check failed" }
```

该清单只核对产物一致性。需从可信运行环境获取验收记录，另行验证已签名安装包和实际的升级回退。

在正常色彩设置和高对比度设置下分别复核窗口、按钮、列表选中状态和焦点。测试完成后恢复原有显示设置。验收截图使用合成数据。

## 构建范围

在完整仓库用 `make windows-kit` 生成本包。Linux 上可以在解压目录运行 `python3 -B tests/windows/check.py --version 1.0.0.0` 完成交叉构建和跨平台测试。Windows 原生隔离和界面需要在真机执行。安装、签名、版本回退和卸载属于后续独立发布验证，需由持有发布凭据的维护者另行完成。
