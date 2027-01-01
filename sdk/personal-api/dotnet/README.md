# CampusOS 个人 API SDK

面向本人授权的工具和 Windows 客户端，目标框架为 .NET 10。`CampusOS.Personal` 不引用网页、后台、机器客户端或插件执行器。包版本 `1.0.0-dev` 对应个人 API `v1`，与站点程序的版本分开。

## 只查校园帖子

先在信任的站点通过浏览器进入「已授权设备」，为这个工具单独签发密钥。勾选校园帖读取并限制版块。只向核对过的 HTTPS 源提交密钥。以下方法中的 `key` 来自工具的凭据库，`board` 必须在批准范围内。

```csharp
using CampusOS.Personal;

static async Task<PostPage> Search(Uri origin, string key, Guid board, CancellationToken ct)
{
    using var site = new PersonalSite(origin);
    using var device = site.Device(key);
    var scope = await device.DescribeAsync(ct);
    if (!scope.Scopes.Contains("posts.campus.read") ||
        !(scope.Resources.Boards.All || scope.Resources.Boards.Ids.Contains(board)))
        throw new InvalidOperationException("请先在站点授予所需的版块读取权限。");

    ResourceSet Empty() => new() { All = false, Ids = [] };
    var grant = Guid.NewGuid();
    var token = await device.ExchangeAsync(new TokenRequest
    {
        CommandId = Guid.NewGuid(), GrantId = grant, Scopes = ["posts.campus.read"],
        Resources = new Resources
        {
            Boards = new() { All = false, Ids = [board] },
            Files = Empty(), Documents = Empty(),
            CreatePosts = false, CreateFiles = false, CreateDocuments = false
        }
    }, ct);
    try
    {
        using var api = site.Access(token.AccessToken);
        var session = await api.SessionAsync(ct);
        if (session.GrantId != grant) throw new InvalidDataException();
        return await api.SearchAsync(board, tag: "校园", keyword: "自习室", cancellationToken: ct);
    }
    finally
    {
        await device.RevokeGrantAsync(grant);
    }
}
```

这是单次调用例子。长期运行的工具为同一身份和不变范围保存同一个授权 ID，续签时使用新命令 ID。确认更换站点、账号或设备前，核对 `SessionInfo` 中的标识。撤销后重新授权需另生成 ID。`DisconnectAsync` 会令整个设备失效。`Dispose` 只释放本地对象，无法替代远端撤销。禁止向插件直接传递这两个客户端。

## 请求与失败处理

- `PersonalSite` 只接受不含路径、查询和用户名的 HTTPS 源。`ForLocalTesting` 只接受字面回环 IP 和 HTTP，用于一次性测试。禁用自动跳转和 Cookie。发送时使用独立凭证种类，不做自动写重试。
- 先调用 `SessionAsync` 确认版本。v1 兼容新增可选响应字段。变更授权、删除必需字段或改变操作语义需要另一条版本路径。遇到 `unsupported_version` 请升级工具。禁止改走其他受众接口。
- `PersonalApiException` 暴露 HTTP 状态、安全错误码、可选请求 ID 和重试间隔。状态 0 表示传输、超时或协议错误。401 需重验当前身份，403 需缩小请求范围，404 也可能表示不可见。409 重读当前修订并让用户决定。429 遵守 `RetryAfter`。清理失败单独提示用户到站点撤销设备。
- 读写分别授权。编辑用最新 `ExpectedRevision`，同一命令 ID 只用于内容完全一致的同一次写操作。连接中断不等于写入失败。先核对状态，避免再次发布。所有方法支持取消。旧的游标不能跨筛选条件使用。
- `ReserveUploadAsync` 后调用 `UploadAsync`，上传会随请求释放来源流。下载前先读修订。`DownloadFileAsync` 和 `DownloadDocumentAsync` 仅向调用方提供的流写入，调用方负责关闭流。写入同目录临时文件，完整成功才改名，失败或取消应丢弃部分数据。
- 传输层不把原始响应、关键字或凭据写入异常。调用方也应避免记录 URL、对象序列化结果和授权请求头。

## 仓库内复验

在仓库根执行 `make personal-check`，依次比对生成物、构建并本地打包、运行离线样例及异常测试、在临时 PostgreSQL 上运行完整客户端。可单独在本目录执行 `dotnet build Walkthrough -c Release`。`Walkthrough` 含主动写入与撤销动作，只供一次性测试站。`Generated.cs` 由个人 OpenAPI 和 `tools/personalapi/generate.py` 生成。
