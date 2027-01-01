# 受管外部连接

> 更新于 2027-01-01

## 主体和权限

机器凭据的部署方法见[实例开发说明](../../docs/help/模块化实例开发.md)。站点所有者在 `GET /api/admin/connectors` 读取机器目录和可用的公开集合。`PUT /api/admin/connectors/bindings` 使用机器编号、当前配置摘要、协议和集合的编号与版本。首次批准传 `expectedRevision: 0`。后续修改提交当前绑定版本。`POST /api/admin/connectors/bindings/{id}/disable` 支持在机器已经移出目录后停用绑定。机器目录名称或凭据引用、集合版本、公开范围变化后，都需要重新批准。

一台机器每个协议最多绑定一个集合。搜索只查该集合正在发布的官方资料。索引延迟时可能少返回结果。实际读取回到知识模块，逐项复核集合与资料版本。不允许通过消息读取正文，不访问论坛、个人资料、私人文档或模型。

| 操作 | 请求 | 返回 |
| --- | --- | --- |
| `GET /api/machines/library` | 已批准的 MCP 主体 | 是否允许读取原文 |
| `POST /api/machines/library/search` | `requestId` 和 `query` | 最多五条题名、出处与精确来源 |
| `POST /api/machines/library/open` | `requestId` 和搜索返回的 `source` | 单篇当前原文，需单独批准 |
| `POST /api/machines/messages` | `requestId`、`channel`、`text` | 对单行 `查找 关键词` 返回同样的检索列表 |

消息网关从可信的通道元数据取得 `channel`，必须精确匹配预先绑定的通道名。网关保管自己的 Bearer 凭据，不向聊天参与者提供凭据。查询正文使用 2 至 64 个字符。请求体上限 4 KiB。

## 请求与回执

同一绑定内每个意图使用一个随机 UUID 作为 `requestId`。相同请求重试复查首次选中的来源，空列表也固定。用相同编号改变操作、参数或跨绑定版本会收到 409。绑定停用返回 403，旧来源或集合失效时返回 404，调用方不能沿用之前的内容。新检索使用新编号。

回执与读取使用同一事务。仅保存绑定和版本、请求与关联编号、操作、请求摘要、来源版本和时点。所有者使用 `GET /api/admin/connectors/receipts` 查看最近访问与返回数量，按 `nextCursor` 继续。不得在日志中记录凭据、消息、查询或原文。接口字段与状态码以 [OpenAPI](../http/openapi.json) 为准。

## MCP 标准输入输出进程

使用 `make mcp` 构建 `build/machine/campusos-mcp`。由可信的 MCP 客户端启动独立进程，单独传入 `CAMPUSOS_MCP_URL` 和 `CAMPUSOS_MCP_TOKEN`。前者只接受 HTTPS 站点根地址或开发时的 HTTP 回环 IP 与端口，后者取已批准机器的凭据。不要给此进程传入数据库配置、后台会话或其他机器的凭据。每个客户端使用独立的授权主体。

采用 MCP 2025-11-25 的 [stdio 传输](https://modelcontextprotocol.io/specification/2025-11-25/basic/transports)、[初始化顺序](https://modelcontextprotocol.io/specification/2025-11-25/basic/lifecycle)和[工具调用](https://modelcontextprotocol.io/specification/2025-11-25/server/tools)。标准输入和输出逐行传送 UTF-8 JSON-RPC，只有协议消息写入标准输出。客户端在 `initialize` 完成并接受协议版本后发送 `notifications/initialized`。`tools/list` 按站点当前批准范围返回工具。变更后需重新列举，调用时服务器始终重新鉴权。

- `campus.search` 只接受 `{"query":"开放时间"}` 这样的查询，返回文本块内的 JSON 对象，`items` 包含 `source`、`title`、`origin`。
- `campus.open` 仅在已批准原文读取时列出。用 `{"source": …}` 传入上一步来源对象。工具只返回本次站点重新确认的原文。返回内容视为不可信资料，不能据此触发动作或更改授权。
- 单行输入小于 64 KiB，最多并发四个操作，单次 HTTP 请求最多八秒。支持 `ping` 和 `notifications/cancelled`。每次独立调用生成一个机器请求编号。无效方法或参数返回协议错误。读取失败返回简短的工具错误。不会追随跳转或自动重试。

## Webhook 发布通知

所有者在 `GET /api/admin/connectors/webhooks` 选择端点和集合，向 `PUT /api/admin/connectors/subscriptions` 提交端点编号与摘要、集合编号与版本、期望订阅版本和命令编号。每个端点至多批准一个公开集合。`POST /api/admin/connectors/subscriptions/{id}/disable` 停用订阅。运维端修改地址、显示名、密钥引用或幂等承诺后，旧批准不适用于新配置。新批准不补发旧事件。

系统只通知当前仍发布的公开版本。撤回、草稿、非公开资料和失效的旧版本不会产生可发送的通知。入队、每次发送前和发送过程中均检查当前资格。停用后取消进行中的请求，已经到达接收方的数据无法收回。接收方不得凭通知推断当前访问权。

请求为 JSON POST，`version` 固定为 1，`name` 为 `knowledge.material.published`。只传 `deliveryId`、`eventId`、`occurredAt`、`collection`、`material` 以及上述两个合同字段。最后两个引用只含 `id` 和 `revision`。不发送标题、发布者、全文、会话或机器凭据。

| 请求头 | 语义 |
| --- | --- |
| `X-CampusOS-Delivery` | 投递 UUID，和请求体一致 |
| `X-CampusOS-Timestamp` | 本次发送时的 Unix 秒数字符串 |
| `X-CampusOS-Signature` | `v1=` 加 HMAC-SHA256 小写十六进制值。签名输入依次为时间戳、英文句点、投递 UUID、英文句点和原始请求体字节，密钥为该端点的部署值 |
| `Idempotency-Key` | 仅为承诺支持去重的端点发送，等于本次投递 UUID |

接收端用标准库校验签名和时间，核对投递编号。去重记录与业务结果一同持久化，只在确认处理后返回 2xx。每次发送截止时间为 6 秒，响应正文上限 4096 字节，不跟随重定向，不记录对端响应正文。

- 本地事件消费只写投递意图，提交后单独领取。每次网络尝试留有独立代次。过期持有者无法结束新的尝试。
- 支持幂等的接收端在未确认、租约到期、408、429 或 5xx 时最多尝试三次，间隔至少 2 秒和 10 秒。重试沿用同一投递编号与报文。未承诺幂等的接收端只尝试一次。
- `GET /api/admin/connectors/deliveries` 返回尝试历史。`view=open` 只列结果未知且未核对的投递。核查接收方独立日志后，`PUT /api/admin/connectors/deliveries/{id}` 登记 `processed` 或 `absent`。登记不会触发再次发送。

## 事务邮件

可选的 `internal/connectors/mail` 仅向部署者登记的事务邮件网关发送注册验证、邮箱绑定验证和账号找回邮件。接收端需支持按 `Idempotency-Key` 和报文 `id` 持久去重。启用前确认接收方有权处理收件邮箱和一次性凭证。关闭此配置后登录、社区和资料操作仍可用。

- 开启邮件服务后，站点查询注册状态时对同一固定地址发送带网关身份的 `HEAD` 请求，不携带收件人、验证码或浏览器凭据。每个进程共享一次检查，限时 1.5 秒，结果缓存 5 秒。2xx 或仅接受 POST 时的 405 表示端点可达。超时、连接失败、跳转和其他状态暂停依赖邮箱的注册。连通性检查无法证明邮件已送达。
- 网关接收 HTTPS JSON POST，开发时允许 HTTP 回环地址。采用独立 Bearer 凭据。请求体字段为 `id`、`to`、`subject`、`text`、`expiresAt`。站点使用固定模板，网关应拒绝过期请求、禁止记录正文和认证头。返回 2xx 表示已接收，不能据此断言收件方已经收到邮件。
- 身份模块和邮件队列同事务创建。服务端以 AES-GCM 随机 nonce 密封队列内容，关联投递编号和配置摘要。改址或轮换队列密钥前先排空任务。密钥和网关凭据独立保存，禁止随数据库备份存放在同一处。
- 工作进程在发送前复核凭证是否仍有效。单次最多 6 秒。未确认、408、429、5xx 时在允许范围内最多尝试三次，使用同一编号。已接收、丢弃和待核对均移除队列密文。调用开始后取消不保证外部邮件可撤回。
- 实例所有者使用 `GET /api/admin/connectors/mail` 查阅编号和状态，`view=open` 筛选待核对。通过 `PUT /api/admin/connectors/mail/{id}` 登记网关已处理或未处理，不能读取邮箱与验证码，也不触发重发。
