<script setup lang="ts">
import { ReviewDesk, type ReviewAPI } from "@campusos/review-ui";
import { useClient } from "../../../shared/api";

const props = defineProps<{ generation: number }>();
const emit = defineEmits<{ expired: [generation: number] }>();
const api = useClient();
const service: ReviewAPI = {
  article: api.publishingModeratorArticle,
  attachment: api.publishingModeratorAttachment,
  boards: api.moderationUserReviewBoards,
  queue: api.moderationUserReviewQueue,
  detail: api.moderationUserReviewDetail,
  decide: api.moderationUserDecide,
};
</script>
<template>
  <nav><RouterLink to="/">校园社区</RouterLink> / <RouterLink to="/cases">举报与申诉</RouterLink></nav>
  <h1>版块审核</h1>
  <p class="muted">可处理授权版块的举报，涉及本人发布或举报的案件会自动回避。</p>
  <ReviewDesk :api="service" @expired="emit('expired', props.generation)" />
</template>
<style scoped>
h1 { margin-block: 1.4rem .6rem }
p { margin-bottom: 1.5rem }
nav { color: var(--muted); font-size: .92rem; word-spacing: .35rem }
</style>
