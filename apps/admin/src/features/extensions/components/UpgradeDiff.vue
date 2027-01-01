<script setup lang="ts">
import RulePreview from "./RulePreview.vue";
import { computed } from "vue";
import { describe, type Package } from "../model/directory";
const props = defineProps<{ current: Package; target: Package }>();
const differences = computed(() => {
  const old = props.current.rules.map(describe);
  const next = props.target.rules.map(describe);
  return Array.from({ length: Math.max(old.length, next.length) }, (_, i) => ({
    n: i + 1, from: old[i], to: next[i],
  })).filter(row => row.from !== row.to);
});
</script>
<template>
  <div class="diff">
    <strong>{{ current.version }} → {{ target.version }}</strong>
    <small>目标摘要 {{ target.digest }}</small>
    <RulePreview :key="target.digest" :pkg="target" :previous="current" />
    <p v-if="!differences.length">规则及顺序没有变化。</p>
    <div v-for="row in differences" :key="row.n">
      <p>第 {{ row.n }} 条规则</p>
      <del v-if="row.from">{{ row.from }}</del>
      <ins v-if="row.to">{{ row.to }}</ins>
    </div>
  </div>
</template>
<style scoped>
.diff { overflow-wrap: anywhere; font-size: .92rem }
.diff small { margin-top: .35rem }
del, ins { display: block }
ins { color: var(--ok) }
del { color: var(--danger) }
</style>
