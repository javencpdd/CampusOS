---
updatedAt: '2027-01-01'
---

# 管理包开发

管理插件 v1 用 JSON 描述有限规则。当前能力 `moderation.queue-hints` 根据案件的状态、等待时长分组和举报次数分组，返回宿主认识的提示类型。输入只含临时行号和分组后的字段，规则无法读取原帖、举报人、数据库、凭据或网络。

## 从示例开始

在完整仓库执行 `make admin-kit`，把 `build/admin-plugins/` 中的 ZIP 和通过可信渠道核对的 SHA-256 交给开发者。解压至空目录，按包内说明先执行 `python3 -I -B verify.py --admin`。开发包只需本地 Go 1.25 以上版本和 Python 3.10 以上版本，不需要论坛服务或个人密钥。

`plugins/admin/review-hints/manifest.json` 提供可运行示例。每条规则的条件全部满足才命中。按顺序取第一条匹配结果。展示文案由管理端提供。

<<< ../../plugins/admin/review-hints/manifest.json

## 先试算，再签包

在开发包根目录或仓库根目录运行。`check` 检查格式，`preview` 输出每一种条件及其首条匹配结果。编辑规则后再次试算，检查顺序是否符合预期。

```bash
manifest=plugins/admin/review-hints/manifest.json
go run ./tools/adminpack check "$manifest"
go run ./tools/adminpack preview "$manifest"
```

示例覆盖 7 种案件状态、3 种举报次数和 3 种建案时长。63 组条件中，前三条规则分别首先命中 9、3、17 组。剩余 34 组不提示。`shadowedRules` 给出完全被前序规则覆盖的规则序号。结果只表示示例组合，不涉及真实案件。

## 本机签包演练

在受信任的开发机进入开发包或仓库根目录。下例在临时私有目录创建一次性签名材料，供隔离站点验证。正式发布请分别保管签名私钥和服务器配置。

```bash
keydir="$(mktemp -d)"
manifest=plugins/admin/review-hints/manifest.json
go run ./tools/adminpack keygen campus "$keydir/publisher.seed" > "$keydir/public.env"
go run ./tools/adminpack pack "$keydir/publisher.seed" "$manifest" "$keydir/review-hints.cosadmin"
export CAMPUSOS_ADMIN_EXTENSION_KEYS="$(cut -d= -f2- "$keydir/public.env")"
go run ./tools/adminpack verify "$keydir/review-hints.cosadmin"
go run ./tools/adminpack preview "$keydir/review-hints.cosadmin"
```

试算 `.cosadmin` 先验签，只有通过后才返回 `signatureVerified: true`。独立试算清单 JSON 时该值为 `false`。演练结束请清理临时私钥。

只有公钥配置传给站点，多个 `publisher=Base64` 项用英文逗号分隔，最多 128 项。请通过独立可信渠道核对公钥。若目录为空或格式错误，站点停用管理插件。安装权限见[审批流程](/plugins/package-import)。

## 文件与检查

- `.cosadmin` 文件最多 384 KiB。信封只包含 `keyId`、`payload` 和 `signature`。后两项按标准 Base64 编码。
- `payload` 解码后是最多 256 KiB 的 UTF-8 清单。签名绑定管理用途和清单原始字节。任何改动都须重新签包。发布新内容时提高版本号。
- 两份 JSON 模式位于 `contracts/admin-plugins/`。实际字节校验见 `sdk/admin-plugins/`。独立开发包运行 `go test ./...`。完整仓库用 `make admin-kit-check` 在隔离目录重建和核对。
