<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, useId } from "vue";
const props = defineProps<{ title: string; busy: boolean }>();
const emit = defineEmits<{ close: [] }>();
const dialog = ref<HTMLDialogElement>();
const heading = useId();
onMounted(() => dialog.value?.showModal());
onBeforeUnmount(() => dialog.value?.close());
function close() { if (!props.busy) emit("close"); }
</script>

<template>
  <dialog ref="dialog" :aria-labelledby="heading" @cancel.prevent="close">
    <div class="dialog-head">
      <h2 :id="heading">{{ title }}</h2>
      <button class="icon" aria-label="关闭" type="button" :disabled="busy" @click="close">×</button>
    </div>
    <slot />
  </dialog>
</template>
