<script setup lang="ts">
import { BrandMark, FeedCard, FeedList, HomeGrid, HomeHero } from "@campusos/ui-web";
import { Icon } from "@campusos/icons";
import { navigation, type Pack } from "@campusos/theme-schema";
import type { Layout } from "@campusos/layout-engine";
defineProps<{ layout: Layout; pack?: Pack; page?: string; brand?: string }>();
const threads = [
  ["校园生活", "周末校园旧书交换会", "同学们可以带上闲置书籍，在图书馆前的长廊互换。记得在书里放一张写给下一位读者的卡片。", "post"],
  ["学习交流", "夜观星空，第一次参加天文社", "操场的灯熄灭后，我们在北边的天空中找到了北斗七星。", "article"],
  ["兴趣社团", "招募春日摄影伙伴", "想一起记录校园四季，欢迎来参加。", "mutualaid"],
  ["校园生活", "沿着湖边走一圈", "从钟楼出发，傍晚的小径特别安静。", "post"],
] as const;
</script>
<template>
  <div class="masthead">
    <strong><BrandMark :logo="pack?.logo" />{{ brand || "CampusOS" }}</strong>
    <div v-if="layout.device!=='mobile'" class="links"><span v-for="key in layout.navigation" :key="key">{{ navigation[key] }}</span></div>
    <span><Icon name="user" /> 林同学</span>
  </div>
  <div class="body">
    <div v-if="page==='reading'" class="post sheet">
      <span class="pill">校园生活</span><h2>周末校园旧书交换会</h2>
      <p class="byline">林同学 · 10 月 12 日</p>
      <p>图书馆前的长廊是许多人每天经过的地方。这个周末，我们想在那里和你交换一本好书。</p>
      <h3>写给下一位读者</h3>
      <p>书里夹着一张卡片，写下你最喜欢的一句话，或是一段读书时的心情。翻开书，就能认识另一个喜欢阅读的同学。</p>
      <p>请带来你愿意分享的书，在周六下午两点到四点间来到图书馆。雨天活动移至一楼大厅。</p>
      <span class="cta">写回复</span>
    </div>
    <template v-else>
      <HomeHero heading="校园社区" :scene="layout.hero" :artwork="pack?.artwork" :compact="layout.variant==='forum'" description="发现校园新鲜事，和同学交流想法。" preview>
        <span class="cta"><Icon name="pen" :size="17" />发布帖子</span>
      </HomeHero>
      <HomeGrid :layout="layout">
        <template #boards>
          <div class="sheet boards"><b>版块</b><span class="pill">全部版块</span><span># 校园生活</span><span># 学习交流</span><span># 兴趣社团</span></div>
          <div class="sheet select">全部版块</div>
        </template>
        <template #shortcuts>
          <div class="sheet"><b>快捷入口</b>
            <div class="tools">
              <span v-for="title in ['创作文章','查看课表','文件管理','装扮主页']" :key="title"><Icon name="right" :size="16" />{{ title }}</span>
            </div>
          </div>
        </template>
        <template #feed>
          <div class="sheet">
            <div class="tabs"><b>最新发布</b>我的帖子</div>
            <div class="types"><span class="pill">全部</span>帖子　文章　互助　二手</div>
            <FeedList :variant="layout.list">
              <FeedCard v-for="([board,title,excerpt,kind],index) in threads" :key="title"
                :board="board" :excerpt="excerpt" :index="index" :kind="kind" date="10 月 12 日" :variant="layout.list">{{ title }}</FeedCard>
            </FeedList>
          </div>
        </template>
      </HomeGrid>
    </template>
    <div v-if="layout.variant==='dock'" class="dock"><span v-for="key in layout.navigation" :key="key">{{ navigation[key] }}</span></div>
  </div>
</template>
<style scoped>
.masthead, .links, .masthead strong, .masthead span, .cta, .tabs, .tools span, .dock { display: flex; align-items: center; gap: .65em }
.masthead, .dock { justify-content: space-between; padding: 1em max(1.2em, calc((100% - var(--content)) / 2)); background: var(--paper); border-bottom: 1px solid var(--line) }
.masthead strong { font-size: 1.2em; color: var(--brand); max-width: 30% }
.links { gap: 2em }
.body { width: min(var(--content), 100% - 4em); margin: auto; padding: 2.5em 0 }
.sheet { border: 1px solid var(--line); box-shadow: var(--shadow); border-radius: var(--panel-radius); background: var(--paper); padding: 1.1em }
.boards { display: var(--board-mode); gap: 1em; align-items: center; flex-wrap: wrap }
.select { display: var(--select-mode); padding-block: .55em }
.tools { display: grid; gap: 1.25em; margin-top: 1em; font-size: .91em }
.tools svg { color: var(--brand) }
.pill { padding: .45em .75em; background: var(--pale); color: var(--brand); border-radius: var(--control-radius); font-weight: 660 }
.cta { padding: .65em 1.05em; font-weight: 650; border-radius: var(--button-radius); background: var(--brand); color: var(--on-brand); width: fit-content }
.tabs { gap: 2em; color: var(--muted); border-bottom: 1px solid var(--line); padding-bottom: 1em }
.tabs b { color: var(--brand) }
.types { padding: 1em 0 .4em; color: var(--muted); font-size: .91em }
.types span { margin-right: 1em }
.post { max-width: var(--reading); margin: auto; padding: 2em; line-height: 1.95 }
.post h2 { margin-top: 1em; font-size: 1.8em }
.post p { margin-block: 1em }
.byline { color: var(--muted) }
@container (min-width: 330px) { .tools { grid-template-columns: repeat(4,1fr) } }
@container sample (max-width: 700px) {
  .masthead { padding: .85em }
  .masthead strong { max-width: 60%; font-size: 1em }
  .body { width: calc(100% - 1.5em); padding-block: 1em }
  .post { padding: 1.25em }
}
</style>
