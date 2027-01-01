<script setup lang="ts">
import RulePreview from "./RulePreview.vue";
import { describe, type Package } from "../model/directory";
defineProps<{ pkg: Package }>();
</script>

<template>
  <section class="review">
    <div class="line">
      <strong>{{ pkg.plugin }} · {{ pkg.version }}</strong>
      <span :class="{ active: pkg.trusted }" class="tag">{{ pkg.trusted ? "签名已核验" : "已隔离" }}</span>
    </div>
    <p class="muted">发布者 {{ pkg.publisher }}<template v-if="pkg.trusted"> · 宿主协议 v{{ pkg.hostApi }}</template></p>
    <small>SHA-256</small><code>{{ pkg.digest }}</code>
    <template v-if="pkg.trusted">
      <h3>举报队列提示</h3>
      <p>仅处理当前页的案件状态、举报次数区间和建案时长区间。按顺序显示首条匹配的提示。</p>
      <RulePreview :key="pkg.digest" :pkg="pkg" />
      <ol><li v-for="(r, index) in pkg.rules" :key="index">{{ describe(r) }}</li></ol>
      <small>不能读取正文、操作案件或连接外部服务。</small>
    </template>
    <p v-else class="warning">当前公钥无法核验此包，请先联系运维人员核对发布者。</p>
  </section>
</template>
<style scoped>
.review { border: 1px solid var(--border); padding: 1rem; border-radius: var(--control-radius); overflow-wrap: anywhere }
.line { display: flex; gap: .5rem; justify-content: space-between; align-items: center; flex-wrap: wrap }
.tag { margin: 0 }
.review small { margin-top: .4rem }
code { font-size: .8rem; user-select: all; display: block; color: var(--muted) }
h3 { margin: 1rem 0 .25rem; font-size: 1rem }
ol { margin: .6rem 0; padding-left: 1.5rem; font-size: .92rem }
li { margin: .25rem 0 }
p { font-size: .92rem; margin: .5rem 0 }
</style>
