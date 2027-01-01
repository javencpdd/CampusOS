<script setup lang="ts">
import { Drawer } from "@campusos/ui-admin";
import type { Board } from "../model/batch";
defineProps<{ board: Board }>();
defineEmits<{ close: []; edit: [] }>();
</script>
<template>
  <Drawer title="版块详情" @close="$emit('close')">
    <h2>{{ board.name }}</h2>
    <dl>
      <dt>版块标识</dt><dd>{{ board.id }}</dd>
      <dt>当前版本</dt><dd>{{ board.revision }}</dd>
      <dt>开放状态</dt><dd>{{ board.enabled ? "已启用" : "已停用" }}</dd>
    </dl>
    <p v-if="!board.enabled" class="warning">成员暂时无法阅读或发帖。启用后，原有授权也会恢复。</p>
    <div class="actions"><button class="primary" @click="$emit('edit')">编辑版块</button></div>
  </Drawer>
</template>
<style scoped>
dt { font-size: .88rem; color: var(--muted) }
dd { margin: .2rem 0 1rem; padding-bottom: .8rem; border-bottom: 1px solid var(--line) }
.actions { margin-top: 1.3rem }
</style>
