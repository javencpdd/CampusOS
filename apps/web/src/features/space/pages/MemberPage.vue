<script setup lang="ts">
import { PageCrumb } from "@campusos/ui-web/shell";
import { computed, shallowRef, watch } from "vue";
import type { SpaceProfileResult } from "@campusos/api-client/web";
import { useRequest } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { useAppearance, usePublished } from "../../appearance";
import ProfileCard from "../components/ProfileCard.vue";

const props = defineProps<{ generation: number; id: string }>();
const emit = defineEmits<{ expired: [generation: number] }>();
const api = useClient();
const profile = shallowRef<SpaceProfileResult>();
const { catalog } = useAppearance();
const { pack } = usePublished(
  computed(() => profile.value ? catalog.value : undefined),
  computed(() => profile.value?.presentation.templateId || ""), "personal-space");
const expire = () => emit("expired", props.generation);
const { run, error, loading } = useRequest(expire, () => { profile.value = undefined; });
function load() {
  profile.value = undefined;
  void run(signal => api.spaceProfile({ id: props.id }, { signal }), value => { profile.value = value; });
}
watch(() => props.id, load, { immediate: true, flush: "sync" });
</script>
<template>
  <div class="member">
    <PageCrumb current="成员主页"><RouterLink to="/">校园社区</RouterLink></PageCrumb>
    <ProfileCard v-if="profile" :profile="profile" :pack="pack" @expired="expire" @stale="profile = undefined" />
    <p v-else-if="loading" role="status" class="status">正在读取主页…</p>
    <section v-else class="panel status" role="alert">
      <h1>主页暂不可见</h1>
      <p>{{ error || '主页已变更，请刷新后查看。' }}</p>
      <button class="secondary" @click="load">刷新主页</button>
    </section>
  </div>
</template>
<style scoped>
.member { max-width: 1040px; margin-inline: auto }
nav { color: var(--muted); margin-bottom: 22px }
</style>
