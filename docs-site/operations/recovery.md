---
updatedAt: '2027-01-01'
---

# 备份与恢复

先在隔离实例演练。以同一份备份恢复数据库及原件，只允许一个站点接收写入。容器挂载和运行账号请先对照[Docker 部署](/deployment/docker)。

<!--@include: ../../docs/help/模块化备份与恢复.md#recovery-->

## 恢复后检查

分别核对成员登录、后台登录、帖子访问范围、文档与原件。重新登记[外部连接](/operations/integrations)，按需重新批准[管理插件](/plugins/package-import)和[模型目标](/guide/managed-ai)。成员使用新设备凭证。站点备份不包含用户电脑中的插件、草稿和模型密钥。
