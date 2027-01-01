<script setup lang="ts">
import { ref } from "vue";
import { Drawer } from "@campusos/ui-admin";
import { useClient } from "../../../shared/api";
import { commandForForm, useMutation } from "../../../shared/resources";
import { issue, type Package } from "../model/directory";
import PackageReview from "./PackageReview.vue";

const props = defineProps<{ pkg?: Package; installed?: boolean; publishers: string[] }>();
const emit = defineEmits<{ close: []; saved: [message: string, packageId?: string] }>();
const api = useClient();
const { run, pending, problem } = useMutation(issue);
const id = commandForForm();
const file = ref<File>();
const label = ref(props.pkg?.plugin ?? "");
const clearing = ref(false);
function choose(e: Event) {
  const next = (e.target as HTMLInputElement).files?.[0];
  file.value = undefined;
  problem.value = "";
  if (!next) return;
  if (!next.name.toLowerCase().endsWith(".cosadmin") || !next.size || next.size > 384 * 1024) {
    problem.value = "请选择非空且不超过 384 KiB 的 .cosadmin 文件。";
    return;
  }
  file.value = next;
}
function verify() {
  const selected = file.value;
  if (!selected) return;
  let packageId = "";
  void run(async signal => {
    const bundle = new TextDecoder("utf-8", { fatal: true }).decode(await selected.arrayBuffer());
    const result = await api.extensionsAddPackage({ commandId: id({ bundle }), bundle }, { signal });
    packageId = result.id;
  }, () => emit("saved", "签名已核验。请检查插件用途和规则后安装。", packageId));
}
function install() {
  const pkg = props.pkg;
  if (!pkg || !label.value.trim()) return;
  const data = { packageId: pkg.id, digest: pkg.digest, label: label.value.trim() };
  void run(signal => api.extensionsInstall({ ...data, commandId: id(data) }, { signal }),
    () => emit("saved", "已安装「" + data.label + "」。请在详情中批准版块并启用。"));
}
function clear() {
  const pkg = props.pkg;
  if (!pkg) return;
  const body = { expectedRevision: pkg.revision, commandId: id({ clear: pkg.id }) };
  void run(signal => api.extensionsClear({ id: pkg.id }, body, { signal }),
    () => emit("saved", "已清理包文件，版本摘要将保留。"));
}
</script>
<template>
  <Drawer :title="pkg ? '管理包详情' : '导入管理包'" :busy="pending" @close="emit('close')">
    <form v-if="!pkg" @submit.prevent="verify">
      <p>选择本地签名文件，核验后会加入包目录。安装前可先查看全部规则。</p>
      <label>管理包文件<input type="file" accept=".cosadmin" :disabled="pending" @change="choose" /></label>
      <small>只接受 .cosadmin 文件，最大 384 KiB。</small>
      <section><strong>受信发布者</strong><p>{{ publishers.join("、") }}</p></section>
      <button class="primary" :disabled="pending || !file">{{ pending ? "正在核验…" : "核验并导入" }}</button>
    </form>
    <template v-else>
      <PackageReview :pkg="pkg" />
      <form v-if="clearing" @submit.prevent="clear">
        <p class="warning">清理 {{ pkg.plugin }} {{ pkg.version }} 后，依赖此版本的回退需要重新导入原包。</p>
        <div class="actions">
          <button type="button" :disabled="pending" @click="clearing = false">取消</button>
          <button class="danger" :disabled="pending">确认清理</button>
        </div>
      </form>
      <form v-else @submit.prevent="install">
        <template v-if="pkg.trusted">
          <label>实例名称<input v-model="label" maxlength="64" required :disabled="pending" /></label>
          <small>初始状态为停用，需要单独批准版块和启用。</small>
          <button class="primary" :disabled="pending || !label.trim()">安装为停用实例</button>
        </template>
        <button v-if="!installed" type="button" :disabled="pending" @click="clearing = true">清理包文件</button>
        <p v-else class="muted">此包正在使用。请先卸载关联实例再清理。</p>
      </form>
    </template>
    <p v-if="problem" role="alert">{{ problem }}</p>
  </Drawer>
</template>
<style scoped>
form, [role=alert] { margin-top: 1rem }
input[type=file] { padding: .65rem; white-space: normal }
</style>
