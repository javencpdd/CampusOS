---
updatedAt: '2027-01-01'
---

# 外部连接

后台 `/admin/connectors` 用于管理站点与外部服务的连接。运维登记允许的主体、目标和凭证引用，管理员核对用途和范围。外部连接默认不会授予成员会话或个人 API 权限。

| 连接 | 受控用途 | 需要核对的内容 |
| --- | --- | --- |
| 机器账号 | MCP 工具或消息适配器检索公开资料 | 允许的公开集合，是否单独允许原文 |
| Webhook | 向登记地址发送新发布资料的编号、版本和事件信息 | 目的地址、集合、签名校验和去重 |
| 事务邮件 | 使用受管网关发送事务邮件 | 固定服务、凭据和按编号去重能力 |

## 注册与邮件服务

站点所有者进入「系统管理 → 注册设置」查看生效方式和邮件状态。新站默认验证邮箱。管理员可在后台决定注册方式，邮件网关由运维单独部署。网关地址与密钥只在服务器配置。

1. 准备一个符合仓库 `contracts/connectors/README.md` 的事务邮件网关。它接收带有 Bearer 凭据和投递编号的 HTTP 请求，并按编号去重。网关需支持同一地址的 `HEAD` 连通性检查，正常返回 2xx。仅支持 POST 的端点可返回 405。站点不跟随重定向。
2. 设置 `CAMPUSOS_MAIL_RELAY`。下面是该变量的值示例。请替换为 API 服务实际可以访问的地址。

   ```json
   {"url":"https://mail.example.org/messages","credential":"SCHOOL","key":"QUEUE","idempotent":true}
   ```

3. 对应的 `CAMPUSOS_MAIL_TOKEN_SCHOOL` 为网关提供的 32 至 256 个可见 ASCII 字符。为 `CAMPUSOS_MAIL_SEAL_QUEUE` 单独生成 32 字节随机值，采用无填充 Base64URL 编码。使用受保护的配置提供这两项。不要把真实密钥写进源码或前端。
4. 启动网关，保持 `CAMPUSOS_LOCAL_WORKERS=on`，重启站点服务加载配置。开发站见[Docker 邮件设置](/deployment/docker-development#启用邮箱验证)。正式部署模板初始关闭注册，完成管理员初始化后再切换到 `CAMPUSOS_REGISTRATION=managed`。
5. 刷新后台状态，确认邮箱验证已开放。网关连通性结果缓存 5 秒。使用授权测试邮箱核对收信，到「外部连接 → 验证邮件」查看投递记录。网关接收后，邮件仍有可能延迟或退回。

## 给机器工具授权

1. 运维参照 `contracts/connectors/README.md` 配置 `CAMPUSOS_MACHINE_CATALOG`。每个服务使用独立凭据。
2. 管理员选择一个已启用的公开集合，先批准题名和出处检索。按需单独开放完整资料。重新核对变更后的服务和集合。
3. `make mcp` 将标准输入输出客户端构建到 `build/machine/`。机器接口位于 `/api/machines/`，与后台会话、个人令牌分开。

## 其他需求

- 用[个人 API](/api/personal)访问本人文件、修改本人帖子。只给工具所需对象。
- 为校内审核员提供提示，使用[管理包](/plugins/overview)。
- [QQ 文档助手](/plugins/qqbot-napcat-tutorial)在独立进程中检索随包公开说明。它无需连接本站业务数据库或模型。
