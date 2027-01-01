<script setup lang="ts">
import { computed, reactive, ref } from "vue";
import { DialogPanel } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { useMutation } from "../../../shared/resources";
import { applyChanges, prepare, type Board } from "../model/batch";

const props = defineProps<{ boards: Board[]; enable: boolean }>();
const emit = defineEmits<{ close: [message?: string] }>();
const rows = reactive(prepare(props.boards, props.enable));
const api = useClient();
const { pending, run, problem } = useMutation();
const attempted = ref(false);
const saved = computed(() => rows.filter(row => row.state === "saved").length);
const retry = computed(() => rows.some(row => row.state === "failed"));
const action = props.enable ? "启用" : "停用";
const summary = computed(() => "已确认" + action + " " + saved.value + " / " + rows.length + " 个版块。");
function close() {
  emit("close", attempted.value ? summary.value + "已重新读取状态，请核对未确认的版块。" : undefined);
}
function submit() {
  attempted.value = true;
  void run(signal => applyChanges(api, rows, props.enable, signal), () => {
    if (saved.value === rows.length) emit("close", summary.value);
  });
}
</script>
<template>
  <DialogPanel :title="'批量' + action + '版块'" :busy="pending" @close="close">
    <p class="warning">{{ enable ? "开放后，原有内容和授权将恢复可用。" : "停用后，成员将无法阅读或发布帖子。原有内容与授权会保留。" }}</p>
    <p>仅修改下列 {{ rows.length }} 个版块。逐项保存，部分失败时保留已成功的操作。</p>
    <ul>
      <li v-for="row in rows" :key="row.board.id">
        <strong>{{ row.board.name }}</strong>
        <small v-if="row.message" class="error">{{ row.message }}</small>
        <small v-else>{{ row.state === 'saved' ? '已' + action : row.state === 'saving' ? '保存中…' : '版本 ' + row.board.revision }}</small>
      </li>
    </ul>
    <p v-if="attempted" role="status">{{ summary }}</p>
    <p v-if="problem" role="alert">{{ problem }}</p>
    <div class="actions">
      <button :disabled="pending" autofocus @click="close">{{ attempted ? "关闭并刷新" : "取消" }}</button>
      <button v-if="!attempted || retry" :class="enable ? 'primary' : 'danger'" :disabled="pending || !!problem" @click="submit">
        {{ pending ? "保存中…" : attempted ? "重试未确认项" : "确认" + action }}
      </button>
    </div>
  </DialogPanel>
</template>
<style scoped>
ul { max-height: 35dvh; overflow: auto; padding: 0 }
li { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: .5rem; padding-block: .65rem; border-bottom: 1px solid var(--line) }
.error { color: var(--danger) }
.actions { margin-top: 1.2rem }
</style>
