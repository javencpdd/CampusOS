<script setup lang="ts">
import { ref } from "vue";
import { ArticleContent, type ArticleAPI } from "@campusos/article-ui";
import { actionLabel, stateLabel, kindLabel, formatTime, type Detail } from "./model";
const props = defineProps<{ detail: Detail; busy: boolean; api: ArticleAPI }>();
const emit = defineEmits<{ back: []; expired: []; stale: []; decide: [action: string, reason: string] }>();
const article = props.detail.contentKind === "article" && !!props.detail.body;
const loaded = ref(!article);
const action = ref("");
const reason = ref("");

function submit() {
  if (!loaded.value || props.busy || !reason.value.trim() || !props.detail.actions.includes(action.value)) return;
  emit("decide", action.value, reason.value.trim());
}
</script>

<template>
  <article class="case-sheet">
    <header>
      <button class="quiet" :disabled="busy" @click="emit('back')">返回案件列表</button>
      <span class="flag">{{ stateLabel(detail.case.state) }}</span>
    </header>
    <h2>案件详情</h2>
    <p class="muted">{{ kindLabel(detail.case.target.targetKind) }}版本 {{ detail.currentRevision }}
      · 案件版本 {{ detail.case.revision }} · {{ formatTime(detail.case.createdAt) }}</p>
    <section v-if="detail.title || detail.body" class="evidence">
      <h3>{{ detail.title || "回复内容" }}</h3>
      <ArticleContent v-if="article" :id="detail.case.target.targetId" :case-id="detail.case.id"
        :revision="detail.currentRevision" :api="api" @expired="emit('expired')"
        @stale="loaded=false; emit('stale')" @ready="loaded=true" />
      <p v-else class="text">{{ detail.body }}</p>
    </section>
    <h3>举报理由 · {{ detail.case.count }}</h3>
    <p v-if="detail.case.count > detail.reports.length">显示最早 {{ detail.reports.length }} 条举报。</p>
    <ul>
      <li v-for="(report, i) in detail.reports" :key="i">
        <p class="text">{{ report.text }}</p><small>{{ formatTime(report.createdAt) }}</small>
      </li>
    </ul>
    <template v-if="detail.history.length">
      <h3>处置记录</h3>
      <ul>
        <li v-for="step in detail.history" :key="step.revision">
          <strong>{{ actionLabel(step.action) }}</strong> <small>{{ formatTime(step.createdAt) }}</small>
          <p v-if="step.reason" class="text">{{ step.reason }}</p>
        </li>
      </ul>
    </template>
    <p v-if="!loaded" role="status" class="muted">读取正文后可处理此案件。</p>
    <form v-else-if="detail.actions.length" @submit.prevent="submit">
      <h3>处理案件</h3>
      <label>处置方式
        <select v-model="action" required :disabled="busy">
          <option value="" disabled>请选择处置方式</option>
          <option v-for="verb in detail.actions" :key="verb" :value="verb">{{ actionLabel(verb) }}</option>
        </select>
      </label>
      <p v-if="action === 'withdraw'" class="warn">撤回后成员将无法查看该内容。请向作者说明具体理由。</p>
      <p v-if="action === 'restore'" class="warn">确认后，原有可见范围内的成员将能再次阅读此内容。</p>
      <label>处置理由
        <textarea v-model="reason" rows="3" maxlength="500" required :disabled="busy" placeholder="请说明依据，请勿包含举报人信息"></textarea>
      </label>
      <button class="primary" :disabled="!action || !reason.trim() || busy">{{ busy ? "提交中…" : "确认处置" }}</button>
    </form>
    <p v-else class="muted">此案件已处理或需由其他审核员复核。</p>
  </article>
</template>
