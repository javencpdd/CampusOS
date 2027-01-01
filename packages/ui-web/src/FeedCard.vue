<script setup lang="ts">
import FeedArt from "./FeedArt.vue";
import { Icon } from "@campusos/icons";
defineProps<{
  board: string; excerpt: string; variant: string; kind: string; index: number;
  date: string; timestamp?: string; status?: string; archived?: boolean; marker?: string;
}>();
</script>
<template>
  <article class="feed-entry" :class="variant">
    <div v-if="['cards','feature','masonry'].includes(variant)" class="picture">
      <FeedArt :index="index" />
    </div>
    <div class="story">
      <div class="meta">
        <span class="board">{{ board }}</span>
        <span v-if="kind !== 'post'" class="kind">
          <Icon :name="kind==='article' ? 'file' : kind==='secondhand' ? 'bag' : 'heart'" :size="14" />
          {{ kind === "article" ? "文章" : kind === "mutualaid" ? "互助" : "二手" }}
        </span>
        <span v-if="status" class="activity" :class="{ archived }">{{ status }}</span>
        <span v-if="marker">{{ marker }}</span>
        <time :datetime="timestamp">{{ date }}</time>
      </div>
      <h2><slot /></h2>
      <p v-if="excerpt">{{ excerpt }}</p>
      <slot name="tags" />
    </div>
  </article>
</template>
<style scoped>
.feed-entry { position: relative; min-width: 0; padding-block: var(--row-pad); color: var(--ink); break-inside: avoid; overflow-wrap: anywhere }
.feed-entry:not(.cards,.masonry,.feature) { border-bottom: 1px solid var(--line) }
.feed-entry:not(.cards,.masonry,.feature):last-child { border-bottom: 0 }
.story { min-width: 0 }
.meta { display: flex; align-items: center; flex-wrap: wrap; gap: 7px 12px; color: var(--muted); font-size: .82rem; line-height: 1.45 }
time { margin-left: auto; font-variant-numeric: tabular-nums }
.board, .activity { background: var(--pale); color: var(--brand); font-weight: 650; padding: 3px 9px; border-radius: var(--chip-radius) }
.kind { display: inline-flex; gap: 4px; align-items: center }
.activity { color: var(--warn); background: var(--warn-wash) }
.activity.archived { color: var(--muted); background: var(--canvas) }
h2 { font-size: 1.2rem; line-height: 1.45; margin: .7rem 0 .32rem }
h2 :deep(a) { color: inherit; text-decoration: none }
h2 :deep(a)::after { content: ""; position: absolute; inset: 0 }
.feed-entry:hover h2 { color: var(--brand) }
p { color: var(--muted); display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; font-size: .95rem; line-height: 1.7; margin: 0 }
:is(.cards,.masonry,.feature) { padding: 0; border: 1px solid var(--line); border-radius: var(--panel-radius); background: var(--paper); overflow: hidden; box-shadow: var(--shadow) }
:is(.cards,.masonry,.feature) .story { padding: var(--row-pad) }
.picture { background: linear-gradient(120deg, var(--pale), var(--hero)); display: flex; justify-content: center; height: 138px; overflow: hidden }
.picture svg { height: 100%; max-width: 100% }
.masonry { margin-bottom: 1rem }
.masonry:nth-child(3n+1) .picture { height: 184px }
.masonry p { -webkit-line-clamp: 5 }
.feature .picture { height: clamp(150px, 30cqi, 250px) }
.feature h2 { font-size: 1.42rem }
.feature p { -webkit-line-clamp: 4 }
.compact { padding-block: .8rem }
.compact h2 { margin: .28rem 0 0; font-size: 1.04rem }
.compact p { display: none }
@container (min-width: 610px) {
  .compact .story { display: grid; grid-template-columns: 1fr auto; align-items: center; gap: 1rem }
  .compact .meta { grid-area: 1/2; justify-content: end }
  .compact h2 { grid-area: 1/1; margin: 0 }
}
@container (max-width: 425px) {
  .picture, .masonry:nth-child(3n+1) .picture { height: clamp(92px, 34cqi, 138px) }
  .feature .picture { height: clamp(110px, 41cqi, 164px) }
  h2 { font-size: 1.07rem }
  .meta { gap: .38rem .54rem }
  .meta time { font-size: .76rem }
}
</style>
