<script setup lang="ts">
import { computed, ref } from "vue";
import { Drawer } from "@campusos/ui-admin";
import { useClient } from "../../../shared/api";
import { commandForForm, useMutation } from "../../../shared/resources";
import { issue, labels, names, reasons, status, verbs, versions, type Action, type Board, type Installation, type Package } from "../model/directory";
import PackageReview from "./PackageReview.vue";
import InstallScope from "./InstallScope.vue";
import UpgradeDiff from "./UpgradeDiff.vue";

const props = defineProps<{ item: Installation; packages: Package[]; boards: Board[] }>();
const emit = defineEmits<{ close: []; saved: [message: string] }>();
const api = useClient();
const { run, pending, problem } = useMutation(issue);
const command = commandForForm();
const selected = ref<string[]>([]);
const action = ref<Action>();
const version = ref("");
const current = computed(() => props.packages.find(p => p.id === props.item.packageId));
const upgrades = computed(() => current.value ? versions(props.item, current.value, props.packages, "upgrade") : []);
const rollbacks = computed(() => current.value ? versions(props.item, current.value, props.packages, "rollback") : []);
const options = computed(() => action.value === "upgrade" ? upgrades.value : action.value === "rollback" ? rollbacks.value : []);
const target = computed(() => options.value.find(p => p.id === version.value));
const scope = computed(() => names(props.item.boards, props.boards));
function choose(value?: Action) {
  problem.value = "";
  action.value = value;
  version.value = options.value[0]?.id ?? "";
}
function apply() {
  const op = action.value;
  const pkg = current.value;
  const candidate = target.value;
  if (!op || (op !== "remove" && !pkg)) return;
  const path = { id: props.item.id };
  const basic = { commandId: command({ op, boards: selected.value, package: candidate?.id }), expectedRevision: props.item.revision };
  void run(signal => {
    switch (op) {
      case "approve": return api.extensionsApprove(path, { ...basic, digest: pkg!.digest, boards: selected.value }, { signal });
      case "enable": return api.extensionsEnable(path, basic, { signal });
      case "disable": return api.extensionsDisable(path, basic, { signal });
      case "remove": return api.extensionsRemove(path, basic, { signal });
      case "rollback":
      case "upgrade": {
        const input = { ...basic, digest: candidate!.digest, packageId: candidate!.id };
        return op === "upgrade" ? api.extensionsUpgrade(path, input, { signal }) : api.extensionsRollback(path, input, { signal });
      }
    }
  }, () => emit("saved", "已" + verbs[op] + " · " + props.item.label));
}
</script>
<template>
  <Drawer title="安装详情" :busy="pending" @close="emit('close')">
    <div class="stack">
      <section>
        <h3>{{ item.label }}</h3>
        <small>{{ labels[status(item)] }} · 修订 {{ item.revision }} · 批准代次 {{ item.grantEpoch }}</small>
        <p>版块范围　{{ scope }}</p>
        <small v-if="item.lastRun">最近运行　{{ new Date(item.lastRun).toLocaleString() }} · {{ labels[item.lastResult ?? ""] }}</small>
        <small v-else>暂无运行记录</small>
      </section>
      <p v-if="item.quarantine" class="warning">{{ reasons[item.quarantine] }}</p>
      <PackageReview v-if="current && !action" :pkg="current" />
      <details v-else-if="current">
        <summary>{{ current.publisher }} · {{ current.version }} · 查看包信息</summary>
        <PackageReview :pkg="current" />
      </details>
      <div v-if="!action" class="stack">
        <template v-if="!item.quarantine && current?.trusted">
          <button v-if="item.status === 'disabled'" class="primary" @click="choose('approve')">选择批准范围</button>
          <button v-if="item.status === 'approved'" class="primary" @click="choose('enable')">启用插件</button>
          <RouterLink v-if="item.status === 'enabled'" to="/review">前往举报审核试运行</RouterLink>
          <button v-if="item.status !== 'disabled'" @click="choose('disable')">停用并撤销批准</button>
          <button v-if="upgrades.length" @click="choose('upgrade')">升级版本</button>
          <button v-if="rollbacks.length" @click="choose('rollback')">回退版本</button>
        </template>
        <button @click="choose('remove')">{{ item.quarantine ? "清理隔离实例" : "卸载插件" }}</button>
      </div>
      <form v-else @submit.prevent="apply">
        <InstallScope v-if="action === 'approve'" v-model="selected" :busy="pending" :boards="boards" />
        <template v-if="options.length">
          <label>目标版本<select v-model="version" :disabled="pending">
            <option v-for="p in options" :key="p.id" :value="p.id">{{ p.version }}</option>
          </select></label>
          <UpgradeDiff v-if="current && target" :current="current" :target="target" />
        </template>
        <section class="warning">
          <strong>{{ verbs[action] }} · {{ item.label }} {{ current?.version }}</strong>
          <p>涉及版块　{{ action === "approve" ? names(selected, boards) : scope }}</p>
          <p v-if="action === 'approve'">批准后仍需单独启用。</p>
          <p v-else-if="action === 'enable'">启用后，版块审核人员可主动运行提示。</p>
          <p v-else-if="action === 'remove'">将撤销全部运行权限，并清理不再使用的管理包。保留审计记录。</p>
          <p v-else>操作会立即停止运行并清除批准，需要重新审批。</p>
        </section>
        <div class="actions">
          <button type="button" :disabled="pending" @click="choose()">取消</button>
          <button :class="action === 'remove' ? 'danger' : 'primary'" :disabled="pending || (action === 'approve' && !selected.length)">确认{{ verbs[action] }}</button>
        </div>
      </form>
      <p v-if="problem" role="alert">{{ problem }}</p>
    </div>
  </Drawer>
</template>
<style scoped>
.stack { display: grid; gap: 1rem; grid-template-columns: minmax(0, 1fr); overflow-wrap: anywhere }
summary { cursor: pointer; color: var(--brand); padding-block: .45rem }
h3 { margin: 0 0 .3rem }
a { color: var(--brand); text-align: center; font-weight: 600; padding: .7rem; background: var(--pale); border-radius: var(--control-radius) }
</style>
