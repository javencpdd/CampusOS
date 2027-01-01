<script setup lang="ts">
import { computed, shallowRef } from "vue";
import { formatTime } from "@campusos/ui";
import { approved, description, names, type Collection, type Target } from "../model/directory";
import ApprovalDialog from "./ApprovalDialog.vue";

const props = defineProps<{ targets: Target[]; choices: Collection[]; publishing: boolean }>();
defineEmits<{ saved: [message: string] }>();
const edit = shallowRef<{ target: Target; disable: boolean }>();
const rows = computed(() => props.targets.map(target => {
  const collection = approved(target, props.choices);
  const permission = target.permission;
  const state = !permission ? "未批准" : !permission.enabled ? "已停用" : collection ? "已生效" : "已失效";
  return { target, permission, collection, state };
}));
const active = computed(() => rows.value.filter(row => row.collection).length);
</script>

<template>
  <section class="card approvals" aria-label="批准范围">
    <header>
      <div>
        <h2>{{ publishing ? "发布订阅" : "服务授权" }}</h2>
        <p>{{ publishing ? "仅通知新发布的资料编号与版本。接收地址由运维登记。" : "每个服务可按协议分别选择一个公开集合。更改集合后需重新批准。" }}</p>
      </div>
      <div class="count"><strong>{{ active }}</strong> / {{ targets.length }} 已生效</div>
    </header>
    <p v-if="!targets.length" class="empty">{{ publishing ? "尚未登记 Webhook 接收端。" : "尚未登记机器账号。" }}请先配置运维目录并重启实例。</p>
    <template v-else>
      <p v-if="!choices.length" class="warning">暂无可用的公开集合。可在「官方资料」中新增或启用。</p>
      <ul class="records">
        <li v-for="{target, permission, collection, state} in rows" :key="target.id + target.kind">
          <div class="record-name">
            <div class="row-head"><strong>{{ target.label }}</strong><span class="protocol">{{ names[target.kind] }}</span>
              <span class="tag" :class="{ active: collection, stale: state==='已失效' }">{{ state }}</span></div>
            <small v-if="target.destination">{{ target.destination }}</small>
            <p v-if="collection">{{ collection.name }} · 修订 {{ collection.revision }}</p>
            <p v-else-if="state==='已失效'" class="stale-text">服务或集合已变化，请核对后重新批准。</p>
            <small v-if="target.digest">{{ description(target) }}</small>
            <details>
              <summary>查看编号</summary>
              <small>服务 {{ target.id }}</small>
              <small v-if="permission">批准 {{ permission.id }} · 修订 {{ permission.revision }} · {{ formatTime(permission.changedAt) }}</small>
              <small v-if="permission">集合 {{ permission.collection.id }} · 修订 {{ permission.collection.revision }}</small>
            </details>
          </div>
          <div class="actions">
            <button v-if="permission?.enabled" @click="edit={ target, disable: true }">停用</button>
            <button v-if="target.digest" :disabled="!choices.length" @click="edit={ target, disable: false }">
              {{ collection ? "调整范围" : permission ? "重新批准" : "批准访问" }}
            </button>
          </div>
        </li>
      </ul>
    </template>
  </section>
  <ApprovalDialog v-if="edit" v-bind="edit" :choices="choices" @close="edit=undefined" @saved="$emit('saved', $event)" />
</template>

<style scoped>
.approvals { overflow: hidden; margin-bottom: 1.25rem }
header { display: flex; flex-wrap: wrap; align-items: center; gap: .7rem; padding: 1.3rem 1.5rem; background: var(--wash); justify-content: space-between }
header p { margin: .35rem 0 0; font-size: .92rem; color: var(--muted) }
.count { white-space: nowrap; color: var(--accent) }
.count strong { font-size: 1.65rem; line-height: 1.1 }
.row-head { display: flex; flex-wrap: wrap; align-items: center; gap: .55rem }
.protocol { font-size: .83rem; font-weight: 550; color: var(--muted) }
.stale { background: var(--warn-wash); color: var(--warn) }
.stale-text { color: var(--warn) }
.record-name p { font-size: .93rem; margin: .35rem 0 0 }
details { margin-top: .4rem; font-size: .85rem }
summary { width: fit-content; cursor: pointer; color: var(--accent) }
@media (max-width: 640px) {
  header { padding: 1rem }
  .records li { align-items: stretch; flex-direction: column }
  .record-name { flex-basis: auto }
  .actions button { flex: 1 }
}
</style>
