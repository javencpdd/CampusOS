---
updatedAt: '2027-01-01'
---

# 开发与验证

先阅读[当前架构](/guide/architecture)，按[本机开发](/deployment/development)或[Docker 开发](/deployment/docker-development)准备隔离实例。开始修改前检查分支和现有改动，保留其他人尚未完成的工作。仓库内的协作指引以 `skills/sources/` 为准，`.agents/skills/` 提供发现入口，使用说明在 `skills/guides/`。

更新公开文档时，在受影响的页面头部填写 `updatedAt: 'YYYY-MM-DD'`，使用内容实际更新的北京时间日期。若改动共用正文，请同时核对引用该段的页面。详见[文档版本说明](/project/document-lifecycle)。

## 先确定本次范围

只读咨询（L0）只核对现状。文案和局部样式（L1）检查相关文档或页面。单模块改动（L2）先做定向测试。认证、权限、迁移、跨端等关键改造（L3）完成相应的全量回归和隔离演练。用户要求的验收仍需单独核对。

在仓库根使用以下命令预览检查或查看已有记录。Windows 可将 `python3` 换为 `py -3`。

```bash
# 预览当前改动需要的检查，支持重复传入 --scope 指定本次变更路径
python3 -I -B skills/sources/campusos-dev-nocommit/scripts/check_task.py --plan

# 只读查看最近任务，续做前还要核对运行中的进程和实际产物
python3 -I -B skills/sources/campusos-dev-nocommit/scripts/check_task.py --resume

# 核对本机 Docker 服务、API 和通过论坛端口生效的注册方式
python3 -I -B skills/sources/campusos-docker-development/scripts/check_dev.py
```

指定 `--task` 后，开发检查可在 Git 忽略的 `.campusos/agent/` 保存本地检查点。仅当任务、命令、输入和环境仍匹配时，才可用 `--reuse` 复用 24 小时内的成功项。运行站点和实际页面仍需另行验证。未明确要求提交时保留工作区改动。

## 选择验证命令

| 改动 | 建议检查 |
| --- | --- |
| 服务端、领域规则、接口 | 定向测试和 `make architecture-check`，核心改动加 `make test`。修改合同后用 `make contracts` 重新生成并审阅 |
| 迁移、表、字段或引用 | `make database-er database-check lineages`，同步管理端「数据架构」 |
| 页面、权限与样式 | 检查受影响的页面和交互。跨端或权限改动执行 `make ui-test browser`，风格包加 `theme-test visual` |
| 开发技能 | `make skill-check` 使用临时仓库和模拟服务，另用 `make docs-links` 核对发现入口 |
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
