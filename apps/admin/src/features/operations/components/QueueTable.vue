<script setup lang="ts">
import { age, consumers, type Overview } from "../model/signals";

defineProps<{ rows: Overview["queues"] }>();
</script>
<template>
  <section class="card panel" aria-labelledby="queues-title">
    <h2 id="queues-title">事件队列</h2>
    <p class="muted">重试中的任务已计入排队或处理中。最早等待时间从事件发生时计算。</p>
    <table v-if="rows.length" aria-label="本地任务">
      <thead><tr>
        <th scope="col">消费者</th><th scope="col">排队</th><th scope="col">处理中</th>
        <th scope="col">重试中</th><th scope="col">死信</th><th scope="col">最早等待</th>
      </tr></thead>
      <tbody>
        <tr v-for="q in rows" :key="q.consumer">
          <th scope="row">{{ consumers[q.consumer] || q.consumer }}</th>
          <td data-label="排队">{{ q.ready }}</td>
          <td data-label="处理中">{{ q.leased }}</td>
          <td data-label="重试中">{{ q.retried }}</td>
          <td data-label="死信" :class="{ issue: q.dead }">{{ q.dead }}</td>
          <td data-label="最早等待">{{ q.ready + q.leased ? age(q.oldestSeconds) : "—" }}</td>
        </tr>
      </tbody>
    </table>
    <p v-else>未登记事件消费者。</p>
  </section>
</template>
