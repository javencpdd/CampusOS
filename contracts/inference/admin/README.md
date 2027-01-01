# 管理模型的手动试用

站点只支持 `admin.manual-draft`。拥有相应后台权限的管理员选择模型，预览并逐次确认手动输入的文本。论坛、举报、文件、个人资料、搜索结果和历史试用均不自动加入输入。结果只在发起页当次展示为文本，不调用工具、不发布。后台接口以[生成合同](../../http/admin.openapi.json)为准。

## 不用模型密钥的本地演练

在仓库根运行 `make model-check`，会启动临时 PostgreSQL 和本机模拟网关。真实后台接口先批准再试用，检查未确认不扣额、确认只发一次、同一命令重放不重复发送或取回正文。需要 Go 1.25、Python 3.10 以上版本、Bash、OpenSSL 和 Docker。只想核对模拟服务的请求与错误处理，可运行 `python3 -B -m unittest discover -s tests/inference`。

要手动操作页面，请使用**没有真实配置和数据的独立开发站**。两种方式任选一种。

- **原生实例**。在一个终端运行 `python3 -I -B contracts/inference/admin/mock_provider.py` 并保持打开。在另一个终端执行下列命令，沿用自己的开发站数据库和页面设置。若本机 18423 端口已占用，在两条 Python 命令中都加入相同的 `--port 18424`。
- **Docker 开发站**。执行 `python3 -I -B contracts/inference/admin/mock_provider.py --catalog`，将输出的单行 JSON 作为 `CAMPUSOS_MODEL_CATALOG` 的原始值写入该开发站的 `management.env`。运行 `./scripts/docker-dev.sh up` 后，再在单独终端运行 `./scripts/docker-dev.sh model-mock`。Windows 使用 `.\scripts\docker-dev.ps1` 传入相同子命令。模拟网关运行在 API 容器内，不发布端口。每次重新创建 API 容器后都需要重新启动网关。

```bash
# 仅供原生开发站的第二个终端使用
CAMPUSOS_MODEL_CATALOG="$(python3 -I -B contracts/inference/admin/mock_provider.py --catalog)" \
  build/site/bin/server
```

1. 在 `/admin/inference` 选择「配置场景」，核对「本机演练」、回环地址、模型「固定示例」和输出上限 **512**，再确认批准。演练无需设置任何 `CAMPUSOS_MODEL_TOKEN_*`。
2. 点击「手工试用」，粘贴整句 `把这句话改得简短一些。周末开放时间暂定为上午九点。`。第一次预览按 Esc 退出，终端应没有 HTTP 记录。
3. 重新输入、预览，点击「确认发送一次」。终端应只显示一条 `HTTP 200`，页面显示 `周末暂定上午九点开放。`。模拟服务只接受[这一份公开示例](request.example.json)。其他输入会失败，错误的已派发请求可能占用当天额度。
4. 关闭场景后按 Ctrl+C 退出网关。移除临时目录配置，再重启该实例。工具不修改配置文件，不访问任何模型服务。请勿对它输入密钥或真实业务内容。

## 接入

1. 运维参照[目录示例](catalog.example.json)设置 `CAMPUSOS_MODEL_CATALOG`，将示例域名替换为自己的完整 POST 地址。推荐把 JSON 压成一行后通过进程环境注入。只允许 HTTPS 或本机回环 IP 上的 HTTP，禁止 URL 用户信息、片段和查询串。地址与展示名不得放置秘密。
2. 示例的 `CHAT` 只读取 `CAMPUSOS_MODEL_TOKEN_CHAT`。密钥由运维单独注入。网关不使用 Bearer 时可省略 `credential`。单个凭据缺失只阻止对应连接。空目录、无效目录和未批准均不会发出试探请求。无效目录会禁用管理模型，核心论坛仍可用。
3. 目录为版本 1，最多 64 KiB，最多 16 个服务商、64 个文本模型。服务商与模型 ID 使用小写字母开头的 1 至 48 位小写字母、数字、下划线或短横线，各自唯一。模型必须引用现有服务商。输出上限为 32 至 2048 个 token。拒绝重复键和未知字段。
4. 在管理端选择连接及模型，核对展示的来源、标识、能力、限制，明确启用。目标摘要绑定连接和模型的配置，包括完整路径、凭据引用，不含密钥值。在原引用轮换密钥无需重新批准。变更目标、目录移除原项、站点恢复后须重新启用。

## 网关交互

每次手动确认后只 POST 一份[请求](request.example.json)。仅有一条用户消息，最多 2000 个 Unicode 码点。`Content-Type` 与 `Accept` 均为 `application/json`。`X-Request-ID` 和 `Idempotency-Key` 均为执行记录的 UUID。不会携带站点 Cookie、自动重试或跟随重定向。

目录中的服务商、模型与地址，实际令牌值，试用输入和回复均拒绝 `cosd1_` 或 `cosa1_` 标记，大小写不敏感。试用文本仅允许换行、回车和制表这三种控制字符，不接受双向文本控制符。标记检查无法识别任意其他秘密，预览时仍需自行核对。

网关返回 HTTP 200，`Content-Type` 为 `application/json`。参照[响应示例](response.example.json)，上限 128 KiB，须有且只有一条结束原因为 `stop` 的助手消息，去掉首尾空白后文本 1 至 32768 字节。禁止工具和函数调用。最多 16 层 JSON，不接受重复键及协议字段的大小写变体，允许附带无关的用量等元数据。拒绝将回显密钥交给页面。上游超时、断连、408、5xx 或无法验证的成功响应按结果未知处理。

## 额度和核对

- UTC 每站每日上限 1 至 10000，每管理员每日上限不得超过站点上限。并发 1 至 16，超时 1 至 20 秒，输出不超过模型上限。更新策略不会重置用量。
- 操作携带命令 UUID 和预期修订号。当前场景审批摘要、操作者、会话、权限和额度核对通过才预留。只有成功认领的执行能发送。等待网关期间不持有数据库事务。周期复核并在展示前再次验证。撤权后丢弃结果，无法撤回已送达网关的文本。
- 未派发的取消归还额度。已派发的异常保留次数并释放并发位，重启后未完成的发送进入待核对。命令重放不再发送，也不能取回原文。执行、审计和事件不保存试用文本、输出或密钥。
- 使用执行 UUID 对照上游对账单或网关回执，仅在证据充分时选择 `provider-statement` 或 `gateway-receipt`，填写无敏感信息的 3 至 80 位凭证编号。`billed` 确认已计费，`unbilled` 只返还原记账日一次。没有凭证时保留待核对。

可运行 `go test ./internal/domains/inference/...` 和 `./scripts/with-test-postgres.sh go test ./tests/integration/http -run Inference`，无需真实供应商和付费凭据。
