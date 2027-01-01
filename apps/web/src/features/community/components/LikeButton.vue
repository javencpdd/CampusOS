<script setup lang="ts">
import type { CommunityDiscussionResult } from "@campusos/api-client/web";

defineProps<{ like: CommunityDiscussionResult["like"]; target: string; busy: boolean }>();
defineEmits<{ toggle: [] }>();
</script>

<template>
  <button class="reaction" :aria-label="(like.active ? '取消点赞' : '点赞') + target"
    :aria-pressed="like.active" :disabled="busy" @click="$emit('toggle')">
    <svg viewBox="0 0 24 24" width="18" height="18" stroke-width="1.8" stroke="currentColor"
      :fill="like.active ? 'currentColor' : 'none'" aria-hidden="true">
      <path d="M12 21 3.8 12.7C-2 6.5 5.2-.6 11 4.5L12 5.5l1-1c5.8-5.1 13 2 7.2 8.2Z"/>
    </svg>
    {{ like.active ? "已赞" : "赞" }} <span>{{ like.count }}</span>
  </button>
</template>

<style scoped>
.reaction { display: inline-flex; align-items: center; gap: 6px; color: var(--muted); background: var(--paper); border: 1px solid var(--line); padding: 5px 13px; min-height: 40px; border-radius: 20px; font-size: .9rem }
.reaction[aria-pressed=true], .reaction:not(:disabled):hover { color: var(--brand); background: var(--pale); border-color: var(--line) }
span { font-variant-numeric: tabular-nums; font-weight: 650 }
</style>
