<script setup lang="ts">
import { ref } from "vue";
import type { Board } from "../model/batch";
import { DialogPanel } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { commandForForm, useMutation } from "../../../shared/resources";

const props = defineProps<{ board?: Board }>();
const emit = defineEmits<{ close: []; saved: [name: string] }>();
const api = useClient();
const name = ref(props.board?.name ?? "");
const enabled = ref(props.board?.enabled ?? true);
const key = commandForForm();
const { pending, problem, run } = useMutation();

function save() {
  const board = props.board;
  const label = name.value.trim();
  if (!label) return;
  const edit = { name: label, enabled: enabled.value, expectedRevision: board?.revision ?? 0 };
  const commandId = key(edit);
  void run(signal => board
    ? api.communityEditBoard({ id: board.id }, { ...edit, commandId }, { signal })
    : api.communityAddBoard({ name: label, commandId }, { signal }), () => emit("saved", label));
}
</script>
<template>
  <DialogPanel :title="board ? '编辑版块' : '新建版块'" :busy="pending" @close="emit('close')">
    <form @submit.prevent="save">
      <label>版块名称<input v-model="name" autofocus required maxlength="80" :disabled="pending" placeholder="例如，学术交流" /></label>
      <label v-if="board" class="check"><input v-model="enabled" type="checkbox" :disabled="pending" />启用版块</label>
      <p v-if="!enabled" class="warning">停用后，成员无法阅读或发布帖子。原有内容与授权会保留，重新启用后恢复。</p>
      <p v-if="problem" role="alert">{{ problem }}</p>
      <div class="actions">
        <button type="button" :disabled="pending" @click="emit('close')">取消</button>
        <button class="primary" :disabled="pending || !name.trim()">{{ pending ? "保存中…" : board ? "保存修改" : "创建版块" }}</button>
      </div>
    </form>
  </DialogPanel>
</template>
