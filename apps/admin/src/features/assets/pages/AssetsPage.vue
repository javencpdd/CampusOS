<script setup lang="ts">
import { formatTime, formatBytes } from "@campusos/ui";
import type { AssetsOverviewResult } from "@campusos/api-client/admin";
import { useClient } from "../../../shared/api";
import { useResource } from "../../../shared/resources";
import LoadNotice from "../../../shared/LoadNotice.vue";

const client = useClient();
const { data, loading, error, reload } = useResource(signal => client.assetsOverview({ signal }));
type Check = AssetsOverviewResult["recent"][number];
function issues(r: Check) {
  return r.missing + r.corrupt + r.untracked + r.quotaDrift + r.brokenBindings;
}
</script>

<template>
  <div class="page-title">
    <div>
      <h1>原件与容量</h1>
      <p>查看全站文件用量和最近五次对账结果。</p>
    </div>
    <button :disabled="loading" @click="reload">刷新汇总</button>
  </div>
  <LoadNotice v-if="!data" :loading="loading" :error="error" @retry="reload" />
  <template v-else>
    <p v-if="!data.enabled" class="warning">此实例尚未配置私有数据目录。</p>
    <p v-else-if="!data.available" class="notice" role="alert">原件目录异常，请检查挂载和目录标识。</p>
    <section aria-label="当前用量" class="card metrics">
      <div><span>已用空间</span><b>{{ formatBytes(data.used) }}</b><small>含回收站和待清理原件</small></div>
      <div><span>预留空间</span><b>{{ formatBytes(data.reserved) }}</b><small>{{ data.pending }} 项上传或清理未完成</small></div>
      <div><span>文件库原件</span><b>{{ data.ready }}</b><small>回收站另有 {{ data.trashed }} 件</small></div>
      <div><span>业务引用</span><b>{{ data.bindings }}</b><small>{{ data.owners }} 个账号已使用文件库</small></div>
    </section>
    <section class="card checks">
      <h2>原件对账</h2>
      <p class="muted">暂停写入后，在服务端执行下方命令。页面只读取已保存的汇总。</p>
      <code>campusosctl instance assets check --record</code>
      <p v-if="!data.recent.length" class="muted">暂无已保存的对账记录。</p>
      <article v-for="report in data.recent" :key="report.checkedAt">
        <header>
          <time :datetime="report.checkedAt">{{ formatTime(report.checkedAt) }}</time>
          <strong :class="issues(report) || report.pending ? 'attention' : ''">
            {{ issues(report) ? "发现差异" : report.pending ? "存在未完成任务" : "核对一致" }}
          </strong>
        </header>
        <p>核对 {{ report.examined }} 件原件，待处理 {{ report.pending }} 项。</p>
        <ul>
          <li>缺失 {{ report.missing }}</li><li>损坏 {{ report.corrupt }}</li>
          <li>未登记 {{ report.untracked }}</li><li>容量差异 {{ report.quotaDrift }} 个账号</li>
          <li>异常引用 {{ report.brokenBindings }}</li>
        </ul>
      </article>
    </section>
  </template>
</template>

<style scoped>
.metrics, .checks { padding: clamp(1rem, 3vw, 1.75rem); margin-top: 1.25rem }
.metrics { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(160px, 100%), 1fr)); gap: 1.5rem }
span, time { font-size: .94rem; color: var(--muted) }
b { display: block; font-size: clamp(1.3rem, 2vw, 1.7rem); margin: .22rem 0 }
code { display: block; padding: .7rem; background: var(--canvas); border-radius: var(--control-radius); overflow-wrap: anywhere; margin: 1rem 0 }
article { padding: 1rem 0; border-top: 1px solid var(--border) }
header, ul { display: flex; gap: .5rem 1rem; list-style: none; padding: 0; flex-wrap: wrap; align-items: center }
header { justify-content: space-between }
ul { color: var(--muted); font-size: .92rem }
strong { color: var(--accent) }
strong.attention { color: var(--danger) }
</style>
