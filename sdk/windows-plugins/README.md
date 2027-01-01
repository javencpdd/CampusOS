# 自编 Windows 个人插件

需要 .NET 10 SDK。可以使用个人插件开发包或完整仓库，两个目录的打包命令相同。完整仓库运行 `make plugin-kit` 可生成开发包。独立开发包的校验步骤见包内根目录的说明。打包无需论坛凭证、桌面账号或站点程序，运行插件需要客户端通过 Windows 隔离检查。

## 第一个插件

在解压目录或仓库根目录使用 PowerShell。选择空的输出路径，打包工具拒绝覆盖已有文件。首次恢复需要访问 NuGet 或已有锁定的依赖缓存。

```powershell
dotnet restore tools/clientpack --locked-mode
dotnet build tools/clientpack -c Release --no-restore
$tool = "tools/clientpack/bin/Release/net10.0/clientpack.dll"
dotnet $tool init build/my-search
dotnet $tool check build/my-search
dotnet $tool pack build/my-search build/my-search.cosuser
dotnet $tool check build/my-search.cosuser
```

1. 在 [清单](template/manifest.json) 中改用自己的标识和命令标签。模块可用 [WAT](template/plugin.wat) 或编译好的 `plugin.wasm`，两者只放一个。只打包清单和模块，其他文件不参与。
2. 在 Windows 客户端进入「插件」，先检查隔离环境。只对自己检查过的代码开启本页开发模式。导入包，确认本地摘要。首次无授权，点「离线体验」会用[虚构帖子](fixtures/posts.json)测试检索。页面关闭时开发模式关闭。
3. 勾选「浏览校园帖子」，读取并选择一个可用版块，核对授权和范围。输入标签后手动运行。模板读取标题，不修改帖子。停用时会撤销该插件的子授权。
4. [标签收集](../../plugins/windows/tag-digest/plugin.wat)在模板基础上按编号去重，增加 `storage.private`。使用 `dotnet $tool pack plugins/windows/tag-digest build/digest.cosuser`。离线体验应从 3 条得到 2 个编号，不保存。实际执行时须同意替换收藏，再次打开时只返回仍可读的条目。

## 给其他成员使用

在仅自己可读的目录保管加密私钥。口令长 12–256 个字符，通过交互提示输入，不写入命令或清单。签名命令按需执行，不要复制私钥到插件或客户端目录。

```powershell
$key = Join-Path $HOME "my-publisher.coskey"
dotnet $tool keygen $key
dotnet $tool pack build/my-search build/my-search-v1.cosuser --sign $key
dotnet $tool check build/my-search-v1.cosuser
```

交付 `.cosuser`，通过独立可信渠道告知收件人完整的 `publisher` 指纹。收件人无须开启开发模式。签名绑定发布者，收件人仍需自行核对用途和授权。更新时用同一把密钥，提高版本号，再次确认新增权限。试运行失败保留旧版本并保持停用。签名与未签名包不能原地互换。

## 排查与测试

| 现象 | 处理方式 |
| --- | --- |
| 工具退出码 2 | 检查子命令、参数顺序与数量 |
| 工具退出码 1 | 检查文件、清单、WASM 格式、口令或签名。输出路径须未占用 |
| `manifest` 或 `module-file` | 核对 JSON 字段、ID、版本、命令和权限。入口只能保留 `plugin.wat` 或 `plugin.wasm` 其中之一 |
| `wasm-format` | 核查 WAT 语法、UTF-8 和客户端支持的 WASM 特性。首版关闭多内存、线程、SIMD、GC、异常和尾调用等特性 |
| `wasm-imports` | 移除所有导入，包括 WASI。通过宿主消息申请能力 |
| `wasm-memory` | 导出唯一的 `memory`，使用 32 位内存，至少 4 页，显式声明不超过 1024 页的上限 |
| `wasm-entry` | 将 `campusos_step` 导出为只接收一个 i32 且只返回一个 i32 的函数 |
| 工具退出码 0，试运行失败 | 静态校验不会启动模块。核对初始化行为、燃料上限和 `FE → 00` 响应 |
| 隔离检查失败 | 核对 Windows 11 x64、完整安装、普通用户和执行器目录权限。不得关闭系统隔离 |
| 命令被拒绝 | 对照[消息和能力表](../../contracts/windows-plugins/README.md)核对参数、授权版块和设备范围。缺少权限不会自动补授 |
| 本机已停用，撤销未完成 | 在原设备联网后重试，或在论坛账号安全页撤销该设备 |

构建工具后可运行 `python -I -B tests/windows/author.py`。它会在临时目录修改模板，核对包名、版本、签名和输出冲突。无需 .NET 桌面项目。

完整仓库可用 `python -B tests/windows/check.py` 验证桌面集成。测试使用临时发布者签出 `tag-digest`，比对包内模块和仓库固定样例，再由真实引擎执行固定样例。回环论坛分别核对主授权、插件的单版块只读授权、两次检索、撤回后的不可见状态和撤销记录。不会调用外部站点。

`tests/windows/accept.ps1` 在 Windows 11 x64 交互式普通用户环境把同一份示例包交给受限子进程，检查 `plugin-flow.json`、管道和隔离证据。个人编写的包可在客户端使用「离线体验」，不能把任意包直接载入跨平台测试进程。
