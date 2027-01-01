<script setup lang="ts">
import { computed, ref } from "vue";
import { PageTitle } from "@campusos/ui-admin";
import { useClient } from "../../../shared/api";
import { useResource } from "../../../shared/resources";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { labels, names, status, type Installation, type Package } from "../model/directory";
import PackageManager from "../components/PackageManager.vue";
import InstallationManager from "../components/InstallationManager.vue";

const api = useClient();
const { data, loading, error, reload } = useResource(async signal => {
  const [directory, boards] = await Promise.all([api.extensionsDirectory({ signal }), api.communityManagedBoards({ signal })]);
  return { ...directory, boards: boards.boards };
});
const tab = ref("instances");
const keyword = ref("");
const filter = ref("");
const notice = ref("");
const panel = ref<{ pkg?: Package }>();
const detail = ref<Installation>();
const list = computed(() => data.value?.installations ?? []);
const packages = computed(() => data.value?.packages ?? []);
const byId = computed(() => new Map(packages.value.map(p => [p.id, p])));
function matches(...attrs: (string | undefined)[]) {
  return attrs.join(" ").toLowerCase().includes(keyword.value.trim().toLowerCase());
}
const rows = computed(() => list.value.filter(i => {
  const pkg = byId.value.get(i.packageId);
  return (!filter.value || status(i) === filter.value) && matches(i.label, pkg?.publisher, pkg?.plugin, pkg?.version);
}));
const files = computed(() => packages.value.filter(p => matches(p.plugin, p.publisher, p.version)));
function switchTo(value: string) {
  tab.value = value;
  keyword.value = "";
  filter.value = "";
}
async function saved(message: string, packageId?: string) {
  detail.value = undefined;
  panel.value = undefined;
  notice.value = message;
  switchTo(packageId ? "packages" : "instances");
  await reload();
  const pkg = packageId && byId.value.get(packageId);
  if (pkg) panel.value = { pkg };
}
</script>

<template>
  <PageTitle title="管理插件" description="核验发布者，逐个版块批准举报队列提示。" icon="extensions">
    <button :disabled="loading" @click="reload">刷新目录</button>
    <button class="primary" :disabled="!data?.publishers.length" @click="panel = {}">导入管理包</button>
  </PageTitle>
  <p v-if="notice" role="status" class="success">{{ notice }}</p>
  <LoadNotice :loading="loading" :error="error" @retry="reload" />
  <template v-if="data">
    <p v-if="!data.publishers.length" class="warning trust">
      {{ data.invalidTrust ? "管理公钥目录格式无效。" : "尚未配置受信发布者。" }}
      请运维人员设置 <code>CAMPUSOS_ADMIN_EXTENSION_KEYS</code> 并重启服务。人工审核仍可使用。
    </p>
    <div class="counts">
      <button v-for="key in ['', 'disabled', 'isolated']" :key="key" class="card metric"
        :aria-pressed="tab === 'instances' && filter === key" @click="switchTo('instances'); filter = key">
        <span>{{ key ? labels[key] : "已安装" }}</span>
        <strong>{{ key ? list.filter(i => status(i) === key).length : list.length }}</strong>
      </button>
    </div>
    <section class="card">
      <div class="toolbar">
        <div class="filters">
          <button :aria-pressed="tab === 'instances'" @click="switchTo('instances')">安装实例</button>
          <button :aria-pressed="tab === 'packages'" @click="switchTo('packages')">管理包 <span>{{ packages.length }}</span></button>
        </div>
        <select v-if="tab === 'instances'" v-model="filter" aria-label="安装状态">
          <option value="">全部状态</option>
          <option v-for="key in ['disabled','approved','enabled','isolated']" :key="key" :value="key">{{ labels[key] }}</option>
        </select>
        <input v-model="keyword" type="search" aria-label="搜索名称或发布者" placeholder="名称、发布者或版本" />
      </div>
      <template v-if="tab === 'instances'">
        <ul v-if="rows.length" class="records">
          <li v-for="i in rows" :key="i.id">
            <div class="record-name">
              <strong>{{ i.label }}</strong>
              <small v-if="byId.has(i.packageId)">{{ byId.get(i.packageId)?.publisher }} · {{ byId.get(i.packageId)?.version }}</small>
              <small v-else>旧版实例</small>
            </div>
            <div class="record-name"><small>版块范围</small>{{ names(i.boards, data.boards) }}</div>
            <span class="tag" :class="{ active: status(i) === 'enabled' }">{{ labels[status(i)] }}</span>
            <button :aria-label="'查看 ' + i.label + ' 详情'" @click="detail = i">详情</button>
          </li>
        </ul>
        <div v-else class="empty">
          <strong>{{ list.length ? "没有匹配的安装实例" : "还没有安装管理插件" }}</strong>
          <p v-if="!list.length">从管理包安装后，再批准需要提示的版块。</p>
          <button v-if="packages.length" @click="switchTo('packages')">查看管理包</button>
        </div>
      </template>
      <ul v-else-if="files.length" class="records">
        <li v-for="p in files" :key="p.id">
          <div class="record-name"><strong>{{ p.plugin }}</strong><small>{{ p.publisher }} · {{ p.version }}</small></div>
          <div class="record-name"><small>SHA-256</small><code>{{ p.digest.slice(0, 12) }}…</code></div>
          <span class="tag" :class="{ active: p.trusted }">{{ p.trusted ? "已核验" : "已隔离" }}</span>
          <button :aria-label="'查看 ' + p.plugin + ' ' + p.version" @click="panel = { pkg: p }">查看</button>
        </li>
      </ul>
      <p v-else class="empty">{{ packages.length ? "没有匹配的包" : "尚未导入管理包" }}</p>
    </section>
    <PackageManager v-if="panel" :publishers="data.publishers" :pkg="panel.pkg"
      :installed="list.some(i => i.packageId === panel?.pkg?.id)" @close="panel = undefined" @saved="saved" />
    <InstallationManager v-if="detail" :item="detail" :packages="packages" :boards="data.boards"
      @close="detail = undefined" @saved="saved" />
  </template>
</template>
<style scoped>
.counts { display: grid; grid-template-columns: repeat(3, minmax(0,1fr)); gap: clamp(.35rem, 1.3vw, 1rem); margin-bottom: 1rem }
.metric { display: flex; align-items: center; gap: .3rem; flex-wrap: wrap; justify-content: space-between; padding: clamp(.5rem, 2vw, 1.1rem) }
.metric span { color: var(--muted); font-size: .9rem }
.metric strong { font-size: 1.45rem; font-variant-numeric: tabular-nums }
.metric[aria-pressed=true] { border-color: var(--brand); color: var(--brand); background: var(--pale) }
.trust { margin: 0 0 1rem }
@container workspace (max-width: 620px) {
  .records li { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: .45rem }
  .record-name:nth-child(2) { grid-area: 2 / 1 }
  .tag { justify-self: end }
  .metric { flex-direction: column }
}
</style>
