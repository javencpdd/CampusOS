# 系统架构

> 最新更新时间：2026-12-19（Asia/Shanghai）

浏览器不直接访问 PostgreSQL、Redis、NATS、个人空间文件或插件发布目录。Web/Admin 请求先经 API 的认证、稳定权限、对象归属与业务状态校验，再进入领域服务和存储层。

```text
浏览器 → API middleware → 认证/权限/归属 → 领域服务 → PostgreSQL/文件/事件
                                           ↘ Plugin UI Gateway → 隔离插件 iframe
```

后端默认采用 PostgreSQL，连接失败会停止启动。原生 development/test 可显式选择 `CAMPUSOS_DATABASE_PROFILE=memory`，内存业务记录仅保留到进程结束；Docker 固定使用 PostgreSQL。当前路由合同工具读取 Go AST，换行和注释不改变授权清单；动态路径或无法判定的元数据会拒绝生成。

## 主要模块

| 代码区域 | 职责 |
| --- | --- |
| `internal/modules/core/identity` | 独立 User/Admin 账号、凭据、会话与角色绑定，以及 MFA/恢复。 |
| `internal/modules/core/community` / `moderation` | 版块、帖子、回复、标签、内容状态和治理。 |
| `internal/modules/core/userstorage` | 用户文件路径、配额、原子写入和文件归属。 |
| `internal/modules/core/contenteditor` | 文本/CampusDoc 校验和安全渲染。 |
| `internal/modules/core/academicterm` | 学期开放、默认学期和版本控制。 |
| `internal/modules/features/richtext` / `personaldocuments` | 图文发布、文章附件、个人文档和文件入口。 |
| `internal/plugin` | 当前v5 Manifest/包字节/签名与独立包索引；旧管理/配置数据保留，持久安装/Operation已由03b接入，v4自动发现已退役。 |
| `web/` / `admin/` | 用户与管理端 Vue 应用；核心页面不内嵌插件实现。 |
| `plugins/` | 外部插件独立源码与发布包边界。 |

## 权限与插件

社区和空间操作按“认证 → 稳定权限 → 服务端计算对象范围 → 业务约束 → 审计”处理。插件则额外要求 Manifest 声明、管理员 Grant、用户 Consent（涉及本人数据时）、当前发布版本及资源 ACL 全部同时成立。

PDF Viewer 的 iframe 无法自行读取文件。它通过 Gateway 建立受校验的 Bridge，再请求有限的资源描述或 Range；API 复核文章可读性或个人文件所有权。

进一步阅读：[模块、插件与资源包](/guide/module-plugin-resource-boundaries)、[数据目录](/reference/data-layout)、[三层授权](/plugins/authorization-v3)。


## 运行与数据

- API、迁移、备份与恢复使用相同的数据库连接解析。Docker 以 `/readyz` 检查必需数据库及模块，可选 NATS 中断时报告降级。存活检查为 `/api/v1/health`。
- 可靠事件随业务事务写入 Outbox，重要消费者以持久回执处理。备份与整站恢复的覆盖范围见[数据目录与恢复](/operations/data-layout)。
- 安装、授权和启用是不同状态。管理员可检查当前版本的 Grant，用户侧会复核此版本的同意和资源归属。插件 UI 只调用宿主公开的 Bridge 方法。见[插件包与 Manifest](/plugins/manifest)。

## 后台 Chen ER 逻辑图

在管理端 **系统与运维 → 数据架构 → 数据库关系** 查看 Chen 经典 ER 图。选择当前实体，或点击矩形查看它的属性、联系和完整字段；关联较多时使用“上一组／下一组”，并可缩放、适应宽度或导出当前SVG。

矩形表示实体，椭圆表示属性，主键／标识符加粗并带下划线，菱形表示联系，连接没有箭头。基数1/N标在靠近实体的一端，双线为全参与，单线为部分参与。双矩形与双菱形只用于已确认的弱实体及标识性联系；执行事件的序号须依赖所属执行才能标识。帖子标签数组使用双椭圆；派生属性使用虚线椭圆，但当前不会把已存储的计数当作未存储的派生属性。

此图是仓库模型的只读视图，不展示业务记录。字段、主键、唯一性、外键与可空性从当前迁移和两平台迁移执行器整理；非外键的模型引用有单独标注。必需外键只证明引用端的全参与，不自动证明另一端必须有子记录。完整约束和字段仍以仓库迁移为准。
