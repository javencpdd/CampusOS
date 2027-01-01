<script setup lang="ts">
import { Workspace } from "@campusos/ui-admin";
import { Icon } from "@campusos/icons";
import { choices } from "@campusos/theme-schema";
import type { Layout } from "@campusos/layout-engine";
defineProps<{ layout: Layout; page?: string }>();
const groups: Record<string, string> = choices.admin.regions;
const entries: Record<string, string[]> = {
  community: ["版块管理","举报审核"], resources: ["原件与容量","学期校历","官方资料","受管模型"],
  system: ["角色授权","站点外观","外部连接","扩展管理","运维总览","数据架构"],
};
</script>
<template>
  <div class="masthead"><strong>CampusOS · 管理台</strong><span>管理员　 退出登录</span></div>
  <Workspace class="sample" :variant="layout.variant">
    <template #directory>
      <div class="identity"><Icon name="shield" :size="17" />实例所有者</div>
      <div class="menu">
        <div v-for="group in layout.regions" :key="group" class="group">
          <strong>{{ groups[group] }}</strong>
          <span v-for="title in entries[group]" :key="title" :class="{ current: page==='review' ? title==='举报审核' : title==='版块管理' }">{{ title }}</span>
        </div>
      </div>
    </template>
    <div class="heading"><b>{{ page==='review' ? "举报审核" : "版块管理" }}</b><span>{{ page==='review' ? "刷新" : "新建版块" }}</span></div>
    <div v-if="page==='review'" class="risk">审核前请核对举报理由和原文，处理结果将记录在案。</div>
    <div class="sheet">
      <div class="filters"><b>全部 4</b><span>已启用 3</span><span>已停用 1</span></div>
      <div v-for="(board,i) in ['校园生活','学习交流','兴趣社团','校园集市']" :key="board" class="row">
        <Icon name="grid" :size="20" /><strong>{{ board }}</strong>
        <span>{{ page==='review' ? '待核对' : i===3 ? '已停用' : '已启用' }}</span><b>详情</b>
      </div>
    </div>
  </Workspace>
</template>
<style scoped>
.masthead, .row, .filters, .heading, .identity { display: flex; align-items: center; gap: 1em; flex-wrap: wrap }
.masthead { justify-content: space-between; color: white; background: var(--navy); padding: 1.2em max(1.2em, calc((100% - var(--content)) / 2)) }
.sample { width: min(var(--content),100% - 4em); margin: var(--gutter) auto }
.identity { gap: .5em; font-weight: 700; border-bottom: 1px solid var(--line); padding: .5em }
.group { display: grid; font-size: .94em; margin-block: 1em }
.group strong { color: var(--muted); font-size: .88em }
.group > * { padding: .55em .75em }
.current, .filters b { background: var(--pale); color: var(--brand); border-radius: var(--control-radius); font-weight: 650 }
:is([data-workspace=top],[data-workspace=stack],[data-workspace=drawer]) .menu { display: flex; overflow: hidden; white-space: nowrap }
:is([data-workspace=top],[data-workspace=stack],[data-workspace=drawer]) .group { display: contents }
:is([data-workspace=top],[data-workspace=stack],[data-workspace=drawer]) .group strong { display: none }
.heading { justify-content: space-between; margin-bottom: 1em }
.heading b { font-size: 1.7em }
.heading span { color: var(--on-brand); background: var(--brand); padding: .55em 1em; font-weight: 600; border-radius: var(--button-radius) }
.sheet { border-radius: var(--panel-radius); overflow: hidden; border: 1px solid var(--line); background: var(--paper); box-shadow: var(--shadow) }
.row, .filters { padding: var(--row-pad) 1.2em; border-top: 1px solid var(--line) }
.row strong { flex: 1 }
.row b, .filters b { padding: .38em .8em; border: 1px solid var(--line); border-radius: var(--button-radius) }
.row span { color: var(--muted); font-size: .9em }
[data-records=zebra] .row:nth-child(odd) { background: var(--canvas) }
[data-records=cards] .row { margin: .7em; background: var(--canvas); border: 1px solid var(--line); border-radius: var(--control-radius) }
.risk { background: var(--warn-wash); color: var(--warn); padding: 1em; margin-bottom: 1em; border-radius: var(--control-radius) }
@container sample (max-width: 700px) {
  .sample { width: calc(100% - 1.5em) }
  .masthead { font-size: .9em }
  .row, .filters { padding-inline: .72em; gap: .6em }
}
</style>
