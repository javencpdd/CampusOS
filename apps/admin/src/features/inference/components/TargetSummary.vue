<script setup lang="ts">
import type { Target } from "../model/policy";
defineProps<{ target: Target }>();
</script>
<template>
  <div class="target">
    <strong>{{ target.provider }} · {{ target.label }}</strong>
    <p>接收方　{{ target.origin }}</p>
    <p>远端模型　{{ target.model }}</p>
    <small>{{ target.protocol }} · 纯文本 · {{ target.ready ? target.authenticated ? "凭据就绪" : "连接无需凭据" : "凭据缺失" }}</small>
    <details><summary>核对目标摘要</summary><code>{{ target.digest }}</code></details>
  </div>
</template>
<style scoped>
.target { border-radius: var(--control-radius); background: var(--canvas); padding: 1rem; overflow-wrap: anywhere }
.target p { margin: .35rem 0; font-size: .92rem }
.target small { margin: .4rem 0 }
summary { cursor: pointer; color: var(--brand); font-weight: 600; font-size: .9rem; padding-top: .3rem }
code { user-select: all; font-size: .84rem }
</style>
