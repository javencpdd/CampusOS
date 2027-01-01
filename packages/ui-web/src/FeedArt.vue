<script setup lang="ts">
import { computed } from "vue";
import HeroArt from "./HeroArt.vue";

// Decoration follows the layout. Never derive image URLs or infer a topic
// from a member's title, excerpt, attachments or account.
const props = defineProps<{ index: number }>();
const scenes = ["camera", "reading", "orbit", "breeze", "books", "poster"] as const;
const scene = computed(() => scenes[props.index % scenes.length]);
</script>
<template>
  <svg v-if="scene==='camera' || scene==='reading' || scene==='breeze'" :data-scene="scene"
    viewBox="0 0 420 210" aria-hidden="true" focusable="false">
    <circle cx="207" cy="110" r="91" fill="var(--art-light)" />
    <circle cx="294" cy="59" r="34" fill="var(--art-sun)" />
    <path fill="var(--art-wall)" d="M52 83h28q3-13 19-10 18-34 43 0 17-4 20 10h24v3H52ZM270 120h20q3-12 15-8 18-32 40 0 16-4 19 8h23v3H270Z"/>
    <ellipse cx="210" cy="183" rx="128" ry="9" fill="var(--art-mid)" opacity=".4" />
    <g v-if="scene==='camera'" transform="rotate(-8 205 110)">
      <path d="M132 84h150c30 0 29 67 60 70 38 4 41-44 7-44s-42 44-68 44" fill="none" stroke="var(--tone)" stroke-width="5"/>
      <path d="m165 72 12-20h49l13 20M132 73V59h28v14" fill="var(--art-dark)"/>
      <rect x="115" y="67" width="182" height="106" rx="15" fill="var(--art-wall)"/>
      <rect x="115" y="90" width="182" height="63" rx="3" fill="var(--tone)"/>
      <rect x="256" y="74" width="25" height="9" rx="3" fill="var(--art-dark)"/>
      <circle cx="139" cy="106" r="7" fill="var(--art-sun)" />
      <circle cx="208" cy="120" r="48" fill="var(--art-dark)" />
      <circle cx="208" cy="120" r="39" fill="var(--tone)" stroke="var(--art-mid)" stroke-width="4" />
      <circle cx="208" cy="120" r="26" fill="var(--art-dark)" />
      <circle cx="195" cy="105" r="11" fill="var(--art-wall)"/>
      <circle cx="221" cy="134" r="5" fill="var(--art-light)"/>
    </g>
    <g v-else-if="scene==='reading'">
      <path d="M196 104V39m-17 61-31-42m63 45 27-41" fill="none" stroke="var(--tone)" stroke-width="4"/>
      <path d="M196 70q-36-33 2-53 24 17-2 53M175 94q-43-4-44-49 35 0 44 49M211 94q4-43 43-48-6 33-43 48" fill="var(--tone)"/>
      <path fill="var(--art-dark)" d="m99 98 94 19 93-19v75l-93 14-94-14Z"/>
      <path fill="var(--art-wall)" d="M108 85q40-7 85 17 45-24 85-17v78q-47-6-85 16-35-21-85-16Z"/>
      <path v-for="y in [0,12,24,36]" :key="y" :transform="'translate(0 '+y+')'" d="M121 104q25-2 56 11m31 0q30-12 56-11" stroke="var(--art-mid)" stroke-width="4" fill="none"/>
      <path d="M193 102v77" stroke="var(--art-mid)" stroke-width="4"/>
      <path d="M244 83v40l9-10 9 6V83Z" fill="var(--art-sun)"/>
    </g>
    <g v-else>
      <path d="M63 180q59-96 148-41 81-74 149 41Z" fill="var(--art-mid)"/>
      <path d="M63 180q102-56 199-25 68-21 98 25Z" fill="var(--tone)"/>
      <path d="M155 173q70-28 23-48t25-35" fill="none" stroke="var(--art-dark)" stroke-width="3"/>
      <g transform="rotate(17 204 76)">
        <path d="m204 28-50 41 50 60 49-60Z" fill="var(--art-wall)"/>
        <path d="M204 28v41h-50ZM204 129V69h49Z" fill="var(--tone)"/>
        <path d="m154 69 50 60V69Z" fill="var(--art-sun)"/>
      </g>
    </g>
    <path v-for="xy in ['84 120','146 38','336 85']" :key="xy" :transform="'translate('+xy+')'"
      d="M0-12Q2-2 10 0Q2 1 0 12Q-2 2-10 0Q-2-1 0-12" fill="var(--art-sun)"/>
  </svg>
  <HeroArt v-else :scene="scene" :data-scene="scene" />
</template>
