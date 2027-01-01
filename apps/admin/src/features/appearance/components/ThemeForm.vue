<script setup lang="ts">
import { contrast } from "@campusos/design-tokens";
import { computed, ref } from "vue";
import { DialogPanel } from "@campusos/ui";
import type { AppearanceManageResult, AppearancePublishInput } from "@campusos/api-client/admin";

const props = defineProps<{ item?: AppearanceManageResult["themes"][number]; pending: boolean; error: string }>();
const emit = defineEmits<{ close: []; save: [value: Omit<AppearancePublishInput, "commandId">] }>();
const name = ref(props.item?.name ?? "");
const accent = ref(props.item?.accent ?? "#244879");
const corners = ref(props.item?.corners ?? "soft");
const examples = ["#244879", "#6e3f80", "#185e51", "#78372f"];
const readable = computed(() => contrast(accent.value, "#ffffff") >= 5);
function save() {
  if (!readable.value || !name.value.trim() || Array.from(name.value.trim()).length > 24 || props.pending) return;
  emit("save", { name: name.value.trim(), accent: accent.value, corners: corners.value, enabled: true,
    themeId: props.item?.id, expectedRevision: props.item?.revision ?? 0 });
}
</script>
<template>
  <DialogPanel :title="item ? '编辑主题' : '新建主题'" :busy="pending" @close="emit('close')">
    <form @submit.prevent="save">
      <label>主题名称<input v-model="name" placeholder="例如 湖畔蓝" :disabled="pending" required /></label>
      <label>主色<input v-model="accent" type="color" :disabled="pending" /></label>
      <div class="swatches">
        <button v-for="color in examples" :key="color" type="button" :aria-label="'选用 ' + color"
          :disabled="pending" :style="{ backgroundColor: color }" @click="accent = color" />
        <span>{{ accent }}</span>
      </div>
      <p v-if="!readable" role="alert" class="notice">颜色过浅，请选用更深的主色，使白色文字清晰可读。</p>
      <label>圆角<select v-model="corners" :disabled="pending"><option value="soft">柔和</option><option value="compact">紧凑</option></select></label>
      <div class="sample" :style="{ backgroundColor: accent, borderRadius: corners === 'compact' ? '6px' : '18px' }">校园社区</div>
      <small>发布后成员可使用这一版主题。编辑已停用的主题并发布会重新启用。</small>
      <p v-if="error" class="notice" role="alert">{{ error }}</p>
      <div class="actions">
        <button type="button" :disabled="pending" @click="emit('close')">取消</button>
        <button class="primary" :disabled="pending || !readable || !name.trim() || Array.from(name.trim()).length > 24">发布主题</button>
      </div>
    </form>
  </DialogPanel>
</template>
<style scoped>
.swatches { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; font-size: .85rem }
.swatches button { width: 42px }
.sample { color: white; font-weight: 650; padding: 16px; text-align: center }
</style>
