<script setup lang="ts">
import { ProfileSheet } from "@campusos/ui-web";
import type { Layout } from "@campusos/layout-engine";
import type { Pack } from "@campusos/theme-schema";
defineProps<{ layout: Layout; pack?: Pack }>();
const display = { note: "欢迎来聊聊你最近读过的书。", interests: "胶片摄影　自然观察　文学" };
</script>
<template>
  <div class="space">
    <ProfileSheet preview :layout="layout" :display="display" :artwork="pack?.artwork" name="林同学" bio="喜欢阅读、摄影和去校园湖边散步。" />
  </div>
</template>
<style scoped>
.space { width: min(92%,var(--content) * .75); margin: 2em auto }
</style>
