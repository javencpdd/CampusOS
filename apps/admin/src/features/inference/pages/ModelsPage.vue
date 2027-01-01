<script setup lang="ts">
import { computed, ref } from "vue";
import { PageTitle } from "@campusos/ui-admin";
import { useResource } from "../../../shared/resources";
import { useClient } from "../../../shared/api";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { active, explain } from "../model/policy";
import SceneEditor from "../components/SceneEditor.vue";
import TargetSummary from "../components/TargetSummary.vue";
import TrialDialog from "../components/TrialDialog.vue";
import RunsPage from "./RunsPage.vue";

const api = useClient();
const { data, loading, error, reload } = useResource(signal => api.inferenceManagement({ signal }));
const history = ref(false);
const notice = ref("");
const panel = ref<"edit" | "close" | "trial">();
const target = computed(() => data.value && active(data.value));
const issue = computed(() => data.value ? explain(data.value) : "");
function refresh(msg = "") {
  panel.value = undefined;
  notice.value = msg;
  void reload();
}
function end(sent: boolean) {
  panel.value = undefined;
  if (sent) refresh();
}
</script>
<template>
  <PageTitle title="AI 模型" description="为后台手工草拟选择已登记的文本模型，按 UTC 日管理额度。" icon="inference">
    <button :disabled="loading" @click="refresh()">刷新配置</button>
    <button class="primary" :disabled="!data?.targets.length" @click="panel = 'edit'">配置场景</button>
  </PageTitle>
  <p v-if="notice" role="status" class="success">{{ notice }}</p>
  <nav aria-label="管理模型视图" class="filters">
    <button :aria-pressed="!history" @click="history = false">连接与场景</button>
    <button :aria-pressed="history" @click="history = true">运行记录<span v-if="data?.unresolved"> · {{ data.unresolved }} 待核对</span></button>
  </nav>
  <RunsPage v-if="history" @updated="refresh('已登记核对结论。')" />
  <template v-else>
    <LoadNotice :loading="loading" :error="error" @retry="reload" />
    <div v-if="data" class="grid">
      <section class="card scene">
        <div class="heading">
          <h2>手工草拟</h2>
          <span class="tag" :class="{ active: data.available }">{{ data.available ? "已批准" : data.scene.enabled ? "暂不可用" : "未启用" }}</span>
        </div>
        <p v-if="issue" class="warning">{{ issue }}</p>
        <TargetSummary v-if="target" :target="target" />
        <p>仅接收管理员手动输入的文本，回答不会直接发布。</p>
        <small>修订 {{ data.scene.revision }} · {{ data.scene.timeoutSeconds }} 秒 · 最多 {{ data.scene.outputTokens }} token</small>
        <div class="actions">
          <button v-if="data.scene.enabled" @click="panel = 'close'">关闭场景</button>
          <button class="primary" :disabled="!!issue || !data.available" @click="panel = 'trial'">手工试用</button>
        </div>
      </section>
      <section class="card usage">
        <h2>今日余量</h2>
        <small>{{ data.day }} UTC</small>
        <p class="quota"><strong>{{ data.remaining }}</strong> 次可用</p>
        <div v-for="m in [
          { name: '站点用量', used: data.used, max: data.scene.dailyLimit },
          { name: '本人用量', used: data.personalUsed, max: data.scene.perAdmin },
          { name: '当前并发', used: data.running, max: data.scene.concurrentLimit },
        ]" :key="m.name">
          <p>{{ m.name }} <span>{{ m.used }} / {{ m.max }}</span></p>
          <progress :aria-label="m.name" :value="Math.min(m.used, m.max)" :max="m.max" />
        </div>
      </section>
      <section class="card connections">
        <div class="toolbar"><h2>已登记的模型</h2><small>连接地址和凭据由运维人员管理</small></div>
        <ul v-if="data.targets.length" class="records">
          <li v-for="t in data.targets" :key="t.modelId">
            <div class="record-name"><strong>{{ t.provider }}</strong><small>{{ t.origin }}</small></div>
            <div class="record-name"><strong>{{ t.label }}</strong><small>{{ t.model }} · {{ t.maxOutputTokens }} token</small></div>
            <span class="tag" :class="{ active: t.ready }">{{ t.ready ? "配置就绪" : "缺少凭据" }}</span>
          </li>
        </ul>
        <p v-else class="empty">暂无可选连接</p>
      </section>
    </div>
  </template>
  <SceneEditor v-if="data && (panel === 'edit' || panel === 'close')" :data="data" :stop="panel === 'close'" @saved="refresh" @close="panel = undefined" />
  <TrialDialog v-if="data && panel === 'trial' && target" :target="target" :scene="data.scene" @close="end" />
</template>
<style scoped>
.filters { margin: 0 0 1rem; flex-wrap: wrap }
.grid { display: grid; grid-template-columns: minmax(0, 1.6fr) minmax(15rem,1fr); gap: 1rem }
.scene, .usage { padding: var(--panel-pad); overflow-wrap: anywhere }
.heading, .usage p { display: flex; justify-content: space-between; align-items: center; gap: .4rem }
.heading { margin-bottom: 1rem }
.heading .tag { margin: 0 }
.scene .actions { margin-top: 1.2rem }
.warning { margin-bottom: .9rem }
.usage .quota { justify-content: start; align-items: baseline; color: var(--brand) }
.quota strong { font-size: 2rem; line-height: 1.2 }
.usage span { font-variant-numeric: tabular-nums }
progress { display: block; width: 100%; height: .6rem; accent-color: var(--accent) }
.connections { grid-column: 1/-1 }
@container workspace (max-width: 670px) {
  .grid { grid-template-columns: minmax(0,1fr) }
  .records li { display: grid; grid-template-columns: minmax(0,1fr) auto }
  .record-name:nth-child(2) { grid-area: 2 / 1 / 2 / -1 }
}
</style>
