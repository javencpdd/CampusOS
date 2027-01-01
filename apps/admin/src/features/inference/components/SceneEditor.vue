<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { Drawer } from "@campusos/ui-admin";
import { commandForForm, useMutation } from "../../../shared/resources";
import { useClient } from "../../../shared/api";
import { active, message, type Management } from "../model/policy";
import TargetSummary from "./TargetSummary.vue";

const props = defineProps<{ data: Management; stop: boolean }>();
const emit = defineEmits<{ close: []; saved: [message: string] }>();
const { targets, scene } = props.data;
const start = active(props.data) ?? targets.find(t => t.ready) ?? targets[0];
const providers = [...new Map(targets.map(t => [t.providerId, t.provider])).entries()];
const providerId = ref(start?.providerId ?? "");
const models = computed(() => targets.filter(t => t.providerId === providerId.value));
const modelId = ref(start?.modelId ?? "");
const target = computed(() => models.value.find(t => t.modelId === modelId.value));
const limits = reactive({
  dailyLimit: scene.dailyLimit, perAdmin: scene.perAdmin, concurrentLimit: scene.concurrentLimit,
  timeoutSeconds: scene.timeoutSeconds, outputTokens: props.stop ? scene.outputTokens : Math.min(scene.outputTokens, start?.maxOutputTokens ?? 2048),
});
const review = ref(props.stop);
watch(providerId, () => { modelId.value = (models.value.find(t => t.ready) ?? models.value[0])?.modelId ?? ""; });
watch(target, v => { if (v) limits.outputTokens = Math.min(limits.outputTokens, v.maxOutputTokens); });
const api = useClient();
const { run, pending, problem } = useMutation(message);
const key = commandForForm();
function save() {
  if (!review.value) { review.value = true; return; }
  if (!props.stop && !target.value?.ready) return;
  const input = {
    ...limits, expectedRevision: scene.revision, enabled: !props.stop,
    providerId: props.stop ? "" : providerId.value, modelId: props.stop ? "" : modelId.value,
    targetDigest: props.stop ? "" : target.value!.digest,
  };
  void run(signal => api.inferenceConfigure({ id: scene.id }, { ...input, commandId: key(input) }, { signal }),
    () => emit("saved", props.stop ? "已关闭场景，后续请求已停止。" : "已批准管理模型，可手动试用。"));
}
</script>
<template>
  <Drawer :title="stop ? '关闭手工草拟' : review ? '核对批准范围' : '选择连接和模型'" :busy="pending" @close="emit('close')">
    <form @submit.prevent="save">
      <template v-if="!review">
        <label>服务商连接<select v-model="providerId" required>
          <option v-for="[id, name] in providers" :key="id" :value="id">{{ name }} · {{ id }}</option>
        </select></label>
        <label>文本模型<select v-model="modelId" required>
          <option v-for="t in models" :key="t.modelId" :value="t.modelId">{{ t.label }} · {{ t.model }}</option>
        </select></label>
      </template>
      <TargetSummary v-if="target && (!stop || active(data))" :target="target" />
      <p v-if="stop" class="warning">将停止后续试用并丢弃尚未交付的结果。此前发送给接收方的文本无法撤回。</p>
      <template v-else-if="review">
        <strong>管理场景 · 手工草拟</strong>
        <p>全站每天 {{ limits.dailyLimit }} 次，每位管理员每天 {{ limits.perAdmin }} 次。最多同时 {{ limits.concurrentLimit }} 个请求。</p>
        <p>每次最长 {{ limits.timeoutSeconds }} 秒，最多输出 {{ limits.outputTokens }} token。</p>
        <p class="warning">批准后仍需每次确认才会发送文本。更换模型不会重置用量。</p>
      </template>
      <template v-else>
        <p v-if="!target?.ready" class="warning">此连接缺少凭据，请联系运维人员。</p>
        <div class="limits">
          <label>站点每日次数<input v-model.number="limits.dailyLimit" required type="number" min="1" max="10000" /></label>
          <label>每位管理员每日次数<input v-model.number="limits.perAdmin" required type="number" min="1" :max="limits.dailyLimit" /></label>
          <label>并发上限<input v-model.number="limits.concurrentLimit" required type="number" min="1" max="16" /></label>
          <label>请求时限（秒）<input v-model.number="limits.timeoutSeconds" required type="number" min="1" max="20" /></label>
          <label>输出上限（token）<input v-model.number="limits.outputTokens" required type="number" min="32" :max="target?.maxOutputTokens" /></label>
        </div>
        <small>限额按 UTC 日计算，当前模型最多输出 {{ target?.maxOutputTokens }} token。</small>
      </template>
      <p v-if="problem" role="alert">{{ problem }}</p>
      <div class="actions">
        <button v-if="review && !stop" type="button" :disabled="pending" @click="review = false">返回修改</button>
        <button :class="stop ? 'danger' : 'primary'" :disabled="pending || (!stop && !target?.ready)">
          {{ stop ? "确认关闭" : review ? "确认批准" : "核对配置" }}
        </button>
      </div>
    </form>
  </Drawer>
</template>
<style scoped>
.limits { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 10rem),1fr)); gap: .8rem }
</style>
