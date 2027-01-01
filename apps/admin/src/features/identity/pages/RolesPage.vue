<script setup lang="ts">
import { computed, ref } from "vue";
import { useResource } from "../../../shared/resources";
import { useClient } from "../../../shared/api";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { roleName, type Binding } from "../model/grants";
import GrantEditor from "../components/GrantEditor.vue";
import ProvisionAdmin from "../components/ProvisionAdmin.vue";

const api = useClient();
const { data, loading, error, reload } = useResource(async signal => {
  const [{ boards }, { items }] = await Promise.all([
    api.communityManagedBoards({ signal }),
    api.identityListRoles({ signal }),
  ]);
  return { boards, items, byId: new Map(boards.map(board => [board.id, board])) };
});
const editing = ref<{ current?: Binding; reviewer?: string }>();
const provision = ref(false);
const notice = ref("");
const keyword = ref("");
const status = ref("all");
const rows = computed(() => (data.value?.items ?? []).filter(item =>
  (status.value === "all" || item.active === (status.value === "active")) &&
  [item.login, item.displayName, roleName(item.role), data.value?.byId.get(item.boardId)?.name ?? ""]
    .some(text => text.toLowerCase().includes(keyword.value.trim().toLowerCase()))));

function created(login: string) {
  provision.value = false;
  notice.value = "已创建后台账号 " + login + "。";
  editing.value = { reviewer: login };
}

function saved(message: string) {
  status.value = "all";
  editing.value = undefined;
  notice.value = message;
  keyword.value = "";
  void reload();
}
</script>
<template>
  <div class="page-title">
    <div><h1>角色授权</h1><p>按版块管理用户版主和后台审核员。</p></div>
    <div class="actions">
      <button :disabled="!data" @click="provision=true">新建后台账号</button>
      <button class="primary" :disabled="!data" @click="editing={}">添加授权</button>
    </div>
  </div>
  <p v-if="notice" class="success" role="status">{{ notice }}</p>
  <LoadNotice :loading="loading" :error="error" @retry="reload" />
  <section v-if="data" class="card">
    <div class="toolbar">
      <strong>版块授权 · {{ rows.length }}</strong>
      <select v-model="status" aria-label="授权状态">
        <option value="all">全部状态</option><option value="active">已授权</option><option value="inactive">已撤销</option>
      </select>
      <input v-model="keyword" type="search" placeholder="账号、版块或角色" aria-label="搜索授权" />
      <button @click="notice=''; reload()">刷新</button>
    </div>
    <div v-if="!rows.length" class="empty">{{ keyword || status !== "all" ? "没有符合条件的授权。" : "没有版块授权。实例所有者无需重复授权。" }}</div>
    <ul v-else class="records roles">
      <li v-for="item in rows" :key="item.id">
        <div class="record-name"><strong>{{ item.displayName }}</strong><small>{{ item.login }}</small></div>
        <div class="record-name">{{ data.byId.get(item.boardId)?.name ?? "未知版块" }}
          <small>{{ roleName(item.role) }}{{ data.byId.get(item.boardId)?.enabled ? "" : " · 版块已停用" }}</small>
        </div>
        <span class="tag" :class="{ active: item.active }">{{ item.active ? "已授权" : "已撤销" }}</span>
        <button :disabled="!item.active && !data.byId.get(item.boardId)?.enabled"
          @click="editing={current:item}">{{ item.active ? "撤销" : "重新授权" }}</button>
      </li>
    </ul>
  </section>
  <ProvisionAdmin v-if="provision" @close="provision=false" @created="created" />
  <GrantEditor v-if="editing && data" :items="data.items" :boards="data.boards"
    :current="editing.current" :reviewer="editing.reviewer" @close="editing=undefined" @saved="saved" />
</template>
