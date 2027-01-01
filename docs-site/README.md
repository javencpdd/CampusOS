# CampusOS 文档站维护

> 更新于 2027-01-01 · [文档门户](../docs/README.md)

首页使用 `index.md` 的版本元数据和 `.vitepress/theme/CampusHome.vue`。产品导航、侧栏和本地搜索在 `.vitepress/config.mts` 中维护。面向新读者时从[项目介绍](guide/introduction.md)开始。

```bash
cd docs-site
pnpm install --frozen-lockfile
pnpm dev
```

开发预览默认端口 3002。在仓库根执行 `make docs-build docs-links readme-check version-check`，生成 `docs-site/.vitepress/dist/`。`make docs-browser` 还会在已配置 `CAMPUSOS_BROWSER` 的 Chrome 中离线检查整站日期、路由、锚点、搜索、键盘操作、横向溢出和选定页面的无障碍规则。结果见 `build/docs-review/`。独立静态站需要支持无后缀链接，不能将不存在的页面全部返回首页。

`make docs-links` 会检查本地文件与 Markdown 锚点、当期进度表及正文日期是否一致、仓库技能发现入口是否与各自源文件同步。

## 更新日期与共用正文

每个发布页面在 Markdown 文件头部维护自己的日期，使用北京时间、半角单引号和真实日历日期。

```yaml
---
updatedAt: '2027-01-01'
---
```

日期随内容更新。不要使用打包时间、文件复制时间或最后一次 Git 提交批量覆盖日期。首页和项目进度页从同一份页面元数据渲染正文中的日期。构建会拒绝缺失或无效的日期。

配置、部署、恢复和风格包页面会引用 `docs/help/` 中指定的正文。修改共用段落时，用 `rg '@include:' docs-site -g '*.md'` 核对受影响的页面及日期。构建时保留这四份指南及管理包清单示例。

编辑公开目录中的源文档后运行 `node integrations/napcat-campusos/tools/catalog.mjs` 和 `make qqbot-check`。不要将私有配置、设备凭证、用户数据或运行环境日志引入站点。更多说明见[文档版本说明](project/document-lifecycle.md)。
