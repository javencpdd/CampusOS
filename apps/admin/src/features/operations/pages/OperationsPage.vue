<script setup lang="ts">
import { computed } from "vue";
import { RouterLink } from "vue-router";
import { formatTime } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { useResource } from "../../../shared/resources";
import LoadNotice from "../../../shared/LoadNotice.vue";
import QueueTable from "../components/QueueTable.vue";
import RequestSamples from "../components/RequestSamples.vue";
import { age, backlog, inspection } from "../model/signals";

const client = useClient();
const { data, loading, error, reload } = useResource(signal => client.operationsOverview({ signal }));
const queue = computed(() => backlog(data.value?.queues ?? []));
const check = computed(() => data.value && inspection(data.value.assets));
const pending = computed(() => {
  const current = data.value;
  return current ? current.connectors.unknownHooks + current.connectors.unknownMail + current.inference.unknown : 0;
});
</script>

<template>
  <div class="page-title">
    <div>
      <h1>运维总览</h1>
      <p v-if="data">采样于 <time :datetime="data.asOf">{{ formatTime(data.asOf) }}</time> · 手动刷新</p>
      <p v-else>查看当前进程、任务和原件状态。</p>
    </div>
    <button :disabled="loading" @click="reload">刷新总览</button>
  </div>
  <LoadNotice v-if="!data" :loading="loading" :error="error" @retry="reload" />
  <div v-else class="ops">
    <section class="card" aria-label="当前实例">
      <div class="identity">
        <div class="section-title">
          <span class="tag active">在线 · {{ data.instance.restored ? "恢复后启用" : "当前实例" }}</span>
          <span>版本 {{ data.version }} · 迁移 {{ data.instance.migration }}</span>
        </div>
        <details>
          <summary>写入代次 <code>{{ data.instance.epoch.slice(0, 8) }}…</code></summary>
          <dl>
            <dt>实例编号</dt><dd>{{ data.instance.id }}</dd>
            <dt>完整代次</dt><dd>{{ data.instance.epoch }}</dd>
            <dt>启用时间</dt><dd>{{ formatTime(data.instance.changedAt) }}</dd>
            <dt>构建标识</dt><dd>{{ data.revision === "development" ? "本地开发构建" : data.revision }}</dd>
          </dl>
          <p class="muted">切换前请在服务端复核完整代次和备份清单。还原与启用仅可通过本机命令执行。</p>
        </details>
      </div>
      <div class="stats">
        <div><span>占用连接</span><strong>{{ data.pool.inUse }} <small>/ {{ data.pool.max }}</small></strong><small>空闲 {{ data.pool.idle }} 个</small></div>
        <div><span>未完成事件</span><strong>{{ queue.total }}</strong><small>{{ queue.total ? "最早等待 " + age(queue.oldest) : "暂无积压" }}</small></div>
        <div><span>死信</span><strong :class="{ issue: queue.dead }">{{ queue.dead }}</strong><small>已暂停的投递</small></div>
        <div><span>外发待核对</span><strong :class="{ issue: pending }">{{ pending }}</strong><small>模型、通知和邮件</small></div>
      </div>
    </section>
    <section v-if="pending || queue.dead || !data.workers || check?.issue" class="warning" aria-label="需要处理">
      <strong>需要处理</strong>
      <p v-if="pending">外发结果未确定，请先在受管模型或外部连接中核对回执，避免重复发送。</p>
      <p v-if="queue.dead">请在服务端执行 <code>campusosctl instance deliveries</code> 查看暂停原因，核实后再决定是否重投。</p>
      <p v-if="!data.workers">本进程已关闭后台任务。仅在其他进程接管时，排队事件才会继续处理。</p>
      <p v-if="check?.issue">{{ check.text }}。请检查原件目录，并核对原件与容量报告。</p>
    </section>
    <div class="columns">
      <section class="card panel" aria-labelledby="runtime-title">
        <h2 id="runtime-title">连接与原件</h2>
        <article>
          <div class="section-title"><b>数据库</b><span>累计获取 {{ data.pool.acquires }} 次</span></div>
          <small>本进程等待连接 {{ data.pool.waits }} 次，共 {{ data.pool.waitMs }} 毫秒</small>
        </article>
        <article>
          <div class="section-title"><RouterLink to="/assets">原件与容量</RouterLink><span :class="{ issue: check?.issue }">{{ check?.text }}</span></div>
          <small v-if="data.assets.latest.length">{{ formatTime(data.assets.latest[0].checkedAt) }} 检查了 {{ data.assets.latest[0].examined }} 件原件</small>
          <small>当前有 {{ data.assets.pending }} 项上传或清理未完成</small>
        </article>
      </section>
      <section class="card panel" aria-labelledby="external-title">
        <h2 id="external-title">后台任务与外发</h2>
        <article>
          <div class="section-title"><RouterLink to="/inference">受管模型</RouterLink><span>{{ data.inference.enabled ? "已启用" : "未启用" }}</span></div>
          <small>进行中 {{ data.inference.active }} · 待核对 {{ data.inference.unknown }}</small>
        </article>
        <article>
          <div class="section-title"><RouterLink to="/connectors">外部连接</RouterLink><span>本地任务{{ data.workers ? "已启用" : "已关闭" }}</span></div>
          <small>通知未完成 {{ data.connectors.pendingHooks }} · 待核对 {{ data.connectors.unknownHooks }}</small>
          <small>邮件未完成 {{ data.connectors.pendingMail }} · 待核对 {{ data.connectors.unknownMail }}</small>
        </article>
      </section>
    </div>
    <QueueTable :rows="data.queues" />
    <RequestSamples :rows="data.requests" :size="data.window" />
  </div>
</template>

<style src="./operations.css"></style>
