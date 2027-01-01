---
updatedAt: '2027-01-01'
---

# 生成合同

HTTP 路由、操作、调用方与类型由服务端声明。仓库中的生成文件用于审阅和客户端开发，修改入口在对应领域的路由和类型定义。

## 文件位置

- `internal/transport/http/registry` 约束路由和调用身份。`tools/contracts` 从实际装配导出 `contracts/http/openapi.json` 和[各受众文件](/api/overview)。
- 浏览器与机器 TypeScript 客户端分别从 `@campusos/api-client/web`、`/admin`、`/machine` 入口使用。个人 API 使用独立的 `sdk/personal-api/dotnet`。
- `contracts/events` 保存站点业务事件合同。管理规则和个人插件各有独立的 `contracts/admin-plugins`、`contracts/windows-plugins`。
- `contracts/inference/admin` 包含管理模型的连接目录以及请求、响应示例。

## 改动流程

```bash
make contracts-check
# 修改相应领域的路由、请求与返回类型
make contracts
make architecture-check
make test
```

审阅新增、删除或改变受众的操作，检查导出的字段是否包含不该向调用者提供的数据。分页、可见性、撤销和重复命令需要在真实接口测试中证明，生成检查只覆盖结构一致性。个人接口另跑 `make personal-check`，前端变更运行 `make browser`。
