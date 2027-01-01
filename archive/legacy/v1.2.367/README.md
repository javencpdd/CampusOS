# 三端改造前的笔记与文档封存

> 封存于 2027-01-01（北京时间） · [当前文档](../../../docs/README.md) · [本次整理](../../../docs/进度/v1.2-dev/v1.2.367-dev.md)

以三端计划开始的 `v1.2.321-dev` 为进度分界。移出 1,183 份旧资料，另保留 14 份修改前的原文。仍需对照的迁移、风格包和性能测量留在[验收材料](../../../docs/evidence/README.md)。本次不含站点配置、数据库快照或用户对象卷。

| 本机文件 | 份数 | 查阅范围 |
| --- | ---: | --- |
| `guides.zip` | 298 | 旧 API 描述与生成文件、操作指南、架构专题、旧资源示例说明和两份过期开发笔记 |
| `drafts.zip` | 11 | 旧需求原文、问题草稿和复现样例，限本机查阅 |
| `pre-321-progress.zip` | 681 | v0.1 至 v1.1，v1.2.0 至 v1.2.320 的逐次进度与附件 |
| `legacy-evidence.zip` | 193 | 旧容量试验、早期 v1.2 合同验证和冻结输入 |
| `previous-indexes.zip` | 14 | 本轮更新前的文档入口和两份旧候选验收原文 |

## 查找与还原

仓库保存[逐文件索引](sources.json)和[压缩包摘要](SHA256SUMS)。`modified` 是封存时读到的文件系统修改时间，原文的记录日期仍以正文为准。压缩包只保存在本机 `backups/source/legacy/v1.2.367/`。更换工作区前请另行保管这五个包，单独克隆仓库无法恢复未跟踪的原文。

在仓库根目录执行以下命令。第一条核对摘要、路径、大小和内容，第二条解出到一个尚不存在的目录。

```bash
python3 -B archive/verify.py --index archive/legacy/v1.2.367 backups/source/legacy/v1.2.367
python3 -B archive/verify.py --index archive/legacy/v1.2.367 backups/source/legacy/v1.2.367 --restore .cache/docs-367-recovered
```

按原相对路径查找，例如 `.cache/docs-367-recovered/docs/进度/v1.2-dev/v1.2.312-dev.md`。旧命令和接口仅供追溯，切勿在现有实例执行。其他封存分卷见[旧文档站](../v1.2.334/README.md)、[原应用](../v1.2.323/README.md)和[原成员端模块](../../windows-client/v1.2.321/README.md)。
