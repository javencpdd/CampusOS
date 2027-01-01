# CampusOS API 与机器合同

> 更新于 2027-01-01 · 当前接口由 [HTTP 合同](../../contracts/http/README.md)和各受众的生成文件维护。实际路径、身份和字段以相应版本为准。

- 浏览器使用[论坛合同](../../contracts/http/web.openapi.json)和[管理端合同](../../contracts/http/admin.openapi.json)。
- 自编工具使用[个人 v1](../../contracts/http/personal-v1.openapi.json)与[请求示例](../../contracts/http/examples/personal-v1/README.md)。[机器接口](../../contracts/http/machine.openapi.json)只服务获批的外部连接。
- [管理插件](../../contracts/admin-plugins/README.md)、[Windows 个人插件](../../contracts/windows-plugins/README.md)、[管理模型](../../contracts/inference/admin/README.md)分别维护输入、输出和授权规则。
- [连接器](../../contracts/connectors/README.md)说明外部系统的接入方式。[个人开发包](../../tools/personalapi/README.md)提供本地调试工具。

更新 HTTP 接口时请同步注册、示例与生成结果。用 `make contracts-check` 对照当前实现。

[返回文档门户](../README.md) · [改造前的资料](../../archive/legacy/v1.2.367/README.md)
