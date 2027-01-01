<script setup lang="ts">
import ThreadTags from "./ThreadTags.vue";
import { FeedCard } from "@campusos/ui-web/community";
import type { Item } from "../api";
defineProps<{ item: Item; index: number; variant: string }>();
const date = new Intl.DateTimeFormat("zh-CN", { month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" });
</script>

<template>
  <FeedCard :board="item.board.name" :excerpt="item.excerpt" :variant="variant" :kind="item.kind"
    :index="index" :timestamp="item.createdAt" :date="date.format(new Date(item.createdAt))"
    :status="item.feedLabel" :archived="item.archived"
    :marker="item.visibility === 'owner' ? '仅自己可见' : item.mine ? '我发布的' : ''">
    <RouterLink :to="{ name: 'thread', params: { id: item.id } }">{{ item.title }}</RouterLink>
    <template #tags><ThreadTags :tags="item.tags" :private-post="item.visibility==='owner'" /></template>
  </FeedCard>
</template>
