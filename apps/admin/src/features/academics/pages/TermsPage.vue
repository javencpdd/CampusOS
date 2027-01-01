<script setup lang="ts">
import { ref } from "vue";
import { dateAfter } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { useResource } from "../../../shared/resources";
import TermEditor from "../components/TermEditor.vue";
import type { Term } from "../model/term";

const api = useClient();
const { loading, error, data, reload } = useResource(signal => api.academicsManageTerms({ signal }));
const modal = ref<{ term?: Term }>();
const message = ref("");
function saved(name: string) {
  modal.value = undefined;
  message.value = "已保存学期「" + name + "」";
  void reload();
}
</script>
<template>
  <div class="page-title">
    <div><h1>学期校历</h1><p>管理开学日期、教学周和停补课安排。校历使用北京时间。</p></div>
    <button class="primary" :disabled="!data" @click="modal={}">新建学期</button>
  </div>
  <p v-if="message" class="success" role="status">{{ message }}</p>
  <LoadNotice :loading="loading" :error="error" @retry="reload" />
  <section v-if="data" class="card">
    <div class="toolbar">
      <strong>共 {{ data.terms.length }} 个学期</strong>
      <button @click="message=''; reload()">刷新校历</button>
    </div>
    <p v-if="!data.terms.length" class="empty muted">暂无学期。创建后成员可在个人课表中添加课程。</p>
    <article v-for="term in data.terms" :key="term.id">
      <div>
        <h2>{{ term.name }}</h2>
        <p>{{ term.startsOn }} 至 {{ dateAfter(term.startsOn, term.weeks * 7 - 1) }}</p>
        <p class="muted">{{ term.weeks }} 周 · {{ term.closed ? "已关闭，只读" : "开放编辑" }} · 版本 {{ term.revision }}</p>
      </div>
      <button @click="modal={ term }">编辑校历</button>
      <ul v-if="term.adjustments.length">
        <li v-for="day in term.adjustments" :key="day.date">
          {{ day.date }} · {{ day.follows ? "按 " + day.follows + " 上课" : "停课" }} · {{ day.reason }}
        </li>
      </ul>
    </article>
  </section>
  <TermEditor v-if="modal" :term="modal.term" @close="modal=undefined" @saved="saved" />
</template>
<style scoped>
article { display: flex; align-items: center; flex-wrap: wrap; justify-content: space-between; padding: clamp(15px, 3vw, 25px); gap: 12px; border-top: 1px solid var(--border); overflow-wrap: anywhere }
article p { margin-bottom: 0 }
ul { width: 100%; padding: 12px 20px 12px 36px; border-radius: var(--control-radius); background: var(--wash) }
</style>
