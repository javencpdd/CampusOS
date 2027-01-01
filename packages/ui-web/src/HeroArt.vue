<script setup lang="ts">
import { computed } from "vue";
import { pngSource } from "@campusos/theme-schema";
import CampusScene from "./scenes/CampusScene.vue";
import LibraryScene from "./scenes/LibraryScene.vue";
import OrbitScene from "./scenes/OrbitScene.vue";
import PosterScene from "./scenes/PosterScene.vue";
const props = defineProps<{ scene?: string; artwork?: string }>();
const src = computed(() => pngSource(props.artwork));
</script>
<template>
  <img v-if="src" :src="src" alt="" decoding="async" />
  <LibraryScene v-else-if="scene === 'books'" />
  <OrbitScene v-else-if="scene === 'orbit'" />
  <PosterScene v-else-if="scene === 'poster'" />
  <CampusScene v-else-if="scene !== 'minimal'" />
</template>
