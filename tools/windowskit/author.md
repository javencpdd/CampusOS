# CampusOS 个人插件开发包

用文字格式的 WebAssembly 编写并打包自己的 `.cosuser` 插件。示例可在本机生成，整个流程无需论坛账号、个人 API 密钥、管理权限或桌面客户端。运行个人插件仍需要通过隔离检查的 Windows 客户端。

## 校验与构建

需要 Python 3.10+ 和 [global.json](../../apps/windows/global.json) 指定的 .NET 10 SDK。下载后先用 `Get-FileHash -Algorithm SHA256` 核对 ZIP 与独立取得的摘要。解压到空目录，在根目录打开 PowerShell。首次还原需要可用的 NuGet 源或已缓存的锁定依赖。

```powershell
python -I -B verify.py --plugin
if ($LASTEXITCODE -ne 0) { throw "Source verification failed" }
dotnet restore tools/clientpack --locked-mode
if ($LASTEXITCODE -ne 0) { throw "Restore failed" }
dotnet build tools/clientpack -c Release --no-restore
if ($LASTEXITCODE -ne 0) { throw "Build failed" }
python -I -B tests/windows/author.py
```

最后一步会临时创建插件签名身份，测试模板、签名、错误口令和损坏包，结束后清理。无需输入个人密钥。创建自己的插件请看[开发入门](../../sdk/windows-plugins/README.md)、[模板](../../sdk/windows-plugins/template/plugin.wat)、[按标签收集](../../plugins/windows/tag-digest/plugin.wat)和[消息协议](../../contracts/windows-plugins/README.md)。

## 使用范围

打包器会检查清单、签名及 WebAssembly 格式，不运行插件代码。未签名的插件只用于显式的本机开发模式。将插件交给其他人时，只分享 `.cosuser` 和经独立渠道核对的发布者指纹。私钥和口令留在自己掌握的安全位置。客户端安装、权限、联网调用与运行隔离应单独验收。

[项目许可](../../LICENSE) · [Wasmtime 许可](../../deploy/windows/notices/wasmtime.LICENSE)
