<script setup lang="ts">
import { LoadingState } from "@campusos/ui";
defineProps<{ loading: boolean; error: string }>();
defineEmits<{ retry: [] }>();
</script>
<template>
  <LoadingState v-if="loading" class="card" />
  <div v-else-if="error" class="card empty">
    <p role="alert">{{ error }}</p>
    <button @click="$emit('retry')">重试</button>
  </div>
</template>
