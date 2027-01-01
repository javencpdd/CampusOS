<script setup lang="ts">
import { useRoute } from "vue-router";
defineProps<{ tags?: string[]; privatePost: boolean }>();
const route = useRoute();
function filter(tag: string) {
  const { kind, scope, boardId } = route.name === "home" ? route.query : {};
  return { name: "home", query: { kind, boardId, scope, tag } };
}
</script>
<template>
  <div v-if="tags?.length" class="tags">
    <template v-for="tag in tags" :key="tag">
      <span v-if="privatePost">#{{ tag }}</span>
      <RouterLink v-else :to="filter(tag)" :aria-label="'按标签筛选 ' + tag">#{{ tag }}</RouterLink>
    </template>
  </div>
</template>
<style scoped>
.tags { display: flex; flex-wrap: wrap; margin-top: .48rem; gap: .4rem; grid-column: 1/-1 }
a, span { background: var(--pale); color: var(--brand); border-radius: var(--control-radius); padding: .3rem .6rem; font-size: .88rem; overflow-wrap: anywhere }
a { position: relative; z-index: 1; text-decoration: none }
a:hover { text-decoration: underline }
</style>
