<script setup lang="ts">
import { computed, reactive, watch } from "vue";
import { DialogPanel } from "@campusos/ui";
import { useClient, errorMessage } from "../../../shared/api";
import { ApiError } from "@campusos/http-client";
import { useMutation, commandForForm } from "../../../shared/resources";
import { channelValid, names, selection, type Collection, type Target } from "../model/directory";

const { target, disable, choices } = defineProps<{ target: Target; disable: boolean; choices: Collection[] }>();
const emit = defineEmits<{ close: []; saved: [message: string] }>();
const api = useClient();
const draft = reactive(selection(target, choices));
const key = commandForForm();
const hook = computed(() => target.kind === "webhook");
const selected = computed(() => choices.find(c => c.id === draft.collectionId));
const valid = computed(() => disable ? target.permission?.enabled :
  target.digest && selected.value && (target.kind !== "message" || channelValid(draft.channel)));
const { pending, problem, run } = useMutation(error => error instanceof ApiError && [404, 409].includes(error.status)
  ? "端点、授权或集合已变化。请关闭窗口，刷新状态后再核对。" : errorMessage(error));

watch(() => draft.collectionId, () => { draft.allowRead = false; }, { flush: "sync" });
function save() {
  if (!valid.value) return;
  const expectedRevision = target.permission?.revision ?? 0;
  const done = () => emit("saved", target.label + " · " + names[target.kind] + (disable ? " 已停用。" : " 已批准。"));
  if (disable && target.permission) {
    const path = { id: target.permission.id };
    const body = { expectedRevision, commandId: key(path) };
    void run(signal => hook.value ? api.connectorsUnsubscribe(path, body, { signal })
      : api.connectorsDisableBinding(path, body, { signal }), done);
    return;
  }
  if (!target.digest || !selected.value) return;
  const collection = { id: selected.value.id, revision: selected.value.revision };
  if (hook.value) {
    const input = { expectedRevision, endpointId: target.id, endpointDigest: target.digest, collection };
    void run(signal => api.connectorsSubscribe({ ...input, commandId: key(input) }, { signal }), done);
  } else {
    const input = {
      expectedRevision, machineId: target.id, machineDigest: target.digest, protocol: target.kind, collection,
      channel: target.kind === "message" ? draft.channel : "", allowRead: target.kind === "mcp" && draft.allowRead,
    };
    void run(signal => api.connectorsSetBinding({ ...input, commandId: key(input) }, { signal }), done);
  }
}
</script>

<template>
  <DialogPanel :title="disable ? '停用连接' : '批准公开范围'" :busy="pending" @close="emit('close')">
    <form @submit.prevent="save">
      <div class="subject">
        <strong>{{ target.label }} · {{ names[target.kind] }}</strong>
        <small>{{ target.id }}</small>
        <p v-if="target.destination && !disable">{{ target.destination }}</p>
      </div>
      <p v-if="disable" class="warning">{{ hook ? "停止后续投递。已发送的通知无法收回，未确认的结果仍需核对。" : "此协议将无法继续访问资料。已被对方读取的内容无法收回。" }}</p>
      <template v-else>
        <label>公开集合
          <select v-model="draft.collectionId" required :disabled="pending">
            <option disabled value="">请选择一个集合</option>
            <option v-for="c in choices" :key="c.id" :value="c.id">{{ c.name }} · 修订 {{ c.revision }}</option>
          </select>
        </label>
        <template v-if="target.kind === 'message'">
          <label>消息通道
            <input v-model="draft.channel" required maxlength="64" :disabled="pending" aria-describedby="channel-help" autocomplete="off" />
          </label>
          <small id="channel-help">限 1 至 64 位字母、数字、英文句点、下划线或连字符。区分大小写。</small>
          <p>通道内的「查找 关键词」只返回题名与出处。</p>
        </template>
        <template v-else-if="target.kind === 'mcp'">
          <p>允许此服务检索集合中的公开题名和出处。</p>
          <label class="check"><input v-model="draft.allowRead" type="checkbox" :disabled="pending || !selected" />同时允许读取原文</label>
          <p v-if="draft.allowRead" class="warning">服务可以读取此集合当前和后续发布的完整资料。请先核对用途。</p>
        </template>
        <template v-else>
          <p>仅向上方地址发送今后发布的资料编号、集合版本和事件信息。</p>
          <p class="warning">{{ target.idempotent ? "接收方已承诺按编号去重。部分失败可重试，总计最多三次。" : "接收方未承诺去重。只投递一次，结果未知时需人工核对。" }}</p>
        </template>
      </template>
      <p v-if="problem" role="alert">{{ problem }}</p>
      <button :class="disable ? 'danger' : 'primary'" :disabled="!valid || pending">
        {{ pending ? "正在保存…" : disable ? "确认停用" : "确认批准" }}
      </button>
    </form>
  </DialogPanel>
</template>
<style scoped>
.subject { background: var(--canvas); overflow-wrap: anywhere; padding: .8rem 1rem; border-radius: .65rem }
.subject p { margin-top: .35rem; font-size: .94rem }
</style>
