<script setup lang="ts">
import { ActivityStatus } from "../../activities";
import { useClient } from "../../../shared/api";
import { status, verbs } from "../model/request";

defineProps<{ id: string; revision: number; archived?: boolean }>();
defineEmits<{ expired: []; stale: []; refresh: [] }>();
const api = useClient();
async function read(id: string, signal: AbortSignal) {
  return status(await api.mutualaidRead({ id }, { signal }));
}
</script>

<template>
  <ActivityStatus title="校园互助" :id="id" :revision="revision" :archived="archived" :verbs="verbs"
    :read="read" :change="api.mutualaidChange" @expired="$emit('expired')" @stale="$emit('stale')" @refresh="$emit('refresh')" />
</template>
