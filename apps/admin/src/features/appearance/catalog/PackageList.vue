<script setup lang="ts">
import { computed, ref } from "vue";
import { Icon } from "@campusos/icons";
import { targets, type Theme } from "@campusos/theme-schema";
import { current, targetLabel, targetOf, type Decision, type Site } from "../model/directory";

const props = defineProps<{ site: Site; removed: boolean; editable: boolean }>();
defineEmits<{ decide: [decision: Decision]; inspect: [item: Theme]; edit: [item: Theme]; copy: [item: Theme] }>();
const target = ref("");
const enabled = ref("");
const keyword = ref("");
const packages = computed(() => props.site.themes.filter(t => t.slug && !!t.removed === props.removed));
const items = computed(() => packages.value.filter(t => (!target.value || target.value === t.target) &&
  (!enabled.value || t.enabled === (enabled.value === "yes")) &&
  [t.slug, t.name, t.author].some(text => text?.toLowerCase().includes(keyword.value.toLowerCase().trim()))));
function selected(item: Theme) { return current(props.site, targetOf(item)) === item.id; }
</script>
<template>
  <section class="card" :aria-label="removed ? '已卸载的风格包' : '已安装的风格包'">
    <div class="toolbar">
      <strong>{{ removed ? '已卸载' : '风格包' }} · {{ items.length }}</strong>
      <select v-model="target" aria-label="筛选风格目标">
        <option value="">所有目标</option>
        <option v-for="(label,key) in targets" :key="key" :value="key">{{ label }}</option>
      </select>
      <select v-if="!removed" v-model="enabled" aria-label="风格包状态">
        <option value="">全部状态</option><option value="yes">已启用</option><option value="no">已停用</option>
      </select>
      <input v-model="keyword" type="search" placeholder="名称、标识或作者" aria-label="搜索风格包" />
    </div>
    <div v-if="!items.length" class="empty">
      <template v-if="packages.length">没有匹配的风格包。</template>
      <template v-else-if="removed">没有已卸载的风格包。</template>
      <template v-else>
        <Icon name="palette" :size="30" /><p>尚未安装风格包</p>
        <small>导入 v3 文件，预览通过后再发布。各端可单独设置默认风格。</small>
      </template>
    </div>
    <div v-for="item in items" :key="item.id" class="pack">
      <div class="identity">
        <span class="sample" :style="{ backgroundColor: item.accent }"><Icon :name="item.target==='admin' ? 'shield' : item.target==='web' ? 'home' : 'user'" :size="25" /></span>
        <div>
          <strong>{{ item.name }}</strong>
          <small>{{ targetLabel(item) }} · {{ item.slug }} · {{ item.version }} · {{ item.author }}</small>
        </div>
        <span v-if="!removed" class="tag" :class="{active:item.enabled}">{{ item.enabled ? "已启用" : "已停用" }}{{ selected(item) ? " · 默认" : "" }}</span>
      </div>
      <div class="actions">
        <button @click="$emit('inspect',item)">预览与历史</button>
        <template v-if="!removed">
          <button :disabled="!editable" @click="$emit('edit',item)">编辑风格</button>
          <button :disabled="!editable" @click="$emit('copy',item)">复制为新包</button>
          <button v-if="item.enabled && !selected(item)" class="primary" @click="$emit('decide',{action:'select',item,target:targetOf(item)})">设为默认</button>
          <button @click="$emit('decide',{action:item.enabled ? 'disable' : 'enable',item})">{{ item.enabled ? "停用风格包" : "启用风格包" }}</button>
          <button v-if="!selected(item)" @click="$emit('decide',{action:'remove',item})">卸载</button>
        </template>
        <button v-else @click="$emit('decide',{action:'restore',item})">恢复风格包</button>
      </div>
      <small v-if="selected(item)">如需卸载，请先切换或重置该目标的默认风格。</small>
    </div>
  </section>
</template>
<style scoped>
section { container: catalog / inline-size }
.empty, .pack { border-top: 1px solid var(--border) }
.empty { padding: 1.7rem var(--panel-pad) }
.pack { display: grid; gap: .85rem; padding: var(--row-pad) var(--panel-pad); overflow-wrap: anywhere }
.identity { display: flex; flex-wrap: wrap; gap: .75rem; align-items: center }
.identity div { flex: 1 1 10rem; min-width: 0 }
.sample { display: grid; place-items: center; width: 46px; height: 46px; color: white; border-radius: var(--control-radius) }
.actions { justify-content: flex-start; gap: .45rem }
.actions button { font-size: .87rem; padding-inline: .82rem; min-height: 40px }
@container catalog (min-width: 810px) {
  .pack { grid-template-columns: minmax(0,1fr) auto }
  .actions { max-width: 29rem; justify-content: flex-end }
  .pack > small { grid-column: 1/-1 }
}
</style>
