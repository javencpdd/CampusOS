<script setup lang="ts">
import { DialogPanel } from "@campusos/ui";
import { targets } from "@campusos/theme-schema";
import { useClient } from "../../../shared/api";
import { commandForForm, useMutation } from "../../../shared/resources";
import { current, explain, targetOf, type Decision, type Site } from "../model/directory";

const props = defineProps<{ decision: Decision; site: Site }>();
const emit = defineEmits<{ close: []; saved: [text: string] }>();
const api = useClient();
const key = commandForForm();
const { problem, run, pending } = useMutation(explain);
const d = props.decision;
const target = d.action === "select" ? d.target : targetOf(d.item);
const previous = props.site.themes.find(t => t.id === current(props.site, target));
const label = targets[target];
const titles = {
  enable: "启用风格包", disable: "停用风格包", remove: "卸载风格包", restore: "恢复风格包",
  rollback: "回滚风格包", select: d.item ? "设为默认" : "恢复系统内置",
};
const descriptions = {
  enable: "重新开放选择。之前使用此包的成员会恢复原有风格。",
  disable: "刷新后使用此包的页面会回到可用的默认样式。已保存的选择仍会保留。",
  remove: "从可用目录移除，保留历史和原标识。之后可恢复该风格包。",
  restore: "恢复到可用目录并立即启用。之前选择此包的成员会重新看到该风格。",
  rollback: "以历史版本创建新的发布记录并立即启用。现有历史不会丢失。",
  select: "当前默认是「" + (previous?.name || "系统内置") + "」。个人的有效选择优先于站点默认。",
};
const title = titles[d.action];
function commit() {
  if (d.action === "select") {
    const value = { target: d.target, expectedRevision: props.site.revision, themeId: d.item?.id ?? "" };
    void run(signal => api.appearanceSelect({ ...value, commandId: key(value) }, { signal }),
      () => emit("saved", label + "默认已切换为「" + (d.item?.name || "系统内置") + "」。"));
  } else {
    const value = { action: d.action, themeId: d.item.id, revision: d.revision, expectedRevision: d.item.revision };
    void run(signal => api.appearanceChange({ ...value, commandId: key(value) }, { signal }),
      () => emit("saved", title + "成功。"));
  }
}
</script>
<template>
  <DialogPanel :title="title" :busy="pending" @close="emit('close')">
    <form @submit.prevent="commit">
      <strong>{{ label }} · {{ d.item?.name || "系统内置" }}</strong>
      <p v-if="d.action==='rollback'">从 {{ d.item.version }} 回到 {{ d.version }}（记录 #{{ d.revision }}）</p>
      <p class="warning">{{ descriptions[d.action] }}</p>
      <p v-if="target==='admin'">管理台将即时更新。登录、权限、退出和风险提示始终由系统控制。</p>
      <p v-if="problem" role="alert">{{ problem }}</p>
      <div class="actions">
        <button type="button" :disabled="pending" autofocus @click="emit('close')">取消</button>
        <button :class="['disable','remove','rollback'].includes(d.action) ? 'danger' : 'primary'" :disabled="pending">{{ pending ? "提交中…" : "确认" + title }}</button>
      </div>
    </form>
  </DialogPanel>
</template>
