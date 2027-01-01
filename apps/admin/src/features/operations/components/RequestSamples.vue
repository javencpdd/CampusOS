<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { millis, requests, type Overview } from "../model/signals";

const props = defineProps<{ rows: Overview["requests"]; size: number }>();
const search = ref("");
const step = 8;
const limit = ref(step);
const matches = computed(() => requests(props.rows, search.value));
watch(search, () => { limit.value = step; });
</script>

<template>
  <section class="card panel samples" aria-labelledby="request-title">
    <div class="section-title">
      <h2 id="request-title">请求样本</h2>
      <input v-model="search" type="search" aria-label="筛选接口" placeholder="筛选接口" />
    </div>
    <p class="muted">每个接口取本进程最近 {{ size }} 次已完成请求，按 5xx 次数和 P95 耗时降序排列。耗时单位为毫秒，SQL 次数为样本总计。</p>
    <table v-if="matches.length" aria-label="接口性能">
      <thead><tr>
        <th scope="col">接口</th><th scope="col">样本</th><th scope="col">P50</th><th scope="col">P95</th>
        <th scope="col">SQL P95</th><th scope="col">SQL 次数</th><th scope="col">4xx</th><th scope="col">5xx</th>
      </tr></thead>
      <tbody>
        <tr v-for="r in matches.slice(0, limit)" :key="r.operation">
          <th scope="row">{{ r.operation }}</th>
          <td data-label="样本">{{ r.samples }}</td>
          <td data-label="P50">{{ millis(r.p50Us) }}</td>
          <td data-label="P95">{{ millis(r.p95Us) }}</td>
          <td data-label="SQL P95">{{ millis(r.sqlP95Us) }}</td>
          <td data-label="SQL 次数">{{ r.sqlCount }}</td>
          <td data-label="4xx">{{ r.clientErrors }}</td>
          <td data-label="5xx" :class="{ issue: r.serverErrors }">{{ r.serverErrors }}</td>
        </tr>
      </tbody>
    </table>
    <p v-else role="status">{{ rows.length ? "没有匹配的接口。" : "本进程还没有请求样本。" }}</p>
    <button v-if="matches.length > limit" class="more" @click="limit += step">查看更多接口（剩余 {{ matches.length - limit }}）</button>
  </section>
</template>

<style scoped>
input { max-width: 13rem }
.more { margin-top: 1rem }
</style>
