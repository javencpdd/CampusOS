# 用虚构数据调试个人 API

[个人 v1 OpenAPI](../../personal-v1.openapi.json) · [独立 SDK](../../../../sdk/personal-api/dotnet/README.md) · [完整请求示例](../../../../sdk/personal-api/dotnet/Walkthrough/Program.cs) · [授权与文件示例](access_check.py)

## 运行

从仓库根目录或独立个人 API 开发包的解压目录执行。需要 Python 3.10 以上版本。`make personal-kit` 在完整仓库导出源码。独立包解压到空目录后先执行 `python3 -I -B verify.py --personal`。核对包外摘要和解压清单再构建。

### Python 示例

下列两条命令只用 Python 标准库。第一条按标签和关键词找帖。第二条用互不共享的授权验证版块可见性、重复命令、上传、文档版本、下载和撤销。末尾应显示 54 次请求，其中 26 次符合预期地被拒绝。

```sh
python3 -B contracts/http/examples/personal-v1/mock_site.py -- python3 -B contracts/http/examples/personal-v1/search.py
python3 -B contracts/http/examples/personal-v1/mock_site.py --check-access
```

### .NET 全流程

可选。使用 .NET 10 SDK 构建类型化客户端，核对个人合同中的 27 个操作。

```sh
(cd sdk/personal-api/dotnet && dotnet build Walkthrough -c Release)
python3 -B contracts/http/examples/personal-v1/mock_site.py --check
```

`--` 后的进程从标准输入读取一次 JSON，字段为 `origin` 和 `key`。服务仅在随机的 `127.0.0.1` 端口接受请求，随子进程结束。密钥和数据为当次生成，禁止输入真实凭证。进程有正常的本地程序权限，只启动自己信任的工具。

模拟站点使用 OpenAPI 检查方法、路径、参数、请求体和成功响应。小型内存数据集只包含一名用户和一个版块，覆盖授权绑定、资源范围、撤销、重复提交和修订冲突。它不模拟多账号并发、流量限制、租用、分页、附件识别或搜索索引。完整仓库的 `make personal-check` 还会在隔离的 PostgreSQL 测试站点运行同一组 Python 授权检查和 .NET 全流程。

## 请求顺序

每一步都以 `/api/personal/v1` 为前缀。仅用 `Authorization: Bearer <凭证>`，不带 Cookie。不拼接凭证到 URL。

| 步骤 | 头部凭证 | 操作 |
| --- | --- | --- |
| 核对可申请的范围 | 设备密钥 | `GET /device` 仅读动作和资源上限 |
| 缩小到特定版块 | 设备密钥 | `POST /tokens`。`commandId` 每次生成，`grantId` 对应一个授权。`resources` 明确给出三个对象集合和三个新建开关 |
| 识别站点与账号 | 短令牌 | `GET /session` 返回授权、有效期、站点、用户、设备与协议版本。版本必须为 `v1` |
| 标签与关键词筛选 | 短令牌 | `GET /campus/posts?tag=校园&q=自习室`。查询值以 UTF-8 百分号编码。`nextCursor` 仍存在时可以继续，即使本页为空 |
| 编辑本人普通帖 | 短令牌 | `GET /me/posts/{id}`，然后 `PATCH /me/posts/{id}` 传 `commandId`、`expectedRevision` 和修改项。仅在另有本人读写权限时使用 |
| 编辑文档 | 短令牌 | 读当前修订，下载，预留，上传，最后 `POST /me/documents/{id}/versions`。上传用途 `file` 为独立原件，`new-document` 为新建文档，`version` 另带目标 `documentId` |
| 缩回访问 | 设备密钥 | `DELETE /grants/{grantId}` 撤销一个授权。`DELETE /device` 解除整个设备 |

`search.py` 在一次查询后主动撤销本次授权。`Walkthrough` 另外测试只授权校园读取时的本人帖和文档拒绝、私密帖的 404、撤销后的 401。禁止直接把测试脚本用于个人生产数据。
