<script setup lang="ts">
import { computed, ref } from "vue";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { useClient } from "../../../shared/api";
import { useResource } from "../../../shared/resources";
import IndexDialog from "../components/IndexDialog.vue";
import CollectionEditor from "../components/CollectionEditor.vue";
import MaterialList from "../components/MaterialList.vue";
import { audience } from "../model/materials";

const api = useClient();
const { data, reload, error, loading } = useResource(signal => api.knowledgeManageCollections({ signal }));
const selected = ref("");
const current = computed(() => data.value?.collections.find(v => v.id === selected.value) ?? data.value?.collections[0]);
const indexOpen = ref(false);
const modal = ref<"new" | "edit">();
const message = ref("");
function saved(id: string) {
  message.value = "资料集合已保存。";
  selected.value = id;
  modal.value = undefined;
  void reload();
}
</script>
<template>
  <div class="page-title">
    <div><h1>官方资料</h1><p>按集合管理阅读范围，保留每次编辑和发布的记录。</p></div>
    <div class="actions">
      <button @click="indexOpen=true">管理索引</button>
      <button class="primary" :disabled="!data" @click="modal='new'">新建集合</button>
    </div>
  </div>
  <p v-if="message" class="success" role="status">{{ message }}</p>
  <LoadNotice :loading="loading" :error="error" @retry="reload" />
  <section v-if="data" class="card">
    <div class="toolbar">
      <select v-if="current" :value="current.id" aria-label="资料集合"
        @change="selected=($event.target as HTMLSelectElement).value; message=''">
        <option v-for="group in data.collections" :key="group.id" :value="group.id">{{ group.name }}</option>
      </select>
      <button @click="message=''; reload()">刷新资料</button>
    </div>
    <p v-if="!current" class="empty">还没有资料集合。先创建集合并指定谁能阅读。</p>
    <template v-else>
      <div class="summary">
        <div>
          <h2>{{ current.name }}</h2>
          <p class="muted">{{ current.enabled ? "已启用" : "已停用" }} · {{ audience(current.audience).text }}
            <span v-if="current.audience === 'selected'"> · {{ current.members.length }} 人</span></p>
        </div>
        <button @click="modal='edit'">集合设置</button>
      </div>
      <MaterialList :key="current.id + current.revision" :group="current" @notice="message=$event" />
    </template>
  </section>
  <IndexDialog v-if="indexOpen" @close="indexOpen=false" />
  <CollectionEditor v-if="modal" :group="modal === 'edit' ? current : undefined"
    @close="modal=undefined" @saved="saved" />
</template>
<style scoped>
select { max-width: 100%; flex: 1 }
.summary { display: flex; align-items: center; flex-wrap: wrap; gap: .75rem; justify-content: space-between; padding: 1.3rem; background: var(--wash); overflow-wrap: anywhere }
.summary p { margin: .3rem 0 0 }
</style>
