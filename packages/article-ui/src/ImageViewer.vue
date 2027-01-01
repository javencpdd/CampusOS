<script setup lang="ts">
import { ref } from "vue";
import { DialogPanel } from "@campusos/ui";
defineProps<{ src: string; alt: string }>();
defineEmits<{ close: [] }>();
const actual = ref(false);
</script>
<template>
  <DialogPanel class="image-viewer" title="查看图片" :busy="false" @close="$emit('close')">
    <div class="stage" tabindex="0" role="region" aria-label="图片区域">
      <img :src="src" :alt="alt" :class="{ actual }" />
    </div>
    <div class="foot">
      <span>{{ alt }}</span>
      <button type="button" class="secondary" :aria-pressed="actual" @click="actual = !actual">{{ actual ? "适应窗口" : "原始尺寸" }}</button>
    </div>
  </DialogPanel>
</template>
<style scoped>
dialog.image-viewer { width: min(96vw, 1080px); max-height: 95dvh; padding: clamp(12px, 2vw, 22px) }
.stage { display: flex; overflow: auto; max-height: 66dvh; background: var(--canvas); overscroll-behavior: contain; border-radius: var(--control-radius) }
.stage img { margin: auto; object-fit: contain; max-width: 100%; max-height: 66dvh }
.stage .actual { flex: none; max-width: none; max-height: none }
.foot { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: .8rem; margin-top: 1rem }
</style>
