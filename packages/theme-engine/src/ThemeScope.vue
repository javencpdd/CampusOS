<script setup lang="ts">
import { computed } from "vue";
import { accepted, type Pack, type Target } from "@campusos/theme-schema";
import { attributes, variables } from "./styles";
import { layoutFor, type Device } from "@campusos/layout-engine";
const props = defineProps<{ pack?: Pack; target: Target; device: Device; mode: "light" | "dark" }>();
const validated = computed(() => accepted(props.pack, props.target) ? props.pack : undefined);
const layout = computed(() => layoutFor(props.target, validated.value, props.device));
</script>
<template>
  <div data-theme-scope :data-mode="mode" :data-device="device" :data-layout="layout.variant"
    v-bind="validated ? attributes(validated) : {}" :style="validated ? variables(validated) : {}">
    <slot :layout="layout" :pack="validated" />
  </div>
</template>
