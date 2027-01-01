<script setup lang="ts">
import QueueHints from "../components/QueueHints.vue";
import { annotation, type Annotations } from "../model/hints";
import type { ModerationAdminReviewQueueResult } from "@campusos/api-client/admin";
import { inject, shallowRef } from "vue";
import { ReviewDesk, type ReviewAPI } from "@campusos/review-ui";
import { useClient } from "../../../shared/api";
import { unauthorized } from "../../../shared/resources";

const api = useClient();
const hints = shallowRef<Annotations>();
const reference = (page: ModerationAdminReviewQueueResult) => page.hintRef;
const expired = inject(unauthorized, () => {});
const service: ReviewAPI = {
  article: api.publishingReviewerArticle,
  attachment: api.publishingReviewerAttachment,
  boards: api.moderationAdminReviewBoards,
  queue: api.moderationAdminReviewQueue,
  detail: api.moderationAdminReviewDetail,
  decide: api.moderationAdminDecide,
};
</script>
<template>
  <div class="page-title"><div><h1>举报审核</h1><p>查看管辖版块的举报、上报和申诉，按当前版本处置。</p></div></div>
  <ReviewDesk :api="service" @expired="expired">
    <template #tools="{ page, refresh }">
      <QueueHints v-if="reference(page)" :key="reference(page)" :page="page" @results="hints = $event" @refresh="refresh" />
    </template>
    <template #annotation="{ page, item }">
      <small v-if="annotation(page, item, hints)" class="note">{{ annotation(page, item, hints) }}</small>
    </template>
  </ReviewDesk>
</template>
<style scoped>
.review-ui .note { width: fit-content; padding: .2rem .55rem; border-radius: var(--control-radius); background: var(--warn-wash); color: var(--warn); margin-top: .4rem; font-weight: 600 }
</style>
