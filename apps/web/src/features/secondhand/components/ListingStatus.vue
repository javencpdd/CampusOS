<script setup lang="ts">
import { ActivityStatus } from "../../activities";
import { useClient } from "../../../shared/api";
import { status, verbs } from "../model/listing";

defineProps<{ id: string; revision: number; archived?: boolean }>();
defineEmits<{ expired: []; stale: []; refresh: [] }>();
const api = useClient();
async function read(id: string, signal: AbortSignal) {
  return status(await api.secondhandRead({ id }, { signal }));
}
</script>

<template>
  <ActivityStatus title="二手物品" :id="id" :revision="revision" :archived="archived" :verbs="verbs"
    :read="read" :change="api.secondhandChange" @expired="$emit('expired')" @stale="$emit('stale')" @refresh="$emit('refresh')" />
</template>
