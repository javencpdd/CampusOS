<script setup lang="ts">
import { onBeforeUnmount, ref } from "vue";
import { pngSource } from "@campusos/theme-schema";
import { artwork, limits, type Asset } from "./images";
const props = defineProps<{ name: Asset; value?: string }>();
const emit = defineEmits<{ change: [value: string | undefined]; busy: [value: boolean] }>();
const limit = limits[props.name];
const reading = ref(false);
const error = ref("");
let active = true;
onBeforeUnmount(() => { active = false; });
async function choose(e: Event) {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  reading.value = true;
  emit("busy", true);
  error.value = "";
  try {
    const value = await artwork(file, props.name);
    if (active) emit("change",value);
  } catch (err) {
    error.value = err instanceof DOMException ? "无法解码此 PNG 图片。" : (err as Error).message;
  } finally {
    reading.value = false;
    emit("busy", false);
    input.value = "";
  }
}
</script>
<template>
  <div class="image-field">
    <label>{{ limit.title }}<input type="file" accept="image/png" :disabled="reading" @change="choose" /></label>
    <small>仅 PNG，最大 {{ limit.width }} × {{ limit.height }} 像素，{{ limit.kib }} KiB。</small>
    <p v-if="error" role="alert">{{ error }}</p>
    <div v-if="value" class="resource">
      <img :src="pngSource(value)" :alt="limit.title" />
      <button type="button" :disabled="reading" @click="emit('change',undefined)">移除{{ limit.title }}</button>
    </div>
  </div>
</template>
<style scoped>
.image-field { margin-top: 1rem; display: grid; gap: .5rem }
input { padding: .45rem; font-size: .85rem }
.resource { display: flex; gap: .6rem; align-items: center; flex-wrap: wrap }
img { width: min(100%, 100px); max-height: 100px; object-fit: contain }
</style>
