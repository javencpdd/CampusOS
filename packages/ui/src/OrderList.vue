<script setup lang="ts">
import { nextTick, ref, useId } from "vue";
import { Icon } from "@campusos/icons";
const props = defineProps<{ title: string; modelValue: string[]; labels: Record<string,string> }>();
const emit = defineEmits<{ "update:modelValue": [items: string[]] }>();
const source = ref("");
const over = ref("");
const announcement = ref("");
const container = ref<HTMLElement>();
const hint = useId();
function end() { source.value = over.value = ""; }
async function move(item: string, index: number, keyboard = false) {
  end();
  const from = props.modelValue.indexOf(item);
  if (from < 0 || from === index || index < 0 || index >= props.modelValue.length) return;
  const order = [...props.modelValue];
  order.splice(from,1);
  order.splice(index,0,item);
  emit("update:modelValue", order);
  announcement.value = props.labels[item] + "已移动到第 " + (index + 1) + " 位";
  if (keyboard) {
    await nextTick();
    const row = container.value?.children[index];
    const controls = row?.querySelectorAll("button");
    const preferred = controls?.[from > index ? 0 : 1];
    (preferred?.disabled ? row?.querySelector("button:enabled") as HTMLButtonElement : preferred)?.focus();
  }
}
function start(event: DragEvent, item: string) {
  if (!event.dataTransfer) return;
  event.dataTransfer.effectAllowed = "move";
  event.dataTransfer.setData("text/plain",item);
  source.value = item;
}
</script>
<template>
  <fieldset class="ordering">
    <legend>{{ title }}</legend>
    <small :id="hint">拖动或用上下移动按钮调整顺序。</small>
    <ol ref="container" :aria-describedby="hint">
      <li v-for="(item,index) in modelValue" :key="item" :class="{ over: over===item }" draggable="true"
        @dragstart="start($event,item)" @dragover.prevent="over=source ? item : ''" @dragend="end" @drop.prevent="move(source,index)">
        <Icon name="grip" :size="17" />{{ labels[item] }}
        <button type="button" :aria-label="'上移' + labels[item]" :disabled="!index" @click="move(item,index-1,true)"><Icon class="up" name="down" :size="18" /></button>
        <button type="button" :aria-label="'下移' + labels[item]" :disabled="index===modelValue.length-1" @click="move(item,index+1,true)"><Icon name="down" :size="18" /></button>
      </li>
    </ol>
    <span class="sr-only" role="status">{{ announcement }}</span>
  </fieldset>
</template>
<style scoped>
.ordering { min-width: 0; border: 0; padding: 0; margin: 0 }
legend { padding: 0; font-weight: 650 }
small { margin: .35rem 0; display: block; color: var(--muted) }
ol { list-style: none; margin: 0; padding: 0; display: grid; gap: .38rem }
li { display: flex; gap: .3rem; align-items: center; color: var(--ink); font-size: .9rem; background: var(--canvas); border-radius: var(--control-radius); padding: .25rem .35rem; cursor: grab }
li.over { box-shadow: inset 0 0 0 2px var(--brand) }
button { display: grid; place-items: center; border-radius: var(--control-radius); border: 1px solid var(--line); width: 40px; min-height: 40px; background: var(--paper); color: var(--brand); cursor: pointer; padding: 0 }
button:disabled { cursor: default; opacity: .45 }
button:first-of-type { margin-left: auto }
.up { transform: rotate(180deg) }
</style>
