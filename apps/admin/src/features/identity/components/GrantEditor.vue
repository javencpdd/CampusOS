<script setup lang="ts">
import { computed, ref } from "vue";
import { commandForForm, useMutation } from "../../../shared/resources";
import { DialogPanel } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { matchingBinding, roleName, type Binding, type Board } from "../model/grants";

const props = defineProps<{ boards: Board[]; items: Binding[]; current?: Binding; reviewer?: string }>();
const emit = defineEmits<{ close: []; saved: [message: string] }>();
const api = useClient();
const login = ref(props.current?.login ?? props.reviewer ?? "");
const role = ref(props.current?.role ?? (props.reviewer ? "reviewer" : "moderator"));
const boards = computed(() => props.boards.filter(b => b.enabled || props.current?.boardId === b.id));
const boardId = ref(props.current?.boardId ?? boards.value[0]?.id ?? "");
const existing = computed(() => matchingBinding(props.items, role.value, login.value, boardId.value));
const active = !props.current?.active;
const already = computed(() => active && existing.value?.active);
const key = commandForForm();
const { pending, problem, run } = useMutation();

function submit() {
  if (!login.value.trim() || !boardId.value || already.value) return;
  const payload = { login: login.value.trim().toLowerCase(), boardId: boardId.value,
    role: role.value, active, expectedRevision: existing.value?.revision ?? 0 };
  const commandId = key(payload);
  void run(signal => api.identitySetRole({ ...payload, commandId }, { signal }),
    () => emit("saved", (active ? "已授予 " : "已撤销 ") + payload.login + " 的" + roleName(role.value) + "权限。"));
}
</script>
<template>
  <DialogPanel :title="active ? '授予版块权限' : '撤销版块权限'" :busy="pending" @close="emit('close')">
    <form @submit.prevent="submit">
      <label>角色<select v-model="role" :disabled="pending || !!current">
        <option value="moderator">用户版主</option>
        <option value="reviewer">后台审核员</option>
      </select></label>
      <label>{{ role === "moderator" ? "普通用户账号" : "后台账号" }}
        <input v-model="login" required maxlength="120" autocomplete="off" :disabled="pending || !!current" />
      </label>
      <label>授权版块<select v-model="boardId" :disabled="pending || !!current" required>
        <option v-for="board in boards" :key="board.id" :value="board.id">{{ board.name }}</option>
      </select></label>
      <p v-if="!boards.length" class="warning">请先创建或启用版块。</p>
      <p v-else-if="already" class="warning">该账号已拥有此版块的对应权限。</p>
      <p v-else-if="!active" class="warning">确认后立即撤销该账号在此版块的审核权限。其他版块不受影响。</p>
      <p v-else class="muted">{{ role === "moderator" ? "仅在用户端处理此版块的举报。" : "仅在管理台审核此版块，不授予实例管理权限。" }}</p>
      <p v-if="problem" role="alert">{{ problem }}</p>
      <div class="actions">
        <button type="button" :disabled="pending" @click="emit('close')">取消</button>
        <button :class="active ? 'primary' : 'danger'" :disabled="pending || !boardId || !login.trim() || already">
          {{ pending ? "保存中…" : active ? "确认授权" : "确认撤销" }}
        </button>
      </div>
    </form>
  </DialogPanel>
</template>
