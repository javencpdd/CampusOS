# 数据库 ER 图

当前迁移截至 `000041`，覆盖 20 个 schema、80 张表和 59 个外键列。运行 `make database-er` 可随数据库目录一起更新。

每个框是一张表。箭头从含外键的表指向被引用的表，线上标出源字段和目标字段。同一对表之间的外键列合在一条线上显示，具体约束组合以迁移 SQL 为准。

跨业务模块通过 API 核对的归属关系请参阅存储边界。遇到不渲染 Mermaid 的阅读器，可以在数据库目录的外键列查看相同信息。

[字段、索引与迁移](数据库目录.md) · [数据存储与备份边界](数据存储与备份边界.md)

[账号、会话与设备](#identity) · [论坛帖子](#community) · [个人文档](#documents) · [文件](#assets) · [管理插件](#extensions) · [管理模型](#inference)

[`academics`](#academics) · [`appearance`](#appearance) · [`assets`](#assets) · [`audit`](#audit) · [`commands`](#commands) · [`community`](#community) · [`connectors`](#connectors) · [`documents`](#documents) · [`events`](#events) · [`extensions`](#extensions) · [`identity`](#identity) · [`inference`](#inference) · [`knowledge`](#knowledge) · [`moderation`](#moderation) · [`mutualaid`](#mutualaid) · [`notifications`](#notifications) · [`operations`](#operations) · [`publishing`](#publishing) · [`secondhand`](#secondhand) · [`space`](#space)

## academics

```mermaid
flowchart LR
    t1["academics.adjustments"]
    t2["academics.entries"]
    t3["academics.terms"]
    t4["academics.timetables"]
    t1 -->|"term_id → id"| t3
    t2 -->|"timetable_id → id"| t4
    t4 -->|"term_id → id"| t3
```

## appearance

```mermaid
flowchart LR
    t1["appearance.drafts"]
    t2["appearance.editions"]
    t3["appearance.packages"]
    t4["appearance.releases"]
    t5["appearance.site"]
    t6["appearance.themes"]
    t1 -->|"theme_id → theme_id"| t3
    t2 -->|"theme_id → theme_id"| t3
    t3 -->|"theme_id → id"| t6
    t4 -->|"edition_id → id"| t2
    t4 -->|"theme_id → id"| t6
    t5 -->|"admin_theme_id → theme_id<br/>space_theme_id → theme_id"| t3
    t5 -->|"theme_id → id"| t6
    t6 -->|"id → theme_id<br/>revision → revision"| t4
```

## assets

```mermaid
flowchart LR
    t1["assets.bindings"]
    t2["assets.inspections"]
    t3["assets.objects"]
    t4["assets.personal_uploads"]
    t5["assets.quotas"]
    t6["assets.volume"]
    t1 -->|"object_id → id"| t3
    t3 -->|"owner_id → owner_id"| t5
    t4 -->|"object_id → id"| t3
```

## audit

```mermaid
flowchart LR
    t1["audit.entries"]
```

## commands

```mermaid
flowchart LR
    t1["commands.receipts"]
```

## community

```mermaid
flowchart LR
    t1["community.boards"]
    t2["community.likes"]
    t3["community.replies"]
    t4["community.thread_tags"]
    t5["community.threads"]
    t2 -->|"reply_id → id"| t3
    t2 -->|"thread_id → id"| t5
    t3 -->|"thread_id → id"| t5
    t4 -->|"thread_id → id"| t5
    t5 -->|"board_id → id"| t1
```

## connectors

```mermaid
flowchart LR
    t1["connectors.attempts"]
    t2["connectors.bindings"]
    t3["connectors.deliveries"]
    t4["connectors.mail_queue"]
    t5["connectors.receipts"]
    t6["connectors.subscriptions"]
    t1 -->|"delivery_id → id"| t3
    t3 -->|"subscription_id → id"| t6
    t5 -->|"binding_id → id"| t2
```

## documents

```mermaid
flowchart LR
    t1["documents.items"]
    t2["documents.versions"]
    t1 -->|"current_version → number<br/>id → document_id"| t2
    t2 -->|"document_id → id"| t1
```

## events

```mermaid
flowchart LR
    t1["events.deliveries"]
    t2["events.outbox"]
    t3["events.routes"]
    t1 -->|"event_id → event_id"| t2
```

## extensions

```mermaid
flowchart LR
    t1["extensions.admin_approvals"]
    t2["extensions.admin_installations"]
    t3["extensions.admin_packages"]
    t4["extensions.consents"]
    t5["extensions.installations"]
    t6["extensions.packages"]
    t7["extensions.permissions"]
    t1 -->|"installation_id → id"| t2
    t1 -->|"capability → capability<br/>digest → digest<br/>package_id → id"| t3
    t2 -->|"package_id → id"| t3
    t4 -->|"installation_id → id"| t5
    t5 -->|"package_id → id"| t6
    t7 -->|"installation_id → id"| t5
```

## identity

```mermaid
flowchart LR
    t1["identity.accounts"]
    t2["identity.challenges"]
    t3["identity.personal_attempts"]
    t4["identity.personal_downloads"]
    t5["identity.personal_grants"]
    t6["identity.personal_keys"]
    t7["identity.personal_policy"]
    t8["identity.personal_tokens"]
    t9["identity.personal_usage"]
    t10["identity.recovery_contacts"]
    t11["identity.registration_challenges"]
    t12["identity.registration_policy"]
    t13["identity.role_bindings"]
    t14["identity.sessions"]
    t2 -->|"account_id → id"| t1
    t3 -->|"account_id → id"| t1
    t4 -->|"account_id → id"| t1
    t4 -->|"device_id → id"| t6
    t5 -->|"device_id → id"| t6
    t6 -->|"account_id → id"| t1
    t8 -->|"grant_id → id"| t5
    t9 -->|"account_id → id"| t1
    t10 -->|"account_id → id"| t1
    t13 -->|"account_id → id<br/>changed_by → id"| t1
    t14 -->|"account_id → id"| t1
```

## inference

```mermaid
flowchart LR
    t1["inference.admin_runs"]
    t2["inference.admin_scenes"]
    t3["inference.policy"]
    t4["inference.runs"]
    t1 -->|"scene_id → scene_id"| t2
```

## knowledge

```mermaid
flowchart LR
    t1["knowledge.answer_permits"]
    t2["knowledge.collections"]
    t3["knowledge.document_grants"]
    t4["knowledge.index_runs"]
    t5["knowledge.material_versions"]
    t6["knowledge.materials"]
    t7["knowledge.members"]
    t8["knowledge.search_items"]
    t5 -->|"material_id → id"| t6
    t6 -->|"collection_id → id"| t2
    t6 -->|"id → material_id<br/>published_revision → revision<br/>revision → revision"| t5
    t7 -->|"collection_id → id"| t2
```

## moderation

```mermaid
flowchart LR
    t1["moderation.actions"]
    t2["moderation.cases"]
    t3["moderation.reports"]
    t1 -->|"case_id → id"| t2
    t3 -->|"case_id → id"| t2
```

## mutualaid

```mermaid
flowchart LR
    t1["mutualaid.requests"]
```

## notifications

```mermaid
flowchart LR
    t1["notifications.inbox"]
    t2["notifications.preferences"]
```

## operations

```mermaid
flowchart LR
    t1["operations.instance"]
    t2["operations.schema_history"]
```

## publishing

```mermaid
flowchart LR
    t1["publishing.articles"]
    t2["publishing.attachments"]
    t3["publishing.revisions"]
    t2 -->|"thread_id → thread_id"| t1
    t3 -->|"thread_id → thread_id"| t1
```

## secondhand

```mermaid
flowchart LR
    t1["secondhand.listings"]
```

## space

```mermaid
flowchart LR
    t1["space.profiles"]
```
