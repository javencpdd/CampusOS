# CampusOS 文档门户

> 更新于 2027-01-01 · 运行标识 `v1.1.0-dev`，开发阶段 `v1.2-dev`。
>
> [快速开始](../README.md) · [操作指南](help/README.md) · [接口与协议](api/README.md) · [架构](architecture/README.md) · [项目计划](plan/README.md) · [实施进度](进度/README.md) · [验收材料](evidence/README.md)

## 用户、管理员与运维

| 要解决的问题 | 入口 |
| --- | --- |
| 从浏览器使用校园论坛 | [操作指南](../docs-site/guide/getting-started.md) · [站点介绍](../docs-site/guide/introduction.md) |
| 成员注册与邮箱验证 | [注册设置和邮件网关](../docs-site/operations/integrations.md#注册与邮件服务) · [开发站启用邮箱验证](../docs-site/deployment/docker-development.md#启用邮箱验证) |
| 使用个人工具访问论坛 | [签发和撤销设备](../docs-site/guide/permission-configuration.md) · [27 项个人接口](../contracts/http/personal-v1.openapi.json) · [SDK 与模拟站点](../sdk/personal-api/dotnet/README.md) · [个人 API 开发包](../tools/personalapi/README.md) |
| 在 Windows 阅读、编辑或连接个人模型 | [客户端操作](../apps/windows/README.md) · [打包与回退](../deploy/windows/README.md) · [真机验收条件](plan/04-实施路线与验收.md) |
| 在本机安装或编写插件 | [个人插件协议](../contracts/windows-plugins/README.md) · [模板与示例](../sdk/windows-plugins/README.md) · [个人插件开发包](../tools/windowskit/author.md) |
| 安装后台插件和启用举报提示 | [管理包协议及示例](../contracts/admin-plugins/README.md) · [管理插件开发包](../tools/adminpack/README.md) · [审批和执行](plan/05-管理端插件与模型.md) |
| 配置站点模型、限制使用、核对账务 | [管理模型传输与示例](../contracts/inference/admin/README.md) |
| 风格编辑、预览和交付 | [风格包](help/模块化风格包.md) · [浏览器复核](../tests/visual/README.md) |
| 本机开发与测试 | [独立实例](help/模块化实例开发.md) · [Docker 开发](../docs-site/deployment/docker-development.md) |
| 部署、迁移、恢复 | [发布物](help/模块化部署.md) · [迁移链](../migrations/README.md) · [停写与恢复](help/模块化备份与恢复.md) |
| 机器集成 | [外部连接](../docs-site/operations/integrations.md) · [连接器](../contracts/connectors/README.md) |

## 开发者

- 从[当前架构](architecture/当前架构概览.md)、[物理目录](architecture/源码物理布局与重构路线.md)、[数据库目录](architecture/数据库目录.md)理解现有边界。接口以[实际注册生成的 HTTP 合同](../contracts/http/README.md)为准。
- 从[阶段验收](plan/04-实施路线与验收.md)查看[个人 API](plan/03-数据与交互合同.md)与[Windows](plan/06-Windows客户端.md)的交付条件。桌面程序尚未取得签名发布和标准用户真机验收证据。
- 在[技能与协作指引](../skills/README.md)核对当前阶段和检测命令。发布前查看[进度](进度/README.md)与[证据索引](evidence/README.md)，保留可复现命令和校验信息。

## 笔记与历史资料

- [待评估的想法](Todo/README.md)只收录未排期事项。计划和实际验证结果分开维护，更新规则见[文档维护](../docs-site/project/document-lifecycle.md)。
- [改造前的笔记与文档](../archive/legacy/v1.2.367/README.md)及[上一版文档站](../archive/legacy/v1.2.334/README.md)保留还原索引。旧代码另见[原站点](../archive/legacy/v1.2.323/README.md)和[原成员插件与模型](../archive/windows-client/v1.2.321/README.md)。旧命令不能直接用于现有实例。
