<script setup lang="ts">
import { PageTitle } from "@campusos/ui-admin";
import { computed, ref } from "vue";
import { exportTables, owners, searchCatalog, tables } from "../model/catalog";

import migrations from "../catalog/migrations.json";

const latest = migrations.at(-1)?.file.slice(0, 6);
const owner = ref("");
const query = ref("");
const results = computed(() => searchCatalog(owner.value, query.value));
</script>
<template>
  <PageTitle title="数据架构" icon="layout">
    <template #description><p>本次构建截至迁移 {{ latest }}，包含 {{ owners.length }} 个数据库模式、{{ tables.length }} 张表。仅展示结构说明。</p></template>
    <button @click="exportTables">导出全部 JSON</button>
  </PageTitle>
  <section class="card">
    <details class="history">
      <summary>迁移历史（{{ migrations.length }} 步）</summary>
      <ol reversed>
        <li v-for="step in [...migrations].reverse()" :key="step.file">
          <code>{{ step.file }}</code>
          <p v-if="step.tables.length">新建 {{ step.tables.join("、") }}</p>
          <p v-else>未新增数据表</p>
        </li>
      </ol>
    </details>
    <div class="toolbar">
      <select v-model="owner" aria-label="所属模式">
        <option value="">全部模式</option>
        <option v-for="id in owners" :key="id">{{ id }}</option>
      </select>
      <input v-model="query" type="search" aria-label="搜索数据表" placeholder="表名、用途或字段" />
      <span>{{ results.length }} 项</span>
    </div>
    <div v-if="!results.length" class="empty">没有符合条件的数据表。</div>
    <details v-for="item in results" :key="item.fullName">
      <summary>{{ item.title }} <code>{{ item.fullName }}</code></summary>
      <p>{{ item.purpose }}</p>
      <dl>
        <dt>字段</dt><dd><code v-for="field in item.fields" :key="field">{{ field }}</code></dd>
        <dt v-if="item.indexes?.length">显式索引</dt>
        <dd v-if="item.indexes?.length"><code v-for="key in item.indexes" :key="key">{{ key }}</code></dd>
        <dt v-if="item.references">外键</dt>
        <dd v-if="item.references"><div v-for="(target, field) in item.references" :key="field">{{ field }} → {{ target }}</div></dd>
        <dt>建表迁移</dt><dd>{{ item.migration }}</dd>
      </dl>
    </details>
  </section>
</template>
<style scoped>
.history { border: 0 }
.history ol { margin: .75em 0 0; max-height: 18rem; overflow: auto; padding-inline-start: 2rem }
.history li { padding: .5rem 0 }
.history p { margin: .2rem 0; color: var(--muted) }
details { padding: 1.05rem 1.35rem; border-top: 1px solid var(--border); overflow-wrap: anywhere }
summary { font-weight: 600; cursor: pointer }
summary code { margin-left: .45rem; font-weight: 400; color: var(--muted) }
dt { margin: .8rem 0 .25rem; color: var(--muted); font-weight: 600 }
dd { margin: 0 }
dd code { display: inline-block; background: var(--canvas); padding: .15rem .45rem; border-radius: var(--chip-radius); margin: 0 .4rem .3rem 0 }
</style>
