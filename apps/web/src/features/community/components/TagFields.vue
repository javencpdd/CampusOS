<script setup lang="ts">
import { computed, nextTick, ref, useId } from "vue";

const tags = defineModel<string[]>({ required: true });
const inputs = ref<HTMLInputElement[]>([]);
const hint = useId();
const count = computed(() => Math.max(1, tags.value.length));
const canAdd = computed(() => tags.value.length > 0 && tags.value.length < 5 && tags.value.every(t => t.trim()));
function update(i: number, value: string) {
  const next = [...tags.value];
  next[i] = value;
  tags.value = next;
}
function more() {
  if (!canAdd.value) return;
  tags.value = [...tags.value, ""];
  void nextTick(() => inputs.value.at(-1)?.focus());
}
function remove(index: number) {
  tags.value = tags.value.filter((_, i) => index !== i);
  void nextTick(() => inputs.value[Math.min(index, count.value - 1)]?.focus());
}
</script>
<template>
  <fieldset>
    <legend>标签（可选）</legend>
    <p :id="hint" class="muted">每个标签最多 24 个字，最多 5 个。重复标签会合并。</p>
    <div v-for="i in count" :key="i">
      <input ref="inputs" :aria-label="'标签 ' + i" :aria-describedby="hint" placeholder="例如，考研" :value="tags[i-1] ?? ''"
        @input="update(i-1, ($event.target as HTMLInputElement).value)"
        @keydown.enter.prevent="!$event.isComposing && more()" />
      <button v-if="count > 1 || tags[0]" type="button" class="secondary" :aria-label="'移除标签 ' + i" @click="remove(i-1)">移除</button>
      <button v-if="i === count && count < 5" type="button" class="secondary" :disabled="!canAdd" @click="more">添加标签</button>
    </div>
    <p v-if="tags.some(t => Array.from(t.trim().normalize('NFKC')).length > 24)" class="notice" role="alert">请缩短超过 24 个字的标签。</p>
  </fieldset>
</template>
<style scoped>
fieldset { border: none; margin: 1.1rem 0 0; padding: 0; min-width: 0 }
legend { padding: 0; font-size: .92rem; font-weight: 600 }
p { margin-top: .25rem; font-size: .9rem }
div { display: flex; align-items: center; flex-wrap: wrap; gap: .5rem; margin-top: .6rem }
input { flex: 1 1 10rem }
button { padding-inline: .7rem }
</style>
