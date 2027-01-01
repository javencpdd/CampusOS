---
updatedAt: '2027-01-01'
---

# 接口受众

同一站点区分四类调用者。先确认要访问的资源和调用身份，再选择合同。无授权、权限不足或不可见资源不能靠换一个请求地址绕过。

| 调用方 | 入口和凭证 | 合同文件 |
| --- | --- | --- |
| 论坛浏览器 | `/api/session` 成员会话，另有少量公开入口 | `web.openapi.json` |
| 管理端 | `/api/admin/session` 后台会话 + 当前角色 | `admin.openapi.json` |
| 机器服务 | `/api/machines/`，按固定服务与公开集合授权 | `machine.openapi.json` |
| 个人工具和 Windows | `/api/personal/v1/`，设备密钥与短期令牌分工 | `personal-v1.openapi.json` |

## 浏览器账号

会话入口使用 `POST` 登录、`GET` 核对当前会话、`DELETE` 退出。浏览器保管同源 HttpOnly Cookie。前端从 `/api/scope` 或 `/api/admin/scope` 获取各自的导航范围。操作执行时仍需通过服务端权限检查。

开发新的论坛页面时使用[帖子接口](/api/community)。开发独立程序请查看[个人 API](/api/personal)。机器客户端通过[外部连接](/operations/integrations)访问获准的公开资料。

## 错误定位

保留操作时间、状态码和 `X-Request-ID`。会话失效时重新登录，权限不足时检查授权。对象不可见时可能返回 404，修订冲突时先刷新，限流时等待允许的重试时间。不要把完整请求头、正文、密钥或 Cookie 复制到问题报告。

`/livez` 和 `/readyz` 为独立的进程探针，不能用来证明业务身份有效。详见[生成合同](/api/contracts)。
