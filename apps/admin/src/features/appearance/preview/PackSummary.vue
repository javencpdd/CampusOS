<script setup lang="ts">
import { formatBytes } from "@campusos/ui";
import type { Pack } from "@campusos/theme-schema";
import { targetLabel } from "../model/directory";
defineProps<{ pack: Pack }>();
const size = (pack: Pack) => formatBytes(new TextEncoder().encode(JSON.stringify(pack)).length);
</script>
<template>
  <div class="summary">
    <strong>{{ pack.name }}　{{ pack.version }}</strong>
    <small>{{ targetLabel(pack) }} · {{ pack.id }} · {{ pack.author }} · {{ pack.license }} · {{ size(pack) }}</small>
    <p v-if="pack.description">{{ pack.description }}</p>
  </div>
</template>
<style scoped>
.summary { margin-block: .5rem .95rem; overflow-wrap: anywhere }
.summary strong { font-size: 1.05rem }
.summary p { color: var(--muted); font-size: .9rem }
</style>
