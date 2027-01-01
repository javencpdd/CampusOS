<script setup lang="ts">
import { tokens, type Pack } from "@campusos/theme-schema";
import { contrast } from "@campusos/design-tokens";
const props = defineProps<{ pack: Pack }>();
const emit = defineEmits<{ patch: [value: Partial<Pack>, key?: string] }>();
const colors = { accent: "浅色主色", night: "深色主色", highlight: "插图点缀" };
const names: Record<keyof typeof tokens,string> = {
  mode: "默认明暗", font: "字体", size: "字号", density: "信息密度", corners: "圆角",
  buttons: "按钮形状", shadow: "阴影", icons: "图标粗细", motion: "动效",
};
function update(key: keyof Pack["tokens"], event: Event, merge = false) {
  const value = (event.target as HTMLInputElement).value;
  emit("patch",{ tokens: { ...props.pack.tokens, [key]: value } }, merge ? key : undefined);
}
</script>
<template>
  <div class="colors">
    <label v-for="(label,key) in colors" :key="key">
      <input type="color" :aria-label="label" :value="pack.tokens[key]" @input="update(key,$event,true)" />
      <span>{{ label }}<small>{{ pack.tokens[key] }}</small></span>
      <small v-if="key!=='highlight'" :class="{ low: contrast(pack.tokens[key],key==='accent' ? '#ffffff' : '#192630') < (key==='accent' ? 6 : 7) }">
        {{ contrast(pack.tokens[key],key==='accent' ? '#ffffff' : '#192630').toFixed(2) }} : 1
      </small>
    </label>
  </div>
  <div class="grid">
    <label v-for="(options,key) in tokens" :key="key">{{ names[key] }}
      <select :value="pack.tokens[key]" @change="update(key,$event)">
        <option v-for="(label,id) in options" :key="id" :value="id" :disabled="pack.target==='admin' && id==='lively'">{{ label }}</option>
      </select>
    </label>
  </div>
</template>
<style scoped>
.colors { display: grid; gap: .5rem; margin-bottom: 1rem }
.colors label { display: flex; gap: .75rem; align-items: center; cursor: pointer }
input[type=color] { padding: .14rem; width: 3.4rem; height: 3rem; cursor: pointer }
small { font-variant-numeric: tabular-nums; font-weight: 480 }
label > small { margin-left: auto; color: var(--ok); font-weight: 650 }
label > small.low { color: var(--danger) }
.grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(7rem,100%),1fr)); gap: .9rem }
</style>
