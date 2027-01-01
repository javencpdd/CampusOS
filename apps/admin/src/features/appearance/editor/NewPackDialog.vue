<script setup lang="ts">
import { ref } from "vue";
import { DialogPanel } from "@campusos/ui";
import { targets, type Pack, type Target } from "@campusos/theme-schema";
import type { Site } from "../model/directory";
import { starter, suggestId } from "./new";
const props = defineProps<{ site: Site }>();
const emit = defineEmits<{ close: []; start: [value: Pack] }>();
const target = ref<Target>("web");
function start() {
  const taken = props.site.themes.filter(t => t.target === target.value).map(t => t.slug ?? "");
  emit("start", starter(target.value,suggestId(taken)));
}
</script>
<template>
  <DialogPanel title="新建风格包" :busy="false" @close="emit('close')">
    <form @submit.prevent="start">
      <label>应用目标
        <select v-model="target"><option v-for="(label,key) in targets" :key="key" :value="key">{{ label }}</option></select>
      </label>
      <p class="muted">{{ target==='admin' ? "可调整导航、信息密度和记录样式。权限与风险提示始终可见。" : target==='web' ? "可调整用户导航、社区首页、帖子列表、阅读页和品牌图片。" : "可设置主页卡片、封面和展示顺序，成员可以单独选择。" }}</p>
      <div class="actions"><button type="button" @click="emit('close')">取消</button><button class="primary">开始设计</button></div>
    </form>
  </DialogPanel>
</template>
