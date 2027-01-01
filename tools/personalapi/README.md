# CampusOS 个人 API 开发包

开发本人授权的独立工具。使用个人设备密钥和短期令牌。Windows 个人插件通过宿主申请动作，不能直接取得这两种凭证。开发包只包含[个人 v1 合同](../../contracts/http/personal-v1.openapi.json)、[Python 示例](../../contracts/http/examples/personal-v1/README.md)、[.NET SDK 源码](../../sdk/personal-api/dotnet/README.md)、测试、生成器和[许可](../../LICENSE)。

## 解压验证

在完整仓库用 `make personal-kit` 导出，在 `build/personal-api/` 取得 ZIP。另行交付命令打印的 SHA-256。收到开发包后先核对来源和完整 ZIP 摘要，解压到一个新目录，在解压根目录核对文件。

```sh
python3 -I -B verify.py --personal
```

若校验失败，请停止并重新获取可信副本。校验只能在首次构建前通过。Windows 使用 Python 3.10+，可将 `python3` 换成 `python`。

## 不安装 .NET 也能试用

仅需 Python 3.10 以上版本的标准库。示例使用随机回环地址、虚构的测试账号和临时密钥，不会连接外部论坛。请勿将真实设备密钥用于这些脚本。

```sh
python3 -B contracts/http/examples/personal-v1/mock_site.py -- python3 -B contracts/http/examples/personal-v1/search.py
python3 -B contracts/http/examples/personal-v1/mock_site.py --check-access
```

第一条命令查找带「校园」标签且含「自习室」的帖子并撤销授权。第二条命令模拟两组独立授权的文档上传、修改、下载、冲突和撤销，共 54 次请求。看到 `PERSONAL_SCOPE_OK calls=54 rejected=26` 表明所有预期拒绝和成功状态均已匹配。

## .NET SDK

需要与 `sdk/personal-api/dotnet/global.json` 匹配的 .NET 10 SDK。使用下列命令验证生成物、编译、运行全流程并在本机生成 NuGet 包。不会将包发布到外部服务。

```sh
python3 -B tools/personalapi/generate.py
cd sdk/personal-api/dotnet
dotnet build Walkthrough -c Release
dotnet pack CampusOS.Personal -c Release --no-build
cd ../../..
python3 -B tests/personal/package.py
python3 -B tests/personal/transport.py
python3 -B contracts/http/examples/personal-v1/mock_site.py --check
```

第三方客户端可按照 OpenAPI 开发。模拟器仅用于本机调试。请在真实站点使用独立设备和最少的操作与资源范围，核对站点和账号，不要把密钥放入地址、日志或插件。`Walkthrough` 会修改测试数据并撤销设备，仅可用于一次性测试环境。
