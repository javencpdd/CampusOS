---
updatedAt: '2027-01-01'
---

# 个人 API v1

个人工具使用同一站点的 `/api/personal/v1`。仓库中的 `contracts/http/personal-v1.openapi.json` 列出 27 个操作。只用接口即可编写独立工具。安装桌面应用只在需要桌面界面、本地插件或个人模型时考虑。

## 先试一次查询

在仓库根或个人 API 开发包的解压目录运行下列命令，需要 Python 3.10 以上版本。模拟站点在随机回环端口启动，以标准输入提供临时来源和设备密钥。脚本按标签、关键词查找帖子，随后撤销子授权。无需使用真实账号。

```bash
python3 -B contracts/http/examples/personal-v1/mock_site.py -- python3 -B contracts/http/examples/personal-v1/search.py
python3 -B contracts/http/examples/personal-v1/mock_site.py --check-access
```

第二条命令独立运行 54 次授权和文件请求。成功结果含 `rejected=26`，表示预期拒绝的请求均已拒绝。用完整仓库的 `make personal-kit` 生成独立源码包。使用开发包时先核对 ZIP 摘要，解压后在首次构建前执行 `python3 -I -B verify.py --personal`。

真实站点先在网页[创建设备](/guide/permission-configuration)。只向已核对的 HTTPS 来源发送 `Authorization: Bearer <凭证>`，不得附带浏览器 Cookie、将凭证写入 URL 或自动跟随重定向。不要把自己的密钥交给第三方插件。

## 使用两种凭证

下表路径均省略公共前缀。

| 顺序 | 请求 | 凭证与用途 |
| --- | --- | --- |
| 1 | `GET /device` | 设备密钥。读取设备可授予的操作和资源上限 |
| 2 | `POST /tokens` | 设备密钥。每次请求生成 `commandId`，同一授权使用独立 `grantId`，明确操作、对象集合和创建选项 |
| 3 | `GET /session` | 短期令牌。核对站点、成员、授权、有效期和版本 |
| 4 | `GET /campus/posts?tag=校园&q=自习室` | 短期令牌。使用 URL 编码，将标签和关键词组合查询 |
| 5 | `DELETE /grants/{grantId}` | 设备密钥。结束该项授权，已经撤销的编号不可复用 |
| 6 | `DELETE /device` | 设备密钥。仅在解绑时撤销整台设备 |

设备的范围是上限。每个工具或插件的实际范围可以更小，业务请求还会核对账号状态、对象所有权和当前可见性。

## 按任务选择范围

| 任务 | 操作范围 | 主要路径 |
| --- | --- | --- |
| 全站可读帖子、版块和标签 | `posts.campus.read` | `/campus/posts`、`/campus/posts/{id}`、`/boards`、`/tags` |
| 查看本人帖子 | `posts.mine.read` | `/me/posts`、`/me/posts/{id}` |
| 新发或修改本人普通帖 | `posts.mine.write` | `POST /me/posts`、`PATCH /me/posts/{id}` |
| 列出文档和原件、查看元数据 | `files.list` | `/me/documents`、`/me/files` 及相应详情 |
| 下载当前版本 | `files.download` | 在文档或原件详情路径后加 `/content?revision=…` |
| 预留、上传、重命名、追加版本 | `files.write` | `/me/uploads`、`/me/documents` 和 `/me/documents/{id}/versions` |
| 查看或更新昵称与简介 | `profile.read`、`profile.write` | `GET /me/profile`、`PATCH /me/profile` |

按版块、标签或关键词查询时可单独提供 `boardId`、`tag`、`q`，也可组合。校园读取不会带出仅自己可见帖。即使本页为空，只要还有 `nextCursor` 就可用原条件继续读取。切换条件须清空游标。

## 修改一篇文档

1. 获取文档详情，记录修订号，下载该修订对应的内容。在本机编辑后计算新文件字节数与 SHA-256。
2. 向 `POST /me/uploads` 提交用途 `version`、目标 `documentId` 和文件信息。使用 `PUT /me/uploads/{id}/content` 上传约定长度的二进制。放弃尚未完成的预留时使用 `DELETE /me/uploads/{id}`。
3. 使用 `POST /me/documents/{id}/versions` 提交原件引用、`expectedRevision` 和新 `commandId`。若版本冲突，先获取新内容，与本地修改比较。不要自动覆盖。
4. 再读详情并下载核对。独立原件和文档有各自的资源范围，获准下载文档不会自动获得原件库的访问权。

.NET 10 使用 `sdk/personal-api/dotnet/CampusOS.Personal`，示例见同目录的 `Walkthrough`。构建 `Walkthrough` 后可用 `python3 -B contracts/http/examples/personal-v1/mock_site.py --check` 核验 27 个操作。完整仓库的 `make personal-check` 还会运行真实临时站点及越权、撤销等反例。其他工具可按[分端合同](/api/contracts)开发。
