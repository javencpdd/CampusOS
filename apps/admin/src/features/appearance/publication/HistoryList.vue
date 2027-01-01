<script setup lang="ts">
import { inject, ref } from "vue";
import { formatTime, useRequest } from "@campusos/ui";
import type { Theme } from "@campusos/theme-schema";
import { useClient } from "../../../shared/api";
import { unauthorized } from "../../../shared/resources";
import { explain, type Edition } from "../model/directory";
const props = defineProps<{ item: Theme; selected: number }>();
defineEmits<{ choose: [entry: Edition] }>();
const api = useClient();
const entries = ref<Edition[]>([]);
const cursor = ref<string>();
const names: Record<string,string> = { install: "安装", update: "更新", rollback: "回滚", disable: "停用", enable: "启用", remove: "卸载", restore: "恢复" };
const { run, loading, error } = useRequest(inject(unauthorized, () => {}), undefined, explain);
function more() {
  void run(signal => api.appearanceHistory({ themeId: props.item.id, before: cursor.value }, { signal }), result => {
    entries.value.push(...result.items);
    cursor.value = result.next;
  });
}
more();
</script>
<template>
  <div class="history" role="group" aria-label="发布历史">
    <div class="entries">
      <button v-for="entry in entries" :key="entry.revision" :aria-pressed="selected===entry.revision" @click="$emit('choose',entry)">
        #{{ entry.revision }} {{ names[entry.action] }} · {{ entry.version }}
        <small>{{ formatTime(entry.createdAt) }}{{ entry.revision === item.revision ? " · 当前" : "" }}</small>
      </button>
    </div>
    <p v-if="loading" role="status">正在读取历史…</p>
    <p v-if="error" role="alert">{{ error }}</p>
    <button v-if="cursor || error" :disabled="loading" @click="more">{{ error ? "重试" : "更早记录" }}</button>
  </div>
</template>
<style scoped>
.entries { display: grid; gap: .36rem; max-height: 45dvh; overflow: auto; padding: .25rem; margin: -.25rem }
button { text-align: left; white-space: normal; font-size: .86rem; border-color: var(--border) }
button[aria-pressed=true] { color: var(--brand); background: var(--pale); border-color: var(--brand) }
small { font-size: .78rem }
@media (max-width: 750px) { .entries { display: flex; flex-wrap: wrap; max-height: 9rem } .entries button { flex: 1 1 8rem; min-width: 0 } }
</style>
