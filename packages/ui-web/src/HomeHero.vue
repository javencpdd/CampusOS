<script setup lang="ts">
import HeroArt from "./HeroArt.vue";
defineProps<{ scene: string; artwork?: string; compact?: boolean; heading: string; description: string; preview?: boolean }>();
</script>
<template>
  <section class="home-hero" :class="{ plain: scene === 'minimal' && !artwork, short: compact && scene === 'minimal' && !artwork }">
    <div class="intro">
      <slot name="eyebrow" />
      <component :is="preview ? 'h3' : 'h1'">{{ heading }}</component>
      <p>{{ description }}</p>
      <div class="cta"><slot /></div>
    </div>
    <HeroArt class="scene" :scene="scene" :artwork="artwork" />
  </section>
</template>
<style scoped>
.home-hero { position: relative; isolation: isolate; overflow: hidden; border-radius: var(--panel-radius); background: linear-gradient(105deg, var(--hero), var(--pale)); margin-block-end: var(--gutter); container-type: inline-size; color: var(--ink) }
.intro { position: relative; padding: clamp(1.75rem, 3cqi, 2.6rem) 5%; max-width: 60% }
h1, h3 { font-size: clamp(1.9rem, 3.35cqi, 2.8rem); line-height: 1.25; margin: 0; letter-spacing: -.04em }
p { color: var(--ink); font-size: 1rem; margin: .5rem 0 0 }
.cta { margin-top: 1.3rem; display: flex; align-items: center; gap: 1rem; flex-wrap: wrap }
.scene { z-index: -1; position: absolute; width: auto; height: 98%; max-width: 46%; inset: auto 0 0 auto; mask-image: linear-gradient(90deg, transparent, black 18%) }
img.scene { width: 46%; height: 100%; object-fit: cover; right: 0 }
.short .intro, .plain .intro { max-width: 100%; display: grid; grid-template-columns: 1fr auto; align-items: center; gap: .2rem 1rem; padding: 1.45rem var(--panel-pad) }
:is(.short,.plain) :is(h1,h3) { font-size: 1.8rem }
:is(.short,.plain) .cta { grid-column: 2; grid-row: 1 / 3; margin: 0 }
.short .scene { display: none }
.plain { background: transparent; border-radius: 0; border-bottom: 1px solid var(--line) }
.plain .intro { padding-inline: 0 }
@container (max-width: 660px) {
  .intro { padding: 1.3rem; max-width: 65% }
  h1, h3 { font-size: 1.5rem }
  p { display: none }
  .cta { margin-top: .9rem }
  .scene { right: 0; width: 48% }
  :is(.short,.plain) :is(h1,h3) { font-size: 1.35rem }
}
</style>
