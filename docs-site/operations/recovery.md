# 备份、恢复与版本验收

> 更新时间：2026-11-17（Asia/Shanghai）；整站 v3 离线恢复与数据库在线覆盖备份分别管理。Linux 结果见当前进度；Windows 实机结果不由 Linux 验证替代。

## 管理端手动与定时覆盖数据库备份

独立 Admin 在 **系统与运维 → 数据库备份** 选择“仅手动”“按间隔定时”或“每天定时”，保存策略后可点击“立即覆盖备份”。默认仅手动，不会自动为当前实例启用定时任务。按间隔允许 60 分钟至 7 天；每天模式明确保存 IANA 时区（默认 `Asia/Shanghai`）和时间。已错过的时间点只补执行一次，不逐条追赶历史任务。

此功能使用匹配服务端主版本的 `pg_dump`/`pg_restore`，可在线导出全部表的结构和数据（custom dump），不逐表写入可编辑的 CSV/JSON。每个文件为 `campusos.database-backup/v1` 的 tar，只有 `manifest.json` 与 `database.dump`，清单包含摘要、字节数、PostgreSQL 主版本和 migration 指纹，不包含连接口令。单次 dump 上限 8 GiB，任务期限 10 分钟；磁盘需容纳当前、上一份、dump 暂存及新归档，最坏约为四份备份大小。

| 部署方式 | 宿主机保存位置 |
| --- | --- |
| Docker 开发 | `backups/database/dev/`，使用当前开发用户，随工作区绑定持久化 |
| Docker 正式/独立 API 组件 | `backups/database/deploy/`，单独绑定到 `/app/backups/database`，目录由标准启动器准备给 UID 10001 |
| 原生进程 | 默认 `backups/database/`；部署变量 `CAMPUSOS_DATABASE_BACKUP_DIR` 可指定其他私有目录 |

当前文件是 `database-backup.tar`，上一份是 `database-backup.previous.tar`，策略与运行状态是同目录的 `policy.json`、`status.json`。新 dump 完成后检查格式和 SHA-256，生成并校验候选归档，再原子替换当前文件；失败保留已成功备份。旧当前文件通过校验才晋升为上一份，损坏时保留更早的成功版本。目录 0700、文件 0600；上次进程中断的已知暂存文件仅在独占备份租约下清理，不清空其他目录。删除容器或 PostgreSQL 命名卷不会删除这个宿主机目录；删除宿主目录本身或损坏同一硬盘仍会丢失备份，因此需要独立复制的保管位置。

正式/组件启动器在构建 API 后，用一次性、断网、只读根文件系统且只具 `CHOWN/FOWNER` 的目录准备容器设置该专用 bind 根目录；不递归修改其他文件，不向 API 提供 Docker Socket。直接运行 Compose 的运维需先执行 `bash scripts/docker-backup-dir.sh campusos-api:<已构建的版本>`（Windows 使用同名 PowerShell 脚本 `-Image`），再启动 API。开发与正式备份使用不同目录，不互相覆盖。

查看状态、管理策略/执行备份、下载归档分别受 `platform.database_backup.read/manage/export` 控制，默认只授予 `security_admin`。写操作和下载要求当前独立 Admin 权限、会话策略下的近期 MFA 与 CSRF，操作意图必须先写审计。定时执行使用系统调度者及已审批策略，不保存 Admin 会话；管理员账号版本、相关角色/权限事实或恢复认证代次变更后暂停，核对并重新保存策略才能继续。只展示运行时间、大小与固定错误原因；表内容不进入日志、审计事件或状态页。浏览器下载上限 256 MiB，更大的归档由运维从固定宿主目录私密复制。

**这些是数据库备份，不是完整站点备份**：不含用户附件、插件磁盘数据、资源文件或独立部署主密钥，也不承诺数据库与磁盘文件的在线一致性。完整恢复仍需下文的 v3 停写备份；不要将数据库 archive 传给 `restore.sh`。

### 数据库备份的校验与空库恢复

可信运维先准备与备份完全相同的运行版本/migration、匹配 PostgreSQL 主版本的客户端、独立保管的部署密钥及需要保留的磁盘文件。停止 API 和所有外部写入者；准备一个**未执行迁移的空数据库**。这个入口拒绝覆盖已含业务表/函数的数据库，与下文 v3 整站恢复的“先初始化同版本 schema”不同。通过私有环境提供目标 `DATABASE_DSN`，口令不写到命令行参数。

```bash
go build -o bin/campusosctl ./cmd/campusosctl
bin/campusosctl database-backup verify --archive backups/database/dev/database-backup.tar
# 可选：只检查导出文件；destination 必须不存在。
bin/campusosctl database-backup extract --archive backups/database/dev/database-backup.tar --destination backups/inspect-database
# 已停写；DATABASE_DSN 指向独立准备的空库，--database 再核对确切名称。
bin/campusosctl database-backup restore --archive backups/database/dev/database-backup.tar \
  --database campusos --data-root data --migrations migrations --confirm-offline
bin/campusosctl recovery status
```

Docker 正式栈保持应用停止、只启动 PostgreSQL 后，可使用已构建的非 root `maintenance` 容器：归档在 `/backups/database/deploy/database-backup.tar`，数据根为 `/app/data`，migration 为 `/app/migrations`。使用 `docker compose --env-file .env.docker -f compose.deploy.yml run --rm --no-deps maintenance /app/bin/campusosctl database-backup restore ...`，显式填写上述路径与确切目标数据库名；不运行 API 的自动迁移来预先占用这个空库。

恢复完整校验归档、核对数据库名/版本和 runtime migration 指纹、独占维护锁后，先写持久隔离标记，再以单事务 `pg_restore` 导入；磁盘文件保持原样。随后复用整站恢复的隔离：废止旧会话、机器凭据及插件授权，暂停出站，并生成新认证代次。任何中途失败都保留隔离标记，不自动开服。按下文 `recovery status/review` 复核确切当前权限，并对账缺失附件/插件文件后，才重新启动。这里的摘要校验不证明归档来源可信，只接受可信运维保管的备份。

## 整站文件路径预检

先构建与当前源码对应的 CLI，再运行 `bin/campusosctl storage layout --check --backup-output backups`。整站脚本通过同一清单取得目录和归档映射，检查在 dump/创建输出前完成；开发 backup 的停服前预检也运行此命令。旧 CLI 不含 layout 命令时先显式更新，不在停服后临时构建。

普通 `data/config` 继续保留。自定义 `RESOURCE_DIR` 的实际 Logo 来源为其同级 `config/branding`，归档到 `data/config/branding`；如果两处 Logo 均有数据，报告冲突，不静默选择覆盖。备份不能放入业务、公开资源、密钥目录或其父级，符号链接父级也会检查。

v3 恢复仍采用规范化 `data/*`。CLI 在数据库导入前检查当前部署的文件根与 `--data-root`、启动围栏是否一致；自定义源目录归档不自动变成任意目标迁移。目标应先配置为匹配布局，SQL-only 恢复也须选对恢复标记根。更多分类见[数据布局与只读盘点](./data-layout.md)。

## 准备与备份

原生维护先显式构建当前运行版本的 CLI，之后备份/安装/恢复均使用预构建产物，不自动构建宿主：

```bash
go build -o bin/campusosctl ./cmd/campusosctl
# 停止 API 和所有其它写入者，保留 PostgreSQL。
make backup
./scripts/restore.sh verify <确切的v3备份.tar.gz>
./scripts/restore.sh extract <确切的v3备份.tar.gz> <新的私有检查目录>
```

v3 包含 PostgreSQL dump、migration、编译期模块描述符、External Plugin 包和数据、Built-in Feature 数据、Resource Package、对象字节与普通本地配置；数据库和完整 `PLUGIN_DATA_DIR/v5` 五棵受管目录属于同一备份集合。宿主和插件容器镜像由部署方独立保管并按固定 digest 准备，不在普通 SQL/文件备份中自动拉取或构建。脚本不提供跨数据库/文件的在线一致性快照。Docker 的 backup/restore 命令会停止 API/Web/Admin，使用非 root 维护容器操作数据；结束后保持停止，维护者明确完成后再启动。

根 `.env` 不进入普通备份。Secret/MFA 解密材料、JWT/挑战等部署认证配置由可信运维单独保管，不得放进 `data/config` 或插件普通数据树；脚本不自动识别任意文件里的秘密。缺少正确密钥时，数据库密文无法解密。默认从可信部署根 `.env` 读取连接配置；`CAMPUSOS_SKIP_DOTENV=true` 明确只使用进程环境。所有备份含私有数据，均须私密保管。

备份使用 0700 暂存、0600 归档、唯一名称及原子无覆盖发布；发布前由预构建 CLI 校验。dump 或校验失败不会发布半成品。外层只允许四个确切文件和三条确切 SHA 清单；两层均拒绝路径穿越、链接、特殊文件、重复/冲突项、额外 gzip 成员、非零追加载荷及超限解压。提取仅发布到新建或空私有目录，不继承归档 owner/执行权限。默认每层最多 16 GiB、250000 项，可通过 CLI 显式设置限额。

校验用于发现损坏和限制文件结构，不证明来源可信；SQL 恢复仍只接受可信运维保管的备份。整站恢复入口只支持 v3 与**相同运行版本的完整 migration/checksum**。v1/v2 可能带 `.env`、旧身份域和旧 schema，当前入口明确拒绝；应在隔离旧版本环境中按前向迁移方案处理，不能仅改格式标记或重算摘要冒充当前备份。

## 离线恢复与授权复核

先保管原部署密钥，核对目标数据库、数据根与当前运行版本，停止所有 API/其它写入者。新建空数据库须先显式执行当前运行版本的迁移，建立相同 schema/checksum。原生机器需要 PostgreSQL 客户端 `psql`；Docker 维护镜像内已包含当前 CLI 与客户端：

```bash
# 使用本地可信环境配置 DATABASE_DSN、DB_NAME 等，不把连接口令写入命令行。
./scripts/restore.sh apply <v3备份.tar.gz> --confirm
bin/campusosctl recovery status
```

原生标准数据根为 `data`；可用 `CAMPUSOS_RECOVERY_DATA_ROOT` 明确目标根，`PLUGIN_DATA_DIR` 应指向该根内的 `plugin_data`。恢复不覆盖宿主源码、模块代码或 migration 文件，只核对当前运行版本并恢复受管数据。需要不同目录布局时，应先在隔离目标配置并验收，不把任意路径当默认受管根。

恢复先持久写入 `data/.campusos-recovery.json`，再替换受管文件、执行 SQL；文件和目录同步落盘后，事务内生成新的随机实例认证代次，废止 User/Admin 旧会话、刷新/恢复票据、旧机器凭据及委托，撤回插件 Grant/Consent、停止安装与待执行操作、暂停 Webhook/消息绑定和 AI 出站，并保存必需恢复证据。共享启动锁与独占维护锁禁止在存活 API 上执行恢复。失败保留隔离标记；相同归档可在修复原因后重试，不自动撤销隔离或清除历史。

此时 API 启动应明确拒绝。可信运维必须依据独立运维/撤权记录逐项检查 status 输出的当前账号、角色、权限和插件授权；先纠正不应保留的账号/绑定，再重新取得盘点摘要。不可直接把“备份里有”当成当前仍获批准。完成后使用**该次实际盘点结果**：

```bash
bin/campusosctl recovery review --data-root data \
  --epoch <当前epoch> --inventory-sha256 <已核对的当前盘点SHA256> \
  --operator <可信运维引用> --reason <复核记录引用，勿填秘密> --confirm-offline
```

陈旧指纹会拒绝。复核与证据同事务；数据库已提交而标记写入失败时，同一复核可修复标记，不重复认证轮换或审计。只有数据库和文件的代次、归档、复核摘要和隔离状态一致，服务才允许启动；数据库不可用时不会带着恢复标记回退为内存模式。恢复后的 JWT 签名派生绑定新代次，避免认证版本数字回到旧值时复活旧 Token。复核后的启动跳过 bootstrap 补种，保留运维已核对的角色移除结果。

复核允许重新启动基础应用，**不会自动重新批准插件或出站**。插件仍须由当前独立 Admin 重批用途/资源及用户重新同意；Webhook/消息绑定须按当前目标重新配置，AI 出站维持恢复隔离。部署主密钥从独立保管材料恢复，不从普通备份导出。

Docker 使用同一套协议；先显式构建/准备匹配版本的镜像，再执行 `docker-deploy.sh restore ... --confirm`（恢复命令不构建、不拉取），再在相同维护镜像/数据卷中执行 `recovery status` 与 `review`，最后显式 `up`。维护容器与 API 使用相同非 root UID，运行时根文件系统只读，只有受管数据卷与临时目录可写。PowerShell 入口保持同一停止/复核合同；语法或 Linux 结果不代表 Windows 实机已验收。

## Linux 完整演练与容量

```bash
make restore-drill
# 或指定必须尚不存在的独占证据目录：
python3 scripts/v12-08b-exit-drill.py --work .cache/v12-08b-exit/acceptance-<唯一名称>
```

演练只使用已缓存镜像、独占 PG16/桥接网络、两个空库与新数据根；端口仅发布到回环，不覆盖现有实例。实际执行备份、严格校验、原生恢复脚本和 Docker 维护脚本、隔离/陈旧复核拒绝、新代次重开、当前 Secret 正负例、对象对账、两用户及独立 Admin 的真实浏览器流程；比较源码、依赖、ELF/SPA、整个 schema 和镜像指纹。

容量配置在执行前单独冻结：一万帖子、200 文档、两用户、一签名插件、8 并发，每目标 600 次测量请求；p95、API 实际 ELF RSS 和恢复到复核后健康的时限均保留原始结果与目标硬件。固定阈值为 p95 ≤1000 ms、峰值 RSS ≤512 MiB、恢复至健康 ≤180 s、非预期响应/越权成功均为零。该恢复时限包含自动化可信测试运维的精确盘点复核，不能当作真实人工复核或生产 SLA。

## 插件回滚与整库恢复的区别

v5 检查点只保存本插件、本 owner 的配置和有限私有文件，不保存 Grant/Consent；仅支持同 schema preserve 和可验证回退，仍须当前授权、真实后端 ready 或 UI-only 激活及必需审计。整库恢复可能把权限数据带回旧时点，因此必须执行前述新认证代次、凭据废止和运维复核，不能套用插件检查点的授权语义。

`make release-check` 属于整版发布门禁；某个恢复或容量目标通过不代表尚未完成的 Knowledge/AI/RAG 或 v1.2 Final 已交付。
