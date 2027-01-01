<script setup lang="ts">
import { computed } from "vue";
import { Icon } from "@campusos/icons";
import { targets } from "@campusos/theme-schema";
import { current, type Site, type Decision } from "../model/directory";

const props = defineProps<{ site: Site }>();
defineEmits<{ decide: [decision: Decision] }>();
const entries = computed(() => (Object.keys(targets) as (keyof typeof targets)[]).map(target => {
  const id = current(props.site, target);
  return { target, id, theme: props.site.themes.find(t => t.id === id) };
}));
</script>
<template>
  <section class="defaults" aria-label="当前默认风格">
    <article v-for="slot in entries" :key="slot.target" class="card">
      <div class="label"><Icon :name="slot.target==='web' ? 'home' : slot.target==='admin' ? 'shield' : 'user'" :size="17" />{{ targets[slot.target] }}</div>
      <div class="line">
        <strong>{{ slot.theme?.name || "系统内置" }}</strong>
        <button v-if="slot.id" type="button" :aria-label="'重置' + targets[slot.target] + '默认风格'" @click="$emit('decide',{action:'select',target:slot.target})">重置</button>
      </div>
      <small v-if="slot.id && !slot.theme?.enabled">已停用，使用系统内置</small>
    </article>
  </section>
</template>
<style scoped>
.defaults { display: grid; gap: .85rem; grid-template-columns: repeat(3,minmax(0,1fr)) }
article { padding: .95rem 1.12rem }
.label, .line { display: flex; gap: .5rem; align-items: center }
.label { font-size: .89rem }
.line { min-height: 40px; justify-content: space-between }
strong { font-size: 1.1rem }
button { flex: none; color: var(--brand); border: 0; font-size: .87rem; padding: .35rem; min-height: 38px }
@container workspace (max-width: 630px) {
  .defaults { grid-template-columns: 1fr; gap: .4rem }
  article { display: flex; align-items: center; flex-wrap: wrap; gap: .25rem 1rem; padding: .36rem .8rem }
  .label { flex-basis: 5.5rem }
  .line { flex: auto }
  strong { font-size: .96rem }
}
</style>
