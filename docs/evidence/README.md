# 验收记录与测量样本

> 更新于 2027-01-01 · [当前计划](../plan/README.md) · [按开发编号查进度](../进度/README.md)

文件名前的数字对应开发记录编号。例如 `361-release.json` 对应 [v1.2.361-dev](../进度/v1.2-dev/v1.2.361-dev.md)。复核时先对照候选修订、环境和测试范围。新测量另存文件，保留原始日期和结果。

## 当前三端验收

| 范围 | 可复核的材料 | 结论与限制 |
| --- | --- | --- |
| 论坛与管理端 | [Linux 与 Docker](v1.2/site/361-release.json) · [操作图册](v1.2/site/362-access.json) · [性能](v1.2/site/363-performance.json) | 已在隔离环境验证升级、回退、恢复及浏览器操作。生产实例未切换 |
| 管理插件与模型 | [开发站联调](v1.2/site/335-development.json) · [本机模拟模型](v1.2/site/339-model.json) · [规则试算](v1.2/site/358-rule-preview.json) | 核对批准、试用、撤销与试算。模拟服务结果不代表外部供应商的可用性 |
| 个人 API | [站点与 SDK](v1.2/site/328-release.json) · [授权范围](v1.2/personal/356-scope.json) · [接口清单](../../contracts/http/personal-v1.openapi.json) | 对照每项操作需要的设备授权和资源归属 |
| 独立开发包 | [四份源码清单](v1.2/kits/366-sources.json) · [重建记录](v1.2/windows/366-kit.json) | 核对源码输入、安装内容与分块。未签名容器的时间和顺序可能不同 |
| Windows 客户端 | [离线验收脚本测试](v1.2/windows/364-harness.json) · [依赖比对](v1.2/windows/366-staging.json) · [交叉构建](v1.2/windows/366-portable.json) | 离线样例和交叉构建已通过。仍需 Windows 标准用户真机测试、正式签名与安装、升级、回退验证 |

其他轮次按主题保存在[站点](v1.2/site/)、[个人授权](v1.2/personal/)、[源码包](v1.2/kits/)和[Windows](v1.2/windows/)目录。环境要求和复验步骤见[实施路线](../plan/04-实施路线与验收.md)与[桌面验收说明](../../deploy/windows/README.md)。

## 改造前的对照样本

[模块化样本](v1.2/modular/)保留迁移链引用的查询计划、[M5 发布与恢复](v1.2/modular/312-release.md)和[M13 风格包验收](v1.2/modular/320-acceptance.md)。这些结果只对应当时的构建。重新部署请使用[当前部署手册](../help/模块化部署.md)。

旧容量测量、早期合同验证和冻结输入见[文档封存](../../archive/legacy/v1.2.367/README.md)。
