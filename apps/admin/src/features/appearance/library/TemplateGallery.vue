<script setup lang="ts">
import { computed, ref } from "vue";
import { PreviewFrame } from "@campusos/theme-preview";
import { targets, versionCode, type Pack, type Target, type Theme } from "@campusos/theme-schema";
import { installed, type Site } from "../model/directory";
import { templates } from "./templates";

const props = defineProps<{ site: Site; editable: boolean }>();
defineEmits<{ stage: [pack: Pack]; inspect: [item: Theme]; copy: [pack: Pack]; removed: [] }>();
const target = ref<Target>("web");
const items = computed(() => templates.filter(pack => pack.target === target.value).map(pack => {
  const item = installed(props.site,pack);
  const upgrade = item && versionCode(item.latest || item.version || "") < versionCode(pack.version);
  return { pack, item, upgrade };
}));
</script>
<template>
  <section aria-label="官方风格">
    <div class="targets" role="group" aria-label="官方风格目标">
      <button v-for="(label,key) in targets" :key="key" :aria-pressed="target===key" @click="target=key">
        {{ label }} <span>{{ templates.filter(t => t.target===key).length }}</span>
      </button>
    </div>
    <div class="gallery">
      <article v-for="{pack,item,upgrade} in items" :key="pack.id" class="card" :aria-label="pack.name">
        <PreviewFrame :pack="pack" :target="target" device="desktop" :mode="pack.tokens.mode==='dark' ? 'dark' : 'light'" :brand="site.brand" crop />
        <div class="details">
          <h2>{{ pack.name }} <small>{{ pack.version }}</small></h2>
          <p>{{ pack.description }}</p>
          <div class="actions">
            <button :disabled="!editable" @click="$emit('copy',pack)">用作模板</button>
            <button v-if="item?.removed" @click="$emit('removed')">前往已卸载</button>
            <button v-else-if="item && !upgrade" @click="$emit('inspect',item)">查看已安装</button>
            <button v-else class="primary" @click="$emit('stage',pack)">{{ upgrade ? "预览更新" : "预览安装" }}</button>
          </div>
        </div>
      </article>
    </div>
  </section>
</template>
<style scoped>
.targets { display: flex; flex-wrap: wrap; gap: .4rem; margin-bottom: 1rem }
.targets button { background: transparent; border-color: transparent; font-size: .89rem; padding-inline: .7rem }
.targets span { margin-left: .3rem; font-variant-numeric: tabular-nums }
.targets button[aria-pressed=true] { background: var(--pale); color: var(--brand); border-color: var(--line) }
.gallery { display: grid; gap: 1.15rem; grid-template-columns: repeat(auto-fit, minmax(min(100%, 19rem),1fr)) }
article { overflow: hidden; display: flex; flex-direction: column }
.details { display: flex; flex: 1; flex-direction: column; padding: 1rem 1.15rem; border-top: 1px solid var(--line) }
h2 { display: flex; justify-content: space-between; align-items: center; font-size: 1.1rem }
small { font-size: .82rem; font-weight: 500 }
p { font-size: .9rem; color: var(--muted); line-height: 1.65; margin: .45rem 0 1rem }
.actions { margin-top: auto; justify-content: space-between }
.actions button { font-size: .87rem; padding-inline: .85rem }
@container workspace (max-width: 370px) { .targets button { font-size: .81rem; padding-inline: .38rem } .targets { gap: .2rem } }
</style>
