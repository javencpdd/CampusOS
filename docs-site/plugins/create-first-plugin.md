---
updatedAt: '2027-01-01'
---

# 创建第一个 Windows 个人插件

从只读模板开始，尝试按标签查询所选版块的可读帖子。打包需要 .NET 10 SDK。首次还原需要访问 NuGet 或使用已有缓存。客户端当前尚待 Windows 11 x64 真机验收。

## 从模板打包

可直接使用独立的个人插件开发包。项目维护者在完整仓库根目录运行 `make plugin-kit`，在 `build/windows/plugin-kit/` 获取 ZIP。核对独立取得的 SHA-256 摘要，解压到空目录。首次构建前使用 Python 3.10+ 运行 `python -I -B verify.py --plugin`，通过后继续。开发包不包含论坛程序、账号存储和模型。

在解压目录或仓库根目录使用 PowerShell。请使用尚不存在的输出目录和文件名。

```powershell
dotnet restore tools/clientpack --locked-mode
dotnet build tools/clientpack -c Release --no-restore
$tool = "tools/clientpack/bin/Release/net10.0/clientpack.dll"
dotnet $tool init build/my-search
dotnet $tool check build/my-search
dotnet $tool pack build/my-search build/my-search.cosuser
dotnet $tool check build/my-search.cosuser
```

在 `manifest.json` 修改插件 ID 和命令标签。目录里放一份 `plugin.wat` 或一份已编译的 `plugin.wasm`。打包工具生成固定结构的 `.cosuser`，上限 8 MiB。请使用工具生成包，普通压缩软件会改变格式。

打包器会在打开签名私钥前检查模块。看到 `wasm-imports` 时移除所有导入。`wasm-memory` 表示需导出 `memory`，至少 4 页，显式上限不超过 1024 页。`wasm-entry` 表示导出函数名或类型不符。可先在开发包根目录运行 `python -I -B tests/windows/author.py`，验证模板、打包器及临时签名，不会连接论坛或运行插件。

## 第一次运行

1. 在客户端检查隔离环境。只对自己已核对的代码开启当前页本地开发模式，选择生成的未签名包，检查摘要。
2. 安装后点「离线体验」。模板使用虚构帖子，不消耗设备授权。静态检查通过的模块仍要通过隔离试运行。
3. 需要读真实帖子时，先为客户端[授权](/guide/permission-configuration)校园读取，再单独授权插件一个版块。输入标签并手动运行。
4. 尝试 `dotnet $tool pack plugins/windows/tag-digest build/digest.cosuser`。这个示例额外要求 `storage.private`。离线输入 3 条记录，去重后应得到 2 个编号。在线替换收藏需再确认，再次阅读会复核权限。

## 编写处理逻辑

模块必须没有导入项，导出 `memory` 和 `campusos_step(i32) -> i32`。从偏移 0 读取输入，将输出写回同一位置并返回字节数。单次消息最多 256 KiB。权限和动作表在 `contracts/windows-plugins/README.md`。

插件通过固定消息请求宿主查帖子、读取指定的本人普通帖、建议改写正文或让宿主选择一个文件。模块不接触令牌、文件路径、完整原件字节或模型。写入前由宿主结束进程并向用户展示核对窗口。

## 给其他成员使用

```powershell
$key = Join-Path $HOME "my-publisher.coskey"
dotnet $tool keygen $key
dotnet $tool pack build/my-search build/my-search-v1.cosuser --sign $key
dotnet $tool check build/my-search-v1.cosuser
```

在交互提示中输入口令，妥善保管加密私钥。只交付签名包，通过独立渠道告知完整发布者指纹。升级要使用同一发布者、提高版本号并重新授权。更换签名来源或由未签名切换到已签名时不可直接覆盖安装。

停止插件会撤销子授权。离线停用后须联网重试，或在浏览器中撤销设备。更换权限或版本时旧收藏会封存。
