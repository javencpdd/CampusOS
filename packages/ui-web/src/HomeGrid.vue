<script setup lang="ts">
import { computed } from "vue";
import type { Layout } from "@campusos/layout-engine";
const props = defineProps<{ layout: Layout }>();
// Slot names are fixed by the host, packages only supply an order.
const regions = computed(() => props.layout.regions.filter(name => ["boards", "feed", "shortcuts"].includes(name)));
const columns = computed(() => regions.value.map(name => name === "feed" ? "minmax(0,1fr)" : name === "boards" ? "minmax(0,17%)" : "minmax(0,20%)").join(" "));
</script>
<template>
  <div class="grid-frame">
    <div class="home-grid" :data-variant="layout.variant" :style="{ '--campus-columns': columns }">
      <div v-for="region in regions" :key="region" class="home-region" :class="'zone-' + region">
        <slot :name="region" />
      </div>
    </div>
  </div>
</template>
<style scoped>
.grid-frame { container-type: inline-size }
.home-grid { display: grid; gap: var(--gutter); grid-template-columns: minmax(0, 1fr); align-items: start }
.home-region { min-width: 0; container-type: inline-size }
.zone-boards { --board-mode: none; --select-mode: block }
[data-variant=reader] { max-width: var(--reading); margin: auto }
@container (min-width: 640px) {
  :is([data-variant=split],[data-variant=stream]) { grid-template-columns: minmax(0, 1fr) minmax(180px, 23%) }
  :is([data-variant=split],[data-variant=stream]) .zone-boards { grid-column: 1/-1; --board-mode: flex; --select-mode: none }
  :is([data-variant=split],[data-variant=stream]):has(.zone-shortcuts ~ .zone-feed) { grid-template-columns: minmax(180px, 23%) minmax(0, 1fr) }
  :is([data-variant=split],[data-variant=stream]):has(.zone-boards:nth-child(2)) { grid-template-columns: minmax(0, 1fr) }
  :is([data-variant=gallery],[data-variant=forum]) .zone-boards { --board-mode: flex; --select-mode: none }
  [data-variant=portal] { grid-template-columns: minmax(0, 1fr) minmax(170px, 21%) }
  [data-variant=portal]:has(.zone-boards ~ .zone-feed) { grid-template-columns: minmax(170px, 21%) minmax(0,1fr) }
  [data-variant=portal] .zone-shortcuts { grid-column: 1/-1 }
  [data-variant=portal] .zone-boards { --board-mode: grid; --select-mode: none }
  [data-variant=portal]:has(.zone-shortcuts:nth-child(2)) { grid-template-columns: minmax(0,1fr) }
  [data-variant=portal]:has(.zone-shortcuts:nth-child(2)) .zone-boards { --board-mode: flex }
}
@container (min-width: 800px) {
  [data-variant=campus] { grid-template-columns: var(--campus-columns) }
  [data-variant=campus] .zone-boards { --board-mode: grid; --select-mode: none }
  [data-variant=campus] :is(.zone-boards,.zone-shortcuts) { position: sticky; top: 1rem; max-height: calc(100dvh - 2rem); overflow-y: auto }
}
</style>
