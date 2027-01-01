<script setup lang="ts">
import { computed, ref } from "vue";
import { DialogPanel } from "@campusos/ui";
import { commandFor } from "@campusos/http-client";
import { useClient } from "../../../shared/api";
import { useMutation } from "../../../shared/resources";
import { audience, audiences, describe, groupInput, type Collection } from "../model/materials";

const props = defineProps<{ group?: Collection }>();
const emit = defineEmits<{ close: []; saved: [id: string] }>();
const name = ref(props.group?.name ?? "");
const scope = ref(props.group?.audience ?? "selected");
const enabled = ref(props.group?.enabled ?? true);
const members = ref(props.group?.members.map(m => m.id).join("\n") ?? "");
const invalid = ref("");
const confirmed = ref(false);
const widening = computed(() => enabled.value && (scope.value === "public" ||
  (props.group && (!props.group.enabled || props.group.audience !== scope.value || scope.value === "selected"))));
const api = useClient();
const command = commandFor();
const { pending, problem, run } = useMutation(describe);
function save() {
  let input;
  try { input = groupInput(name.value, scope.value, enabled.value, members.value, props.group?.revision ?? 0); }
  catch (e) { invalid.value = (e as Error).message; return; }
  if (widening.value && !confirmed.value) return;
  const body = command(input);
  const group = props.group;
  let id = "";
  void run(async signal => {
    const saved = group ? await api.knowledgeUpdateCollection({ id: group.id }, body, { signal })
      : await api.knowledgeCreateCollection(body, { signal });
    id = saved.id;
  }, () => emit("saved", id));
}
</script>
<template>
  <DialogPanel :title="group ? '集合设置' : '新建集合'" :busy="pending" @close="emit('close')">
    <form @submit.prevent="save">
      <fieldset :disabled="pending" @input="invalid = ''; confirmed = false">
        <label>集合名称<input v-model="name" required maxlength="64" placeholder="例如 图书馆服务" /></label>
        <label>阅读范围
          <select v-model="scope">
            <option v-for="item in audiences" :key="item.value" :value="item.value">{{ item.text }}</option>
          </select>
        </label>
        <small>{{ audience(scope).hint }}</small>
        <template v-if="scope === 'selected'">
          <label>成员编号<textarea v-model="members" rows="4" placeholder="每行一位，最多 200 位" /></label>
          <small>请成员从用户端的校园知识页复制本人的编号。</small>
          <details v-if="group?.members.length">
            <summary>原名单 · {{ group.members.length }} 人</summary>
            <p v-for="m in group.members" :key="m.id">{{ m.name || "已不可用" }} · {{ m.id }}</p>
          </details>
        </template>
        <label class="check"><input v-model="enabled" type="checkbox" />启用集合</label>
        <small v-if="!enabled">停用时整个集合对读者隐藏。重新启用后，已发布资料会恢复展示。</small>
      </fieldset>
      <label v-if="widening" class="check">
        <input v-model="confirmed" type="checkbox" required :disabled="pending" />
        确认把全部已发布资料开放给{{ scope === "public" ? "所有访客" : audience(scope).text }}
      </label>
      <p v-if="invalid || problem" class="notice" role="alert">{{ invalid || problem }}</p>
      <div class="actions">
        <button type="button" :disabled="pending" @click="emit('close')">取消</button>
        <button class="primary" :disabled="pending || (widening && !confirmed)">保存集合</button>
      </div>
    </form>
  </DialogPanel>
</template>
<style scoped>
fieldset { display: grid; padding: 0; border: 0; min-width: 0; gap: .8rem; margin: 0 }
small, details { color: var(--muted); overflow-wrap: anywhere }
details p { font-size: .85rem; margin: .4rem 0 }
summary { cursor: pointer }
</style>
