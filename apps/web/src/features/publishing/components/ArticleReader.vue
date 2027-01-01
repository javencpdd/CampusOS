<script setup lang="ts">
import { ArticleContent, type ArticleAPI } from "@campusos/article-ui";
import { useClient } from "../../../shared/api";

defineProps<{ id: string; revision: number }>();
defineEmits<{ expired: []; stale: [] }>();
const api = useClient();
const service: ArticleAPI = { article: api.publishingReadArticle, attachment: api.publishingReadAttachment };
</script>

<template>
  <ArticleContent :id="id" :revision="revision" :api="service" @expired="$emit('expired')" @stale="$emit('stale')" />
</template>
