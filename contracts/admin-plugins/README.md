# 管理插件 v1

站点所有者在「管理插件」导入管理包，版块审核员只在「举报审核」看到获得授权的提示。服务器接受一个有界的声明式 JSON 文件。普通 Web 账号、旧插件和个人桌面插件没有安装入口。

## 制作审核提示包

用 `make admin-kit` 导出[管理插件开发包](../../tools/adminpack/README.md)。从仓库根目录或核对摘要并解压后的开发包根目录执行。示例使用一次性的私有目录。正式发布请使用持久、隔离的签包环境，并通过独立可信渠道将公钥交给站点运维。服务端只需公钥，私钥不得放入项目、站点配置或包内。

```bash
keydir="$(mktemp -d)"
manifest=plugins/admin/review-hints/manifest.json
go run ./tools/adminpack check "$manifest"
go run ./tools/adminpack preview "$manifest"
go run ./tools/adminpack keygen campus "$keydir/publisher.seed" > "$keydir/public.env"
go run ./tools/adminpack pack "$keydir/publisher.seed" "$manifest" "$keydir/review-hints.cosadmin"
export CAMPUSOS_ADMIN_EXTENSION_KEYS="$(cut -d= -f2- "$keydir/public.env")"
go run ./tools/adminpack verify "$keydir/review-hints.cosadmin"
go run ./tools/adminpack preview "$keydir/review-hints.cosadmin"
```

`preview` 按照 [SDK 的首条命中逻辑](../../sdk/admin-plugins/queue.go)试算 63 种固定条件。清单只校验格式，试算 `.cosadmin` 时必须通过公钥验签。结果包括每条规则首先命中的组合数和完全被覆盖的规则序号。示例总计 29 组命中，34 组不提示。完成演练后清理临时目录。

`keygen` 使用排他创建且只允许当前用户读写。管理公钥环境变量由逗号分隔的 `publisher=Base64` 组成，最多 128 个独立发布者。每个密钥只能登记一次。空目录或格式错误时管理包全部停用，人工审核可继续。运维更改后重启。移除或更换公钥会撤销原批准，恢复同一密钥也须重新审批。

## 协议

- [信封](envelope.v1.schema.json)只允许 `keyId`、`payload`、`signature`。文件上限 384 KiB。后两个字段必须是标准带填充 Base64，`keyId` 等于清单发布者。
- [清单](manifest.v1.schema.json)是最多 256 KiB 的 UTF-8 JSON。Ed25519 签名覆盖 ASCII 文本 `CampusOS admin extension v1`、一个 LF 字节和原始清单字节。摘要是原始清单的 SHA-256 小写十六进制。空白变更也会改变摘要。拒绝重复键、未知属性、大小写变体与空条件。SDK 的字节检查是最终依据。
- 仅支持 `moderation.queue-hints`。每行输入只有临时序号、案件状态、按建案时间分段的时长和举报次数分段。每条规则的所有条件须同时成立，取首个命中。少于 1 小时、1 至 24 小时、超过 24 小时分别映射至三个时段。插件只能返回预定义提示，宿主提供文案。
- 公开[官方示例](../../plugins/admin/review-hints/manifest.json)与 [Go SDK](../../sdk/admin-plugins/manifest.go)。`go test ./sdk/admin-plugins ./tools/adminpack ./internal/extensions/rules` 验证格式、签名和规则。

## 安装与运维

1. 选择本地 `.cosadmin` 文件并核验。核对发布者、版本、完整摘要、规则顺序和读取范围。可先在「试算规则」查看提示。目录允许 64 个现存包和 32 个安装实例。重复导入相同内容复用包，同版本变更内容会冲突。
2. 为实例命名，安装后处于停用状态。在详情中选定 1 至 32 个已开放版块，批准后另行启用。每个版块最多启用一个同类能力。新建版块不会自动加入。
3. 用后台审核员进入相应版块的非空举报队列，点击“检查积压”。引用绑定当前会话、页、案件修订和运行授权，有效期两分钟。结果最多显示 30 秒。队列变化或超时可刷新后再试。提示不会代替人工决定。
4. 调整范围前先停用。升级或回退时使用「对比两版提示」核对差异，再重新审批。回退候选必须是同一实例曾批准的较低版本。卸载会清理无引用的包内容，版本摘要与必要审计保留。留存旧包可在卸载后重新导入。
5. 从站点备份恢复后先复核公钥和包来源，逐一重新审批。查看接口时使用[管理端合同](../http/admin.openapi.json)。旧版成员源码见[封存索引](../../archive/windows-client/v1.2.321/README.md)。
