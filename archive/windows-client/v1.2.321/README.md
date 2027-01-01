# Windows 客户端迁移参考源码

2026-12-31 从 `djw-update` 的实际工作树封存，基准提交 `be7904559962d5fc3d0afe5627ec4af61b24163c`。该提交只包含部分输入。506 个条目里有 501 个来自当时尚未跟踪的工作树。逐文件路径、大小、SHA-256 和跟踪情况见 `sources.json`，三个包的摘要见 `SHA256SUMS`。

| 本机备份文件 | 条目 | 内容 |
| --- | ---: | --- |
| `member-plugins.zip` | 63 | 成员授权、预览、框架、旧整数运行器、插件源码与测试 |
| `member-models.zip` | 92 | 原模型执行、许可、知识问答、Web 组件与测试 |
| `shared-contracts.zip` | 351 | 装配、合同、工具、管理界面、运行上下文、测试、依赖和许可 |

本机位置为仓库根下 `backups/source/windows-client/v1.2.321/`。压缩包不随 Git、服务器发布物或数据库备份分发，异机核对时须单独复制此目录。制作时按源码路径和类型筛选，排除符号链接、依赖、运行库、真实凭证、用户数据与构建产物，已检查秘密标识。测试中的示例地址属于无效链接测试。

```bash
python3 archive/windows-client/v1.2.321/verify.py backups/source/windows-client/v1.2.321
python3 archive/windows-client/v1.2.321/verify.py backups/source/windows-client/v1.2.321 --restore /tmp/campusos-client-reference
```

第二条命令需要一个尚不存在的目标目录。校验全部条目后才写入，遇到已存在目录会拒绝覆盖。仅供隔离阅读、对照 API 与测试场景，不能作为完整可启动的旧实例，不要将归档覆盖回当前工作树。Windows 新插件使用独立的签名用途和权限合同，禁止将旧成员授权直接转入后台。
