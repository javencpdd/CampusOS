---
updatedAt: '2027-01-01'
---

# 开发与验证

先阅读[当前架构](/guide/architecture)，按[本机开发](/deployment/development)或[Docker 开发](/deployment/docker-development)准备隔离实例。开始修改前检查分支和现有改动，保留其他人尚未完成的工作。仓库内的协作指引以 `skills/sources/` 为准，`.agents/skills/` 提供发现入口，使用说明在 `skills/guides/`。

更新公开文档时，在受影响的页面头部填写 `updatedAt: 'YYYY-MM-DD'`，使用内容实际更新的北京时间日期。若改动共用正文，请同时核对引用该段的页面。详见[文档版本说明](/project/document-lifecycle)。

## 选择验证命令

| 改动 | 建议检查 |
| --- | --- |
| 服务端、领域规则、接口 | `make architecture-check test`，修改合同后用 `make contracts` 重新生成并审阅 |
| 迁移、表、字段或引用 | `make database-er database-check lineages`，同步管理端「数据架构」 |
| 页面、权限与样式 | `make ui-test browser`，改风格包另跑 `make theme-test visual` |
| 个人 API 和 .NET SDK | `make personal-check` |
| Windows 客户端 | `make windows-check desktop-integration`。原生验收另在 Windows 11 x64 交互式标准用户下执行 |
| 公开文档 | `make docs-browser docs-links readme-check version-check qqbot-check` |
| 站点发布 | `make package`，使用独立校验值执行 `make release-check` |

`make check` 覆盖站点、架构、浏览器、风格、资料和部署脚本的组合检查。SDK、Windows、文档站构建和真实发布演练有独立目标。测试库由脚本临时创建，切勿向测试进程注入共享站点的数据库地址。

## 提交改动前

1. 核对实际访问者与文件归属。跨领域操作通过公开接口和流程装配，浏览器只使用本端接口。
2. 补充失败路径。考虑撤权、跨账号、切换版块、并发编辑、网络中断和重启。
3. 更新相应的用户操作说明与工程记录。列清已运行的命令、验证环境、未验证的环节和回退步骤。日志或截图不得包含真实凭据和用户内容。
4. 核对 `git diff --check` 及新增文件。工作区、数据库、原件、缓存、密钥和安装测试包不进入交付源码。
