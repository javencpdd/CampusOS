# 站点 HTTP 合同

业务路由在各自领域的 `internal/http/routes.go` 声明，装配代码只注册模块。运行时和导出器使用同一张路由表。探针 `/livez`、`/readyz` 由 HTTP 服务器单独处理。

- `make contracts` 生成 [OpenAPI](openapi.json)、分端合同与 SDK。浏览器及机器分别使用 [Web](web.openapi.json)、[管理端](admin.openapi.json)、[机器](machine.openapi.json) 和对应的 `@campusos/api-client/web`、`/admin`、`/machine` 导出。
- `make contracts-check` 只比对，缺失路由、错误受众或类型变化都需要重新核对。
- `make test` 在临时数据库上验证真实 HTTP 行为和合同反例。

- `make personal-check` 演练[个人 v1](personal-v1.openapi.json) 的 27 项操作。[SDK](../../sdk/personal-api/dotnet/README.md) 和[模拟站点](examples/personal-v1/README.md) 独立于另外三种受众。长期密钥仅可管理本机及子授权。帖子、资料和文件只接受短期令牌。

普通用户通过同源 `POST /api/session` 登录，JSON 输入字段是 `login` 与 `password`。浏览器保管 HttpOnly 且 SameSite=Strict 的会话 Cookie。登录成功切换账号时撤销旧会话。`GET /api/session` 读取当前用户，`DELETE /api/session` 可重复退出。Cookie 值不放入 URL、日志或前端持久化存储。

后台登录、检查和退出分别使用 `POST`、`GET`、`DELETE /api/admin/session`。后台仅接受 `campusos_admin` 会话，Cookie 路径限定为 `/api/admin/`。普通账号即使同名也无法读取该会话。`GET /api/scope` 和 `GET /api/admin/scope` 返回各自的导航范围。执行操作时须重新检查当前授权。

用户访问 `GET /api/threads/{id}` 时提供规范的小写 UUID。缺少有效会话返回 401。资源不存在、不可见、版块停用或已撤回均返回 404。响应不使用共享缓存。业务错误体中的 `requestId` 对应 `X-Request-ID`、服务操作名及该请求的数据库查询次数和耗时。

## 发布普通文字帖

用户通过 `POST /api/threads` 提交 `commandId`、`boardId`、`title`、`body`、`visibility` 和可选的 `tags`。前两个字段是规范小写 UUID。标题去除首尾空白后限 1 至 160 字符且不能换行，正文限 1 至 20000 字符。可见范围 `members` 表示所有登录用户，`owner` 只允许本人。请求整体不超过 128 KiB，服务不接受客户端指定作者和身份。

每次发布生成新命令 ID，网络异常时携带原始内容与原 ID 重试。同一登录主体同一命令只产生一个帖子版本和一条[发布事件](../events/README.md)。成功与获准的重复提交均为 201，返回 `id` 和 `revision`。参数变更返回 409。发布权失效、版块停用时拒绝重试。收据只记录当时的结果，读取仍按当前帖子状态校验。

本人可对普通帖执行 `PATCH /api/threads/{id}`。传 `commandId`、`expectedRevision` 和需修改的 `title`、`body` 或 `tags`。显式空数组清空标签。修改不会改变作者、版块或可见范围。

## 版块和列表

登录用户可请求 `GET /api/boards` 读取启用版块，请求 `GET /api/threads` 获取不含完整正文的摘要。列表的查询参数均为可选，未知参数、重复键、格式错误及超过 4096 字节的查询返回 400。

| 参数 | 取值 |
| --- | --- |
| `scope` | 缺省或 `members` 只返回成员可见内容。选择 `mine` 返回本人发布的可见内容，包括仅本人可见帖 |
| `tag` | 按规范化后的标签精确筛选 |
| `boardId` | 启用的版块 UUID。不指定时查全部启用版块。不存在或停用的版块返回空页 |
| `cursor` | 续页使用上一次的 `nextCursor`。切换版块或范围时应丢弃游标 |

按发布时间和 UUID 共同倒序。每页最多 20 条，额外取 1 条判断是否有后续结果。无后续时省略 `nextCursor`，无数据时 `items` 为 `[]`。摘要截取前 140 个 Unicode 字符。页面无需全表计数。游标只表达位置和筛选条件，每次请求复核主体和当前状态。并发新增帖子在刷新首页后显示，已撤回内容不能由旧游标取回。

## 普通账号注册

`GET /api/registration` 返回注册是否可用的 `open` 和是否要求邮箱验证的 `emailRequired`。开启时，`POST /api/accounts` 接受 `login`、`displayName` 和 `password`，只创建普通用户。账号忽略首尾空白和大小写，3 至 120 个字符，首位为英文字母或数字，其他位置还允许 `_.@+-`。昵称为 1 至 80 个字符，密码至少 12 个字符，UTF-8 编码不超过 72 字节。

站点要求邮箱验证时，用 `POST /api/registration/code` 提交 `address`。返回 204 表示邮件已排队。注册提交时携带同一 `address` 和邮件中的完整 `code`。验证码 15 分钟有效，最新一次发送使之前的待使用验证码失效。每个地址每分钟最多一次、每小时四次。另设每站点每小时 120 封、每个直接对端 IP 每分钟 30 次的上限。验证码仅能用于创建账号，同一事务消费验证码、绑定邮箱并建立会话。默认要求验证邮箱。若网关未配置、连通性检查失败或本进程停止邮件投递，`emailRequired` 仍为 `true`，`open` 为 `false`。主动暂停注册时两者均为 `false`。

成功时用 201 返回会话公开投影，由同源 Cookie 保存登录状态。注册不可用返回 403，账号或邮箱重复返回 409。网络中断时请先尝试登录。注册审计失败、签发失败或旧会话切换失败会回滚同一事务。注册和登录共享有限的密码运算并发槽，满载返回 429。

### 后台注册设置

仅站点所有者可用。普通成员和审核员均无权读取或修改。

| 操作 | 含义 |
| --- | --- |
| `GET /api/admin/registration` | 返回生效方式 `mode`、部署是否锁定 `locked`、是否实际开放 `open`、邮件状态 `mailStatus` 及库中策略的 `revision`、`changedAt`。不暴露密钥、地址或响应内容 |
| `PUT /api/admin/registration` | 提交 `commandId`、`expectedRevision` 和 `mode`。可选 `email` 验证邮箱、`open` 免邮箱注册或 `closed` 暂停注册。成功后返回策略编号和新修订号 |

邮件状态为 `unconfigured`、`stopped`、`unreachable` 或 `ready`。配置为 `CAMPUSOS_REGISTRATION=managed` 或未指定时使用数据库策略。运维显式指定其他方式时，后台修改返回 403。修订过期、提交相同方式、同一命令编号携带不同参数均返回 409。同一请求按原编号重试可取回原结果。后台切换方式时，未用的注册验证码同时失效。

## 版块与审核授权

以下操作均使用后台会话且仅实例所有者可用。列表可用于重读当前版本。

| 路径 | 方法 | 约定 |
| --- | --- | --- |
| `/api/admin/boards` | GET、POST | 包含停用版块。新建提供 `commandId` 和 `name`，默认启用，名字去首尾空白后限 1 至 80 字符 |
| `/api/admin/boards/{id}` | PUT | 要求 `commandId`、`name`、`enabled` 和 `expectedRevision`。同键换版块、同名或版本冲突返回 409 |
| `/api/admin/accounts` | POST | 用 `login`、`displayName` 和 `password` 新建独立后台账号。密码不进命令回执，禁止自动重试。新账号没有角色 |
| `/api/admin/roles` | GET、PUT | 查询含已撤销的版块角色。修改需要 `commandId`、`boardId`、`login`、`role`、`active`、`expectedRevision`。首授版本 0，撤销及重授用查询返回的版本 |

`moderator` 对应普通用户版主，`reviewer` 对应独立后台审核员。角色不能变成实例所有者。目标不存在、首授或重授时版块已停用返回 404，仍可撤权。重试成功过的命令只返回当时的版本，请刷新当前状态。停用版块会立即隐藏列表和帖子，不清空原授权，恢复后原有授权继续生效。

## 举报、处置与申诉

- `POST /api/reports` 接收 `commandId`、`targetKind`、`targetId`、`targetRevision` 和 `reason`。当前可举报他人发布的成员帖 `thread` 和回复 `reply`，举报同一版本时归入同一未决案件，同一用户重复举报返回 409。各项理由去除首尾空白后限 1 至 500 字符。
- `GET /api/my/cases?view=reports` 查看本人的举报及结果，`view=actions` 查看本人内容的处置及理由。仅原作者可通过 `POST /api/my/cases/{id}/appeals` 对已撤回案件提出一次申诉，输入为 `commandId`、`expectedRevision` 和 `reason`。
- 版主使用 `/api/review`，后台管理员使用 `/api/admin/review`。两个前缀下均有 `GET /boards` 查询本人的可用版块，`GET /cases?boardId=…&view=pending` 读取待办，`view=history` 读取已结案件，`GET /cases/{id}` 读取详情。列表每页 20 件，下一页在原查询上携带 `cursor`。详情返回最早 50 条举报原因、总数和处置历史，不返回举报人身份。
- `POST /cases/{id}/decisions` 需要 `commandId`、`expectedRevision`、`targetRevision`、`action` 和 `reason`。使用详情返回的案件版本和 `currentRevision`，并按 `actions` 展示可用操作。发生 409 后刷新详情。每次尝试均由服务端重新复核当前授权。
- 版主可上报 `escalate` 或驳回 `dismiss`，本人发布或举报的案件回避。管理员可撤回 `withdraw` 或驳回，另一名有管辖权的管理员才能在申诉后恢复 `restore` 或维持 `uphold`。申诉原文对原撤回人和用户版主隐藏，撤回后的内容仅供独立申诉复核读取，已结案详情不带原文。若只有一个后台账号，处理申诉前需为另一名审核员开通对应版块权限。

## 讨论与点赞

- `GET /api/threads/{id}/discussion` 返回帖主显示名、点赞信息和按时间倒序排列的回复。每页 20 条，`cursor` 指向更早的一页。使用 `replyId` 可单独定位一条回复，不能和游标同用。只返回普通用户的公开显示名，不返回登录名。
- `POST /api/threads/{id}/replies` 需要 `commandId`、`threadRevision` 和 `body`，正文限 1 至 5000 字符。帖子版本已变化返回 409，禁用版块、私有帖和已撤回内容返回 404。
- `PUT /api/likes` 通过 `targetKind`、`targetId` 和 `targetRevision` 指定当前成员帖或回复。另传 `commandId`、`active` 与 `expectedRevision`，后者是本人对该目标的点赞版本，首次为 0。响应返回点赞记录的 ID 和版本。撤销后版本继续增加。重试使用原命令，操作完成后重读讨论列表取得当前计数。
- 回复的可见性始终受父帖和版块约束。撤回单条回复后，父帖仍可阅读。撤回父帖后，该讨论的读取、新回复、点赞和重放均不可用。

## 本人通知

- `GET /api/notifications` 默认 `view=all`，也可选 `view=unread`。按事件时间和通知 ID 倒序，每次读取最多 20 条记录。返回前再核对当前版本和权限，因此本页可能为空。只要响应包含 `nextCursor`，就能用相同身份及筛选条件传入 `cursor` 查看更早记录。
- 互助进度通知 `kind=aid` 仅向对方返回授权帖子定位、标题和状态 `in_progress`、`open` 或 `resolved`。无对方的关闭操作不产生收件箱记录。
- 回复或点赞通知只带可访问帖子的当前标题和定位标识。处置及举报结果只带状态。通知 ID 不能作为内容授权。`PUT /api/notifications/{id}/read` 无请求体，重复标记返回 204。其他人的通知和不存在的通知均返回 404。
- `GET /api/notifications/preferences` 返回 `replies`、`likes`、`aid`、`revision`。三个开关默认开启，配置版本为 0。`PUT` 同一路径提交三个开关及 `expectedRevision`、`commandId`。版本冲突返回 409。开关只控制后续处理的互动事件，处理结果通知始终保留。

## 个人文件库

| 操作 | 输入与结果 |
| --- | --- |
| `GET /api/assets` | `view=ready` 或 `trash`，每页最多 20 条，`cursor` 查询更早记录。`usage` 按字节统计容量、预留和已用。纯文字实例返回 `enabled=false` |
| `POST /api/assets/reservations` | `commandId`、`name`、`size` 和可选的小写 64 位十六进制 `sha256`。返回预留 ID 和版本，15 分钟内开始上传。超额返回 409 及 `quota_exhausted` |
| `PUT /api/assets/{id}/bytes` | `Content-Type: application/octet-stream`，固定 `Content-Length` 且与预留相等，上限 8 MiB。确认后不可覆盖，重发相同字节取得已有结果。未确认的中断或校验失败会取消预留，重新上传时申请新 ID |
| `DELETE /api/assets/{id}/reservation` | 无请求体，取消未开始写入的预留。已取消可重复调用。正在写入或已确认返回 409 |
| `GET /api/assets/{id}/bytes` | 仅本人文件库中的已确认原件。下载以二进制返回，带 `Content-Disposition: attachment`。错误仍是带请求编号的 JSON |
| `PUT /api/assets/{id}/trash` | `commandId`、`expectedRevision`、`trashed`。`false` 时还原并重新校验字节。仍有业务引用的原件可以通过获准的业务入口访问 |

支持 PDF、PNG、JPEG 与 UTF-8 纯文本。服务检查文件名、大小、文件类型特征和摘要，图像读取头部尺寸，PDF 检查头尾标记。文件按附件处理，不保证任意源文件一定可渲染。服务器不解析用户传入的磁盘路径，也不对外提供对象键对应的静态地址。

实例所有者可以访问 `GET /api/admin/assets` 查看在库、回收站、预留、占用、引用以及最近五次有记录的[本机检查](../../docs/help/模块化实例开发.md)。接口不读原件字节，也不返回文件名、用户或对象标识。

## 富文本文章和业务附件

- `POST /api/articles` 需要 `commandId`、`boardId`、`visibility`、`title`、`blocks` 和 `files`，总上限 256 KiB。响应 `id` 即帖子 ID。`PUT /api/articles/{id}` 提交 `commandId`、`expectedRevision`、`title`、`blocks` 和 `files` 完整替换内容，版块和可见范围保持原值。当前作者才能改稿，案件正在审核中时返回 409。
- 正文为 1 至 300 个段落，`kind` 可选 `paragraph`、`heading`、`quote`、`bullet`、`code`。每段的 `spans` 含文本 `text` 和可选 `bold`、`italic`、`code`、`link`。代码不叠加其他格式，链接仅允许无账号信息的绝对 HTTPS 地址。总共最多 2000 个文本片段。含链接目标和段间换行的文本投影限 20000 个字符。前端按节点渲染，禁止将输入作为 HTML 执行。
- 附件最多 8 项。新增时提交本人文件库中的 `objectId` 和 `objectRevision`。保留时只交同一篇文章上次返回的 `keepId`。可附上 `caption`，以 `inline=true` 表示正文图片。改稿省略的引用会解除留存。返回的附件 ID 只标识这次业务引用，不能据此访问个人文件库。
- `GET /api/threads/{id}` 和列表中的 `kind=article` 表示富文本。使用当前帖子的 `revision` 读取 `GET /api/articles/{id}?revision=…` 及 `GET /api/articles/{id}/files/{file}?revision=…`。附件原件沿用二进制下载合同。禁止跨帖拼接引用，帖子撤回、版块停用或版本变化均使原链接不可用。
- 案件证据返回 `contentKind=article` 时使用 `/api/review/cases/{id}/article` 或 `/api/admin/review/cases/{id}/article`，此处 `id` 为案件 ID。读取原件在后面追加 `/files/{file}`。两者均传 `revision`，值为案件详情中的 `currentRevision`。每次重新检查授权、回避和案件状态。已结案件无正文或附件，新申诉仅对有权独立复核的管理员开放。

## 校园互助和二手

`GET /api/threads` 可用 `kind=post|article|mutualaid|secondhand` 单独筛选，默认全部。游标同时绑定种类、版块和范围。列表通过 `feedLabel` 给出业务状态。互助完成、关闭，或物品成交、下架后，帖子标记 `archived=true`，移出公共列表。“我的帖子”仍能找到。持有链接的成员可按原权限查看讨论和举报。管理员撤回或版块停用后，列表、详情及以下读写均拒绝访问。

| 接口 | 请求与结果 |
| --- | --- |
| `POST /api/mutualaid/requests` | `commandId`、`boardId`、`title`、`body`、`category` 及可选 `location`。分类取 `request`、`offer`、`volunteer` 或 `resource_share` |
| `POST /api/secondhand/listings` | 同样的命令、版块、标题、正文和可选地点。另填 `priceFen` 人民币分，含零且不高于 100000000，`condition` 取 `new/like_new/good/fair`，`method` 取 `in_person/campus_dropoff` |
| `GET` 对应集合路径追加 `/{id}` | `id` 与帖子相同。返回业务字段、`state`、业务 `revision`、`threadRevision` 和当前主体可用的 `actions`。参与人仅对互助双方显示昵称 |
| `POST` 对应集合路径追加 `/{id}/actions` | 提交 `action`、`commandId`、`threadRevision` 和业务 `expectedRevision`。与首次发布一样返回 `id` 和业务 `revision`。未确认时沿用原操作键和请求体。无权操作返回 403，资源不可见返回 404，版本或状态冲突返回 409 |

互助 `open` 状态允许其他成员 `accept` 进入 `in_progress`，双方可以 `release` 返回待参与。发布人可 `resolve` 完成进行中的事项，或 `close` 关闭尚未受理的事项。二手 `available` 状态由卖家 `reserve`，`reserved` 可以 `release`。两种状态均可由卖家 `sell` 成交、`delist` 下架。终态不能再次变更。每个命令按同一事务更新业务事实和列表投影。归档和处置分别记录，不因申诉成功而重新启用交易。

## 个人文档

`/api/documents` 仅允许普通用户操作自己的文档。`revision` 是文档访问修订号。所有成功修改都递增它。`current.number` 是当前原件版本号，切换回旧版时可以减小。新增文件按历史最大值继续编号。文档版本只引用已有原件，不复制字节。

| 操作 | 约定 |
| --- | --- |
| `GET /api/documents` | 默认返回在用文档，`view=trash` 返回回收站。`cursor` 绑定当前用户和视图，每页最多 20 条 |
| `POST /api/documents` | 传 `commandId`、`title` 与 `file: { id, revision }`。文件 ID 和修订号来自本人的原件库 |
| `GET /api/documents/{id}/versions` | 必填文档 `revision`，可选 `before` 取上一页的 `nextBefore`，按原件版本号递减 |
| `GET /api/documents/{id}/original` | 必填文档 `revision`，默认下载当前版。本人可指定 `version` 下载历史版 |
| `PUT /api/documents/{id}/title` | 修改标题，`title` 去除两端空白后为 1 至 100 字 |
| `POST /api/documents/{id}/versions` | 传 `file` 增加新版本并切换。该原件已在文档中时返回 409 和 `document_duplicate_file` |
| `PUT /api/documents/{id}/current` | 用 `version` 选择已保留的原件版本 |
| `POST /api/documents/{id}/versions/remove` | 用 `version` 移除一项历史版本，不可移除当前版 |
| `PUT /api/documents/{id}/trash` | `trashed=true` 将文档移至回收站，`false` 还原。回收期间不能下载或查历史 |
| `POST /api/documents/{id}/purge` | 仅限回收站，移除文档和全部历史引用。跨来源的其他引用继续有效 |

已有文档的修改都带 `expectedRevision` 和 `commandId`。写入成功返回文档 `id` 和新的 `revision`。若响应丢失，按原键和请求体重试。错误的原件修订号、并发修改和无效状态变更返回 409。非本人、已移除版本、回收后访问内容或沿用旧修订号读取均返回 404。再次还原或切回同一份文件不能恢复旧链接。

## 站点外观

`GET /api/appearance` 无需登录。返回站点名称、配置版本、有效默认主题和启用目录。`GET /api/admin/appearance` 仅实例所有者可读，包含停用条目及原先的默认选择。`PUT /api/admin/appearance` 提交 `brand` 和 `themeId`，空字符串表示内置样式。主题停用后公开默认值回退，重新启用后原选择可再次使用。

`POST /api/admin/appearance/themes` 由实例所有者发布。`name` 和站点名称限 1 至 24 个可打印字符。`accent` 取六位十六进制 RGB，要求与白色的对比度至少为 5。`corners` 取 `soft` 或 `compact`。新建时省略 `themeId`，`enabled=true`，`expectedRevision=0`。更新或停用传主题标识和当前版本，完整提交下一版配置。配色写入携带 `commandId` 和 `expectedRevision`。此入口不能修改 v3 包。

### 风格包 v3

公开目录只返回已启用的用户端和空间条目。配色、按钮和布局等完整设置仅按需请求。公开的 `GET /api/appearance/edition?themeId=…&revision=…` 只接受当前有效修订。过期、停用、卸载或管理端的包返回 404。若请求失败，浏览器按个人、站点、内置的顺序回退。

以下路径相对于 `/api/admin/appearance`。`GET /console` 供已登录后台账号读取生效的管理端风格，返回零个或一个包。其余操作需要实例所有者，写入都要求 `commandId`，相同意图重试沿用原键。版本或状态冲突返回 409，越权返回 403。导入和发布均执行独立的服务端校验。

| 方法与路径 | 输入及结果 |
| --- | --- |
| `POST /inspect` | `source` 是完整 UTF-8 JSON 字符串。返回校验后的包，不写入。未知字段、重复键和不符合 [SDK](../../sdk/theme/) 的内容返回 400 |
| `POST /packs` | 传 `pack`。首次安装 `baseRevision=0`，升级指定 `themeId` 和当前修订。包名和目标不变，版本高于历史最高值。传入 `draftRevision` 时仅同步清理同一所有者、相同来源和修订的草稿。完成后启用 |
| `PUT /default` | `target` 为 web、admin 或 personal-space，`themeId` 为空恢复系统样式。按站点 `expectedRevision` 更新 |
| `POST /changes` | `themeId`、`expectedRevision` 和 `action`。支持 enable、disable、rollback、remove、restore。回滚额外指定历史已发布的 `revision`，复制其引用并启用。卸载前先解除默认选择，恢复时重新启用 |
| `GET /history`、`GET /edition` | 前者按 `themeId` 逆序列出 25 条记录，后续用 `before=next`。后者按 `themeId` 与 `revision` 导出含图片的单一版本 |
| `GET /draft`、`PUT /draft`、`POST /discard` | 当前所有者一份草稿。新建、替换与清空均按草稿 `expectedRevision`，清空仍递增。保存另传 `pack` 与来源 `baseRevision`，修改已安装包时带 `themeId` |

## 个人主页

`GET /api/space` 返回本人的显示资料、`members` 展示范围和主题选择。`presentation` 是个人空间展示对象，与全站主题独立。未保存时修订号为 0，未分配可分享的主页，默认仅自己可见。`GET /api/space/preference` 仅返回 `themeId`，空字符串跟随站点。

`PUT /api/space` 传 `commandId`、`expectedRevision`、`bio`、`members`、`themeId` 和 `avatar`。简介去除两端空白后最多 300 字。头像操作 `keep` 保持，`remove` 解除原件引用，`replace` 另需本人 `fileId` 和 `fileRevision`。只接受 2 MiB 以内、每边至多 2048 像素的 JPEG 或 PNG。新选用已停用主题会失败。原选择停用后可保留或改为跟随站点。

可选的 `presentation` 整体替换空间设置。省略时保留已存内容，空对象重置。拒绝 null、未知字段和重复区域。空间保存请求最大 8192 字节。

| 字段 | 允许值或语义 |
| --- | --- |
| `templateId` | 已启用的个人空间模板 UUID，空串跟随空间默认。不能引用用户端或管理端包 |
| `cover`、`card` | 内置插画 campus、books、minimal、poster、orbit 和卡片 portrait、postcard、journal，空串继承模板 |
| `accent` | jade、ocean、plum、amber、rose 之一，空串继承 |
| `order`、`hidden` | bio、note、interests 的完整排列或空数组、需要隐藏的无重复子集 |
| `note`、`interests` | 留言与兴趣分别最多 160、100 字，按纯文本显示 |

成员主页接口也检查可见范围，省略不可用的模板 ID，清空被隐藏的简介，移除隐藏的留言和兴趣。私人全站偏好只通过本人接口读取。

`GET /api/people/{id}` 只接受主页 ID。本人和获准的校园成员可查看昵称、简介和头像状态。`GET /api/people/{id}/avatar?revision=...` 按当前主页版本返回至多 256 像素见方的 PNG。访问无权限、成员账号停用和旧头像版本都返回 404，不返回原件。

## 学期、校历与个人课表

`GET /api/terms` 和 `GET /api/admin/terms` 提供校园日期 `today` 及学期列表。前者需普通用户登录，后者限实例所有者。校园时间采用 UTC+8，日期和起止时刻分别为 `YYYY-MM-DD` 与 `HH:MM`。时段包含开始时刻，不含结束时刻。

- `POST /api/admin/terms` 新建，`PUT /api/admin/terms/{term}` 完整修改。传 `commandId`、`expectedRevision`、`name`、`startsOn`、`weeks`、`closed`、`adjustments`。第一周从周一开始，学期为 1 至 52 周。新建版本填 0。调整包含 `date`、`reason` 和可选的 `follows`，留空表示当天停课，填写表示改用参照日的常规课程，不递归。已有课程或安排将超出新范围时返回 `409 term_would_exclude_entries`。
- `GET /api/timetable/{term}` 返回本人课表版本、完整课程和安排、学期规则和当周七天的实际安排。可传 `week`。默认取当天所在周，超出范围时取第一周或最后一周。每日返回 `entryId` 与 `conflict`。调课引入的既有冲突会标注，原记录保留。
- `POST /api/timetable/{term}/entries` 添加，`PUT /api/timetable/{term}/entries/{entry}` 编辑，`POST /api/timetable/{term}/entries/{entry}/remove` 移除。写操作均传 `commandId`、学期 `termRevision` 和课表 `expectedRevision`，本人空课表版本为 0。返回整份课表 ID 和新修订号。读取时只依赖当次会话身份。
- 新增和编辑填写 `title`、`begins`、`ends` 和可选 `location`。课程填 `weekday`（周一为 1）、`firstWeek`、`lastWeek`、`step`（1 或 2），可填 `teacher`。个人安排改填固定 `date`，不受停补课影响。关闭学期和发生有效日期上的时间冲突分别返回 `409 term_closed`、`409 schedule_overlap`。

## 管理插件与举报提示

`GET /api/admin/extensions`、`POST /api/admin/extensions/packages` 和安装操作仅限实例所有者。包体为 `bundle` 字符串和 `commandId`。安装须提交已核验的 `packageId`、`digest` 和 `label`。后续操作逐项核对 `expectedRevision`。详见[管理包协议](../admin-plugins/README.md)。

具有当前版块审核权限的后台账号可以对非空队列返回的 `hintRef` 主动调用 `POST /api/admin/review/queue/hints`，正文仅含 `reference`。结果按案件 ID 和修订定位，时效见 `validForMs`。前端不得自动执行，页面变化立即清除。成员审核接口不含此功能。

## 官方资料与集合

站点所有者从 `/api/admin/knowledge` 管理 `collections` 与 `materials`。写操作均需命令 ID 和预期版本，新建时版本填 0。集合支持 `public`、`campus` 和 `selected`，仅指定成员集合可提交普通账号 ID 数组。关闭集合后读者无法访问。限制 100 个集合，每个集合最多 200 位指定成员。

资料写入同时确认集合 ID 和修订号，不能通过编辑切换集合。`draft` 保留原有发布版，`publish` 以新版本替换发布版，`withdraw` 单独撤回。后台 `history` 使用 `before` 向前分页。恢复旧版时先读取历史正文，再对最新编辑版提交新修订。

访客入口为 `/api/public/knowledge`，始终忽略会话，只读取明确公开的集合。普通用户入口为 `/api/knowledge`。分别访问 `/collections`、`/collections/{id}/materials` 及 `/materials/{id}?revision=...`。列表支持游标。过期、无权查看和不存在的资料统一返回 404。读者接口不返回编辑历史和成员名单。

站点所有者可从 `GET /api/admin/knowledge/index` 查看全量重建进度和范围任务数。`POST` 同一路径并提交 `commandId` 和 `kind`（`thread` 或 `material`）请求重建。新的命令会使同类旧批次失效，已确认的相同命令返回原回执。已扫描数量包含不满足收录条件的来源。

### 本地搜索与引用

`POST /api/public/knowledge/search` 使用 `area=material`，普通成员使用 `POST /api/knowledge/search`，校园范围支持 `material`、`thread` 和 `all`，个人文档见下文。`query` 为 2 至 64 个字符的连续查找词。大小写和连续空白归一后在标题、出处或正文内查找。搜索词通过 JSON 请求体传递。每页最多 20 项，下一页原样带回 `cursor`，切换主体、范围或搜索词需从首页开始。

`POST` 到同一前缀下的 `/resolve`，提交命中的 `source`，包括种类、来源 ID、资源版本和访问范围修订号。用户必须仍能打开这一版本。引用不授予阅读权。已撤回、换版或变更访问范围后旧引用均返回 404，刷新并重新检索。新内容进入索引前可能搜不到，正式资料列表和原帖可直接打开。

### 私人检索

- `GET /api/knowledge/documents` 列出自己选择的文档，`GET /api/knowledge/documents/{id}` 查看自己的选择。未选择统一返回 `off` 和修订号 0，不说明该文档是否存在。失效待清理的选择只返回先前选择时的标识、版本、范围与 `current=false`。
- 同一路径 `PUT` 提交 `commandId`、选择修订号 `expectedRevision`、文档的访问修订号 `documentRevision` 和模式 `mode`。`title` 只读标题。`text` 还读取不超过 256 KiB 的 UTF-8 纯文本。`off` 使用原选择的文档修订号，换版或回收后仍可撤回。回执 ID 指向这次更新的选择记录。每人至多同时选择 32 份。
- 登录后指定 `area=document` 在这些选择中查找。`all` 只含校园内容。每次打开 `kind=document` 的命中都要核对选择修订号和来源修订号。更改后旧引用失效。此操作不授权调用模型。

### 管理模型

成员问答、许可与模型路径已经退役。管理端单独使用[模型协议](../inference/README.md)。本地资料搜索、文档和阅读不依赖外部模型。

### 机器主体

机器服务使用独立的 `/api/machines/` 前缀、`Authorization: Bearer …` 和 `createMachineAPI`。机器客户端自行提供服务端传输实现。不可把凭据传给 Web、Admin、浏览器插件或 URL。浏览器的 `createAPI` 仅用于交互式请求。带 Cookie 的机器请求会被拒绝，机器凭据不能作为成员或管理员会话使用。

`GET /api/machines/identity` 返回当前服务的编号、名称和配置摘要。认证成功只说明主体已登记。每项数据操作还需本实例批准该主体、协议、操作范围和对应集合。

机器资料访问与消息查询需要独立的协议绑定。参数、回执与重试见[受管外部连接](../connectors/README.md)。

### 普通账号邮箱验证与找回

`GET /api/registration` 的 `recovery` 表示邮件找回是否可用。默认没有邮件网关。登录后仅本人可在 `GET /api/account/recovery` 查到已验证的脱敏邮箱。

| 请求 | 输入与行为 |
| --- | --- |
| `POST /api/account/recovery/verify` | 邮箱和当前密码。验证通过后加密排队，暂不修改原绑定 |
| `POST /api/account/recovery/confirm` | 原邮箱和完整验证码。匹配账号、版本、用途和地址，成功后撤销其他待使用的凭证 |
| `POST /api/account/recovery/remove` | 当前密码。立即解除绑定并取消旧凭证，邮件停用期间仍可操作 |
| `POST /api/recovery/request` | 普通账号名。不能指定接收地址。已登记、未登记、限额已满或账号不存在时均返回 204，不签发会话 |
| `POST /api/recovery/reset` | 完整找回码与新密码。一次使用，更新账号版本、撤销旧会话和凭证。成功后需要重新登录 |

设计参考 [OWASP 账号找回指引](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html)。验证和找回使用不同用途的随机一次性凭证，15 分钟有效。使用 JSON 请求体提交，禁止放到 URL、遥测、浏览器持久存储和审计条目。用户保存已验证邮箱，身份验证记录仅保留凭证与目标地址摘要。成功消费与变更在同一事务内。管理员和机器账号没有此找回路径。

同一账号同一用途每分钟最多新发一次，每小时最多四次。同一邮箱和用途每小时也最多四次。公共入口按直接对端 IP 共享每分钟 30 次的进程内额度，超限返回 429。不读取客户端自报的转发地址。部署反向代理时需要考虑共享额度。公开申请正常路径共用最短等待时间，外部邮件异步处理。数据库不可用时仍可能返回错误。
