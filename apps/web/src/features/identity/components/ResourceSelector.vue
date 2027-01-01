<script setup lang="ts">
import { computed, ref } from "vue";
import { formatBytes, useRequest } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { resources, type Collection, type Selection } from "../model/devices";

const props = defineProps<{ kind: Collection }>();
const emit = defineEmits<{ expired: [] }>();
const chosen = defineModel<Selection>({ required: true });
const api = useClient();
type Option = { id: string; name: string };
const options = ref<Option[]>([]);
const filter = ref("");
const visible = computed(() => {
  const term = filter.value.trim().toLowerCase();
  if (!term) return options.value;
  return options.value.filter(item => item.name.toLowerCase().includes(term) || item.id.includes(term));
});
const cursor = ref<string>();
const { loading, error, run } = useRequest(() => emit("expired"));
async function choices(signal: AbortSignal): Promise<{ items: Option[]; nextCursor?: string }> {
  const query = { cursor: cursor.value };
  if (props.kind === "boards") return api.communityListBoards({ signal });
  if (props.kind === "documents") {
    const page = await api.documentsList(query, { signal });
    return { ...page, items: page.items.map(x => ({ id: x.id, name: x.title + " · v" + x.current.number + " · " + x.id.slice(-6) })) };
  }
  const page = await api.assetsLibrary(query, { signal });
  return { ...page, items: page.items.map(x => ({ id: x.id, name: x.name + " · " + formatBytes(x.size) + " · " + x.id.slice(-6) })) };
}
function more() {
  void run(choices, page => {
    const merged = new Map(options.value.map(item => [item.id, item]));
    for (const item of page.items) merged.set(item.id, item);
    options.value = [...merged.values()];
    cursor.value = page.nextCursor;
  });
}
function toggleAll() { chosen.value = { all: !chosen.value.all, ids: [] }; }
function toggle(id: string) {
  const ids = new Set(chosen.value.ids);
  if (ids.has(id)) ids.delete(id);
  else if (ids.size < 100) ids.add(id);
  chosen.value = { all: false, ids: [...ids] };
}
more();
</script>
<template>
  <fieldset>
    <legend>{{ resources[kind] }}范围</legend>
    <label><input type="checkbox" :checked="chosen.all" @change="toggleAll" />全部{{ resources[kind] }}（含以后新增）</label>
    <template v-if="!chosen.all">
      <label v-if="options.length > 6 || cursor || filter">筛选已加载的{{ resources[kind] }}
        <input type="search" v-model="filter" maxlength="100" autocomplete="off" placeholder="名称或编号" @keydown.enter.prevent />
      </label>
      <small class="muted">已选 {{ chosen.ids.length }} / 100</small>
      <div class="options">
        <label v-for="item in visible" :key="item.id">
          <input type="checkbox" :checked="chosen.ids.includes(item.id)"
            :disabled="chosen.ids.length >= 100 && !chosen.ids.includes(item.id)" @change="toggle(item.id)" />{{ item.name }}
        </label>
      </div>
      <p v-if="filter.trim() && !visible.length && !loading" role="status">已加载的{{ resources[kind] }}中没有匹配项。</p>
      <p v-if="loading" role="status">正在读取…</p>
      <p v-else-if="error" role="alert">{{ error }} <button type="button" class="secondary" @click="more">重试</button></p>
      <button v-else-if="cursor" class="secondary" type="button" @click="more">更多{{ resources[kind] }}</button>
      <p v-else-if="!options.length" class="muted">暂无可选{{ resources[kind] }}</p>
    </template>
  </fieldset>
</template>
<style scoped>
.options { max-height: 12rem; overflow: auto; overflow-wrap: anywhere; scroll-padding: .4rem }
</style>
