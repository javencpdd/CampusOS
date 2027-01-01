<script setup lang="ts">
import { computed } from "vue";
import { Icon } from "@campusos/icons";
import { choices } from "@campusos/theme-schema";
import type { Layout } from "@campusos/layout-engine";
import HeroArt from "./HeroArt.vue";
const props = defineProps<{
  layout: Layout; name: string; avatar?: string; artwork?: string; bio?: string; preview?: boolean;
  display?: { card?: string; cover?: string; note?: string; interests?: string; order?: string[]; hidden?: string[] };
}>();
const kind = computed(() => props.display?.card || props.layout.profile);
const artwork = computed(() => props.display?.cover ? "" : props.artwork);
const cover = computed(() => props.display?.cover || props.layout.hero);
const labels: Record<string,string> = choices["personal-space"].regions;
const sections = computed(() => {
  const order = props.display?.order?.length ? props.display.order : props.layout.regions;
  const contents: Record<string,string> = { bio: props.bio ?? "", note: props.display?.note ?? "", interests: props.display?.interests ?? "" };
  return order.filter(key => !props.display?.hidden?.includes(key) && (key === "bio" || contents[key]))
    .map(key => ({ key, title: labels[key], text: contents[key] }));
});
</script>
<template>
  <div class="profile-sheet" :data-card="kind">
    <div class="card-body" :class="{ split: layout.variant==='split' }">
      <div class="cover" :class="{ simple: cover==='minimal' && !artwork }">
        <HeroArt class="illustration" :scene="cover" :artwork="artwork" />
      </div>
      <div class="person">
        <div class="portrait" aria-hidden="true">
          <img v-if="avatar" :src="avatar" width="104" height="104" alt="" />
          <span v-else>{{ Array.from(name)[0] }}</span>
        </div>
        <component :is="preview ? 'h2' : 'h1'">{{ name }}</component>
        <slot name="identity" />
      </div>
      <div v-if="sections.length" class="entries">
        <div v-for="entry in sections" :key="entry.key" :data-region="entry.key">
          <strong><Icon :name="entry.key==='bio' ? 'user' : entry.key==='note' ? 'pen' : 'heart'" :size="17" />{{ entry.title }}</strong>
          <p :class="{ placeholder: !entry.text }">{{ entry.text || "还没有填写简介" }}</p>
        </div>
      </div>
      <div v-if="$slots.default" class="foot"><slot /></div>
    </div>
  </div>
</template>
<style scoped>
.profile-sheet { min-width: 0; overflow: hidden; border: 1px solid var(--line); border-radius: var(--panel-radius); background: var(--paper); box-shadow: var(--shadow); container: profile / inline-size }
.card-body { display: grid; grid-template-columns: minmax(0,1fr) }
.cover { display: flex; justify-content: flex-end; align-items: flex-end; height: clamp(135px, 32cqi, 270px); background: linear-gradient(115deg,var(--hero),var(--pale)); overflow: hidden; grid-column: 1/-1 }
.cover.simple { height: clamp(96px,20cqi,150px); background: var(--pale) }
.illustration { max-height: 99%; width: auto; max-width: 74%; mask-image: linear-gradient(90deg,transparent,black 22%) }
img.illustration { width: 100%; max-width: 100%; height: 100%; max-height: 100%; object-fit: cover; mask: none }
.person, .entries, .foot { position: relative; min-width: 0; padding-inline: clamp(1em,5cqi,2.3em); padding-bottom: 1.35em }
.person { margin-top: -55px }
.portrait { display: grid; place-items: center; border-radius: 50%; border: 5px solid var(--paper); background: var(--pale); color: var(--brand); width: 112px; height: 112px; font-size: 2.4em; font-weight: 680; overflow: hidden; margin-bottom: .34em }
.portrait img { width: 100%; height: 100%; object-fit: cover }
h1, h2 { margin: 0; font-weight: 720; font-size: 1.65em; letter-spacing: -.035em; line-height: 1.38 }
.entries { display: grid; gap: var(--row-pad); align-content: start }
strong { display: flex; align-items: center; gap: .5em; color: var(--brand); font-size: .93em; margin-bottom: .4em }
p { white-space: pre-wrap; margin: 0; line-height: 1.8 }
.placeholder { color: var(--muted); font-size: .94em }
.foot { grid-column: 1/-1 }
[data-card=postcard] .portrait { border-radius: var(--panel-radius); transform: rotate(-4deg) }
[data-card=postcard] .entries > div { background: var(--canvas); border: 1px dashed var(--edge); border-radius: var(--control-radius); padding: 1em }
[data-card=postcard] .cover { height: clamp(160px, 37cqi, 295px) }
[data-card=journal] .cover { border-bottom: 5px solid var(--brand); height: clamp(110px,23cqi,175px) }
[data-card=journal] .person { display: flex; margin-top: 0; gap: 1em; align-items: center; flex-wrap: wrap; padding-top: 1.4em }
[data-card=journal] .portrait { width: 72px; height: 72px; font-size: 1.65em; margin: 0; border-radius: var(--control-radius); border: 0 }
[data-card=journal] .entries > div { border-left: 3px solid var(--brand); padding-left: 1em }
[data-card=journal] p { line-height: 2em; background-image: repeating-linear-gradient(transparent 0 calc(2em - 1px),var(--line) calc(2em - 1px) 2em) }
@container profile (min-width: 560px) {
  .split:has(.entries) { grid-template-columns: minmax(0,36%) minmax(0,1fr) }
  .split .entries { padding-block-start: 1.7em; padding-inline-start: 0 }
  .split .person { padding-bottom: 1.8em }
  .split .portrait { width: 124px; height: 124px }
  .card-body:not(.split) .entries { padding-bottom: 2em }
}
</style>
