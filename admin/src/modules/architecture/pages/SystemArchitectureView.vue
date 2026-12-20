<template>
  <div class="system-architecture">
    <section class="page-header">
      <div>
        <p class="eyebrow">只读架构视图</p>
        <h2>系统数据架构</h2>
        <p>
          从当前迁移文件和数据目录整理的结构图，用于了解表的逻辑关联、职责和不在
          PostgreSQL 中保存的文件数据。
        </p>
      </div>
      <el-tag type="info" effect="plain"
        >当前迁移 000001 - 000037（v1.1 基线 + v1.2
        授权审计/插件版本/配置仓储/身份委托/管理身份域/管理员会话/MFA
        恢复/准入解耦/管理域授权/FK 索引补齐/帖子与管理权限事实版本/v5包身份账本/安装/独立元数据队列/受管AI模型）</el-tag
      >
    </section>

    <el-alert
      class="architecture-alert"
      type="info"
      :closable="false"
      show-icon
    >
      PostgreSQL 已对核心身份、管理员准入、社区、个人空间、富文本和 Webhook
      关系启用外键；其余连线表示代码与字段可追踪的逻辑关系。本页不会读取或展示真实业务记录。
    </el-alert>

    <el-tabs v-model="activeTab" class="architecture-tabs">
      <el-tab-pane label="数据库关系" name="database">
        <section class="toolbar-band">
          <div>
            <strong>Chen 经典 ER 逻辑关系图</strong>
            <p>矩形表示实体、椭圆表示属性、菱形表示联系。领域筛选可选实体，图中保留所选实体的跨域关联。</p>
          </div>
          <el-radio-group v-model="domainFilter" aria-label="数据库领域筛选">
            <el-radio-button label="all">全部</el-radio-button>
            <el-radio-button label="identity">身份与社区</el-radio-button>
            <el-radio-button label="space">空间与内容</el-radio-button>
            <el-radio-button label="plugin">插件、集成与系统</el-radio-button>
          </el-radio-group>
        </section>

        <div class="database-layout">
          <ChenDiagram
            :focus="selectedTable"
            :entities="databaseTables"
            :options="visibleTables"
            :relations="chenRelations"
            @select="selectEntity"
          />

          <aside class="table-inspector" aria-live="polite">
            <div class="inspector-heading">
              <div>
                <span class="node-domain">{{
                  domainLabel(currentTable.domain)
                }}</span>
                <h3>{{ currentTable.name }}</h3>
                <p>{{ currentTable.title }}</p>
              </div>
              <el-tag effect="plain">{{ currentTable.migration }}</el-tag>
            </div>
            <p class="table-purpose">{{ currentTable.purpose }}</p>
            <el-descriptions :column="1" border size="small">
              <el-descriptions-item label="标识符">
                {{ schemaFacts[currentTable.name].primaryKey.join(' + ') }}
              </el-descriptions-item>
              <el-descriptions-item label="实体类型">
                {{ weakEntities[currentTable.name] ? '弱实体，依赖 ' + weakEntities[currentTable.name].owner + ' 标识' : '实体' }}
              </el-descriptions-item>
              <el-descriptions-item label="全部字段">
                <div class="field-list">
                  <code v-for="field in schemaFacts[currentTable.name].columns" :key="field" :class="{ 'is-key': schemaFacts[currentTable.name].primaryKey.includes(field) }">{{
                    field
                  }}</code>
                </div>
              </el-descriptions-item>
              <el-descriptions-item label="关联提示">
                {{ currentTable.relationshipNote }}
              </el-descriptions-item>
              <el-descriptions-item label="持久化位置"
                >PostgreSQL</el-descriptions-item
              >
            </el-descriptions>
          </aside>
        </div>

        <section class="catalog-section">
          <div class="section-heading">
            <div>
              <h3>全部数据表</h3>
              <p>按业务域分组；选择后右侧会显示对应说明。</p>
            </div>
            <el-tag type="info" effect="plain"
              >{{ visibleTables.length }} 张表</el-tag
            >
          </div>
          <div class="table-catalog">
            <button
              v-for="table in visibleTables"
              :key="table.name"
              class="catalog-node"
              :class="[
                `domain-${table.domain}`,
                { selected: selectedTable === table.name },
              ]"
              type="button"
              @click="selectedTable = table.name"
            >
              <strong>{{ table.name }}</strong>
              <span>{{ table.title }}</span>
            </button>
          </div>
        </section>
      </el-tab-pane>

      <el-tab-pane label="数据与文件" name="storage">
        <section class="toolbar-band">
          <div>
            <strong>持久化数据全景</strong>
            <p>
              业务元数据进入
              PostgreSQL；文件、插件运行数据和日志按目录归属保存。
            </p>
          </div>
          <el-tag type="warning" effect="plain">本地开发默认布局</el-tag>
        </section>

        <section class="data-flow" aria-label="应用数据流图">
          <article class="flow-node flow-client">
            <el-icon><DataAnalysis /></el-icon>
            <strong>web / admin</strong>
            <span>浏览、管理、上传和配置</span>
          </article>
          <div class="flow-arrow" aria-hidden="true">
            <span>HTTP / JSON</span>
          </div>
          <article class="flow-node flow-api">
            <el-icon><Connection /></el-icon>
            <strong>CampusOS API</strong>
            <span>鉴权、业务规则、文件分类和插件 Runtime</span>
          </article>
          <div class="flow-arrow flow-branch" aria-hidden="true">
            <span>读写</span>
          </div>
          <div class="flow-targets">
            <article class="flow-node flow-postgres">
              <el-icon><Document /></el-icon>
              <strong>PostgreSQL</strong>
              <span>用户、社区、配置、插件元数据、审计和集成记录</span>
            </article>
            <article class="flow-node flow-files">
              <el-icon><FolderOpened /></el-icon>
              <strong>本地 data/</strong>
              <span>个人文件、插件代码、插件数据、风格包和本地配置</span>
            </article>
            <article class="flow-node flow-logs">
              <el-icon><Document /></el-icon>
              <strong>.campusos/logs/</strong>
              <span>API、web、admin 开发期输出，管理端可只读查看</span>
            </article>
          </div>
        </section>

        <section class="storage-grid">
          <el-card
            v-for="store in storageRows"
            :key="store.path"
            shadow="never"
            class="storage-card"
          >
            <template #header>
              <div class="storage-card-heading">
                <code>{{ store.path }}</code>
                <el-tag :type="store.type" size="small" effect="plain">{{
                  store.category
                }}</el-tag>
              </div>
            </template>
            <p>{{ store.purpose }}</p>
            <ul>
              <li v-for="item in store.contents" :key="item">{{ item }}</li>
            </ul>
            <div class="storage-note">{{ store.note }}</div>
          </el-card>
        </section>

        <el-alert
          title="个人空间数据会计入用户本地配额；插件实现目录与插件运行数据目录必须分开。数据库备份不能替代 data/ 与 .env 的文件备份。"
          type="warning"
          :closable="false"
          show-icon
        />
      </el-tab-pane>

      <el-tab-pane label="迁移与维护" name="migrations">
        <section class="toolbar-band">
          <div>
            <strong>Schema 变更来源</strong>
            <p>
              每一行对应仓库中的 migration
              文件；本页不会绕过迁移系统直接修改数据库。
            </p>
          </div>
          <el-tag type="success" effect="plain"
            >schema_migrations 记录执行状态</el-tag
          >
        </section>

        <el-timeline class="migration-timeline">
          <el-timeline-item
            v-for="migration in migrations"
            :key="migration.version"
            :timestamp="migration.file"
            placement="top"
          >
            <el-card shadow="never" class="migration-card">
              <div class="migration-card-heading">
                <div>
                  <code>{{ migration.version }}</code>
                  <strong>{{ migration.title }}</strong>
                </div>
                <el-tag size="small" effect="plain">{{
                  migration.scope
                }}</el-tag>
              </div>
              <p>{{ migration.summary }}</p>
              <div class="migration-tables">
                <el-tag
                  v-for="table in migration.tables"
                  :key="table"
                  size="small"
                  effect="plain"
                  >{{ table }}</el-tag
                >
              </div>
            </el-card>
          </el-timeline-item>
        </el-timeline>

        <section class="maintenance-grid">
          <article>
            <h3>查看迁移状态</h3>
            <code>make migrate-status</code>
            <p>核对数据库已执行的版本与仓库 migration 文件是否一致。</p>
          </article>
          <article>
            <h3>应用迁移</h3>
            <code>make migrate-up</code>
            <p>
              只执行尚未记录在 <code>schema_migrations</code> 中的 up
              migration。
            </p>
          </article>
          <article>
            <h3>备份边界</h3>
            <code>PostgreSQL + data/ + .env</code>
            <p>
              恢复时三者需要使用同一时间点的备份，尤其是用户头像、图文图片和插件文件。
            </p>
          </article>
        </section>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";
import ChenDiagram from "../components/ChenDiagram.vue";
import { buildChenRelations, schemaFacts, weakEntities } from "../chen-model";
import {
  Connection,
  DataAnalysis,
  Document,
  FolderOpened,
} from "@element-plus/icons-vue";

type Domain =
  "identity" | "community" | "space" | "plugin" | "integration" | "system";

interface DbTable {
  name: string;
  title: string;
  domain: Domain;
  purpose: string;
  fields: string[];
  migration: string;
  relationshipNote: string;
}

interface Relation {
  id: string;
  source: string;
  target: string;
  sourceCardinality: string;
  targetCardinality: string;
  label: string;
  domains: Domain[];
}

const activeTab = ref("database");
const domainFilter = ref<"all" | "identity" | "space" | "plugin">("all");
const selectedTable = ref("users");

const databaseTables: DbTable[] = [
  {name: "ai_model_profiles", title: "受管模型 Profile", domain: "integration", purpose: "固定部署定义、模型、精确端点、启停与非复用修订；无调用方覆盖。", fields: ["id", "revision", "definition", "model", "enabled", "secret_ref", "timeout_ms", "max_tokens", "max_concurrent"], migration: "000035", relationshipNote: "secret_ref逻辑引用ai_model_secrets.id，双向绑定由AEAD和服务复核；定义为编译内置，不依赖插件。"},
  {name: "ai_model_secrets", title: "受管 AI Secret 密文", domain: "integration", purpose: "独立AI密钥环加密凭据，AAD绑定Profile、定义、精确端点、用途和引用。", fields: ["id", "profile_id", "key_id", "nonce", "ciphertext", "endpoint", "purpose"], migration: "000035", relationshipNote: "profile_id外键Profile；仅Broker执行边界解密，主密钥不入数据库或备份。"},
  {name: "ai_model_bindings", title: "Chat 模型绑定", domain: "integration", purpose: "唯一chat绑定与非复用CAS版本，当前Admin/MFA变更取消旧实例。", fields: ["name", "profile_id", "revision"], migration: "000035", relationshipNote: "profile_id外键Profile；重启保留选择，不从默认配置覆盖。"},
  {name: "ai_model_budgets", title: "持久请求单位预算", domain: "integration", purpose: "每Profile预留和结算，分发后未知结果保守收费1；令牌不是货币账单。", fields: ["profile_id", "quota", "charged", "reserved"], migration: "000035", relationshipNote: "profile_id外键Profile，锁序binding→profile→budget→run；恢复不清零。"},
  {name: "ai_model_runs", title: "受管模型执行元数据", domain: "integration", purpose: "仅owner逻辑引用、Profile/Binding修订、Instance、状态、租约与用量；无提示词和答案。", fields: ["id", "owner_id", "profile_id", "profile_revision", "binding_revision", "instance_id", "state", "lease_until_ms", "charged_units", "usage_known"], migration: "000035", relationshipNote: "profile_id外键Profile；owner_id为当前User逻辑引用，逐次会话复核，无Admin/机器同号复用。"},
  {name: "ai_model_run_events", title: "受管执行有序事件", domain: "integration", purpose: "每run最多started/usage/terminal三项版本化元数据，禁止改写历史。", fields: ["run_id", "ordinal", "kind"], migration: "000035", relationshipNote: "run_id外键执行；事件顺序及正文脱敏由事务和服务共同保障，取消不重放模型。"},
 {name:"knowledge_private_sources",title:"私人知识逐项同意与密文",domain:"community",purpose:"本人逐项选择的精确原来源修订与AEAD密文；无默认入库或外发同意。",fields:["id","owner_user_id","kind","source_id","revision","format","consent_version","state","nonce","ciphertext"],migration:"000034",relationshipNote:"owner_user_id外键users；来源为逻辑引用。独立外置每选择密钥，不进入应用备份；先退役删钥再撤回。新请求逐次原域复核，非空拒绝down。"},
 {name:"knowledge_private_tasks",title:"私人密文索引任务",domain:"community",purpose:"只调度已加密快照的发布与当前事实对账；不持有User凭据或读取原始字节。",fields:["source_id","consent_version","state","attempts","lease_token","lease_until_ms","available_at_ms","error_code"],migration:"000034",relationshipNote:"source_id外键私人选择并级联清理；源行→任务锁序、单赢家租约、5次尝试与显式本人重试，不复用围栏。"},
  {name: "knowledge_index_jobs", title: "知识索引执行与断点", domain: "community", purpose: "每集合独立保存请求代次、租约围栏、有限重试、来源/成员分页断点和已完成代次；周期复核消失目标。", fields: ["id","data","facts_version","state","available_at_ms","lease_until_ms","lease_token"], migration: "000033", relationshipNote: "id逻辑引用集合，无FK以保留消失目标清理任务；请求表仍不可变pending，只有完成代次可进入当前来源复核。非空拒绝down。"},
  {name: "knowledge_index_documents", title: "公开知识文本投影", domain: "community", purpose: "当前G1复核后的Community/RichText/官方公开文本分块与来源/规则修订、解析器/分块器/Profile指纹及构建代次。", fields: ["id","data","facts_version","collection_id","selection_id","generation"], migration: "000033", relationshipNote: "集合/规则/成员均逻辑引用以允许删除对账；正文是非可信数据，输出仍复核来源和完成代次，未提供检索/AI/出站权。非空拒绝down。"},
  {name: "knowledge_index_backfill_checkpoints", title: "知识元数据补扫断点", domain: "community", purpose: "常驻补扫器按集合/官方资料分别保存分页进度与下次扫描时限；请求和断点原子提交。", fields: ["target_kind","after_id","completed_passes","next_scan_at","updated_at"], migration: "000032", relationshipNote: "after_id是可缺失的逻辑枚举边界，不是来源/权限快照或事件ID水位；每轮完成后从头周期重扫，有断点拒绝down，不代表索引或权威全量对账就绪。"},
  {name: "knowledge_index_tasks", title: "知识索引任务请求", domain: "community", purpose: "Outbox常驻消费者保存当前目标版本的不可变pending请求；执行状态由独立jobs保存。", fields: ["id","target_kind","target_id","target_version","status","created_at"], migration: "000031", relationshipNote: "target_kind区分集合/官方资料，target_id为逻辑引用；允许缺失目标的0版本清理意图，不存正文/ACL/凭据或event_id游标。当前请求不可更新/删除/清空，非空拒绝down。"},
  {name: "knowledge_collections", title: "公开知识集合", domain: "community", purpose: "公开集合展示/启停与当前不可复用版本；默认关闭Feature。", fields: ["id", "data", "facts_version"], migration: "000030", relationshipNote: "Admin创建者是独立管理域逻辑审计引用，不外键到User。"},
  {name: "knowledge_official_sources", title: "官方知识资料", domain: "community", purpose: "有界text/Markdown正文及draft/published/withdrawn生命周期。", fields: ["id", "data", "facts_version"], migration: "000030", relationshipNote: "当前内容与追加修订同必需审计事务；不抓取URL或执行指令。"},
  {name: "knowledge_official_revisions", title: "官方资料修订历史", domain: "community", purpose: "每次官方写入追加完整内容、状态与显式Admin变更者；数据库禁止修改/删除/清空。", fields: ["id", "data", "source_id", "facts_version"], migration: "000030", relationshipNote: "source_id外键到官方资料；版本是历史事实，不是公开授权。"},
  {name: "knowledge_source_selections", title: "知识来源选择规则", domain: "community", purpose: "独立存储单篇/公开板块/官方规则与当前active及代次。", fields: ["id", "data", "collection_id", "facts_version"], migration: "000030", relationshipNote: "collection_id外键到集合；来源ID逻辑关联Community或官方域，不复制来源ACL。"},
  {name: "knowledge_collection_sources", title: "知识集合显式成员", domain: "community", purpose: "每条规则的独立来源引用、观察修订和规则代次；无Community正文副本。", fields: ["id", "data", "collection_id", "selection_id", "facts_version"], migration: "000030", relationshipNote: "集合及(selection_id,collection_id)复合外键；每次输出复核当前来源/板块/规则，成员不授予出站权限。"},
  {name: "plugin_packages", title: "v5 包族", domain: "plugin", purpose: "按发布者与插件键区分包族，不对应账号身份。", fields: ["publisher", "plugin_key", "created_at"], migration: "000027", relationshipNote: "与发布版本一对多，不外键绑定User/Admin。"},
  {name: "plugin_package_releases", title: "v5 发布目录", domain: "plugin", purpose: "保存签名包元数据、可用性与修订；真实字节由摘要定位受管文件。", fields: ["record_id", "state", "publisher", "plugin_key", "version"], migration: "000027", relationshipNote: "FK到包族和000026不可变摘要账本；历史不删除。"},
  {name: "plugin_installations", title: "v5 全局安装", domain: "plugin", purpose: "安装事实与desired/observed/current代次分离，审批不自动安装/启用。", fields: ["record_id", "state", "publisher", "plugin_key", "version", "desired_version", "generation", "revision"], migration: "000027", relationshipNote: "current与desired分别FK到发布版本；全局安装唯一。"},
  {name: "plugin_user_installations", title: "v5 用户安装", domain: "plugin", purpose: "由当前User会话派生owner，状态与全局安装独立。", fields: ["record_id", "state", "owner_user_id", "version", "desired_version", "generation", "revision"], migration: "000027", relationshipNote: "FK到User、全局安装及current/desired发布版本；owner不可变。"},
  {name: "plugin_v5_admin_grants", title: "v5 管理员批准", domain: "plugin", purpose: "按发布版本记录精确typed consumes和资源上限，不等于资源ACL。", fields: ["record_id", "state", "publisher", "plugin_key", "version", "revision"], migration: "000027", relationshipNote: "FK到发布版本，重批不复活旧代次或旧同意。"},
  {name: "plugin_v5_user_consents", title: "v5 用户同意", domain: "plugin", purpose: "按版本、owner、用途摘要和Grant修订绑定同意。", fields: ["record_id", "state", "owner_user_id", "revision"], migration: "000027", relationshipNote: "FK到User和发布版本，不引用可变展示名。"},
  {name: "plugin_v5_configurations", title: "v5 分域配置", domain: "plugin", purpose: "按版本和system/User域保留配置与不透明Secret ref，禁止明文凭据。", fields: ["record_id", "state", "owner_user_id", "revision"], migration: "000027", relationshipNote: "FK到发布版本与可空User；系统域owner为空。"},
  {name: "plugin_operations", title: "v5 持久生命周期操作", domain: "plugin", purpose: "幂等意图、租约、重试、准备绑定与进度；同事务审计和Outbox。", fields: ["record_id", "state", "actor_kind", "actor_id", "idempotency_key", "revision"], migration: "000027", relationshipNote: "FK到发布版本；actor是显式域审计标识，不以User外键误绑Admin。"},
  {name: "instance_recovery_epochs", title: "实例恢复认证围栏", domain: "system", purpose: "可信离线恢复的新认证代次、隔离/授权复核与必需证据；普通HTTP配置不可修改。", fields: ["singleton", "epoch", "archive_sha256", "phase", "inventory_sha256", "reviewed_by", "egress_paused", "audit"], migration: "000029", relationshipNote: "单行运维状态，不外键依赖User/Admin；operator为可信本地审计引用。非空拒绝down，文件标记与DB一致方可启动。"},
  {name: "plugin_v5_event_deliveries", title: "v5 独立元数据事件队列", domain: "plugin", purpose: "仅保留白名单资源引用、修订及投递状态；插件回调不占用Core事务或Outbox工作器。", fields: ["id", "state", "source_event_id", "instance_id", "publisher", "plugin_key", "version", "instance_generation"], migration: "000028", relationshipNote: "FK到发布版本；来源事件为逻辑引用，独立租约/重试/死信保留证据，重启不复活旧实例。"},
  { name: "plugin_package_identities", title: "v5 包不可变发布身份", domain: "plugin", purpose: "按publisher/key/version永久固定首个已验证包摘要，跨进程/重启拒绝同版本不同字节；不保存包字节、信任凭据、安装或授权状态。", fields: ["publisher", "plugin_key", "version", "package_digest", "created_at"], migration: "000026", relationshipNote: "独立于旧Manager与plugin_versions，不转换旧身份，不外键关联User/Admin；publisher来自当前受信包声明，信任仍须每次重新验证。" },
  { name: "integration_principals", title: "独立机器集成身份", domain: "identity", purpose: "保存机器名称、当前启停/永久撤销及非复用事实版本，独立于 User/Admin/插件身份。", fields: ["id","name","status","facts_version","created_by_admin_id","created_at","updated_at"], migration: "000025", relationshipNote: "integration_credentials.principal_id 外键引用本表；created_by_admin_id 为独立 Admin 域逻辑审计关联，不关联用户 ID。" },
  { name: "integration_credentials", title: "机器集成凭据摘要与白名单", domain: "identity", purpose: "仅存256位随机token的单向摘要、可辨识前缀、用途、有效期、精确通道/端点/资源规则及撤销事实；不保存原始凭据。", fields: ["id","principal_id","prefix","digest","purpose","status","rules","not_before_ms","expires_at_ms","facts_version","created_by_admin_id"], migration: "000025", relationshipNote: "principal_id 显式外键且禁止级联删除；created_by_admin_id 为 Admin 逻辑审计关联；生命周期命令关联平台必需审计/Outbox。" },
  {
    name: "schema_migrations",
    title: "迁移执行记录",
    domain: "system",
    purpose:
      "记录已执行版本、文件 SHA-256、执行耗时、执行者和时间；发现文件漂移时拒绝继续。",
    fields: [
      "version",
      "name",
      "checksum",
      "execution_ms",
      "executor",
      "applied_at",
    ],
    migration: "scripts/migrate.sh / migrate.ps1",
    relationshipNote: "只用于 schema 版本管理，不与业务表建立关系。",
  },
  {
    name: "schema_migration_locks",
    title: "迁移互斥锁",
    domain: "system",
    purpose:
      "为跨进程 migration 执行提供数据库级互斥；正常完成或失败退出后由执行器释放。",
    fields: ["id", "owner_name", "acquired_at"],
    migration: "scripts/migrate.sh / migrate.ps1",
    relationshipNote:
      "固定 id=1；异常遗留锁只能在确认没有迁移进程后显式强制释放。",
  },
  {
    name: "users",
    title: "用户",
    domain: "identity",
    purpose: "系统中的用户主体，社区、个人空间、权限和上传资源的归属起点。",
    fields: ["id", "username", "email", "status", "auth_version"],
    migration: "000001",
    relationshipNote:
      "通过受外键约束的 user_id、author_id、created_by、uploader_id 等字段被多个业务表引用。",
  },
  {
    name: "accounts",
    title: "登录凭据",
    domain: "identity",
    purpose:
      "保存邮箱、手机号或 OAuth 标识及密码哈希等认证凭据；邮箱使用规范化标识和显式验证状态。",
    fields: [
      "id",
      "user_id",
      "type",
      "identifier_normalized",
      "verification_state",
    ],
    migration: "000001",
    relationshipNote:
      "一个用户可有多个登录账号；邮箱账户以规范化标识全局唯一，user_id 由外键保护。",
  },
  {
    name: "identity_admin_accounts",
    title: "管理员准入账号",
    domain: "identity",
    purpose:
      "独立保存管理平面的准入状态、凭据引用、最近认证和变更原因；管理员角色负责授权，本表负责是否允许进入 Admin。",
    fields: [
      "id",
      "user_id",
      "credential_account_id",
      "status",
      "status_reason",
      "status_changed_by",
      "status_changed_at",
      "last_authenticated_at",
      "version",
    ],
    migration: "000001",
    relationshipNote:
      "user_id 与 credential_account_id 均由外键保护；全局 admin 角色变更通过数据库触发器同步 active/revoked，suspended 不会被普通角色刷新静默恢复。",
  },
  {
    name: "identity_delegations",
    title: "身份委托授予基线",
    domain: "identity",
    purpose:
      "分离执行权与委托权：management 行见证管理员的 identity.role.assign 授予权，bound 行是管理员在精确版块上的可委托上限，grant 行是普通用户持有的版块治理执行权；全部有限期半开窗口，revoked 终态并以 version 做 CAS。",
    fields: [
      "id",
      "kind",
      "subject_kind",
      "subject_id",
      "action",
      "board_id",
      "not_before",
      "expires_at",
      "required_strength",
      "delegable",
      "status",
      "version",
    ],
    migration: "000008",
    relationshipNote:
      "subject_id 与 board_id 是不透明文本引用，无外键；分别逻辑对应 users/管理员准入主体与 categories 叶子版块，当前性与窗口由服务层每次重新求值。",
  },
  {
    name: "admin_accounts",
    title: "独立管理员账号",
    domain: "identity",
    purpose:
      "Admin 身份域的独立账号主体：不依赖 users/accounts 外键，同数字 ID 或邮箱不跨域合并；状态机 active/suspended/revoked 带 version CAS 与撤销终态。",
    fields: [
      "id",
      "username",
      "email",
      "status",
      "status_reason",
      "version",
      "revoked_at",
    ],
    migration: "000009",
    relationshipNote:
      "无外键；子表经 account_id 外键级联，首个安全管理员只能经受控 bootstrap 开设。",
  },
  {
    name: "admin_credentials",
    title: "独立管理员凭据",
    domain: "identity",
    purpose:
      "每个管理员账号一份当前密码凭据散列，轮换以 credential_version 做 CAS；不存明文。",
    fields: [
      "account_id",
      "credential_hash",
      "credential_version",
      "password_changed_at",
    ],
    migration: "000009",
    relationshipNote: "account_id 外键指向 admin_accounts 并级联删除。",
  },
  {
    name: "admin_roles",
    title: "管理域角色目录",
    domain: "identity",
    purpose:
      "管理域独立角色参考数据；security_admin 标记受最后安全管理员保护的角色。",
    fields: ["id", "name", "is_system"],
    migration: "000009",
    relationshipNote: "与用户域 roles 表无关联；角色 ID 为稳定代码。",
  },
  {
    name: "admin_mfa_totp",
    title: "管理员 TOTP 密钥封装",
    domain: "identity",
    purpose:
      "Admin 域 TOTP 密钥信封，只存 nonce 与密文及密钥版本引用；登记、确认、停用与步进防重放状态独立管理。",
    fields: [
      "account_id",
      "status",
      "key_id",
      "nonce",
      "ciphertext",
      "confirmed_at",
      "disabled_at",
    ],
    migration: "000011",
    relationshipNote: "account_id 外键指向 admin_accounts 并级联删除。",
  },
  {
    name: "admin_mfa_tickets",
    title: "管理员 MFA 票据",
    domain: "identity",
    purpose:
      "Admin 登录与 step-up 的挑战票据：摘要唯一、尝试次数有界、单次消费。",
    fields: [
      "id",
      "account_id",
      "purpose",
      "ticket_digest",
      "expires_at",
      "consumed_at",
      "attempts",
    ],
    migration: "000011",
    relationshipNote:
      "account_id 外键指向 admin_accounts 并级联删除；与用户域 MFA 票据表无关联。",
  },
  {
    name: "admin_recovery_tickets",
    title: "管理员恢复票据",
    domain: "identity",
    purpose:
      "Admin 密码重置/TOTP 恢复/账号恢复的单次票据：摘要唯一、尝试有界、域内消费。",
    fields: [
      "id",
      "account_id",
      "purpose",
      "ticket_digest",
      "expires_at",
      "consumed_at",
      "attempts",
    ],
    migration: "000011",
    relationshipNote: "account_id 外键指向 admin_accounts 并级联删除。",
  },
  {
    name: "admin_sessions",
    title: "独立管理员会话",
    domain: "identity",
    purpose:
      "Admin 域自己的会话与 refresh 家族事实：摘要存储、家族轮换、重放检测整族撤销、认证强度与 MFA 时间；不混用用户会话表。",
    fields: [
      "id",
      "account_id",
      "refresh_token_digest",
      "token_family_id",
      "authentication_strength",
      "expires_at",
      "revoked_at",
      "revoke_reason",
    ],
    migration: "000010",
    relationshipNote:
      "account_id 外键指向 admin_accounts 并级联删除；refresh 摘要唯一索引。",
  },
  {
    name: "admin_role_permissions",
    title: "管理域角色权限绑定",
    domain: "identity",
    purpose:
      "管理域角色到共享权限目录的绑定，带管理域主体约束；security_admin 随迁移获得全量非弃用目录。",
    fields: [
      "role_id",
      "permission_code",
      "created_by",
      "created_at",
      "facts_version",
    ],
    migration: "000013 / 000017",
    relationshipNote:
      "role_id 外键指向 admin_roles；permission_code 引用共享目录但不建外键。facts_version 由非循环序列/触发器维护，删除再加入、元数据往返及回滚分配不复用已观察版本。",
  },
  {
    name: "admin_role_bindings",
    title: "管理员角色绑定",
    domain: "identity",
    purpose:
      "连接管理员账号与管理域角色；同账号同角色至多一条 active 绑定，撤销为终态。",
    fields: [
      "id",
      "account_id",
      "role_id",
      "granted_by",
      "status",
      "version",
      "revoked_at",
    ],
    migration: "000009",
    relationshipNote:
      "account_id 与 role_id 均为外键；活跃绑定唯一部分索引保证不重复授予。",
  },
  {
    name: "identity_legacy_email_placeholders",
    title: "历史邮箱占位标记",
    domain: "identity",
    purpose:
      "保存历史共享邮箱的迁移标记，不是登录凭据、验证目的地或用户邮箱绑定。",
    fields: [
      "id",
      "user_id",
      "placeholder_email",
      "migration_source",
      "resolved_at",
    ],
    migration: "000001",
    relationshipNote:
      "user_id 由外键指向 users；未解决标记每个用户最多一条，不参与 accounts 登录和找回。",
  },
  {
    name: "identity_reserved_identifiers",
    title: "保留身份标识",
    domain: "identity",
    purpose: "声明不能被新注册、绑定或找回流程使用的规范化身份标识及其原因。",
    fields: [
      "identifier_type",
      "identifier_normalized",
      "reason",
      "created_at",
    ],
    migration: "000001",
    relationshipNote:
      "独立策略表；v0.12 首项用于阻止历史共享邮箱被作为个人邮箱重新注册。",
  },
  {
    name: "identity_email_challenges",
    title: "邮箱验证挑战",
    domain: "identity",
    purpose:
      "保存验证码的用途、HMAC 重建元数据、尝试次数和一次性 Ticket 摘要；不保存验证码或原始 Ticket。",
    fields: [
      "id",
      "public_id",
      "purpose",
      "account_id",
      "ticket_digest",
      "expires_at",
    ],
    migration: "000001",
    relationshipNote:
      "account_id 可空外键指向 accounts；Outbox 只保存 challenge_id，邮件正文、验证码和 Secret 不进入该表以外的日志或队列。",
  },
  {
    name: "identity_challenge_rate_limits",
    title: "验证请求限流窗口",
    domain: "identity",
    purpose:
      "按规范化邮箱或 IP 的 HMAC 摘要保存滑动窗口请求计数，跨进程保持一致。",
    fields: [
      "scope",
      "subject_digest",
      "window_started_at",
      "request_count",
      "updated_at",
    ],
    migration: "000001",
    relationshipNote:
      "subject_digest 不是原始邮箱或 IP；通过事务级锁与 Challenge 创建在同一事务内更新，没有业务外键。",
  },
  {
    name: "identity_challenge_policies",
    title: "验证码频率策略",
    domain: "identity",
    purpose: "保存不可关闭、可由管理员热更新的邮箱与 IP 滑动窗口和次数上限。",
    fields: [
      "id",
      "email_window_minutes",
      "email_max_requests",
      "ip_window_minutes",
      "ip_max_requests",
      "version",
    ],
    migration: "000001",
    relationshipNote:
      "updated_by 可空外键指向 users；策略更新使用版本检查、required audit 和非敏感 Outbox 事件。",
  },
  {
    name: "identity_account_recovery_cases",
    title: "管理员辅助恢复 Case",
    domain: "identity",
    purpose:
      "记录经过线下核验后发起的受控恢复流程；不保存密码、验证码、Ticket 或线下证明原文。",
    fields: [
      "id",
      "public_id",
      "user_id",
      "account_id",
      "challenge_id",
      "status",
      "expires_at",
    ],
    migration: "000001",
    relationshipNote:
      "关联用户、原账号、邮件 Challenge 和可选创建人；管理端仅显示脱敏目标邮箱，证明材料只保留非敏感编号。",
  },
  {
    name: "sessions",
    title: "刷新会话",
    domain: "identity",
    purpose:
      "保存不透明 Refresh Token 的摘要、设备、轮换家族、撤销状态与服务端 MFA 认证强度，不保存原始凭据。",
    fields: [
      "id",
      "user_id",
      "refresh_token_digest",
      "token_family_id",
      "authentication_strength",
      "mfa_authenticated_at",
      "revoked_at",
      "expires_at",
    ],
    migration: "000001",
    relationshipNote:
      "一个用户可在多个设备保持会话；user_id 由外键保护，密码恢复、邮箱绑定、管理员暂停或 MFA 关闭会撤销对应会话。",
  },
  {
    name: "identity_mfa_totp_methods",
    title: "TOTP 认证器",
    domain: "identity",
    purpose:
      "保存用户认证器的加密信封、状态和最近接受时间步；不保存明文 TOTP Secret、二维码或手工密钥。",
    fields: [
      "id",
      "user_id",
      "status",
      "key_id",
      "nonce",
      "ciphertext",
      "last_accepted_step",
      "enrollment_expires_at",
    ],
    migration: "000001",
    relationshipNote:
      "user_id 由外键指向 users；每个用户最多一个 active 和一个 pending 认证器，重放保护依赖 last_accepted_step。",
  },
  {
    name: "identity_mfa_tickets",
    title: "MFA 登录 Ticket",
    domain: "identity",
    purpose:
      "保存密码成功后的短期单用途 MFA Ticket 摘要、用途、受众与失败次数；不保存原始 Ticket。",
    fields: [
      "id",
      "user_id",
      "audience",
      "purpose",
      "ticket_digest",
      "expires_at",
      "consumed_at",
      "attempts",
    ],
    migration: "000001",
    relationshipNote:
      "user_id 由外键指向 users；digest 全局唯一，消费和失败次数在事务中更新，不能用作长期会话。",
  },
  {
    name: "identity_mfa_recovery_codes",
    title: "MFA 恢复码摘要",
    domain: "identity",
    purpose:
      "保存一次性恢复码的不可逆摘要和使用时间；页面只在生成时显示原始恢复码一次。",
    fields: [
      "id",
      "user_id",
      "method_id",
      "code_digest",
      "used_at",
      "created_at",
    ],
    migration: "000001",
    relationshipNote:
      "user_id 与 method_id 分别由外键指向 users 和 identity_mfa_totp_methods；一条摘要只能消费一次。",
  },
  {
    name: "identity_mfa_policies",
    title: "管理员 MFA 策略",
    domain: "identity",
    purpose:
      "保存管理员 MFA 的 off、注册宽限期或 required 策略、版本和更新人；不保存个人认证器材料。",
    fields: [
      "id",
      "mode",
      "grace_ends_at",
      "version",
      "updated_by",
      "updated_at",
    ],
    migration: "000001",
    relationshipNote:
      "固定 admin 策略行；updated_by 可空外键指向 users，策略更新使用版本检查和 required audit。",
  },
  {
    name: "roles",
    title: "角色",
    domain: "identity",
    purpose:
      "定义 admin、moderator、member、guest 等系统角色；member 是有效用户的隐式基础角色。",
    fields: ["facts_version", "id", "name", "is_system"],
    migration: "000001 / 000021",
    relationshipNote:
      "user_roles 保存用户额外角色；role_permissions 绑定唯一权威 Permission Code 目录。",
  },
  {
    name: "user_roles",
    title: "用户角色",
    domain: "identity",
    purpose:
      "用户与额外角色的关联；管理员使用 global 作用域，版主使用一个或多个 category 作用域。",
    fields: ["facts_version", "user_id", "role_id", "scope_type", "scope_id"],
    migration: "000001 / 000021",
    relationshipNote:
      "user_id 和 role_id 由外键保护；版主 scope_id 逻辑指向 categories.id，跨版块请求由后端拒绝。",
  },
  {
    name: "permission_definitions",
    title: "权限目录",
    domain: "identity",
    purpose:
      "定义稳定 Permission Code、风险等级、允许作用域和审计等级；不以 URL 或数字 ID 表达业务权限。",
    fields: ["facts_version", "id", "code", "domain", "resource", "action", "risk_level"],
    migration: "000001 / 000021",
    relationshipNote:
      "由 role_permissions 和 route_permission_bindings 关联；旧 resource/action permissions 表已在 v1 基线中删除。",
  },
  {
    name: "role_permissions",
    title: "角色权限绑定",
    domain: "identity",
    purpose: "将角色与 v0.10 权限目录多对多关联，支持软删除的历史保留。",
    fields: ["facts_version", "id", "role_id", "permission_id", "created_by", "deleted_at"],
    migration: "000001 / 000021",
    relationshipNote:
      "role_id 和 permission_id 都有外键；系统角色矩阵由服务端保护。",
  },
  {
    name: "route_operations",
    title: "路由操作目录",
    domain: "identity",
    purpose: "记录 API 的稳定操作 ID、模块所有者、HTTP 方法、路径与兼容别名。",
    fields: ["id", "operation_code", "module_owner", "method", "path_template"],
    migration: "000001",
    relationshipNote:
      "启动时从 Route Registry 同步；一个操作可绑定一个或多个权限定义。",
  },
  {
    name: "route_permission_bindings",
    title: "路由权限绑定",
    domain: "identity",
    purpose: "连接路由操作和权限定义，避免以路径字符串直接充当权限。",
    fields: ["id", "route_operation_id", "permission_id", "deleted_at"],
    migration: "000001",
    relationshipNote: "两端均有外键；最终资源范围仍由 Service 从真实数据验证。",
  },
  {
    name: "authorization_audits",
    title: "授权记录",
    domain: "identity",
    purpose: "保存带主体域的授权判定、角色调整与作用域变更审计证据。",
    fields: [
      "actor_kind",
      "actor_id",
      "permission_code",
      "operation_code",
      "scope_type",
      "outcome",
    ],
    migration: "000001 / 000004",
    relationshipNote:
      "actor_kind + actor_id 标识审计主体；仅 user 主体的 actor_id 与 users.id 有逻辑关联，不是通用外键。历史无主体记录为 legacy_unknown；不保存 Session、Token、JWT 私钥或 Secret。",
  },
  {
    name: "platform_outbox",
    title: "持久事件队列",
    domain: "system",
    purpose: "可靠命令提交后的事务性事件源，Worker 以 lease 领取并处理。",
    fields: [
      "id",
      "event_type",
      "schema_version",
      "status",
      "attempts",
      "lease_generation",
    ],
    migration: "000001",
    relationshipNote:
      "命令审计、消费凭证和投递尝试通过 event_id 关联；payload 不得保存 Token、Secret 或密码。",
  },
  {
    name: "outbox_consumer_receipts",
    title: "事件消费凭证",
    domain: "system",
    purpose:
      "保存指定消费者已成功确认的事件，缩小 Worker 崩溃后的重复副作用窗口。",
    fields: ["consumer_name", "event_id", "attempt", "delivered_at"],
    migration: "000001",
    relationshipNote:
      "event_id 由外键指向 platform_outbox；外部 HTTP 仍是至少一次语义。",
  },
  {
    name: "platform_outbox_attempts",
    title: "事件消费尝试",
    domain: "system",
    purpose:
      "记录每个 Worker 消费尝试、lease generation、消费者结果和系统最终化证据，供 dead-letter 重放审查。",
    fields: ["event_id", "consumer_name", "worker_id", "attempt", "status"],
    migration: "000001",
    relationshipNote:
      "event_id 由外键指向 platform_outbox；system:outbox-finalize 可记录 failed 状态，但不复制业务 payload。",
  },
  {
    name: "platform_command_audits",
    title: "可靠命令审计",
    domain: "system",
    purpose: "关联 command、操作者、权限、资源、请求和持久事件的最小审计封套。",
    fields: [
      "command_id",
      "command_code",
      "permission_code",
      "event_id",
      "created_at",
    ],
    migration: "000001",
    relationshipNote:
      "event_id 可空外键指向 platform_outbox；业务写入、required audit 和事件在同一事务内提交。",
  },
  {
    name: "platform_worker_leases",
    title: "Worker 心跳",
    domain: "system",
    purpose: "显示可靠 Worker 的最近心跳，用于识别积压和处理器不可用。",
    fields: ["worker_id", "last_heartbeat_at", "updated_at"],
    migration: "000001",
    relationshipNote: "独立运行状态表，不保存用户或事件 payload。",
  },
  {
    name: "platform_operation_runs",
    title: "可恢复操作",
    domain: "system",
    purpose:
      "保存插件包和资源应用等跨文件系统工作流的 intent、结果和补偿失败证据。",
    fields: ["kind", "subject_type", "subject_id", "status", "idempotency_key"],
    migration: "000001",
    relationshipNote:
      "不把文件替换、进程或网络调用伪装成数据库事务；失败状态可供管理员检查。",
  },
  {
    name: "platform_compatibility_usage",
    title: "兼容路径遥测",
    domain: "system",
    purpose:
      "统计遗留资源目录、Manifest 或兼容入口的实际使用量，为删除决策提供证据。",
    fields: [
      "usage_key",
      "usage_kind",
      "first_seen",
      "last_seen",
      "usage_count",
    ],
    migration: "000001",
    relationshipNote:
      "只保存兼容路径摘要，不保存用户 Token、请求正文或 Secret。",
  },
  {
    name: "platform_retention_runs",
    title: "保留策略预演",
    domain: "system",
    purpose: "记录受控 dry-run 的目标、截止时间和候选数量；v0.11 不执行删除。",
    fields: ["target", "before_at", "eligible_rows", "mode", "status"],
    migration: "000001",
    relationshipNote:
      "当前只允许 dry-run，正式清理由后续经审批的分批任务实现。",
  },
  {
    name: "categories",
    title: "版块",
    domain: "community",
    purpose:
      "社区内容分区；支持根级 group、board、默认标签和可审计的归档状态。",
    fields: [
      "id",
      "parent_id",
      "node_kind",
      "lifecycle_status",
      "version",
      "color",
      "default_tags",
    ],
    migration: "000001",
    relationshipNote:
      "group 只位于根级，board 只能挂到活动 group；parent_id、threads.category_id 和 user_space_contents.category_id 由约束或外键保护。",
  },
  {
    name: "category_thread_type_policies",
    title: "板块帖子类型策略",
    domain: "community",
    purpose:
      "限定一个 board 可以新建的固定结构化帖子类型；策略只影响新建，不删除或隐藏已有内容。",
    fields: ["category_id", "thread_type", "enabled", "updated_at"],
    migration: "000001",
    relationshipNote:
      "category_id 由外键指向 board；数据库触发器拒绝 group、已删除或不存在的板块策略。",
  },
  {
    name: "threads",
    title: "主题 / 文章入口",
    domain: "community",
    purpose:
      "普通帖子和富文本文章共用的顶层内容实体；thread_type 表达业务类型，v0.10 三维状态决定可见性。",
    fields: [
      "id",
      "author_id",
      "category_id",
      "thread_type",
      "status",
      "publication_status",
      "moderation_status",
      "deletion_status",
      "facts_version",
      "moderation_actor_kind",
      "moderation_actor_id",
    ],
    migration: "000001 / 000016 / 000018",
    relationshipNote:
      "作者和版块由外键保护，并关联回复、内容修订、审核记录、个人空间兼容投影和富文本正文。facts_version 由数据库序列与触发器维护，覆盖 owner、版块、可见性、正文/修订及治理事实变更；浏览/回复等计数不推进该版本，公开详情返回前按版本复核当前快照。 主体域与 opaque actor ID 为逻辑关联，保留旧用户字段/外键与原历史；同数值 User/Admin ID 不合并，Admin 不写旧用户 BIGINT。NULL及旧文本无法证明域时保留 legacy_unknown；回滚遇到不可无损表达的主体证据拒绝。",
  },
  {
    name: "mutual_aid_details",
    title: "校园互助详情",
    domain: "community",
    purpose:
      "互助帖的类型、业务状态、截止时间、位置范围和联系约定；不保存身份、支付或完整住宿敏感信息。",
    fields: [
      "thread_id",
      "aid_type",
      "aid_status",
      "deadline",
      "location_scope",
      "contact_mode",
      "version",
      "created_by",
    ],
    migration: "000001",
    relationshipNote:
      "thread_id 一对一关联 mutual_aid 类型主题，created_by 必须匹配主题作者；业务状态不改变 Community 的发布、审核或回收站状态。",
  },
  {
    name: "secondhand_details",
    title: "校园二手详情",
    domain: "community",
    purpose:
      "二手帖的分价金额、CNY 币种、物品成色、交付方式、交易进度和位置范围；不保存支付、订单或仲裁数据。",
    fields: [
      "thread_id",
      "price_minor",
      "currency",
      "item_condition",
      "trade_method",
      "trade_status",
      "location_scope",
      "version",
      "created_by",
    ],
    migration: "000001",
    relationshipNote:
      "thread_id 一对一关联 secondhand 类型主题，created_by 必须匹配主题作者；交易业务状态不改变 Community 的发布、审核或回收站状态。",
  },
  {
    name: "content_revisions",
    title: "内容修订",
    domain: "community",
    purpose: "保存内容状态转换时的标题、正文、格式、标签和版本快照。",
    fields: [
      "id",
      "thread_id",
      "version",
      "content_format",
      "action",
      "created_by",
      "created_actor_kind",
      "created_actor_id",
    ],
    migration: "000001 / 000018",
    relationshipNote:
      "thread_id 与 threads 关联；同一主题的 version 唯一。 主体域与 opaque actor ID 为逻辑关联，保留旧用户字段/外键与原历史；同数值 User/Admin ID 不合并，Admin 不写旧用户 BIGINT。NULL及旧文本无法证明域时保留 legacy_unknown；回滚遇到不可无损表达的主体证据拒绝。",
  },
  {
    name: "content_moderation_cases",
    title: "内容审核案例",
    domain: "community",
    purpose: "保存下架、整改和审核流程的案例状态、原因与处理人。",
    fields: [
      "id",
      "thread_id",
      "status",
      "reason",
      "opened_by",
      "resolved_by",
      "opened_actor_kind",
      "opened_actor_id",
      "resolved_actor_kind",
      "resolved_actor_id",
    ],
    migration: "000001 / 000018",
    relationshipNote:
      "thread_id 指向内容事实；开放案例与审核动作按时间关联。 主体域与 opaque actor ID 为逻辑关联，保留旧用户字段/外键与原历史；同数值 User/Admin ID 不合并，Admin 不写旧用户 BIGINT。NULL及旧文本无法证明域时保留 legacy_unknown；回滚遇到不可无损表达的主体证据拒绝。",
  },
  {
    name: "content_moderation_actions",
    title: "内容治理动作",
    domain: "community",
    purpose: "保存下架、重提、审核、恢复、回收站和永久清除的前后状态证据。",
    fields: [
      "id",
      "case_id",
      "thread_id",
      "action",
      "actor_id",
      "before_state",
      "after_state",
      "actor_kind",
      "actor_ref_id",
    ],
    migration: "000001 / 000018",
    relationshipNote:
      "case_id 可为空；thread_id 是治理资源的稳定归属。 主体域与 opaque actor ID 为逻辑关联，保留旧用户字段/外键与原历史；同数值 User/Admin ID 不合并，Admin 不写旧用户 BIGINT。NULL及旧文本无法证明域时保留 legacy_unknown；回滚遇到不可无损表达的主体证据拒绝。",
  },
  {
    name: "posts",
    title: "回复",
    domain: "community",
    purpose: "主题下的回复，可通过 parent_id 形成引用/嵌套关系。",
    fields: [
      "id",
      "thread_id",
      "author_id",
      "parent_id",
      "parent_floor_number",
      "floor_number",
      "facts_version",
      "deleted_actor_kind",
      "deleted_actor_id",
    ],
    migration: "000001 / 000019",
    relationshipNote:
      "thread_id、author_id 和 parent_id 由外键保护；parent_floor_number 是创建时快照，父回复删除后引用楼层仍稳定。 facts_version由非循环序列/触发器维护完整回复授权及内容事实，计数不推进；明确删除actor域/opaque ID为逻辑关系，旧历史未验证主体记legacy_unknown，存在typed删除历史拒绝有损回滚。",
  },
  {
    name: "tags",
    title: "标签字典",
    domain: "community",
    purpose: "保留可管理标签元数据；主题当前也以 tags 数组保存标签快照。",
    fields: ["id", "name", "slug", "thread_count"],
    migration: "000001",
    relationshipNote: "当前没有 thread_tags 关联表，主题标签以数组字段为主。",
  },
  {
    name: "likes",
    title: "点赞",
    domain: "community",
    purpose: "记录用户对主题或回复的点赞。",
    fields: ["user_id", "target_type", "target_id"],
    migration: "000001",
    relationshipNote:
      "target_type + target_id 是多态关联，可指向 threads 或 posts。",
  },
  {
    name: "notifications",
    title: "站内通知",
    domain: "community",
    purpose: "保存通知内容、已读状态和跳转地址。",
    fields: ["user_id", "type", "is_read"],
    migration: "000001",
    relationshipNote: "按 user_id 投递给一个用户。",
  },
  {
    name: "audit_logs",
    title: "操作审计",
    domain: "community",
    purpose: "记录操作人、资源、前后数据和 trace id。",
    fields: ["actor_id", "action", "resource", "resource_id"],
    migration: "000001",
    relationshipNote: "actor_id 逻辑指向用户；resource 为多态业务资源。",
  },
  {
    name: "configurations",
    title: "系统配置",
    domain: "community",
    purpose: "保存分组配置及其更新人。",
    fields: ["key", "value", "category", "updated_by"],
    migration: "000001",
    relationshipNote: "updated_by 记录逻辑上的用户归属。",
  },
  {
    name: "api_keys",
    title: "API Key",
    domain: "plugin",
    purpose: "独立管理用户或插件使用的 API Key。",
    fields: ["key", "user_id", "plugin_name", "permissions"],
    migration: "000001",
    relationshipNote: "可关联用户或插件名称，两者属于可选逻辑归属。",
  },
  {
    name: "plugins",
    title: "插件元数据",
    domain: "plugin",
    purpose: "保存插件 manifest、三轴运行状态、配置、checksum 和 UI revision。",
    fields: [
      "name",
      "runtime",
      "status",
      "backend_state",
      "frontend_state",
      "health_state",
      "ui_revision",
      "manifest",
      "config",
    ],
    migration: "000001",
    relationshipNote:
      "通过 plugin_name 与插件权限、日志和 API Key 形成名称关联。",
  },
  {
    name: "plugin_publishers",
    title: "插件发布者身份",
    domain: "plugin",
    purpose: "保存发布者稳定标识、信任状态、签名密钥引用和扩展元数据。",
    fields: ["id", "slug", "trust_status", "signing_key_id", "metadata"],
    migration: "000001",
    relationshipNote:
      "plugins.publisher_id 通过外键指向本表；created_by 可追溯到 users。",
  },
  {
    name: "plugin_versions",
    title: "不可变插件版本",
    domain: "plugin",
    purpose:
      "按插件保存包摘要、Manifest、API 版本、权限指纹和生命周期；000005 固定版本身份，000006 以首次激活时间封存发布状态并在退役时撤销短期委托。",
    fields: [
      "plugin_id",
      "version",
      "package_digest",
      "signature_state",
      "permission_fingerprint",
      "manifest",
      "lifecycle_status",
      "activated_at",
    ],
    migration: "000001 / 000005 / 000006",
    relationshipNote:
      "plugin_id 外键指向 plugins；一个插件最多一个 active 版本，生命周期切换保留版本 ID。",
  },
  {
    name: "plugin_capability_declarations",
    title: "插件能力声明",
    domain: "plugin",
    purpose:
      "逐版本声明能力用途、风险、是否必需、资源范围和数据分级；000005 阻止原地改写，000006 阻止已发布版本的声明集合增删。",
    fields: [
      "plugin_version_id",
      "capability_code",
      "purpose",
      "risk_level",
      "resource_scope",
    ],
    migration: "000001 / 000005 / 000006",
    relationshipNote:
      "版本与能力代码联合唯一，是管理员授权和用户同意的共同事实来源；仅未曾激活的 staged 版本可增删声明，删除父版本时仍可级联清理。",
  },
  {
    name: "plugin_admin_grants",
    title: "管理员平台授权",
    domain: "plugin",
    purpose: "记录管理员对某版本能力的批准、拒绝或撤销、作用域、版本与原因。",
    fields: [
      "plugin_version_id",
      "capability_code",
      "status",
      "granted_scope",
      "policy_revision",
    ],
    migration: "000001",
    relationshipNote:
      "联合外键指向能力声明；每项能力只允许一条未 supersede 的当前决策。",
  },
  {
    name: "plugin_user_consents",
    title: "用户数据同意",
    domain: "plugin",
    purpose: "记录用户对具体插件版本和能力的同意状态、用途摘要、作用域与撤销。",
    fields: [
      "user_id",
      "plugin_version_id",
      "capability_code",
      "status",
      "purpose_hash",
    ],
    migration: "000001",
    relationshipNote:
      "用户同意不能扩大管理员 Grant；用途变化通过 purpose_hash 触发重新确认。",
  },
  {
    name: "plugin_delegations",
    title: "短期委托凭证",
    domain: "plugin",
    purpose:
      "只保存委托 Token 摘要、能力范围、资源范围、有效期和撤销状态；000006 在版本退役时永久撤销该版本未失效委托。",
    fields: [
      "plugin_version_id",
      "subject_user_id",
      "token_digest",
      "granted_capabilities",
      "expires_at",
    ],
    migration: "000001 / 000006",
    relationshipNote:
      "不保存明文 Token；权限不得超过管理员 Grant 与用户 Consent 的交集。",
  },
  {
    name: "plugin_secret_values",
    title: "插件密文 Secret",
    domain: "plugin",
    purpose: "保存由宿主管理的密文、nonce、密钥版本和轮换状态，禁止明文落库。",
    fields: [
      "plugin_id",
      "owner_user_id",
      "secret_name",
      "key_version",
      "ciphertext",
      "nonce",
    ],
    migration: "000001",
    relationshipNote:
      "支持系统级和用户级 Secret；active 名称使用 NULLS NOT DISTINCT 唯一索引。",
  },
  {
    name: "plugin_configurations",
    title: "插件 v5 受管配置",
    domain: "plugin",
    purpose:
      "按不可变插件版本与系统/用户作用域保存有限普通配置和独立 opaque Secret 引用；revision 支持事务比较更新，配置定义来自版本 Manifest。",
    fields: [
      "plugin_version_id",
      "owner_user_id",
      "definition_version",
      "revision",
      "values",
      "secret_refs",
    ],
    migration: "000007",
    relationshipNote:
      "plugin_version_id 外键指向 plugin_versions，owner_user_id 可选外键指向 users；NULLS NOT DISTINCT 限定每版本/owner 一份当前配置。",
  },
  {
    name: "plugin_authorization_decisions",
    title: "插件授权判定证据",
    domain: "plugin",
    purpose:
      "追加保存每次三层授权判定所依据的 Grant、Consent、Delegation 和拒绝原因。",
    fields: [
      "request_id",
      "plugin_version_id",
      "user_id",
      "capability_code",
      "outcome",
      "policy_revision",
    ],
    migration: "000001",
    relationshipNote:
      "request_id 全局唯一；高风险拒绝与错误可按插件、用户和时间检索。",
  },
  {
    name: "builtin_feature_states",
    title: "内置功能状态",
    domain: "system",
    purpose:
      "保存 Personal Space、RichText、Schedule 和 Appearance 的期望/生效启停状态和权威功能配置；不属于可卸载外部插件。",
    fields: [
      "feature_id",
      "desired_enabled",
      "effective_enabled",
      "pending_restart",
      "config",
      "updated_at",
    ],
    migration: "000001",
    relationshipNote:
      "feature_id 对应 Built-in Feature Registry 的稳定 ID；旧插件状态和配置仅在首次迁移时作为兼容来源。",
  },
  {
    name: "plugin_permissions",
    title: "插件权限",
    domain: "plugin",
    purpose: "保存插件声明或同步后的 Host API 权限。",
    fields: ["plugin_name", "permission_type", "permission_value"],
    migration: "000001",
    relationshipNote: "plugin_name 逻辑指向 plugins.name。",
  },
  {
    name: "plugin_logs",
    title: "插件日志",
    domain: "plugin",
    purpose: "保存插件运行、事件和 Host API 日志。",
    fields: ["plugin_name", "level", "event_type", "trace_id"],
    migration: "000001",
    relationshipNote: "plugin_name 逻辑指向 plugins.name。",
  },
  {
    name: "plugin_records",
    title: "受管插件记录",
    domain: "plugin",
    purpose:
      "Host 托管的 v2 插件结构化记录，按插件、所有者和 collection 隔离。",
    fields: [
      "plugin_name",
      "owner_type",
      "owner_id",
      "collection",
      "record_key",
      "version",
    ],
    migration: "000001",
    relationshipNote:
      "plugin_name 逻辑指向 plugins.name；owner_id 由 Host 注入，system 或 user 所有者均不接受插件伪造。",
  },
  {
    name: "plugin_file_metadata",
    title: "插件用户文件元数据",
    domain: "plugin",
    purpose: "记录用户插件附件的受控文件 ID、类型、配额计数和保留策略。",
    fields: [
      "plugin_name",
      "owner_id",
      "storage_key",
      "size_bytes",
      "retention",
    ],
    migration: "000001",
    relationshipNote:
      "plugin_name 和 owner_id 是逻辑归属；实际文件位于个人空间 plugins 子目录。",
  },
  {
    name: "plugin_user_grants",
    title: "插件用户授权",
    domain: "plugin",
    purpose: "保存用户对 v2 插件个人数据能力的精确版本化授权或撤销状态。",
    fields: ["plugin_name", "user_id", "version", "permissions", "status"],
    migration: "000001",
    relationshipNote:
      "plugin_name 和 user_id 是逻辑关系；每次 Gateway 调用均重新核验。",
  },
  {
    name: "plugin_catalog_entries",
    title: "本地插件目录",
    domain: "plugin",
    purpose:
      "保存已安装 v2 外部插件在本地目录中的可见性、风险摘要、普通用户说明和权限信息。",
    fields: [
      "plugin_name",
      "version",
      "visibility",
      "package_checksum",
      "user_permissions",
      "experience",
    ],
    migration: "000001",
    relationshipNote:
      "plugin_name 逻辑指向 plugins.name；目录下架不卸载插件或删除用户数据。",
  },
  {
    name: "plugin_install_requests",
    title: "可信市场插件申请",
    domain: "plugin",
    purpose:
      "保存用户从已启用、证书钉扎的市场解析出的插件 ID、版本和链接快照，以及管理员审核结果；批准不会自动下载、安装或启动插件。",
    fields: [
      "plugin_name",
      "market_source_id",
      "market_plugin_id",
      "market_version",
      "user_id",
      "status",
      "reviewed_by",
    ],
    migration: "000001 / 000003",
    relationshipNote:
      "market_source_id 是受 FK 保护的白名单来源；plugin_name、user_id 和 reviewed_by 为逻辑关系。保存的是签名目录的申请快照，不是可执行包。",
  },
  {
    name: "plugin_market_sources",
    title: "可信插件市场白名单",
    domain: "plugin",
    purpose:
      "保存管理员配置的 HTTPS 插件市场目录和 Ed25519 验签公钥。只有 enabled 来源可被用户检索和申请；公钥是证书而不是 Secret。",
    fields: [
      "id",
      "display_name",
      "catalog_url",
      "public_key",
      "status",
      "created_by",
      "updated_by",
    ],
    migration: "000003",
    relationshipNote:
      "id 通过外键被 plugin_install_requests.market_source_id 引用；有申请记录时禁止删除，改用 disabled 保留审计证据。",
  },
  {
    name: "plugin_releases",
    title: "插件发布记录",
    domain: "plugin",
    purpose: "保存本地包版本、摘要、签名状态、通道和发布状态的治理记录。",
    fields: [
      "plugin_name",
      "version",
      "checksum",
      "signature_state",
      "rollout_state",
    ],
    migration: "000001",
    relationshipNote:
      "plugin_name 逻辑指向 plugins.name；verified 状态只能来自实际包签名校验。",
  },
  {
    name: "plugin_market_audits",
    title: "插件市场审计",
    domain: "plugin",
    purpose: "记录目录、授权、数据删除和发布治理动作的结果与最小元数据。",
    fields: ["plugin_name", "actor_id", "action", "outcome", "created_at"],
    migration: "000001",
    relationshipNote:
      "plugin_name 和 actor_id 为逻辑关系；审计不会保存用户文件正文或 Secret。",
  },
  {
    name: "ai_call_logs",
    title: "AI 调用日志",
    domain: "integration",
    purpose: "记录模型提供方、用量、耗时和失败原因。",
    fields: ["provider", "model", "source", "status"],
    migration: "000001",
    relationshipNote: "按调用来源记录，不强制绑定用户或帖子。",
  },
  {
    name: "user_spaces",
    title: "个人主页",
    domain: "space",
    purpose: "保存用户公开主页、同步设置、样式和禁用状态。",
    fields: [
      "user_id",
      "facts_version",
      "visibility",
      "style_name",
      "sync_enabled",
      "disabled_actor_kind",
      "disabled_actor_id",
    ],
    migration: "000001 / 000018 / 000023",
    relationshipNote:
      "一个用户最多一份个人主页配置；user_id 由外键保护。完整主页/样式/启停元数据推进非复用事实版本；仅同步时间/错误与updated_at不推进。actual row/owner admission锁供命令使用；回滚保留原记录和分配高水位。 主体域与 opaque actor ID 为逻辑关联，保留旧用户字段/外键与原历史；同数值 User/Admin ID 不合并，Admin 不写旧用户 BIGINT。NULL及旧文本无法证明域时保留 legacy_unknown；回滚遇到不可无损表达的主体证据拒绝。",
  },
  {
    name: "user_storage_quotas",
    title: "用户空间配额授权",
    domain: "space",
    purpose:
      "只保存管理员对单个用户授予的 User Storage 配额覆盖；没有记录时使用系统默认 50 MB。",
    fields: [
      "user_id",
      "quota_bytes",
      "updated_by",
      "updated_at",
      "updated_actor_kind",
      "updated_actor_id",
      "facts_version",
    ],
    migration: "000001 / 000018 / 000024",
    relationshipNote:
      "user_id 是主键并外键指向 users；updated_by 仅保留旧 User 外键，独立 Admin 写入 typed actor，旧列保持 NULL。完整行变化/ABA/删除重插推进非复用事实版本；quota owner admission 和实际行锁保证配额命令与字节预留串行，down保留全部配额、主体域和分配高水位。 主体域与 opaque actor ID 为逻辑关联，保留旧用户字段/外键与原历史；同数值 User/Admin ID 不合并，Admin 不写旧用户 BIGINT。NULL及旧文本无法证明域时保留 legacy_unknown；回滚遇到不可无损表达的主体证据拒绝。",
  },
  {
    name: "academic_terms",
    title: "学期目录",
    domain: "space",
    purpose:
      "保存由管理员治理的春/秋学期、第一周、开放状态、默认项与乐观锁版本；不是用户课表正文。",
    fields: [
      "id",
      "year",
      "semester",
      "first_week_start",
      "status",
      "is_default",
      "version",
      "created_by",
      "updated_by",
    ],
    migration: "000001",
    relationshipNote:
      "year + semester 全局唯一；仅 open 学期可为默认；created_by 与 updated_by 是可空外键，关闭状态保留 closed_at 证据。",
  },
  {
    name: "user_storage_accounts",
    title: "对象存储账户账本",
    domain: "space",
    purpose:
      "保存用户对象存储的已用字节、预留字节与版本，避免并发写入绕过个人空间配额。",
    fields: [
      "user_id",
      "used_bytes",
      "reserved_bytes",
      "version",
      "updated_at",
    ],
    migration: "000001",
    relationshipNote:
      "每个用户至多一行；仅 User Storage Object Core 在事务内更新。",
  },
  {
    name: "storage_objects",
    title: "私有存储对象",
    domain: "space",
    purpose:
      "登记所有者、用途、大小、hash、状态与乐观锁；不向业务层暴露 provider key 或宿主路径。",
    fields: [
      "id",
      "owner_user_id",
      "namespace",
      "purpose",
      "size_bytes",
      "sha256",
      "status",
      "version",
    ],
    migration: "000001",
    relationshipNote:
      "owner_user_id 外键保护；provider + storage_key 唯一，ready 对象必须有完整 payload。",
  },
  {
    name: "user_storage_reservations",
    title: "对象写入预留",
    domain: "space",
    purpose:
      "记录 pending 对象的容量预留、有效期和最终状态，用于故障对账而非公开文件索引。",
    fields: [
      "id",
      "user_id",
      "object_id",
      "reserved_bytes",
      "status",
      "expires_at",
    ],
    migration: "000001",
    relationshipNote:
      "每个对象至多一个 Reservation；过期或异常状态由显式对账任务处理。",
  },
  {
    name: "user_schedule_terms",
    title: "用户课表学期引用",
    domain: "space",
    purpose:
      "登记用户/受管学期、最近成功的不可变课表对象和复制后的第一周，保护 AcademicTerm 不能在已有课表数据后被删除。",
    fields: [
      "user_id",
      "academic_term_id",
      "current_object_id",
      "first_week_start",
      "version",
    ],
    migration: "000001",
    relationshipNote:
      "(user_id, academic_term_id) 联合主键；current_object_id 只指向成功登记的私有对象，旧 JSON 保持兼容读取。",
  },
  {
    name: "user_schedule_preferences",
    title: "用户课表查看偏好",
    domain: "space",
    purpose:
      "保存用户当前查看的受管学期；历史 index.json 采用后仅写入此受限引用。",
    fields: ["user_id", "academic_term_id", "updated_at"],
    migration: "000001",
    relationshipNote:
      "每用户一行；academic_term_id 受 RESTRICT 外键保护，不能指向任意 JSON 或文件路径。",
  },
  {
    name: "personal_documents",
    title: "私有个人文档",
    domain: "space",
    purpose:
      "保存文档元数据、当前不可变版本指针、回收站状态与乐观锁，不保存正文或宿主文件路径。",
    fields: [
      "id",
      "owner_user_id",
      "name",
      "document_type",
      "current_version_id",
      "status",
      "version",
    ],
    migration: "000001",
    relationshipNote:
      "用户只能访问自己的文档；回收站是软状态，历史对象和版本不会自动删除。",
  },
  {
    name: "personal_document_versions",
    title: "个人文档不可变版本",
    domain: "space",
    purpose:
      "每次保存或恢复都追加一条版本，引用私有 storage object 并保留 hash、大小和来源类型。",
    fields: [
      "id",
      "document_id",
      "version_number",
      "source_object_id",
      "source_type",
      "sha256",
      "restored_from_version_id",
    ],
    migration: "000001",
    relationshipNote:
      "(document_id, version_number) 唯一；恢复历史版本会新建版本而不回写旧行。",
  },
  {
    name: "personal_document_previews",
    title: "个人文档预览任务",
    domain: "space",
    purpose:
      "预留隔离 Converter 的异步预览状态与输出对象引用；v0.14-dev 默认不启用 DOCX/PDF Converter。",
    fields: [
      "id",
      "document_version_id",
      "preview_object_id",
      "status",
      "error_code",
      "attempts",
    ],
    migration: "000001",
    relationshipNote: "仅保存有界状态和错误类别，不保存文档内容或下载 Token。",
  },
  {
    name: "user_space_contents",
    title: "主页同步内容",
    domain: "space",
    purpose: "缓存同步到个人主页的主题摘要和展示信息。",
    fields: ["user_id", "thread_id", "category_id", "synced_at"],
    migration: "000001",
    relationshipNote:
      "用户、主题和版块均由外键保护；thread_id 在当前表中唯一。",
  },
  {
    name: "user_space_style_snapshots",
    title: "风格快照",
    domain: "space",
    purpose: "在应用风格前保存可回滚的个人主页样式状态。",
    fields: ["user_id", "facts_version", "snapshot_type", "style_name", "style_manifest"],
    migration: "000001 / 000023",
    relationshipNote: "按 user_id 保存历史快照，当前为逻辑关系；完整元数据含排序日期的变化和删除重插推进非复用事实版本。事务命令通过实际行锁及 owner admission 保护完整/空库存；down 保留原快照及分配高水位。",
  },
  {
    name: "richtext_article_contents",
    title: "富文本正文",
    domain: "space",
    purpose: "保存受控图文、JSON/封面/状态及非复用事实版本；原主体域历史保留，事务锁/CAS供治理及完整快照复核。",
    fields: [
      "thread_id",
      "facts_version",
      "created_by",
      "status",
      "content_html",
      "updated_actor_kind",
      "updated_actor_id",
    ],
    migration: "000001 / 000018 / 000020",
    relationshipNote:
      "thread_id、created_by 和 updated_by 由外键保护。 主体域与 opaque actor ID 为逻辑关联，保留旧用户字段/外键与原历史；同数值 User/Admin ID 不合并，Admin 不写旧用户 BIGINT。NULL及旧文本无法证明域时保留 legacy_unknown；回滚遇到不可无损表达的主体证据拒绝。",
  },
  {
    name: "richtext_article_assets",
    title: "富文本资源",
    domain: "space",
    purpose: "保存图片文件元数据，实际文件位于用户个人空间。",
    fields: ["thread_id", "article_content_id", "uploader_id", "file_url"],
    migration: "000001",
    relationshipNote: "主题、富文本正文和上传用户均由外键保护。",
  },
  {
    name: "user_assets",
    title: "用户附件资产",
    domain: "space",
    purpose:
      "为图文文章附件提供 owner、状态、大小和 Storage Object 的稳定业务身份；不保存宿主路径。",
    fields: [
      "facts_version",
      "id",
      "owner_user_id",
      "kind",
      "storage_object_id",
      "mime_type",
      "size_bytes",
      "status",
    ],
    migration: "000001 / 000022",
    relationshipNote:
      "一个 Asset 只引用一个 Storage Object；回收、隔离和删除状态由业务层立即参与访问判断。 完整事实版本覆盖owner/metadata/对象引用/状态/原生命周期version和日期；非循环共享序列保护ABA与重插，down保留原数据及高水位。",
  },
  {
    name: "asset_lifecycle_audits",
    title: "附件生命周期审计",
    domain: "system",
    purpose:
      "以追加记录保存回收、隔离、恢复与清除的低敏治理事实；不保存文件名、对象路径、正文或载荷。",
    fields: [
      "id",
      "asset_id",
      "actor_user_id",
      "actor_type",
      "action",
      "reason",
      "created_at",
      "actor_kind",
      "actor_ref_id",
    ],
    migration: "000001 / 000018",
    relationshipNote:
      "资产或操作者被删除时保留审计记录并将关联置空；仅管理端聚合查看，不作为文件浏览入口。 主体域与 opaque actor ID 为逻辑关联，保留旧用户字段/外键与原历史；同数值 User/Admin ID 不合并，Admin 不写旧用户 BIGINT。NULL及旧文本无法证明域时保留 legacy_unknown；回滚遇到不可无损表达的主体证据拒绝。",
  },
  {
    name: "richtext_article_attachments",
    title: "图文文章附件绑定",
    domain: "space",
    purpose:
      "把文章与附件资产显式绑定，并保存显示名称和稳定排序；附件不会写入 HTML 正文。",
    fields: [
      "facts_version",
      "id",
      "article_content_id",
      "asset_id",
      "display_name",
      "display_order",
    ],
    migration: "000001 / 000022",
    relationshipNote:
      "(article_content_id, asset_id) 与排序均唯一；删除文章只级联删除绑定，不静默删除用户资产。 完整事实版本覆盖实际文章/资产关系、名称、排序和日期；actual binding/asset行锁与空库存admission lock为命令数据前置，原外键、记录和序列高水位保留。",
  },
  {
    name: "plugin_ui_invocations",
    title: "插件界面短期调用上下文",
    domain: "plugin",
    purpose:
      "保存 PDF 预览的用户、上下文类型、文章附件、owner-only 资产或个人文档、Surface、展示方式和到期时间；不保存 JWT、路径或公开下载链接。",
    fields: [
      "id",
      "user_id",
      "surface_id",
      "context_kind",
      "article_content_id",
      "asset_id",
      "attachment_id",
      "personal_document_id",
      "expires_at",
    ],
    migration: "000001",
    relationshipNote:
      "article_attachment 必须同时绑定文章、Asset 和 Attachment；personal_asset 只绑定 owner 的 Asset；personal_document 只绑定 owner 的个人文档。每次内容读取仍回到对应访问策略；过期、撤销或停用后预览立即拒绝。",
  },
  {
    name: "webhook_endpoints",
    title: "Webhook 端点",
    domain: "integration",
    purpose: "保存外部订阅地址、签名密钥、事件和重试设置。",
    fields: [
      "name",
      "url",
      "events",
      "enabled",
      "max_concurrent",
      "rate_limit_per_minute",
    ],
    migration: "000001",
    relationshipNote:
      "一个端点可产生多条投递记录；生产默认拒绝私网和未复核重定向。",
  },
  {
    name: "webhook_deliveries",
    title: "Webhook 投递",
    domain: "integration",
    purpose: "记录投递状态、重试次数、响应状态和错误信息。",
    fields: [
      "endpoint_id",
      "event_type",
      "status",
      "attempts",
      "outbox_event_id",
      "delivery_key",
    ],
    migration: "000001",
    relationshipNote:
      "endpoint_id 和 outbox_event_id 由外键保护；delivery_key 约束同一端点和事件的记录更新。",
  },
  {
    name: "mcp_audit_logs",
    title: "MCP 调用审计",
    domain: "integration",
    purpose: "记录内部 MCP-like 工具调用、参数和结果。",
    fields: ["user_id", "tool", "arguments", "success"],
    migration: "000001",
    relationshipNote: "user_id 为调用主体标识，当前以字符串保存。",
  },
  {
    name: "message_bindings",
    title: "消息账号绑定",
    domain: "integration",
    purpose: "绑定 CampusOS 用户与外部平台账号。",
    fields: ["user_id", "platform", "external_user_id"],
    migration: "000001",
    relationshipNote: "user_id 为 CampusOS 用户标识，当前以字符串保存。",
  },
  {
    name: "message_logs",
    title: "消息日志",
    domain: "integration",
    purpose: "记录 local adapter 或未来外部适配器的消息方向和原始负载。",
    fields: ["platform", "conversation_id", "sender_id", "direction"],
    migration: "000001",
    relationshipNote: "按平台和会话索引，不直接强制关联用户。",
  },
];

const relations: Relation[] = [
  {id: "ai_model_profiles-ai_model_secrets", source: "ai_model_profiles", target: "ai_model_secrets", sourceCardinality: "1", targetCardinality: "N", label: "profile_id FK", domains: ["integration"]},
  {id: "ai_model_profiles-ai_model_bindings", source: "ai_model_profiles", target: "ai_model_bindings", sourceCardinality: "1", targetCardinality: "N", label: "profile_id FK", domains: ["integration"]},
  {id: "ai_model_profiles-ai_model_budgets", source: "ai_model_profiles", target: "ai_model_budgets", sourceCardinality: "1", targetCardinality: "N", label: "profile_id FK", domains: ["integration"]},
  {id: "ai_model_profiles-ai_model_runs", source: "ai_model_profiles", target: "ai_model_runs", sourceCardinality: "1", targetCardinality: "N", label: "profile_id FK", domains: ["integration"]},
  {id: "ai_model_runs-ai_model_run_events", source: "ai_model_runs", target: "ai_model_run_events", sourceCardinality: "1", targetCardinality: "N", label: "run_id FK", domains: ["integration"]},
 {id:"knowledge-collection-index-job",source:"knowledge_collections",target:"knowledge_index_jobs",sourceCardinality:"1",targetCardinality:"1",label:"逻辑集合执行任务（无FK，缺失时仍清理）",domains:["community"]},
 {id:"private-source-owner",source:"users",target:"knowledge_private_sources",sourceCardinality:"1",targetCardinality:"N",label:"私人选择owner外键",domains:["identity","community"]},
 {id:"private-source-task",source:"knowledge_private_sources",target:"knowledge_private_tasks",sourceCardinality:"1",targetCardinality:"1",label:"同意修订与级联任务",domains:["community"]},
 {id:"knowledge-rule-index-document",source:"knowledge_source_selections",target:"knowledge_index_documents",sourceCardinality:"1",targetCardinality:"N",label:"逻辑规则修订投影（无FK）",domains:["community"]},
 {id:"knowledge-job-index-document",source:"knowledge_index_jobs",target:"knowledge_index_documents",sourceCardinality:"1",targetCardinality:"N",label:"逻辑collection_id与完成generation（无FK）",domains:["community"]},
 {id:"knowledge-collection-backfill-cursor",source:"knowledge_collections",target:"knowledge_index_backfill_checkpoints",sourceCardinality:"N",targetCardinality:"1",label:"collection枚举的逻辑边界after_id（无FK，可缺失）",domains:["community"]},
 {id:"knowledge-official-backfill-cursor",source:"knowledge_official_sources",target:"knowledge_index_backfill_checkpoints",sourceCardinality:"N",targetCardinality:"1",label:"official枚举的逻辑边界after_id（无FK，可缺失）",domains:["community"]},
 {id: "knowledge-collection-index-intent",source:"knowledge_collections",target:"knowledge_index_tasks",sourceCardinality:"1",targetCardinality:"N",label:"target_kind=collection 的逻辑目标引用（无FK）",domains:["community"]},
 {id: "knowledge-official-index-intent",source:"knowledge_official_sources",target:"knowledge_index_tasks",sourceCardinality:"1",targetCardinality:"N",label:"target_kind=official 的逻辑目标引用（无FK）",domains:["community"]},
  {id: "knowledge_collections-knowledge_source_selections", source: "knowledge_collections", target: "knowledge_source_selections", sourceCardinality: "1", targetCardinality: "N", label: "集合到选择规则 FK", domains: ["community"]},
  {id: "knowledge_collections-knowledge_collection_sources", source: "knowledge_collections", target: "knowledge_collection_sources", sourceCardinality: "1", targetCardinality: "N", label: "集合到显式成员 FK", domains: ["community"]},
  {id: "knowledge_source_selections-knowledge_collection_sources", source: "knowledge_source_selections", target: "knowledge_collection_sources", sourceCardinality: "1", targetCardinality: "N", label: "规则/集合复合 FK", domains: ["community"]},
  {id: "knowledge_official_sources-knowledge_official_revisions", source: "knowledge_official_sources", target: "knowledge_official_revisions", sourceCardinality: "1", targetCardinality: "N", label: "官方来源修订 FK", domains: ["community"]},
  {id: "v5-27-0", source: "plugin_packages", target: "plugin_package_releases", sourceCardinality: "1", targetCardinality: "0..N", label: "publisher/plugin_key (FK)", domains: ["plugin"]},
  {id: "v5-27-1", source: "plugin_package_identities", target: "plugin_package_releases", sourceCardinality: "1", targetCardinality: "0..N", label: "publisher/plugin_key/version (FK)", domains: ["plugin"]},
  {id: "v5-27-2", source: "plugin_package_releases", target: "plugin_installations", sourceCardinality: "1", targetCardinality: "0..N", label: "current/desired version (FK)", domains: ["plugin"]},
  {id: "v5-27-3", source: "plugin_installations", target: "plugin_user_installations", sourceCardinality: "1", targetCardinality: "0..N", label: "publisher/plugin_key (FK)", domains: ["plugin"]},
  {id: "v5-27-4", source: "plugin_package_releases", target: "plugin_user_installations", sourceCardinality: "1", targetCardinality: "0..N", label: "current/desired version (FK)", domains: ["plugin"]},
  {id: "v5-27-5", source: "users", target: "plugin_user_installations", sourceCardinality: "1", targetCardinality: "0..N", label: "owner_user_id (FK, RESTRICT)", domains: ["plugin"]},
  {id: "v5-27-6", source: "plugin_package_releases", target: "plugin_v5_admin_grants", sourceCardinality: "1", targetCardinality: "0..N", label: "publisher/plugin_key/version (FK)", domains: ["plugin"]},
  {id: "v5-27-7", source: "plugin_package_releases", target: "plugin_v5_user_consents", sourceCardinality: "1", targetCardinality: "0..N", label: "publisher/plugin_key/version (FK)", domains: ["plugin"]},
  {id: "v5-27-8", source: "users", target: "plugin_v5_user_consents", sourceCardinality: "1", targetCardinality: "0..N", label: "owner_user_id (FK, RESTRICT)", domains: ["plugin"]},
  {id: "v5-27-9", source: "plugin_package_releases", target: "plugin_v5_configurations", sourceCardinality: "1", targetCardinality: "0..N", label: "publisher/plugin_key/version (FK)", domains: ["plugin"]},
  {id: "v5-27-10", source: "users", target: "plugin_v5_configurations", sourceCardinality: "1", targetCardinality: "0..N", label: "owner_user_id (可空 FK, RESTRICT)", domains: ["plugin"]},
  {id: "v5-27-11", source: "plugin_package_releases", target: "plugin_operations", sourceCardinality: "1", targetCardinality: "0..N", label: "publisher/plugin_key/version (FK)", domains: ["plugin"]},
  {id: "v5-28-0", source: "plugin_package_releases", target: "plugin_v5_event_deliveries", sourceCardinality: "1", targetCardinality: "0..N", label: "publisher/plugin_key/version (FK)", domains: ["plugin"]},
  { id: "integration-principal-credentials", source: "integration_principals", target: "integration_credentials", sourceCardinality: "1", targetCardinality: "0..N", label: "id -> principal_id (FK, RESTRICT)", domains: ["identity"] },
  { id: "admin-integration-principals", source: "admin_accounts", target: "integration_principals", sourceCardinality: "1", targetCardinality: "0..N", label: "id -> created_by_admin_id（逻辑审计关联，非FK）", domains: ["identity"] },
  {
    id: "users-admin-accounts",
    source: "users",
    target: "identity_admin_accounts",
    sourceCardinality: "1",
    targetCardinality: "0..1",
    label: "id -> user_id",
    domains: ["identity"],
  },
  {
    id: "admin-accounts-credentials",
    source: "admin_accounts",
    target: "admin_credentials",
    sourceCardinality: "1",
    targetCardinality: "0..1",
    label: "id -> account_id",
    domains: ["identity"],
  },
  {
    id: "admin-accounts-totp",
    source: "admin_accounts",
    target: "admin_mfa_totp",
    sourceCardinality: "1",
    targetCardinality: "0..1",
    label: "id -> account_id",
    domains: ["identity"],
  },
  {
    id: "admin-accounts-mfa-tickets",
    source: "admin_accounts",
    target: "admin_mfa_tickets",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> account_id",
    domains: ["identity"],
  },
  {
    id: "admin-accounts-recovery-tickets",
    source: "admin_accounts",
    target: "admin_recovery_tickets",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> account_id",
    domains: ["identity"],
  },
  {
    id: "admin-accounts-sessions",
    source: "admin_accounts",
    target: "admin_sessions",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> account_id",
    domains: ["identity"],
  },
  {
    id: "admin-accounts-bindings",
    source: "admin_accounts",
    target: "admin_role_bindings",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> account_id",
    domains: ["identity"],
  },
  {
    id: "admin-roles-bindings",
    source: "admin_roles",
    target: "admin_role_bindings",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> role_id",
    domains: ["identity"],
  },
  {
    id: "users-identity-delegations",
    source: "users",
    target: "identity_delegations",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "logical id -> subject_id",
    domains: ["identity"],
  },
  {
    id: "categories-identity-delegations",
    source: "categories",
    target: "identity_delegations",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "logical id -> board_id",
    domains: ["identity", "community"],
  },
  {
    id: "accounts-admin-accounts",
    source: "accounts",
    target: "identity_admin_accounts",
    sourceCardinality: "1",
    targetCardinality: "0..1",
    label: "id -> credential_account_id",
    domains: ["identity"],
  },
  {
    id: "users-mfa-totp-methods",
    source: "users",
    target: "identity_mfa_totp_methods",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> user_id",
    domains: ["identity"],
  },
  {
    id: "users-mfa-tickets",
    source: "users",
    target: "identity_mfa_tickets",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> user_id",
    domains: ["identity"],
  },
  {
    id: "users-mfa-recovery-codes",
    source: "users",
    target: "identity_mfa_recovery_codes",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> user_id",
    domains: ["identity"],
  },
  {
    id: "mfa-methods-recovery-codes",
    source: "identity_mfa_totp_methods",
    target: "identity_mfa_recovery_codes",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> method_id",
    domains: ["identity"],
  },
  {
    id: "users-mfa-policies",
    source: "users",
    target: "identity_mfa_policies",
    sourceCardinality: "1",
    targetCardinality: "0..1",
    label: "id -> updated_by (optional)",
    domains: ["identity"],
  },
  {
    id: "users-accounts",
    source: "users",
    target: "accounts",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> user_id",
    domains: ["identity"],
  },
  {
    id: "users-legacy-email-placeholders",
    source: "users",
    target: "identity_legacy_email_placeholders",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> user_id",
    domains: ["identity"],
  },
  {
    id: "accounts-email-challenges",
    source: "accounts",
    target: "identity_email_challenges",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> account_id (optional)",
    domains: ["identity"],
  },
  {
    id: "users-challenge-policies",
    source: "users",
    target: "identity_challenge_policies",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> updated_by (optional)",
    domains: ["identity"],
  },
  {
    id: "users-academic-terms",
    source: "users",
    target: "academic_terms",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> created_by / updated_by (optional)",
    domains: ["identity", "space"],
  },
  {
    id: "users-storage-accounts",
    source: "users",
    target: "user_storage_accounts",
    sourceCardinality: "1",
    targetCardinality: "0..1",
    label: "id -> user_id",
    domains: ["identity", "space"],
  },
  {
    id: "users-storage-objects",
    source: "users",
    target: "storage_objects",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> owner_user_id",
    domains: ["identity", "space"],
  },
  {
    id: "storage-objects-reservations",
    source: "storage_objects",
    target: "user_storage_reservations",
    sourceCardinality: "1",
    targetCardinality: "0..1",
    label: "id -> object_id",
    domains: ["space"],
  },
  {
    id: "users-schedule-terms",
    source: "users",
    target: "user_schedule_terms",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> user_id",
    domains: ["identity", "space"],
  },
  {
    id: "academic-terms-schedule-terms",
    source: "academic_terms",
    target: "user_schedule_terms",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> academic_term_id",
    domains: ["space"],
  },
  {
    id: "storage-objects-schedule-terms",
    source: "storage_objects",
    target: "user_schedule_terms",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> current_object_id (optional)",
    domains: ["space"],
  },
  {
    id: "users-schedule-preferences",
    source: "users",
    target: "user_schedule_preferences",
    sourceCardinality: "1",
    targetCardinality: "0..1",
    label: "id -> user_id",
    domains: ["identity", "space"],
  },
  {
    id: "academic-terms-schedule-preferences",
    source: "academic_terms",
    target: "user_schedule_preferences",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> academic_term_id",
    domains: ["space"],
  },
  {
    id: "users-personal-documents",
    source: "users",
    target: "personal_documents",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> owner_user_id",
    domains: ["identity", "space"],
  },
  {
    id: "documents-document-versions",
    source: "personal_documents",
    target: "personal_document_versions",
    sourceCardinality: "1",
    targetCardinality: "1..N",
    label: "id -> document_id / current_version_id",
    domains: ["space"],
  },
  {
    id: "personal-documents-plugin-ui-invocations",
    source: "personal_documents",
    target: "plugin_ui_invocations",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> personal_document_id",
    domains: ["space", "plugin"],
  },
  {
    id: "storage-objects-document-versions",
    source: "storage_objects",
    target: "personal_document_versions",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> source_object_id",
    domains: ["space"],
  },
  {
    id: "document-versions-previews",
    source: "personal_document_versions",
    target: "personal_document_previews",
    sourceCardinality: "1",
    targetCardinality: "0..1",
    label: "id -> document_version_id",
    domains: ["space"],
  },
  {
    id: "storage-objects-document-previews",
    source: "storage_objects",
    target: "personal_document_previews",
    sourceCardinality: "1",
    targetCardinality: "0..N",
    label: "id -> preview_object_id (optional)",
    domains: ["space"],
  },
  {
    id: "users-recovery-cases",
    source: "users",
    target: "identity_account_recovery_cases",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> user_id / created_by",
    domains: ["identity"],
  },
  {
    id: "accounts-recovery-cases",
    source: "accounts",
    target: "identity_account_recovery_cases",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> account_id",
    domains: ["identity"],
  },
  {
    id: "challenges-recovery-cases",
    source: "identity_email_challenges",
    target: "identity_account_recovery_cases",
    sourceCardinality: "1",
    targetCardinality: "0..1",
    label: "id -> challenge_id",
    domains: ["identity"],
  },
  {
    id: "users-sessions",
    source: "users",
    target: "sessions",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> user_id",
    domains: ["identity"],
  },
  {
    id: "users-user-roles",
    source: "users",
    target: "user_roles",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> user_id",
    domains: ["identity"],
  },
  {
    id: "roles-user-roles",
    source: "roles",
    target: "user_roles",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> role_id",
    domains: ["identity"],
  },
  {
    id: "categories-user-roles",
    source: "categories",
    target: "user_roles",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> category scope_id",
    domains: ["identity", "community"],
  },
  {
    id: "roles-role-permissions",
    source: "roles",
    target: "role_permissions",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> role_id",
    domains: ["identity"],
  },
  {
    id: "role-permissions-definitions",
    source: "role_permissions",
    target: "permission_definitions",
    sourceCardinality: "N",
    targetCardinality: "1",
    label: "permission_id -> id",
    domains: ["identity"],
  },
  {
    id: "route-operations-bindings",
    source: "route_operations",
    target: "route_permission_bindings",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> route_operation_id",
    domains: ["identity"],
  },
  {
    id: "route-bindings-definitions",
    source: "route_permission_bindings",
    target: "permission_definitions",
    sourceCardinality: "N",
    targetCardinality: "1",
    label: "permission_id -> id",
    domains: ["identity"],
  },
  {
    id: "users-authorization-audits",
    source: "users",
    target: "authorization_audits",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "仅 actor_kind=user：id -> actor_id（逻辑）",
    domains: ["identity"],
  },
  {
    id: "outbox-receipts",
    source: "platform_outbox",
    target: "outbox_consumer_receipts",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> event_id",
    domains: ["system"],
  },
  {
    id: "outbox-attempts",
    source: "platform_outbox",
    target: "platform_outbox_attempts",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> event_id",
    domains: ["system"],
  },
  {
    id: "outbox-command-audits",
    source: "platform_outbox",
    target: "platform_command_audits",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> event_id",
    domains: ["system"],
  },
  {
    id: "categories-parent",
    source: "categories",
    target: "categories",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "group.id -> board.parent_id",
    domains: ["community"],
  },
  {
    id: "categories-threads",
    source: "categories",
    target: "threads",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> category_id",
    domains: ["community"],
  },
  {
    id: "categories-thread-type-policies",
    source: "categories",
    target: "category_thread_type_policies",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> category_id (board)",
    domains: ["community"],
  },
  {
    id: "users-threads",
    source: "users",
    target: "threads",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> author_id",
    domains: ["identity", "community"],
  },
  {
    id: "threads-content-revisions",
    source: "threads",
    target: "content_revisions",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> thread_id",
    domains: ["community"],
  },
  {
    id: "threads-moderation-cases",
    source: "threads",
    target: "content_moderation_cases",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> thread_id",
    domains: ["community"],
  },
  {
    id: "threads-moderation-actions",
    source: "threads",
    target: "content_moderation_actions",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> thread_id",
    domains: ["community"],
  },
  {
    id: "moderation-case-actions",
    source: "content_moderation_cases",
    target: "content_moderation_actions",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> case_id",
    domains: ["community"],
  },
  {
    id: "threads-posts",
    source: "threads",
    target: "posts",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> thread_id",
    domains: ["community"],
  },
  {
    id: "posts-parent",
    source: "posts",
    target: "posts",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> parent_id",
    domains: ["community"],
  },
  {
    id: "users-posts",
    source: "users",
    target: "posts",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> author_id",
    domains: ["identity", "community"],
  },
  {
    id: "users-likes",
    source: "users",
    target: "likes",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> user_id",
    domains: ["identity", "community"],
  },
  {
    id: "users-notifications",
    source: "users",
    target: "notifications",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> user_id",
    domains: ["identity", "community"],
  },
  {
    id: "users-audit",
    source: "users",
    target: "audit_logs",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> actor_id",
    domains: ["identity", "community"],
  },
  {
    id: "users-spaces",
    source: "users",
    target: "user_spaces",
    sourceCardinality: "1",
    targetCardinality: "1",
    label: "id -> user_id",
    domains: ["identity", "space"],
  },
  {
    id: "users-storage-quotas",
    source: "users",
    target: "user_storage_quotas",
    sourceCardinality: "1",
    targetCardinality: "0..1",
    label: "id -> user_id",
    domains: ["identity", "space"],
  },
  {
    id: "threads-space-contents",
    source: "threads",
    target: "user_space_contents",
    sourceCardinality: "1",
    targetCardinality: "1",
    label: "id -> thread_id",
    domains: ["community", "space"],
  },
  {
    id: "users-space-contents",
    source: "users",
    target: "user_space_contents",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> user_id",
    domains: ["identity", "space"],
  },
  {
    id: "categories-space-contents",
    source: "categories",
    target: "user_space_contents",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> category_id",
    domains: ["community", "space"],
  },
  {
    id: "users-space-snapshots",
    source: "users",
    target: "user_space_style_snapshots",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> user_id",
    domains: ["identity", "space"],
  },
  {
    id: "threads-richtext",
    source: "threads",
    target: "richtext_article_contents",
    sourceCardinality: "1",
    targetCardinality: "0..1",
    label: "id -> thread_id",
    domains: ["community", "space"],
  },
  {
    id: "threads-mutual-aid",
    source: "threads",
    target: "mutual_aid_details",
    sourceCardinality: "1",
    targetCardinality: "0..1",
    label: "id -> thread_id",
    domains: ["community"],
  },
  {
    id: "users-mutual-aid",
    source: "users",
    target: "mutual_aid_details",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> created_by",
    domains: ["identity", "community"],
  },
  {
    id: "threads-secondhand",
    source: "threads",
    target: "secondhand_details",
    sourceCardinality: "1",
    targetCardinality: "0..1",
    label: "id -> thread_id",
    domains: ["community"],
  },
  {
    id: "users-secondhand",
    source: "users",
    target: "secondhand_details",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> created_by",
    domains: ["identity", "community"],
  },
  {
    id: "users-richtext",
    source: "users",
    target: "richtext_article_contents",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> created_by",
    domains: ["identity", "space"],
  },
  {
    id: "richtext-assets",
    source: "richtext_article_contents",
    target: "richtext_article_assets",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> article_content_id",
    domains: ["space"],
  },
  {
    id: "threads-richtext-assets",
    source: "threads",
    target: "richtext_article_assets",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> thread_id",
    domains: ["community", "space"],
  },
  {
    id: "users-richtext-assets",
    source: "users",
    target: "richtext_article_assets",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> uploader_id",
    domains: ["identity", "space"],
  },
  {
    id: "users-user-assets",
    source: "users",
    target: "user_assets",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> owner_user_id",
    domains: ["identity", "space"],
  },
  {
    id: "storage-objects-user-assets",
    source: "storage_objects",
    target: "user_assets",
    sourceCardinality: "1",
    targetCardinality: "0..1",
    label: "id -> storage_object_id",
    domains: ["space"],
  },
  {
    id: "user-assets-lifecycle-audits",
    source: "user_assets",
    target: "asset_lifecycle_audits",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> asset_id (SET NULL)",
    domains: ["space", "system"],
  },
  {
    id: "users-lifecycle-audits",
    source: "users",
    target: "asset_lifecycle_audits",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> actor_user_id (SET NULL)",
    domains: ["identity", "system"],
  },
  {
    id: "richtext-article-attachments",
    source: "richtext_article_contents",
    target: "richtext_article_attachments",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> article_content_id",
    domains: ["space"],
  },
  {
    id: "user-assets-richtext-attachments",
    source: "user_assets",
    target: "richtext_article_attachments",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> asset_id",
    domains: ["space"],
  },
  {
    id: "users-plugin-ui-invocations",
    source: "users",
    target: "plugin_ui_invocations",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> user_id",
    domains: ["identity", "plugin"],
  },
  {
    id: "richtext-plugin-ui-invocations",
    source: "richtext_article_contents",
    target: "plugin_ui_invocations",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> article_content_id",
    domains: ["space", "plugin"],
  },
  {
    id: "user-assets-plugin-ui-invocations",
    source: "user_assets",
    target: "plugin_ui_invocations",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> asset_id",
    domains: ["space", "plugin"],
  },
  {
    id: "attachments-plugin-ui-invocations",
    source: "richtext_article_attachments",
    target: "plugin_ui_invocations",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> attachment_id",
    domains: ["space", "plugin"],
  },
  {
    id: "plugins-permissions",
    source: "plugins",
    target: "plugin_permissions",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "name -> plugin_name",
    domains: ["plugin"],
  },
  {
    id: "plugins-logs",
    source: "plugins",
    target: "plugin_logs",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "name -> plugin_name",
    domains: ["plugin"],
  },
  {
    id: "plugins-records",
    source: "plugins",
    target: "plugin_records",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "logical name -> plugin_name",
    domains: ["plugin"],
  },
  {
    id: "plugins-files",
    source: "plugins",
    target: "plugin_file_metadata",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "logical name -> plugin_name",
    domains: ["plugin"],
  },
  {
    id: "plugins-grants",
    source: "plugins",
    target: "plugin_user_grants",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "logical name -> plugin_name",
    domains: ["plugin"],
  },
  {
    id: "users-grants",
    source: "users",
    target: "plugin_user_grants",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "logical id -> user_id",
    domains: ["identity", "plugin"],
  },
  {
    id: "plugins-catalog",
    source: "plugins",
    target: "plugin_catalog_entries",
    sourceCardinality: "1",
    targetCardinality: "1",
    label: "logical name -> plugin_name",
    domains: ["plugin"],
  },
  {
    id: "market-sources-install-requests",
    source: "plugin_market_sources",
    target: "plugin_install_requests",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> market_source_id (FK, RESTRICT)",
    domains: ["plugin"],
  },
  {
    id: "users-plugin-install-requests",
    source: "users",
    target: "plugin_install_requests",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "logical id -> user_id",
    domains: ["identity", "plugin"],
  },
  {
    id: "plugins-releases",
    source: "plugins",
    target: "plugin_releases",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "logical name -> plugin_name",
    domains: ["plugin"],
  },
  {
    id: "plugins-market-audits",
    source: "plugins",
    target: "plugin_market_audits",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "logical name -> plugin_name",
    domains: ["plugin"],
  },
  {
    id: "webhook-deliveries",
    source: "webhook_endpoints",
    target: "webhook_deliveries",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> endpoint_id",
    domains: ["integration"],
  },
  {
    id: "outbox-webhook-deliveries",
    source: "platform_outbox",
    target: "webhook_deliveries",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> outbox_event_id",
    domains: ["system", "integration"],
  },
  {
    id: "users-bindings",
    source: "users",
    target: "message_bindings",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> user_id",
    domains: ["identity", "integration"],
  },
  {
    id: "users-api-keys",
    source: "users",
    target: "api_keys",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> user_id",
    domains: ["identity", "plugin"],
  },
  {
    id: "plugins-api-keys",
    source: "plugins",
    target: "api_keys",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "name -> plugin_name",
    domains: ["plugin"],
  },
  {
    id: "publishers-plugins",
    source: "plugin_publishers",
    target: "plugins",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> publisher_id",
    domains: ["plugin"],
  },
  {
    id: "plugins-versions-v1",
    source: "plugins",
    target: "plugin_versions",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> plugin_id",
    domains: ["plugin"],
  },
  {
    id: "versions-capabilities-v1",
    source: "plugin_versions",
    target: "plugin_capability_declarations",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> plugin_version_id",
    domains: ["plugin"],
  },
  {
    id: "capabilities-admin-grants-v1",
    source: "plugin_capability_declarations",
    target: "plugin_admin_grants",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "version + code",
    domains: ["plugin"],
  },
  {
    id: "capabilities-user-consents-v1",
    source: "plugin_capability_declarations",
    target: "plugin_user_consents",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "version + code",
    domains: ["identity", "plugin"],
  },
  {
    id: "versions-delegations-v1",
    source: "plugin_versions",
    target: "plugin_delegations",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> plugin_version_id",
    domains: ["identity", "plugin"],
  },
  {
    id: "plugins-secrets-v1",
    source: "plugins",
    target: "plugin_secret_values",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> plugin_id",
    domains: ["plugin"],
  },
  {
    id: "versions-v5-configurations",
    source: "plugin_versions",
    target: "plugin_configurations",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> plugin_version_id",
    domains: ["plugin"],
  },
  {
    id: "users-v5-configurations",
    source: "users",
    target: "plugin_configurations",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> owner_user_id (nullable)",
    domains: ["identity", "plugin"],
  },
  {
    id: "versions-decisions-v1",
    source: "plugin_versions",
    target: "plugin_authorization_decisions",
    sourceCardinality: "1",
    targetCardinality: "N",
    label: "id -> plugin_version_id",
    domains: ["identity", "plugin"],
  },
];

const storageRows = [
  {path:"backups/database/dev 或 deploy/",category:"数据库导出备份",type:"primary",purpose:"PostgreSQL 全表在线导出，独立于命名卷和普通 data 文件。",contents:["database-backup.tar 与 database-backup.previous.tar", "私有 policy.json/status.json，默认仅手动", "候选校验后原子替换，目录0700/文件0600"],note:"独立Admin按当前权限审批定时策略；此归档不含附件/插件文件或部署密钥。仅可信离线CLI向空库导入并完成认证隔离/复核。"},
 {path:"受管部署 .env / .env.dev.local 及同名 .bak",category:"运行配置",type:"primary",purpose:"当前部署文件是唯一事实源；仅独立Admin按白名单编辑，SMTP凭据不回传。",contents:["同目录原子替换，备份仅保留上一份，文件0600", "配置及备份均含部署秘密，位于普通业务备份集合外，不能作为静态资源提供"],note:"CAMPUSOS_MANAGED_ENV_FILE由部署者指定；API重启仅读取白名单字段，不覆盖数据库、监听端口、加密密钥或Compose网络。权限迁移000036不存储配置值。"},
 {path:"PostgreSQL ai_model_* / 独立AI密钥",category:"受管模型与预算",type:"primary",purpose:"持久模型绑定、AEAD凭据密文、请求单位预算与执行事件，无Prompt或答案。",contents:["主密钥AI_ENCRYPTION_KEYS由部署单独托管，不进入应用备份","恢复隔离停用Profile并推进绑定；只结算未决请求，不重放、不清零预算"],note:"本地模型由运维预先运行；网关固定loopback端点，不安装模型或启动守护进程。缺钥/错钥失败关闭。"},
 {path:"KNOWLEDGE_PRIVATE_KEY_DIR（外置目录）",category:"私人索引密钥",type:"primary",purpose:"Linux0700目录/0600每选择密钥和不可复用的退役标记，位于所有应用备份来源之外。",contents:["每次本人选择独立AES-GCM密钥；数据库/WAL/应用备份只含密文", "撤回先fsync退役标记并删钥，旧数据库恢复不能恢复已撤回密钥", "退役标记永久保留；不保存正文或owner名称，密钥不进入应用备份"],note:"未配置/权限不足/缺钥/Windows未验收时禁止私人索引；丢钥需本人重新选择重建，不从旧备份恢复授权或退役密钥。"},
 { path: "PostgreSQL / plugin_v5_event_deliveries", category: "v5 事件证据", type: "primary", purpose: "独立于Core Outbox的元数据投递及重试证据。", contents: ["白名单资源引用、状态、修订与5分钟期限", "实例代次、单赢家租约、5次尝试与死信"], note: "禁止正文/Prompt/Secret或请求自证提交；备份与v5目录一同保留，重启后旧凭据和发布不恢复。" },
 { path: "PLUGIN_DATA_DIR/v5/", category: "v5 受管插件文件", type: "primary", purpose: "完整签名包、按owner与代次隔离的私有准备配置及数据。", contents: ["packages/<sha256>.tar.gz：不可变完整包，不解压到宿主源码", "prepared/<publisher>/<key>/system|user-ID/<generation>.json：私有配置快照，不经HTTP公开", "data/<publisher>/<key>/system|user-ID：初始私有数据视图，卸载默认保留", "checkpoints/<publisher>/<key>/system|user-ID/<operation-ID>.json：摘要固定的版本/配置/有界私有文件检查点，无Grant或Consent", "restored-data/<publisher>/<key>/system|user-ID/<generation>/：独立恢复视图，真实ready后与版本原子切换数据库指针", "repository/：临时插件仓压缩备份，也随插件数据根保管"], note: "与000026/27数据库作为同一备份集合；显式owner purge清理本owner的配置、原数据、恢复视图和检查点；release GC须无current/desired/回退检查点的已安装引用；插件检查点不恢复Grant/Consent；整库恢复另须新认证代次、废止旧凭据及按盘点指纹授权重核；不自动恢复插件授权或出站。" },
 { path: "data/.campusos-recovery.json", category: "恢复启动围栏", type: "primary", purpose: "SQL/文件恢复前先持久设置隔离，失败后保留；与DB认证代次/复核指纹逐项一致才可启动。", contents: ["仅代次、归档/盘点摘要及状态，不含密钥", "普通备份不带入旧标记，每次恢复新生成"], note: "恢复API保持停止；只有可信本地运维可按当前盘点明确复核。插件与出站仍须独立重新批准。" },
 { path: "部署环境 / .env（普通备份集合外）", category: "独立部署密钥", type: "primary", purpose: "由可信运维独立保管Secret与MFA解密材料及认证配置。", contents: ["v3普通备份不归档根.env；仅备份数据库密文与受管数据", "部署密钥不得放入data/config等普通数据目录；密钥材料另行安全恢复"], note: "缺失或错误密钥不能解密恢复的Secret。v3 apply先完整校验，恢复后生成新认证代次并隔离；本地运维按当前授权盘点指纹复核后才允许启动；旧v1/v2可能含明文密钥，须按敏感备份保管。" },
  {
    path: "PostgreSQL",
    category: "关系数据",
    type: "primary",
    purpose: "系统主数据和需要查询、筛选、审计的元数据。",
    contents: [
      "用户、登录凭据、管理员准入账号、会话、角色与权限",
      "版块、主题、回复、标签、通知和审计",
      "插件元数据、v5 受管配置（普通值与 Secret 引用分列）、Webhook、Message、AI 调用与样式快照",
    ],
    note: "由 migrations/ 和 schema_migrations 管理版本。",
  },
  {
    path: "data/personal-space/<user_id>/",
    category: "用户文件",
    type: "success",
    purpose: "每个用户拥有的本地文件空间，默认 50 MB，可由管理员按用户授权。",
    contents: [
      "img/avatars/：头像源文件，默认保留最近 3 个并可切换，只有新上传才按 FIFO 清理",
      "img/content/：普通帖子、校园互助和二手正文图片；仅当前上传者可在“我的文档 → 已上传资源”中查看清单，文件仍可能被公开帖子引用",
      "img/richtext/：图文文章图片；JPEG/PNG 优化后计入配额",
      "file/objects/<storage_object_id>.bin：Object Port 原子落盘的受管附件字节；文件名和 MIME 只保存在 PostgreSQL 元数据",
      "file/schedule/terms/<year>-<semester>.json：每学期课表",
      "plugins/<plugin>/config/：v4 用户级插件配置；仅在平台完成该用户插件安装关系后按 schema/defaults 创建，不能存放原始附件",
      "file/：兼容文件与受管 Object 边界；不得按原始文件名或平铺目录查找附件",
    ],
    note: "数据库只保存 URL 或元数据；“已上传资源”是只读库存，不会把兼容图片迁入私有文档版本，也不会提供删除，以免破坏已发布内容；恢复时必须与数据库同时恢复。",
  },
  {
    path: "modules/ + internal/modules/",
    category: "编译期模块",
    type: "primary",
    purpose: "Core/Built-in Feature 描述符与 Go 实现；不进入插件安装流程。",
    contents: [
      "modules/core、modules/features：campusos.module/v1 描述符",
      "internal/modules/core、internal/modules/features：编译期实现",
      "internal/platform/observability：有界指标、Admin 摘要与可选 loopback Prometheus 导出",
    ],
    note: "模块随主程序构建；Core 不可停用，Built-in Feature 由 /features 管理。",
  },
  {
    path: "plugins/<plugin>/（源码）与遗留 .installed/",
    category: "插件源码与历史发布目录",
    type: "warning",
    purpose: "当前 v5 源码用于独立构建签名，不由宿主直接执行；旧 .installed 仅作历史资料。",
    contents: ["源码：plugin.yaml、frontend/、backend/、tests/", "v5 完整包显式导入 PLUGIN_DATA_DIR/v5/packages，当前发布身份和配置在 PostgreSQL", "旧 .installed/.staging 不构成当前发现或授权入口"],
    note: "不把源码、构建缓存与已审批的发布包混作同一个事实源；插件不得提交平台 migration。",
  },
  {
    path: "data/plugin_data/<legacy-plugin>/",
    category: "遗留插件数据",
    type: "warning",
    purpose: "旧 External Plugin 的 SQLite KV、私有运行数据和版本快照。",
    contents: [
      "SQLite-backed v1 插件 KV",
      "version-snapshots/",
      "插件私有缓存和可恢复运行状态",
    ],
    note: "当前 v5 配置以 PostgreSQL plugin_v5_configurations 为准；旧个人空间 JSON/v1 SQLite 不作为新配置来源。整棵插件数据根仍纳入停写备份，不能据旧目录名删除数据。",
  },
  {
    path: "data/module_data/<feature>/",
    category: "内置功能数据",
    type: "primary",
    purpose: "Built-in Feature 拥有的本地可变数据。",
    contents: [
      "personal-space/styles/：内置个人主页 JSON 风格",
      "后续 Feature 的本地索引或可恢复状态",
    ],
    note: "不由 Plugin Manager 打包或删除；功能停用必须保留数据。",
  },
  {
    path: "data/resources/<kind>/",
    category: "资源包",
    type: "success",
    purpose:
      "无业务 Runtime 的主题、首页包、个人主页风格包、Skills、Prompt、Persona 与知识元数据。",
    contents: [
      "themes/、homepage-packs/、space-style-packs/",
      "skills/、prompts/、personas/、knowledge-metadata/",
      "校验后的资源与 resource.json",
    ],
    note: "资源包不能包含 plugin.yaml、go.mod、后台进程或数据库迁移；入口、路径与 checksum 必须通过校验。",
  },
  {
    path: "data/images/、data/config/ 与独立的构建/历史目录",
    category: "系统本地数据",
    type: "info",
    purpose:
      "全局非用户图片、本地配置、构建/发布产物和本地 runtime skills 的预留边界。",
    contents: [
      "images/：非个人空间全局图片",
      "config/：普通配置；Logo 另按 dirname(RESOURCE_DIR)/config/branding 取实际源，归档到 data/config/branding",
      "dist/：本地发布或构建产物，不属于整站业务数据归档",
      "skills/：本地 runtime/imported skills",
    ],
    note: "pkg/storagepaths 与本地 CLI storage layout 说明实际根及归档映射。静态页面不读取磁盘或文件内容；备份/恢复拒绝不安全交叉或失配目标。",
  },
  {
    path: ".campusos/logs/",
    category: "开发期日志",
    type: "info",
    purpose:
      "原生和 Docker 开发启动脚本写入 API、Web、Admin 和 Docs 的本地输出。",
    contents: ["api.log", "web.log", "admin.log", "docs.log"],
    note: "开发输出按容量和历史份数轮转；文件日志不是数据库审计表，不据此自动删除审计或队列。",
  },
];

const migrations = [
  {version: "000037", file: "000037_database_backup_permissions.up.sql", title: "数据库备份权限", scope: "独立Admin", summary: "新增备份状态读取、策略/手动执行、全部表导出权限；策略和状态私有落盘，默认仅手动，无新表；非种子授权拒绝回退，保留归档。", tables: ["permission_definitions", "admin_role_permissions"]},
  {version: "000036", file: "000036_runtime_config_permissions.up.sql", title: "受管运行配置权限", scope: "独立Admin", summary: "只增加脱敏读取与高风险保存/重启权限；默认授予security_admin，无新表。存在非种子授权时拒绝回退；保留配置文件与备份。", tables: ["permission_definitions", "admin_role_permissions"]},
  {version: "000035", file: "000035_ai_managed_gateway.up.sql", title: "v1.2 受管 AI 模型与执行", scope: "内置文本模型", summary: "六表持久Profile/Secret/Binding/请求预算/执行/顺序事件；独立Admin管理权限。非空拒绝down，保留非复用版本序列。", tables: ["ai_model_profiles", "ai_model_secrets", "ai_model_bindings", "ai_model_budgets", "ai_model_runs", "ai_model_run_events"]},
 {version:"000034",file:"000034_knowledge_private_index.up.sql",title:"v1.2 私人来源与加密索引任务",scope:"Knowledge 本人逐项选择",summary:"默认不入库、每选择AEAD密文与外置密钥、耐久任务及非复用租约围栏；撤回/源失效删钥和级联清理。非空拒绝down。",tables:["knowledge_private_sources","knowledge_private_tasks"]},
 {version:"000033",file:"000033_knowledge_index_execution.up.sql",title:"v1.2 公开知识索引执行与投影",scope:"Knowledge 有界分页对账",summary:"独立任务租约/有限重试/持久断点和公开文本投影；来源/规则修订与Profile指纹、原子整页提交、周期消失目标清理。非空拒绝down，保留版本序列高水位，不改旧表。",tables:["knowledge_index_jobs","knowledge_index_documents"]},
 {version:"000032",file:"000032_knowledge_index_backfill.up.sql",title:"v1.2 知识元数据补扫断点",scope:"Knowledge 周期补扫",summary:"两个逻辑目标域分别按ID分页，当前版本请求和断点同事务；完成后等待再从头重扫，无正文/授权/事件游标，非空拒绝down。",tables:["knowledge_index_backfill_checkpoints"]},
 {version:"000031",file:"000031_knowledge_index_requests.up.sql",title:"v1.2 索引任务请求",scope:"Knowledge 元数据队列",summary:"按当前集合/官方资料代次幂等入队，任务持久化后才允许Outbox回执；无正文/授权副本/执行器，非空拒绝down。",tables:["knowledge_index_tasks"]},
  {version: "000030", file: "000030_knowledge_sources.up.sql", title: "v1.2 知识集合与来源", scope: "Knowledge 自有事实", summary: "集合/官方资料及不可变修订/选择规则/显式成员五表，匿名来源逐次复核；独立Admin read/manage权限与审计，非空拒绝down，序列高水位保留。", tables: ["knowledge_collections","knowledge_official_sources","knowledge_official_revisions","knowledge_source_selections","knowledge_collection_sources"]},
  {version: "000029", file: "000029_instance_recovery_epochs.up.sql", title: "v1.2 整库恢复认证代次", scope: "离线恢复与安全开服", summary: "独立单行围栏，认证代次/归档/授权盘点指纹与必需审计；无种子，有记录拒绝down，空域down/up保留所有旧数据。", tables: ["instance_recovery_epochs"]},
  {version: "000028", file: "000028_plugin_v5_event_deliveries.up.sql", title: "v1.2 v5 元数据投递队列", scope: "Plugin Platform 提交后事件", summary: "单表有限元数据载荷，独立租约/5次重试/死信与代次围栏，不保留Core正文或Secret；非空拒绝down，旧表/序列不变。", tables: ["plugin_v5_event_deliveries"]},
  {version: "000027", file: "000027_plugin_v5_installations.up.sql", title: "v1.2 v5 安装与操作事实", scope: "Plugin Platform 包目录/分域安装与授权/生命周期", summary: "8张表，独立安装/Grant/Consent/配置，单调代次与租约，审计/Outbox同事务；无默认发布或授权，有数据拒绝down，空域回滚保留代次序列。", tables: ["plugin_packages", "plugin_package_releases", "plugin_installations", "plugin_user_installations", "plugin_v5_admin_grants", "plugin_v5_user_consents", "plugin_v5_configurations", "plugin_operations"]},
  { version: "000026", file: "000026_plugin_package_identities.up.sql", title: "v1.2 v5 包身份持久化", scope: "Plugin Platform 不可变发布坐标与摘要", summary: "单表复合主键固定首个摘要，数据库禁止更新/删除/清空；非空拒绝down，空域down/up保留全部既有数据，不创建安装/Grant/Operation或默认发布记录。", tables: ["plugin_package_identities"] },
  { version: "000025", file: "000025_integration_identity.up.sql", title: "v1.2 独立机器集成与摘要凭据", scope: "Identity Integration Principal 与当前凭据生命周期", summary: "两个独立表、摘要/精确白名单/终态守卫及非复用序列；Admin管理权限独立播种。存在机器数据时拒绝down；空域down/up保留序列高水位，既有24版数据/typed主体均保留。", tables: ["integration_principals", "integration_credentials", "permission_definitions / admin_role_permissions（两个管理码）"] },
  {
    version: "000001",
    file: "000001_v1_1_schema_baseline.up.sql",
    title: "v1.1 单一干净 Schema 基线",
    scope: "全域",
    summary:
      "将此前 000001–000011 的最终有效结构、稳定参考数据、插件三层授权、图文附件、资产治理和三种 PDF Invocation 上下文收敛为可重复的 v1.1 测试基线；不导入用户、邮箱、管理员凭据或业务测试记录。",
    tables: [
      "identity / community / storage / personal documents",
      "plugin authorization / runtime / UI invocation",
      "integration / reliability / governance",
    ],
  },
  {
    version: "000002",
    file: "000002_v1_1_ui_only_plugin_runtime.up.sql",
    title: "v4 UI-only 插件 Runtime 合同",
    scope: "插件控制面",
    summary:
      "仅把 plugins.runtime 的受限枚举扩展为 none，使已校验的隔离 UI 包可以没有后端进程；不新增插件表，不授予权限，也不改变三层授权和业务资源 ACL。回滚前必须先移除所有 runtime=none 插件。",
    tables: ["plugins（CHECK 约束）"],
  },
  {
    version: "000003",
    file: "000003_v1_1_trusted_market_sources.up.sql",
    title: "可信插件市场白名单与申请快照",
    scope: "插件市场治理",
    summary:
      "增加管理员维护的 HTTPS + Ed25519 证书钉扎市场来源，并把用户申请绑定到来源、市场插件 ID 与签名目录快照。无启用来源时用户不能提交外部市场申请；批准仍不自动安装。",
    tables: [
      "plugin_market_sources",
      "plugin_install_requests（来源与快照字段）",
    ],
  },
  {
    version: "000004",
    file: "000004_v1_2_authorization_audit_actor.up.sql",
    title: "v1.2 授权审计主体域",
    scope: "Core Identity 授权审计",
    summary:
      "为授权审计增加 actor_kind，并将 actor_id 扩展为可表示不同主体域的不透明字符串；历史无主体记录标记 legacy_unknown。本迁移只调整审计主体形状，独立 Admin 身份存储由 000009 起的迁移建立。",
    tables: ["authorization_audits（主体域、ID 形状和复合索引）"],
  },
  {
    version: "000005",
    file: "000005_v1_2_plugin_version_identity.up.sql",
    title: "v1.2 插件版本发布身份",
    scope: "Plugin Platform 版本仓储",
    summary:
      "阻止既有插件版本的包摘要、Manifest、API 版本和权限指纹等身份字段原地改写，并阻止既有能力声明原地改写；仍允许版本生命周期切换和旧插件卸载时的级联删除。",
    tables: [
      "plugin_versions（身份更新触发器）",
      "plugin_capability_declarations（声明更新触发器）",
    ],
  },
  {
    version: "000006",
    file: "000006_v1_2_plugin_publication_seal.up.sql",
    title: "v1.2 插件发布声明封存与委托撤销",
    scope: "Plugin Platform 版本仓储",
    summary:
      "回填既有已发布版本的 activated_at，阻止已发布版本回到 staged 或修改声明集合；版本退役时永久撤销其短期委托。回滚只移除本迁移守卫，保留数据和撤销结果。",
    tables: [
      "plugin_versions（发布状态与退役撤销触发器）",
      "plugin_capability_declarations（声明集合守卫）",
      "plugin_delegations（退役委托撤销）",
    ],
  },
  {
    version: "000007",
    file: "000007_v1_2_plugin_v5_configurations.up.sql",
    title: "v1.2 插件 v5 受管配置仓储",
    scope: "Plugin Platform 配置仓储",
    summary:
      "每个不可变插件版本按系统/用户作用域保存普通值与 opaque Secret 引用，revision 支持事务 CAS；数据非空时拒绝回滚。",
    tables: ["plugin_configurations（版本/owner 外键、引用形状与唯一作用域）"],
  },
  {
    version: "000008",
    file: "000008_v1_2_identity_delegations.up.sql",
    title: "v1.2 身份委托授予基线",
    scope: "Identity 执行权/委托权分离",
    summary:
      "新增 identity_delegations，以 management/bound/grant 三类有限期委托分离执行权与委托权；种子从现有准入、叶子版块与版主范围转换，并把两个治理动作移出 moderator 角色目录；存在种子后写入的数据时拒绝回滚。",
    tables: [
      "identity_delegations（kind/subject/action/board 形状 CHECK、半开窗口、revoked 终态、version CAS）",
    ],
  },
  {
    version: "000009",
    file: "000009_v1_2_admin_identity_domain.up.sql",
    title: "v1.2 独立管理员身份域基线",
    scope: "Identity Admin 独立身份域",
    summary:
      "新增 admin_accounts/admin_credentials/admin_roles/admin_role_bindings 四张管理域独立存储，不外键依赖 users/accounts；只播种 security_admin 参考角色，不播种任何账号/凭据；存在账号时拒绝回滚。",
    tables: [
      "admin_accounts（状态机+version CAS）",
      "admin_credentials（单凭据+轮换 CAS）",
      "admin_roles（参考数据）",
      "admin_role_bindings（活跃唯一部分索引）",
    ],
  },
  {
    version: "000010",
    file: "000010_v1_2_admin_sessions.up.sql",
    title: "v1.2 独立管理员会话存储",
    scope: "Identity Admin 独立会话",
    summary:
      "新增 admin_sessions 管理域独立会话存储，承载 refresh 摘要、家族轮换、重放检测整族撤销与认证强度事实；存在会话时拒绝回滚。",
    tables: ["admin_sessions（refresh 摘要唯一、家族轮换、重放检测）"],
  },
  {
    version: "000011",
    file: "000011_v1_2_admin_mfa_recovery.up.sql",
    title: "v1.2 管理员 MFA/恢复独立存储",
    scope: "Identity Admin 安全域",
    summary:
      "新增 admin_mfa_totp、admin_mfa_tickets、admin_recovery_tickets 三张管理域独立存储，与用户域 MFA/恢复表完全分离；存在数据时拒绝回滚。",
    tables: [
      "admin_mfa_totp（信封+确认/停用状态机）",
      "admin_mfa_tickets（挑战票据）",
      "admin_recovery_tickets（恢复票据）",
    ],
  },
  {
    version: "000012",
    file: "000012_v1_2_remove_admin_role_auto_admission.up.sql",
    title: "v1.2 移除用户角色自动开通后台",
    scope: "Identity 准入解耦",
    summary:
      "删除 user_roles 自动同步管理员准入的 SQL 触发器与辅助函数（由前向迁移移除，基线文件保持不可变）；应用层角色授予/撤销不再触碰准入事实，管理员只能经独立管理域显式开设。",
    tables: [],
  },
  {
    version: "000013",
    file: "000013_v1_2_admin_role_permissions.up.sql",
    title: "v1.2 管理域角色权限绑定",
    scope: "Identity Admin 角色目录",
    summary:
      "新增 admin_role_permissions，security_admin 绑定全量非弃用权限目录；独立管理域路由按此表授权。",
    tables: ["admin_role_permissions（角色到目录绑定）"],
  },
  {
    version: "000014",
    file: "000014_v1_2_admin_permission_codes.up.sql",
    title: "v1.2 管理域权限码",
    scope: "Identity 目录",
    summary:
      "新增 identity.admin_account.create/revoke、identity.admin_session.revoke、identity.admin_mfa.manage 四个管理域权限码并绑定 security_admin。",
    tables: ["permission_definitions（追加 4 条管理域码）"],
  },
  {
    version: "000015",
    file: "000015_v1_2_admin_recovery_index.up.sql",
    title: "v1.2 管理员恢复票据外键索引",
    scope: "Identity Admin 恢复存储",
    summary:
      "为 admin_recovery_tickets.account_id 增加前导索引，补齐 Schema 合同要求的外键索引；不新增表、不改写迁移历史，回滚仅移除该索引并保留恢复票据。",
    tables: ["admin_recovery_tickets（account_id 前导索引）"],
  },
  {
    version: "000016",
    file: "000016_v1_2_thread_facts_version.up.sql",
    title: "v1.2 帖子公开详情事实版本",
    scope: "Community 公开详情资源策略",
    summary:
      "新增 threads.facts_version，序列分配与触发器覆盖授权和内容事实变更；仅计数变化不推进版本。公开详情在返回正文前按版本复核当前可见快照，列表/批量策略仍待接入；回滚保留正文和修订，分配序列保留以避免重用已观察版本。",
    tables: ["threads（facts_version、序列与事实更新触发器）"],
  },
  {
    version: "000017",
    file: "000017_v1_2_admin_permission_facts_version.up.sql",
    title: "v1.2 管理域执行权限事实版本",
    scope: "Identity Admin 当前治理授予见证",
    summary:
      "新增管理域角色权限 facts_version，以序列/触发器保护删除再加入和元数据 ABA；实际角色、绑定和权限行可在命令事务中锁定。回滚保留角色权限数据和分配高水位；治理业务接入另行验收。",
    tables: ["admin_role_permissions（facts_version、序列和事实守卫）"],
  },

  {
    version: "000018",
    file: "000018_v1_2_business_actor_domains.up.sql",
    title: "v1.2 业务治理主体域存储",
    scope: "Community/RichText/资产/个人空间与配额的 actor 事实",
    summary:
      "八张现有表增加九组主体域及 opaque ID，保留旧 User 数值字段与外键。旧文本/NULL 保守记为 legacy_unknown，旧资产 admin 标签不改变 User FK 的历史来源；FK SET NULL 保留已知历史主体。帖子 actor 变化推进非复用事实版本，计数不推进；降级会丢失主体域或历史 ID 时拒绝。实际治理授权与入口另行验收。",
    tables: [
      "threads",
      "content_revisions",
      "content_moderation_cases",
      "content_moderation_actions",
      "richtext_article_contents",
      "asset_lifecycle_audits",
      "user_spaces",
      "user_storage_quotas",
    ],
  },

  {
    version: "000019",
    file: "000019_v1_2_post_authority_facts.up.sql",
    title: "v1.2 回复授权事实版本与删除主体",
    scope: "Community 回复事务锁/CAS数据前置",
    summary:
      "posts非复用事实版本覆盖owner/父帖/父回复/正文/状态/排序/metadata及删除actor；计数和普通updated_at不推进。历史缺少删除主体证据保留legacy_unknown，typed主体只与已删除状态并存。down保留原行与序列高水位，存在typed删除历史拒绝。实际作者/治理写入与分页授权另行验收。",
    tables: ["posts（facts_version、删除actor域/ID、序列与守卫）"],
  },
  {
    version: "000020",
    file: "000020_v1_2_article_authority_facts.up.sql",
    title: "v1.2 图文完整事实版本",
    scope: "RichText 事务事实锁/CAS数据前置",
    summary: "图文非复用版本覆盖正文/JSON/metadata/状态/creator/typed updater与删除时间；普通updated_at不推进。up/down/up保留原行和已有actor历史，分配高水位不复用；业务治理及HTTP另行验收。",
    tables: ["richtext_article_contents（facts_version、序列及守卫）"],
  },
  {
    version: "000021",
    file: "000021_v1_2_user_scoped_execution_facts.up.sql",
    title: "v1.2 用户目录执行事实版本",
    scope: "User 角色/作用域/权限事务事实锁数据前置",
    summary: "四张现有用户授权表共享非循环bigint分配，角色/作用域/权限绑定/定义的完整字段变化与删除重插推进版本；仅updated_at与调用者版本忽略。down保留全部原记录和序列高水位；不扩展管理域或冻结版块委派动作，业务命令与当前User证明另行验收。",
    tables: ["roles / user_roles / role_permissions / permission_definitions（facts_version、共享序列及守卫）"],
  },
  {
    version: "000022",
    file: "000022_v1_2_richtext_asset_binding_facts.up.sql",
    title: "v1.2 资产及附件绑定完整事实版本",
    scope: "RichText 命令实际事实锁数据前置",
    summary: "两张既有表的完整事实版本由共享非循环bigint序列和触发器维护；仅updated_at/调用者版本忽略，实际metadata、生命周期version、关系及排序ABA/删除重插可见。down保留原行、引用和分配高水位；认证、授权及实际文件命令另行验收。",
    tables: ["user_assets / richtext_article_attachments（facts_version、共享序列及守卫）"],
  },
  {
    version: "000023",
    file: "000023_v1_2_personal_space_facts.up.sql",
    title: "v1.2 个人空间与样式快照完整事实版本",
    scope: "空间作者及治理命令的事实存储前置",
    summary: "两张既有表共享非循环bigint分配；主页/样式/启停metadata及快照排序日期ABA/重插可见。空间仅同步时间/错误/updated_at忽略，完整私有行与actual锁及空库存admission由仓储提供。down保留原数据、主体域和高水位；业务命令另行验收。",
    tables: ["user_spaces / user_space_style_snapshots（facts_version、共享序列及守卫）"],
  },
  {
    version: "000024",
    file: "000024_v1_2_storage_quota_facts.up.sql",
    title: "v1.2 用户配额完整事实版本",
    scope: "Core User Storage 配额命令事实边界",
    summary: "既有配额表的全部字段（含时间和actor18归属）由非循环bigint序列与触发器维护事实版本；额外写入/ABA/删除重插可见。down保留原配额、User外键、独立Admin主体域及高水位；不新增业务表、不删除文件或变更使用量。",
    tables: ["user_storage_quotas（facts_version、非复用序列与守卫）"],
  },
];
const tableByName = (name: string) =>
  databaseTables.find((table) => table.name === name) || databaseTables[0];
const currentTable = computed(() => tableByName(selectedTable.value));
const chenRelations = buildChenRelations(databaseTables, relations);
function selectEntity(name: string) {
  if (!databaseTables.some(table => table.name === name)) return;
  if (!visibleTables.value.some(table => table.name === name)) domainFilter.value = 'all';
  selectedTable.value = name;
}

const visibleTables = computed(() => {
  if (domainFilter.value === "all") return databaseTables;
  if (domainFilter.value === "identity")
    return databaseTables.filter(
      (table) => table.domain === "identity" || table.domain === "community",
    );
  if (domainFilter.value === "space")
    return databaseTables.filter((table) => table.domain === "space");
  return databaseTables.filter(
    (table) =>
      table.domain === "plugin" ||
      table.domain === "integration" ||
      table.domain === "system",
  );
});



const domainLabel = (domain: Domain) =>
  ({
    identity: "身份",
    community: "社区",
    space: "空间与内容",
    plugin: "插件",
    integration: "集成",
    system: "系统",
  })[domain];

watch(domainFilter, () => {
  if (
    !visibleTables.value.some((table) => table.name === selectedTable.value)
  ) {
    selectedTable.value = visibleTables.value[0]?.name || "users";
  }
});
</script>

<style scoped>
.system-architecture {
  max-width: 1520px;
}
.page-header,
.toolbar-band,
.section-heading,
.inspector-heading,
.storage-card-heading,
.migration-card-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}
.page-header {
  margin-bottom: 16px;
  padding: 22px 24px;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  background: #fff;
}
.page-header h2 {
  margin: 4px 0 8px;
  font-size: 24px;
  color: #1f2937;
}
.page-header p,
.toolbar-band p,
.section-heading p,
.inspector-heading p,
.migration-card p {
  margin: 0;
  line-height: 1.6;
  color: #606266;
}
.eyebrow {
  margin: 0;
  font-size: 13px;
  font-weight: 700;
  color: #2563eb;
}
.architecture-alert {
  margin-bottom: 16px;
}
.architecture-tabs {
  padding: 0 18px 18px;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  background: #fff;
}
.toolbar-band {
  flex-wrap: wrap;
  padding: 16px 0;
  border-bottom: 1px solid #ebeef5;
}
.toolbar-band strong {
  display: block;
  margin-bottom: 4px;
  color: #303133;
}
.database-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 16px;
  margin-top: 16px;
}
.relation-board {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  align-content: start;
  max-height: 720px;
  overflow: auto;
  padding: 4px;
}
.relation-lane {
  display: grid;
  grid-template-columns: minmax(100px, 1fr) minmax(96px, 0.8fr) minmax(
      100px,
      1fr
    );
  align-items: center;
  gap: 8px;
  min-height: 114px;
  padding: 10px;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  background: #fbfcfe;
}
.table-node,
.catalog-node {
  min-width: 0;
  border: 1px solid #dce5f0;
  border-radius: 6px;
  background: #fff;
  color: #1f2937;
  text-align: left;
  cursor: pointer;
  transition:
    border-color 0.18s ease,
    box-shadow 0.18s ease;
}
.table-node {
  min-height: 84px;
  padding: 10px;
}
.table-node:hover,
.table-node[aria-pressed="true"],
.catalog-node:hover,
.catalog-node.selected {
  border-color: #409eff;
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.12);
}
.table-node strong,
.catalog-node strong {
  display: block;
  overflow: hidden;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.table-node small,
.catalog-node span {
  display: block;
  margin-top: 5px;
  overflow: hidden;
  color: #606266;
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.node-domain {
  display: inline-block;
  margin-bottom: 6px;
  color: #64748b;
  font-size: 11px;
  line-height: 1;
}
.relation-link {
  display: grid;
  grid-template-columns: auto minmax(12px, 1fr) auto minmax(12px, 1fr) auto;
  align-items: center;
  gap: 4px;
  color: #64748b;
  font-size: 11px;
  text-align: center;
}
.relation-link i {
  height: 1px;
  background: #94a3b8;
}
.relation-link em {
  max-width: 78px;
  overflow: hidden;
  color: #475569;
  font-style: normal;
  line-height: 1.25;
  text-overflow: ellipsis;
}
.field-list .is-key { font-weight: 700; text-decoration: underline; }
.table-inspector {
  position: static;
  top: 12px;
  align-self: start;
  padding: 18px;
  border: 1px solid #dbe4ee;
  border-radius: 8px;
  background: #f8fafc;
}
.inspector-heading {
  align-items: flex-start;
}
.inspector-heading h3 {
  margin: 0 0 4px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 17px;
}
.table-purpose {
  margin: 14px 0;
  line-height: 1.7;
  color: #475569;
}
.field-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.field-list code,
.maintenance-grid code {
  padding: 3px 5px;
  border-radius: 4px;
  background: #eef2f7;
  color: #334155;
  font-size: 12px;
}
.catalog-section {
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid #ebeef5;
}
.section-heading h3 {
  margin: 0 0 4px;
  font-size: 16px;
}
.table-catalog {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(172px, 1fr));
  gap: 10px;
  margin-top: 14px;
}
.catalog-node {
  padding: 11px;
}
.domain-identity {
  border-left: 3px solid #2563eb;
}
.domain-community {
  border-left: 3px solid #059669;
}
.domain-space {
  border-left: 3px solid #d97706;
}
.domain-plugin {
  border-left: 3px solid #7c3aed;
}
.domain-integration {
  border-left: 3px solid #db2777;
}
.domain-system {
  border-left: 3px solid #475569;
}
.data-flow {
  display: grid;
  grid-template-columns:
    minmax(150px, 0.8fr) minmax(80px, 0.25fr) minmax(180px, 1fr)
    minmax(80px, 0.25fr) minmax(230px, 1.4fr);
  align-items: center;
  gap: 12px;
  padding: 28px 0;
}
.flow-node {
  display: grid;
  justify-items: start;
  gap: 7px;
  min-height: 146px;
  padding: 18px;
  border: 1px solid #dbe4ee;
  border-radius: 8px;
  background: #fff;
}
.flow-node :deep(.el-icon) {
  font-size: 22px;
}
.flow-node strong {
  color: #1e293b;
}
.flow-node span {
  color: #64748b;
  font-size: 13px;
  line-height: 1.55;
}
.flow-client {
  border-top: 3px solid #2563eb;
}
.flow-api {
  border-top: 3px solid #059669;
}
.flow-postgres {
  border-left: 3px solid #7c3aed;
}
.flow-files {
  border-left: 3px solid #d97706;
}
.flow-logs {
  border-left: 3px solid #64748b;
}
.flow-arrow {
  display: grid;
  grid-template-columns: 1fr auto;
  align-items: center;
  gap: 4px;
  color: #64748b;
  font-size: 11px;
}
.flow-arrow::before {
  height: 1px;
  background: #94a3b8;
  content: "";
}
.flow-arrow::after {
  border-top: 5px solid transparent;
  border-bottom: 5px solid transparent;
  border-left: 7px solid #94a3b8;
  content: "";
}
.flow-targets {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}
.flow-targets .flow-node {
  min-height: 146px;
}
.flow-branch {
  align-self: stretch;
}
.flow-branch::before {
  background: repeating-linear-gradient(
    90deg,
    #94a3b8 0 8px,
    transparent 8px 12px
  );
}
.storage-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  margin: 10px 0 16px;
}
.storage-card {
  min-height: 238px;
  border-radius: 8px;
}
.storage-card-heading code {
  overflow: hidden;
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.storage-card p {
  margin: 0;
  color: #475569;
  line-height: 1.6;
}
.storage-card ul {
  min-height: 84px;
  margin: 12px 0;
  padding-left: 18px;
  color: #606266;
  font-size: 13px;
  line-height: 1.7;
}
.storage-note {
  padding-top: 10px;
  border-top: 1px solid #ebeef5;
  color: #909399;
  font-size: 12px;
  line-height: 1.5;
}
.migration-timeline {
  margin: 22px 0 0 4px;
}
.migration-card-heading {
  align-items: flex-start;
}
.migration-card-heading code {
  margin-right: 10px;
  color: #2563eb;
}
.migration-card-heading strong {
  color: #1f2937;
}
.migration-card p {
  margin: 10px 0;
}
.migration-tables {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.maintenance-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  margin-top: 18px;
}
.maintenance-grid article {
  padding: 16px;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  background: #f8fafc;
}
.maintenance-grid h3 {
  margin: 0 0 10px;
  font-size: 15px;
}
.maintenance-grid p {
  margin: 12px 0 0;
  color: #606266;
  line-height: 1.6;
  font-size: 13px;
}
@media (max-width: 1200px) {
  .database-layout {
    grid-template-columns: 1fr;
  }
  .table-inspector {
    position: static;
  }
  .storage-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .data-flow {
    grid-template-columns: 1fr;
  }
  .flow-arrow {
    min-height: 34px;
    grid-template-columns: 1fr;
    grid-template-rows: 1fr auto;
    justify-items: center;
  }
  .flow-arrow::before {
    width: 1px;
    height: 18px;
  }
  .flow-arrow::after {
    border-top: 7px solid #94a3b8;
    border-right: 5px solid transparent;
    border-left: 5px solid transparent;
    border-bottom: 0;
  }
  .flow-targets {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
  .flow-branch {
    display: none;
  }
}
@media (max-width: 820px) {
  .page-header,
  .toolbar-band {
    align-items: flex-start;
    flex-direction: column;
  }
  .relation-board {
    grid-template-columns: 1fr;
    max-height: none;
  }
  .storage-grid,
  .maintenance-grid,
  .flow-targets {
    grid-template-columns: 1fr;
  }
  .relation-lane {
    grid-template-columns: minmax(94px, 1fr) minmax(84px, 0.7fr) minmax(
        94px,
        1fr
      );
  }
  .architecture-tabs {
    padding: 0 12px 12px;
  }
}
</style>
