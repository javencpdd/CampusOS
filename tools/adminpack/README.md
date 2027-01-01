# CampusOS 管理插件开发包

用规则为站点管理员提供举报队列提示。开发包包含[清单模式](../../contracts/admin-plugins/manifest.v1.schema.json)、[信封模式](../../contracts/admin-plugins/envelope.v1.schema.json)、[示例](../../plugins/admin/review-hints/manifest.json)、[Go SDK](../../sdk/admin-plugins/manifest.go)、命令行工具、测试与[许可](../../LICENSE)。只需 Go 标准库，无需启动站点，也无需个人 API 密钥。

## 取得和核对源码

在完整仓库用 `make admin-kit` 生成 `build/admin-plugins/` 下的 ZIP。请经独立可信渠道交付命令打印的完整 SHA-256。收到 ZIP 后先核对来源与摘要，再解压到新目录。以下命令在解压根目录执行，适用于 Linux 上的 Python 3.10+ 和 Go 1.25+。

```sh
python3 -I -B verify.py --admin
export GOWORK=off GOPROXY=off GOFLAGS=-buildvcs=false
go test -count=1 ./...
```

校验器逐一核对文件列表与摘要。如有缺失、额外文件或改动，请停止并重新获取可信副本。开发时请将示例复制到单独的工作目录。

## 修改和试算规则

```sh
manifest=plugins/admin/review-hints/manifest.json
go run ./tools/adminpack check "$manifest"
go run ./tools/adminpack preview "$manifest"
```

每条规则的条件都成立才会命中。每组输入最多取第一条命中的提示。输入仅有案件状态、举报次数区间和建案时长区间。支持的值见清单模式。规则不能执行代码或读取正文。管理端负责显示提示文案。

- `cases` 为 7 × 3 × 3 共 63 种组合，`examples` 逐项列出输入及结果。缺少 `hint` 表示没有提示。
- `firstHits` 按清单顺序列出各条规则首先命中的次数。示例为 `[9, 3, 17]`，共 29 组会提示。`shadowedRules` 列出被前序规则完全覆盖的规则序号，从 1 开始。组合数不代表真实举报量。
- 直接试算 JSON 时 `signatureVerified` 为 `false`。试算 `.cosadmin` 会先按公钥目录验签。验签失败时没有试算结果。

## 在临时私有目录签包

以下命令只用于本机演练。示例发布者为 `campus`。更换发布者时同步调整清单与 `keygen` 的参数。私钥仅归发布者保管，切勿放入开发包、版本库或服务器配置。

```sh
(
  set -eu
  umask 077
  keydir="$(mktemp -d)"
  trap 'rm -f "$keydir/publisher.seed" "$keydir/public.env" "$keydir/review-hints.cosadmin" && rmdir "$keydir"' EXIT
  manifest=plugins/admin/review-hints/manifest.json
  go run ./tools/adminpack keygen campus "$keydir/publisher.seed" > "$keydir/public.env"
  go run ./tools/adminpack pack "$keydir/publisher.seed" "$manifest" "$keydir/review-hints.cosadmin"
  export CAMPUSOS_ADMIN_EXTENSION_KEYS="$(cut -d= -f2- "$keydir/public.env")"
  go run ./tools/adminpack verify "$keydir/review-hints.cosadmin"
  go run ./tools/adminpack preview "$keydir/review-hints.cosadmin"
)
```

演练结束会清理临时文件。正式发布请在独立签名环境保管私钥，通过可信渠道向运维交付公钥与包摘要。站点仅接收 `.cosadmin` 和公钥配置。清单原始字节发生任何变化都需提高版本号并重新签名。站点所有者复核后安装、选择版块、批准并启用。Windows 个人插件使用独立的 `.cosuser` 格式和本地授权。
