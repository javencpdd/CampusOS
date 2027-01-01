<script setup lang="ts">
defineProps<{ variant: string }>();
</script>
<template>
  <div class="feed-list" :class="variant"><slot /></div>
</template>
<style scoped>
.cards, .feature { display: grid; gap: 1rem; padding-block: 1rem }
.cards { grid-template-columns: repeat(auto-fit, minmax(min(245px,100%),1fr)) }
.feature { max-width: var(--reading); margin: auto }
.masonry { columns: 2 250px; column-gap: 1rem; padding-top: 1rem }
</style>
