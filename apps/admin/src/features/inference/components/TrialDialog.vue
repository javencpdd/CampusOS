<script setup lang="ts">
import { computed, inject, onBeforeUnmount, ref } from "vue";
import { Drawer } from "@campusos/ui-admin";
import { ApiError, commandId } from "@campusos/http-client";
import { useClient } from "../../../shared/api";
import { unauthorized } from "../../../shared/resources";
import { message, states, type Scene, type Target } from "../model/policy";
import { checkTrial } from "../model/trial";
import TargetSummary from "./TargetSummary.vue";

const props = defineProps<{ scene: Scene; target: Target }>();
const emit = defineEmits<{ close: [sent: boolean] }>();
const api = useClient();
const expired = inject(unauthorized, () => {});
const prompt = ref("");
const input = computed(() => checkTrial(prompt.value));
const answer = ref("");
const issue = ref("");
const mode = ref<"edit" | "confirm" | "pending" | "done">("edit");
const controller = new AbortController();
function clear() {
  controller.abort();
  prompt.value = answer.value = "";
}
function close() {
  clear();
  emit("close", mode.value === "done" || mode.value === "pending");
}
onBeforeUnmount(clear);
async function send() {
  if (mode.value !== "confirm" || !input.value.ready) return;
  mode.value = "pending";
  try {
    const result = await api.inferenceTrial({
      commandId: commandId(), sceneId: props.scene.sceneId, expectedRevision: props.scene.revision,
      targetDigest: props.target.digest, prompt: prompt.value, confirmed: true,
    }, { signal: controller.signal, timeoutMs: (props.scene.timeoutSeconds + 6) * 1000 });
    if (controller.signal.aborted) return;
    if (result.replay) issue.value = "此命令已登记，当前状态为" + states[result.state] + "。";
    else answer.value = result.text ?? "";
  } catch (err) {
    if (controller.signal.aborted) return;
    if (err instanceof ApiError && err.status === 401) expired();
    else issue.value = err instanceof ApiError ? message(err) : "连接中断，送达情况不明。请先核对运行记录。";
  } finally {
    prompt.value = "";
    mode.value = "done";
  }
}
</script>
<template>
  <Drawer title="手工试用" @close="close">
    <div class="stack">
      <TargetSummary :target="target" />
      <p class="muted">最多输出 {{ scene.outputTokens }} token · 限时 {{ scene.timeoutSeconds }} 秒 · 预计占用 1 次额度</p>
      <template v-if="mode === 'edit'">
        <label>手动输入<textarea v-model="prompt" rows="7" autocomplete="off" spellcheck="false" maxlength="4001"
          aria-describedby="trial-counter trial-safety" :aria-invalid="!!input.warning" /></label>
        <small id="trial-counter">{{ input.count }}/2000</small>
        <p v-if="input.warning" id="trial-safety" class="warning" role="alert">{{ input.warning }}</p>
        <p v-else id="trial-safety" class="warning">请勿粘贴个人资料、凭据或保密内容。只发送这一段文本。</p>
        <div class="actions">
          <button class="primary" :disabled="!input.ready" @click="mode = 'confirm'">预览发送内容</button>
          <button v-if="prompt" @click="prompt = ''">清空输入</button>
        </div>
      </template>
      <template v-else-if="mode === 'confirm'">
        <strong>将发送以下完整文本</strong>
        <pre>{{ prompt }}</pre>
        <p class="warning">接收方收到后无法撤回。试用结果只在当前窗口展示。</p>
        <div class="actions">
          <button @click="mode = 'edit'">返回修改</button>
          <button class="primary" @click="send">确认发送一次</button>
        </div>
      </template>
      <template v-else-if="mode === 'pending'">
        <p role="status">正在等待回答。停止等待无法撤回已发出的内容。</p>
        <button @click="close">停止等待并关闭</button>
      </template>
      <template v-else>
        <p v-if="issue" role="alert">{{ issue }}</p>
        <template v-else>
          <strong>纯文本回答</strong>
          <pre>{{ answer }}</pre>
          <small>未自动保存或发布。关闭后内容清除。</small>
        </template>
        <button @click="close">清除并关闭</button>
      </template>
    </div>
  </Drawer>
</template>
<style scoped>
.stack { display: grid; grid-template-columns: minmax(0,1fr); gap: .85rem }
.stack p { margin: 0 }
pre { margin: 0; font: inherit; overflow-wrap: anywhere; white-space: pre-wrap; padding: 1rem; border-radius: var(--control-radius); background: var(--canvas) }
textarea { resize: vertical }
</style>
