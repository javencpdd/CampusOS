<script setup lang="ts">
import { computed } from "vue";
import { OrderList } from "@campusos/ui";
import { choices, navigation, surfaces, widths, type Pack, type Target } from "@campusos/theme-schema";

const props = defineProps<{ pack: Pack; target: Target }>();
const emit = defineEmits<{ patch: [value: Partial<Pack>] }>();
const options = computed(() => choices[props.target]);
const layouts = computed(() => ({
  desktop: options.value.desktop, tablet: options.value.tablet, mobile: options.value.mobile,
  width: props.target === "admin" ? { normal: widths.normal, wide: widths.wide } : widths,
}));
const layoutNames = { desktop: "桌面布局", tablet: "平板布局", mobile: "手机布局", width: "内容宽度" };
const surfaceNames = { texture: "背景纹理", hero: "主题插画", list: "帖子列表", reading: "阅读宽度", records: "管理记录", profile: "个人卡片" };
const available = computed(() => (Object.keys(surfaces) as (keyof typeof surfaces)[])
  .filter(key => props.pack.surfaces[key] && !(props.target === "admin" && key === "texture")));
function selected(e: Event) { return (e.target as HTMLSelectElement).value; }
function layout(changes: Partial<Pack["layout"]>) { emit("patch", { layout: { ...props.pack.layout, ...changes } }); }
</script>
<template>
  <div class="layout-fields">
    <label v-for="(items,key) in layouts" :key="key">{{ layoutNames[key] }}
      <select :value="pack.layout[key]" :disabled="Object.keys(items).length===1" @change="layout({[key]:selected($event)})">
        <option v-for="(text,id) in items" :key="id" :value="id">{{ text }}</option>
      </select>
    </label>
    <label v-for="key in available" :key="key">{{ surfaceNames[key] }}
      <select :value="pack.surfaces[key]" :disabled="key==='hero' && !!pack.artwork"
        @change="emit('patch',{surfaces:{...pack.surfaces, [key]:selected($event)}})">
        <option v-for="(text,id) in surfaces[key]" :key="id" :value="id">{{ text }}</option>
      </select>
      <small v-if="key==='hero' && pack.artwork">当前使用自定义插画</small>
    </label>
  </div>
  <OrderList title="区域顺序" :labels="options.regions" :model-value="pack.layout.regions" @update:model-value="layout({regions:$event})" />
  <OrderList v-if="target==='web' && pack.layout.navigation" title="导航顺序" :labels="navigation" :model-value="pack.layout.navigation" @update:model-value="layout({navigation:$event})" />
</template>
<style scoped>
.layout-fields { display: grid; gap: .8rem; grid-template-columns: repeat(auto-fit, minmax(min(7.5rem,100%),1fr)); margin-bottom: 1rem }
fieldset + fieldset { margin-top: 1.2rem }
</style>
