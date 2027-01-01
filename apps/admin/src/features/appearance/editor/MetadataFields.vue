<script setup lang="ts">
import type { Pack } from "@campusos/theme-schema";
defineProps<{ pack: Pack; lockId: boolean }>();
defineEmits<{ patch: [value: Partial<Pack>, key?: string] }>();
const fields = [
  ["name","风格名称",24], ["id","包标识",40], ["version","版本号",11],
  ["author","作者",48], ["license","许可",48],
] as const;
function text(e: Event) { return (e.target as HTMLInputElement).value; }
</script>
<template>
  <div class="fields">
    <label v-for="[key,label,limit] in fields" :key="key">{{ label }}
      <input :value="pack[key]" :readonly="key==='id' && lockId" :maxlength="limit" :spellcheck="false" required @input="$emit('patch',{[key]:text($event)},key)" />
      <small v-if="key==='id'">{{ lockId ? '已有风格包的标识固定。可从目录复制为新包。' : '以小写字母开头，可含数字和短横线。' }}</small>
      <small v-if="key==='version'">例如 1.0.0，更新时须高于历史最高版本。</small>
    </label>
    <label>说明<textarea :value="pack.description" maxlength="160" rows="3" @input="$emit('patch',{description:text($event)},'description')" /></label>
  </div>
</template>
<style scoped>
.fields { display: grid; gap: .9rem }
small { font-weight: 400 }
input[readonly] { background: var(--canvas) }
textarea { resize: vertical }
</style>
