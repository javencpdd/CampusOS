---
updatedAt: '2027-01-01'
---

# 从哪里读代码

先完成[源码启动](/deployment/development)，选择一条能亲自验证的路径。下表中的目录均相对仓库根。

## 读一篇帖子

1. 从 `apps/web/src/features/community/routes.ts` 找到 `/threads/:id` 对应的页面。
2. 查看 `contracts/http/web.openapi.json` 中的 `GET /api/threads/{id}`。在 `internal/domains/community/internal/http/` 找到路由和参数解析。
3. 阅读同一领域的用例与存储实现，追踪版块状态、作者可见性和撤回判断。修改前先找 `tests/integration/http` 和 `tests/browser` 中的访问反例。
4. 对照[个人 API](/api/personal)的 `/me/posts` 与 `/campus/posts`。同一资源的不同访问方式拥有不同范围。

## 做一个小改动

| 想完成的事 | 推荐入口 | 验证 |
| --- | --- | --- |
| 调整标签输入与键盘操作 | `apps/web/src/features/community/components` | `make ui-test browser` |
| 写一条积压规则 | `plugins/admin/review-hints` | [校验和签包](/plugins/manifest) |
| 定制首页和后台外观 | `resources/themes`、`sdk/theme` | `make theme-test visual` |
| 写自己的论坛插件 | `sdk/windows-plugins/template` | [打包演练](/plugins/create-first-plugin) |
| 独立读取本人文档 | `sdk/personal-api/dotnet` | `make personal-check` |

## 合并前核对

按[开发和验证](/contributing/workflow)核对依赖边界、生成合同、数据结构及真实浏览器结果。开发环境没有 Windows 桌面时，只能记录已实际执行的交叉测试。
