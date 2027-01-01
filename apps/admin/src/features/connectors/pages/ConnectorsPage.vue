<script setup lang="ts">
import { computed, ref } from "vue";
import { useClient } from "../../../shared/api";
import { useResource } from "../../../shared/resources";
import LoadNotice from "../../../shared/LoadNotice.vue";
import ApprovalList from "../components/ApprovalList.vue";
import ReceiptList from "../components/ReceiptList.vue";
import MailList from "../components/MailList.vue";
import DeliveryList from "../components/DeliveryList.vue";
import { hooks, machines } from "../model/directory";

const api = useClient();
type Tab = "machines" | "hooks" | "mail";
const selected = ref<Tab>("machines");
const publishing = computed(() => selected.value === "hooks");
const refreshKey = ref(0);
const notice = ref("");
const { data, loading, error, reload } = useResource(async signal => {
  if (selected.value === "mail") return;
  if (publishing.value) {
    const view = await api.connectorsWebhooks({ signal });
    return { choices: view.collections, targets: hooks(view) };
  }
  const view = await api.connectorsDirectory({ signal });
  return { choices: view.collections, targets: machines(view) };
});
function refresh(message = "") {
  notice.value = message;
  refreshKey.value++;
  void reload();
}
function show(next: Tab) {
  if (selected.value === next) return;
  selected.value = next;
  refresh();
}
</script>

<template>
  <div class="page-title">
    <div><h1>外部连接</h1><p>{{ selected === "mail" ? "核对邮箱验证和账号找回邮件。收件地址与验证码不会在这里显示。" : "按服务和用途批准公开资料访问。私人文档和校内资料不可选。" }}</p></div>
    <button :disabled="loading" @click="refresh()">刷新状态</button>
  </div>
  <div class="switch" role="group" aria-label="连接类型">
    <button :aria-pressed="selected==='machines'" @click="show('machines')">机器访问</button>
    <button :aria-pressed="publishing" @click="show('hooks')">发布通知</button>
    <button :aria-pressed="selected==='mail'" @click="show('mail')">验证邮件</button>
  </div>
  <p v-if="notice" role="status" class="success">{{ notice }}</p>
  <LoadNotice :loading="loading" :error="error" @retry="reload" />
  <MailList v-if="selected==='mail'" :key="refreshKey" @saved="notice=$event" />
  <template v-else-if="data">
    <ApprovalList :choices="data.choices" :targets="data.targets" :publishing="publishing" @saved="refresh" />
    <DeliveryList v-if="publishing" :targets="data.targets" @saved="notice=$event" />
    <ReceiptList v-else :targets="data.targets" />
  </template>
</template>

<style scoped>
.switch { display: inline-flex; padding: .25rem; border-radius: .8rem; background: var(--canvas); margin-bottom: 1.2rem; max-width: 100% }
.switch button { background: transparent; border: 0; color: var(--muted); padding: .4rem 1.1rem }
.switch button[aria-pressed=true] { color: var(--accent); background: var(--paper); box-shadow: var(--shadow) }
@media(max-width: 440px) {
  .switch { display: flex }
  .switch button { flex: 1; padding: .35rem .2rem; font-size: .89rem }
}
</style>
