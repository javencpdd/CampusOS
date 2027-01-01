<script setup lang="ts">
import { computed, ref, watch } from "vue";
import PreviewFrame from "./PreviewFrame.vue";
import { Icon } from "@campusos/icons";
import type { Device } from "@campusos/layout-engine";
import type { Pack, Target } from "@campusos/theme-schema";
const props = defineProps<{ pack?: Pack; target: Target; brand: string; before?: Pack; compare?: boolean }>();
const devices = { desktop: "桌面", tablet: "平板", mobile: "手机" } as const;
const device = ref<Device>("desktop");
const mode = ref<"light" | "dark">(props.pack?.tokens.mode === "dark" ||
  props.pack?.tokens.mode === "system" && matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
watch(() => props.pack?.tokens.mode, value => {
  mode.value = value === "dark" || (value === "system" && matchMedia("(prefers-color-scheme: dark)").matches) ? "dark" : "light";
});
const actual = ref(false);
const width = computed(() => ({ desktop: 1366, tablet: 820, mobile: 390 })[device.value]);
const page = ref("home");
const compare = ref(false);
const side = ref(false);
const pages = computed((): Record<string, string> => {
  if (props.target === "web") return { home: "社区首页", reading: "阅读详情" };
  if (props.target === "admin") return { home: "版块管理", review: "审核工作区" };
  return { home: "成员主页" };
});
const columns = computed(() => {
  if (side.value) return [{ label: "浅色", pack: props.pack, mode: "light" as const }, { label: "深色", pack: props.pack, mode: "dark" as const }];
  const next = { label: "预览", pack: props.pack, mode: mode.value };
  return props.compare && compare.value ? [{ label: "当前版本", pack: props.before, mode: mode.value }, next] : [next];
});
</script>
<template>
  <div class="previews">
    <div class="controls">
      <div class="switches" role="group" aria-label="预览设备">
        <button v-for="(label,key) in devices" :key="key" type="button" :aria-label="'预览' + label" :aria-pressed="device===key" @click="device=key">
          <Icon :name="key==='desktop' ? 'monitor' : key==='mobile' ? 'phone' : 'tablet'" :size="17" />{{ label }}
        </button>
      </div>
      <select v-if="target!=='personal-space'" v-model="page" aria-label="预览页面">
        <option v-for="(label,key) in pages" :key="key" :value="key">{{ label }}</option>
      </select>
      <select :value="side ? 'both' : mode" aria-label="预览模式" @change="e => {
        const value = (e.target as HTMLSelectElement).value;
        side = value === 'both';
        if (value === 'dark' || value === 'light') mode = value;
      }">
        <option value="light">浅色</option><option value="dark">深色</option><option value="both">深浅对照</option>
      </select>
      <button type="button" :aria-pressed="actual" aria-label="按原尺寸预览" @click="actual=!actual">{{ actual ? "适应宽度" : "100%" }}</button>
      <button v-if="props.compare" type="button" :aria-pressed="compare && !side" @click="compare=!compare || side; side=false">版本对照</button>
    </div>
    <div class="views" :class="{ paired: columns.length>1 && !actual }" :style="actual ? { '--actual': width + 'px' } : {}" tabindex="0" role="region" aria-label="风格效果，可滚动查看">
      <div v-for="col in columns" :key="col.label" class="view">
        <b v-if="columns.length>1">{{ col.label }} · {{ col.pack?.version || '系统内置' }}</b>
        <PreviewFrame :pack="col.pack" :target="target" :page="page" :mode="col.mode" :device="device" :brand="brand" />
      </div>
    </div>
  </div>
</template>
<style scoped>
.previews { min-width: 0; container: preview / inline-size }
.controls, .switches, button { display: flex; flex-wrap: wrap; gap: .45rem; align-items: center }
.controls { margin-bottom: .75rem }
.switches { gap: .2rem }
.controls > * { width: auto }
button, select { font-size: .84rem; min-height: 40px; padding: .42rem .58rem }
button[aria-pressed=true] { background: var(--pale); border-color: var(--brand); color: var(--brand) }
.views { display: grid; grid-template-columns: minmax(0,1fr); gap: .65rem; max-height: var(--preview-height,59dvh); overflow: auto; overscroll-behavior: contain; background: var(--canvas); padding: .65rem; border-radius: var(--control-radius); border: 1px solid var(--border) }
.view { min-width: var(--actual, 0) }
b { display: block; font-size: .84rem; margin-bottom: .5rem }
@container preview (min-width: 690px) { .views.paired { grid-template-columns: repeat(2, minmax(0,1fr)) } }
@container preview (max-width: 320px) { button svg { display: none } .views { padding: .3rem } }
</style>
