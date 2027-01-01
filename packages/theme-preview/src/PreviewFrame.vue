<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref } from "vue";
import type { Pack, Target } from "@campusos/theme-schema";
import type { Device } from "@campusos/layout-engine";
import { ThemeScope } from "@campusos/theme-engine";
import WebSample from "./samples/WebSample.vue";
import AdminSample from "./samples/AdminSample.vue";
import SpaceSample from "./samples/SpaceSample.vue";

const props = defineProps<{ pack?: Pack; target: Target; device: Device; mode: "light" | "dark"; page?: string; crop?: boolean; brand?: string }>();
const host = ref<HTMLElement>();
const canvas = ref<HTMLElement>();
const available = ref(0);
const height = ref(0);
const width = computed(() => ({ desktop: 1366, tablet: 820, mobile: 390 })[props.device]);
const scale = computed(() => Math.min(1, available.value / width.value));
const size = computed(() => props.crop ? Math.round(width.value * .57) : height.value);
let observer: ResizeObserver | undefined;
onMounted(() => {
  function measure() {
    available.value = host.value?.clientWidth ?? 0;
    height.value = canvas.value?.offsetHeight ?? 0;
  }
  observer = new ResizeObserver(measure);
  observer.observe(host.value!);
  observer.observe(canvas.value!);
  measure();
});
onBeforeUnmount(() => observer?.disconnect());
</script>
<template>
  <div ref="host" class="preview-frame" :style="{ height: Math.ceil(scale * size) + 'px' }" role="img" :aria-label="(pack?.name || '系统内置') + '外观预览'">
    <div ref="canvas" class="surface" inert aria-hidden="true" :style="{ width: width + 'px', transform: 'scale(' + scale + ')' }">
      <ThemeScope v-slot="{ layout, pack: valid }" :pack="pack" :target="target" :device="device" :mode="mode" class="canvas">
        <WebSample v-if="target==='web'" :pack="valid" :layout="layout" :page="page" :brand="brand" />
        <AdminSample v-else-if="target==='admin'" :layout="layout" :page="page" />
        <SpaceSample v-else :pack="valid" :layout="layout" />
      </ThemeScope>
    </div>
  </div>
</template>
<style scoped>
.preview-frame { overflow: hidden; position: relative; width: 100%; display: flex; justify-content: center }
.surface { flex: none; transform-origin: top center; align-self: flex-start; user-select: none; pointer-events: none }
.canvas { background-color: var(--canvas); min-height: 780px; container: sample / inline-size; overflow-wrap: anywhere }
</style>
