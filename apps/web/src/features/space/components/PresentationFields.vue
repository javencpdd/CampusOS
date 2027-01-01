<script setup lang="ts">
import { computed } from "vue";
import { OrderList } from "@campusos/ui";
import { choices, surfaces, type Pack, type Theme } from "@campusos/theme-schema";
import { resetLook, tones } from "../model/presentation";
import type { Presentation } from "../model/profile";

const props = defineProps<{ templates: Theme[]; pack?: Pack; loading?: boolean }>();
const model = defineModel<Presentation>({ required: true });
const names = choices["personal-space"].regions;
const order = computed(() => model.value.order?.length ? model.value.order : props.pack?.layout.regions || Object.keys(names));
const unavailable = computed(() => model.value.templateId && !props.templates.some(t => t.id===model.value.templateId));
function update(delta: Presentation) { model.value = { ...model.value, ...delta }; }
function input(e: Event) { return (e.target as HTMLInputElement).value; }
function toggle(name: string) {
  const hidden = new Set(model.value.hidden);
  if (hidden.has(name)) hidden.delete(name);
  else hidden.add(name);
  update({ hidden: Array.from(hidden) });
}
</script>
<template>
  <div class="settings">
    <div class="title">
      <h2>空间样式</h2>
      <button type="button" class="secondary" @click="model=resetLook(model)">重置装扮</button>
    </div>
    <p>只影响你的个人主页。重置保留文字、隐藏设置和全站偏好。</p>
    <div class="field">
      <label>空间风格
        <select :value="model.templateId || ''" @change="update({templateId:input($event)})">
          <option value="">跟随空间默认</option>
          <option v-if="unavailable" :value="model.templateId" disabled>原空间风格不可用</option>
          <option v-for="item in templates" :key="item.id" :value="item.id">{{ item.name }}</option>
        </select>
      </label>
      <small v-if="loading" role="status">正在加载风格…</small>
      <small v-else-if="unavailable || model.templateId && pack?.id!==templates.find(t => t.id===model.templateId)?.slug">此风格暂不可用，预览已回退。仍可保留原选择。</small>
    </div>
    <div class="pair">
      <label>主页封面
        <select :value="model.cover || ''" @change="update({cover:input($event)})">
          <option value="">跟随风格</option>
          <option v-for="(label,key) in surfaces.hero" :key="key" :value="key">{{ label }}</option>
        </select>
      </label>
      <label>卡片版式
        <select :value="model.card || ''" @change="update({card:input($event)})">
          <option value="">跟随风格</option>
          <option v-for="(label,key) in surfaces.profile" :key="key" :value="key">{{ label }}</option>
        </select>
      </label>
    </div>
    <div class="tone-options" role="group" aria-label="空间主色">
      <button type="button" class="secondary" :aria-pressed="!model.accent" @click="update({accent:''})">跟随配色</button>
      <button v-for="([title,color,night],key) in tones" :key="key" type="button" :aria-label="'选用' + title" :title="title"
        :aria-pressed="model.accent===key" @click="update({accent:key})">
        <span :style="{ background: 'linear-gradient(135deg,' + color + ' 50%,' + night + ' 50%)' }" />
      </button>
    </div>
    <div class="field">
      <label>主页留言<textarea :value="model.note" rows="2" placeholder="给来访同学留一句话" @input="update({note:input($event)})" /></label>
      <small>{{ Array.from(model.note?.trim() || '').length }} / 160</small>
      <label>兴趣爱好<input :value="model.interests" placeholder="例如，摄影、阅读、篮球" @input="update({interests:input($event)})" /></label>
      <small>{{ Array.from(model.interests?.trim() || '').length }} / 100</small>
    </div>
    <div class="visibility" role="group" aria-label="展示区域">
      <strong>展示区域</strong>
      <label v-for="(title,key) in names" :key="key">
        <input type="checkbox" :checked="!model.hidden?.includes(key)" @change="toggle(key)" />展示{{ title }}
      </label>
    </div>
    <p>未勾选的文字只有你能在设置中读取。</p>
    <OrderList title="展示顺序" :labels="names" :model-value="order" @update:model-value="update({order:$event})" />
    <button v-if="model.order?.length" type="button" class="secondary" @click="update({order:undefined})">恢复风格顺序</button>
  </div>
</template>
<style scoped>
.settings { margin-top: 1.3rem; min-width: 0 }
.title, .tone-options, .visibility, .visibility label { display: flex; align-items: center; gap: .6rem; flex-wrap: wrap }
.title { justify-content: space-between }
h2 { font-size: 1.2rem }
p, small { color: var(--muted); font-size: .87rem }
p { margin: .55rem 0 .9rem }
small { justify-self: end }
.pair { display: grid; grid-template-columns: repeat(auto-fit,minmax(min(100%,8rem),1fr)); gap: .75rem; margin: 1rem 0 }
label { display: grid; gap: .42rem; font-weight: 600; font-size: .9rem }
label > * { font-weight: 400 }
button { font-size: .86rem; min-height: 42px; padding: .55rem .75rem }
.tone-options { gap: .4rem }
.tone-options button { display: grid; place-items: center; background-color: var(--paper); border-radius: var(--control-radius) }
.tone-options button:not(.secondary) { width: 42px; padding: 4px }
.tone-options span { display: block; width: 30px; height: 30px; border-radius: 50% }
button[aria-pressed=true] { box-shadow: inset 0 0 0 2px var(--brand); background-color: var(--pale) }
.visibility { font-size: .88rem; margin-top: .65rem }
.visibility label { gap: .26rem; min-height: 42px }
input[type=checkbox] { width: 18px; min-height: 18px; margin: 0 }
textarea { resize: vertical }
fieldset + button { margin-top: .75rem }
</style>
