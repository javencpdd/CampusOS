# 持久业务事件

> 更新于 2027-01-01

[封套定义](envelope.v1.schema.json) 同时生成 [Go](envelope.gen.go) 和 [TypeScript](../../sdk/events/envelope.gen.ts) 类型。增加事件名时在所属领域实现业务命令，按 `领域.资源.过去式动作` 登记唯一事件名，补充合同样例和读者授权测试。执行 `make contracts` 更新生成文件，用 `make contracts-check` 检查差异。

[发布样例](thread-published.example.json) 表示资源版本发生变化。该事件不包含发帖人、标题、正文、附件位置或查看凭据。消费者需从所属模块取得资源当前状态及面向目标接收者的投影。对历史版本的重投不能恢复已撤回的内容。

| 列 | 含义 |
| --- | --- |
| `eventId` | 每个已提交事件的唯一标识。不同消费者独立记账 |
| `name`、`schemaVersion` | 业务事实和封套版本。未知版本须停止处理并保留记录 |
| `resourceId`、`resourceVersion` | 业务对象与版本。对同一事件名和对象版本只写一条事实 |
| `occurredAt` | 事务内记录事件时的数据库时钟。只在提交后可见，时间戳不能用于裁决并发顺序 |
| `correlationId` | 产生第一份结果的服务请求编号。命令重试不会覆盖它 |

`events.routes` 按事件名称登记本地消费者。生产者用一个 SQL 语句写入事件并生成各自的投递记录。没有订阅者时仍保留事件。新增消费者时由其迁移显式补齐历史范围。当前保留事件和已完成回执。

## 领取、消费与重投

1. 工作者按消费者和可用时间领取一条记录，使用 `SKIP LOCKED` 跳过已在处理的行。数据库时钟计时，领取后可用时间改为 30 秒租约截止时间，代次加一。
2. 消费时重新读取事件原件，按 ID、消费者、代次、状态和期限核对。消费者在 20 秒上下文内完成本地数据库写入，完成时再次检查租约。结果与完成回执共同提交。外部请求不得放入此回调。
3. 失败延迟依次为 1、2、4、8、16 秒，最多领取 6 次。中途中断的领取到期后可以被接管。未知事件或版本立即停止自动处理。错误原因只存 `failed`、`expired`、`unsupported`。
4. 已完成回执不可重投。达到上限的记录保留，修正依赖或版本后使用[运维命令](../../docs/help/模块化实例开发.md)定向重投。重投写系统审计并推动代次，旧租约不能再完成任务。

## 已登记事件

[注册方式变更](registration-updated.example.json)使用 `identity.registration.updated`，资源指向注册策略及其新修订号。该事件不含网关信息、成员邮箱或验证码。只有站点所有者可在后台查询当前配置。

版块 `community.board.created`、`community.board.changed` 事件的资源指向版块。`identity.role.granted` 和 `identity.role.revoked` 的资源指向版块角色绑定。授权事件不能直接作为操作依据，消费时由身份域重新核对实时状态。凭据和登录名不出现在这些事件中。

`moderation.case.reported`、`moderation.case.decided`、`moderation.case.appealed` 引用案件及其新版本。`community.thread.withdrawn` 和 `community.thread.restored` 引用帖子及其变更版本。可见性变更和裁决分别记审计与事件，使用同一事务和 HTTP 请求编号。撤回后的访问不依赖消费者，旧事件只能作为重新读取当前状态的提示。

`community.reply.published`、`community.reply.withdrawn`、`community.reply.restored` 的资源为回复。`community.like.changed` 的资源是个人点赞记录，包含取消点赞导致的版本增长。处理时需要重新判断点赞是否仍处于该版本的生效状态，回复的父帖及版块是否仍可访问。

## 站内通知消费者

`notifications` 订阅回复发布、点赞变化、互助状态变化和案件裁决。处理时核对来源与版本，忽略本人互动、已取消的点赞和过期裁决。每个收件人对同一事件至多一条记录，写入与投递回执一同提交。收件箱不复制帖子、回复、举报理由或人员信息。读取时再次按当前可见性和收件人过滤。

`notifications.preferences.changed` 引用订阅者及偏好新版本。没有默认外发渠道。已读只改变站内展示状态，可重复请求，不向其他模块广播。

## 原件与容量

`assets.upload.reserved`、`assets.upload.cancelled` 引用预留对应的对象。`assets.object.confirmed` 表示字节已固化且容量从预留转为已用。`assets.object.trashed`、`assets.object.restored` 表示本人文件库可用性变化。`assets.object.purged` 在最后一个引用已移除、磁盘回收和容量释放完成后生成。事件不含文件名、路径、摘要或下载权限。

## 富文本发布和改稿

`publishing.article.published` 与 `community.thread.published`、`publishing.article.revised` 与 `community.thread.updated` 分别成对提交。文章以帖子 ID 标识。修订按提交时的帖子版本编号，因撤回和恢复产生的版本间隔不代表正文缺失。消费旧事件时必须复核当前可见性和实际版本。事件中不附带文章或原件。

互助使用 `mutualaid.request.opened`、`mutualaid.request.changed`，二手使用 `secondhand.listing.published`、`secondhand.listing.changed`。资源 ID 取关联帖子 ID，版本取业务版本。每次受理、释放或终态操作推进业务版本，保留原正文版本和举报证据。参与人、地点和价格从当前授权的业务查询取得。互助进度只通知对方。消费及用户打开通知时，先按确切业务版本核实当前接收人，再按变更时的帖子版本核实来源。解除受理时按解除前的参与人确定接收者。新动作替换旧通知，帖子撤回再恢复不会复用旧版本通知。

### 个人文档

`documents.item.created`、`renamed`、`trashed`、`restored` 和 `purged` 表示建档、改名、回收、还原和永久删除。`documents.version.added`、`selected` 和 `removed` 表示新增、切换与移除原件版本。所有事件使用文档 ID 及递增的文档修订号，不包含原件、标题、原件版本号和用户信息。任何消费方在读取原件前必须核对当前文档状态与来源授权。

### 站点外观

`appearance.site.updated` 使用单例配置的 ID 和修订号。`appearance.theme.published` 和 `appearance.theme.disabled` 使用主题 ID 和发布修订号。事件不带样式和品牌，当前可用目录通过站点外观读接口取得。

### 个人主页

`space.profile.changed` 只包含主页标识和变更修订号等标准字段。成员查看资料和头像时分别核实当前展示范围、会话和账号启用状态。

### 校历与个人课表

`academics.term.created` 和 `academics.term.updated` 标记学校学期版本，包含关闭或重新开启。`academics.timetable.changed` 使用个人课表 ID 及修订号，不含课程、地点、教师或个人安排。校历的变化在课表读取时应用。

扩展的包登记、实例创建、启用、停用、升级、卸载与成员同意分别写入 `extensions.*` 事件。资源 ID 对应包、安装或同意记录。事件不携带脚本、签名、用户选择、授权句柄或文件内容，不得据此恢复任何访问权。

### 官方资料

`knowledge.collection.changed` 使用集合 ID 和访问修订号，`knowledge.material.changed` 使用资料 ID 和最新编辑版本。保存草稿也会触发资料事件。消费者必须读取当前发布指针，不得把事件指向的编辑版本直接展示。两个事件都不含资料内容、出处或成员信息。

### 检索更新

`knowledge` 订阅帖子发布、修订、撤回、恢复、版块变更和官方资料变更。只按资源标识回查当前版本。受控范围变化或全量重建会排入 `knowledge.index.requested`。每批最多 32 条，投影、游标、下一批事件与本次回执共同提交。旧代次直接结束。私人文档不进入校园词项表。

### 私人文档

`knowledge.document.changed` 只含选择记录 ID 和修订号等信封字段。`knowledge` 按文档 ID 处理更名、回收、还原、删除以及版本增删、切换事件。旧事件只关闭比它更早的文档选择，不覆盖新决定。后台停投时检索与引用读取仍会核对文档的实时状态。

### 模型事件

`inference.policy.changed` 标记站点模型策略变更。`inference.run.finished` 和 `inference.run.reviewed` 分别标记执行结束和未知结果已核对。信封仅含资源标识、版本和追踪信息，不能据此再调用模型。

### 回答授权

`knowledge.answer.approved`、`knowledge.answer.consumed`、`knowledge.answer.revoked` 以一次性许可为资源。授权消费与用量预留同成同败。不能从事件重建问题、正文、授权或打开来源。

`connectors.binding.changed` 记录批准、变更或停用后的绑定编号与版本。消费方不从事件推导访问权。机器查询在 `connectors.receipts` 中记录，不代用成员或管理员身份。

`connectors` 消费 `knowledge.material.changed`，先由知识模块核对当前公开发布指针，按事件时点及有效订阅版本生成本地投递意图。`connectors.subscription.changed` 与 `connectors.delivery.reviewed` 只表示管理操作的资源版本。网络尝试在[独立投递账本](../connectors/README.md)记录。

外观草稿保存与主动丢弃产生 `appearance.draft.changed`，仅含草稿标识及修订。发布时可在同一事务内清理匹配的草稿。风格包安装、更新、启用、回滚与恢复使用 `appearance.theme.published`。停用沿用 `appearance.theme.disabled`，卸载使用 `appearance.theme.removed`。事件中不含图片、草稿内容或作者信息。
