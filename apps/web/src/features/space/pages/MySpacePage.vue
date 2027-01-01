<script setup lang="ts">
import { PageCrumb } from "@campusos/ui-web/shell";
import { useRoute } from "vue-router";
import { computed, nextTick, onMounted, reactive, ref, shallowRef } from "vue";
import type { SpaceMyResult } from "@campusos/api-client/web";
import { commandFor } from "@campusos/http-client";
import { DialogPanel, useRequest } from "@campusos/ui";
import { useAppearance, usePublished } from "../../appearance";
import { FileLibrary, type LibraryFile } from "../../assets";
import { useClient } from "../../../shared/api";
import { useThemePreference } from "../index";
import { avatarCandidate, avatarHelp, prepare, saveProblem, type Edit } from "../model/profile";
import { changedLook, normalize, overLimit } from "../model/presentation";
import type { Presentation } from "../model/profile";
import PresentationFields from "../components/PresentationFields.vue";
import ProfileCard from "../components/ProfileCard.vue";

const props = defineProps<{ generation: number }>();
const emit = defineEmits<{ expired: [generation: number] }>();
const api = useClient();
const updatePreference = useThemePreference();
const { catalog, refresh, error: catalogError } = useAppearance();
const expire = () => emit("expired", props.generation);
const profile = shallowRef<SpaceMyResult>();
const draft = reactive<Edit>({ bio: "", themeId: "", members: false, picture: "keep" });
const presentation = ref<Presentation>({});
const visitor = ref(false);
const designing = ref(useRoute().query.view === "style");
const title = ref<HTMLElement>();
async function switchView() {
  visitor.value = !visitor.value;
  await nextTick();
  title.value?.focus();
  title.value?.scrollIntoView({ block: "start" });
}
const confirmReload = ref(false);
const templates = computed(() => catalog.value?.themes.filter(t => t.target === "personal-space" && t.enabled && !t.removed) || []);
const { pack, loading: pendingStyle } = usePublished(
  computed(() => profile.value ? catalog.value : undefined),
  computed(() => presentation.value.templateId || ""), "personal-space");
const preview = computed(() => profile.value && ({
  ...profile.value, presentation: presentation.value, bio: draft.bio.trim(),
  hasAvatar: draft.picture === "keep" && profile.value.hasAvatar,
}));
const picker = ref(false);
const hint = ref("");
const notice = ref("");
const read = useRequest(expire);
const write = useRequest(expire, () => {}, saveProblem);
const command = commandFor();
const busy = computed(() => read.loading.value || write.loading.value);
const length = computed(() => Array.from(draft.bio.trim()).length);
const changed = computed(() => {
  const p = profile.value;
  return p && (draft.bio.trim() !== p.bio || draft.themeId !== p.themeId || draft.members !== p.members || draft.picture !== "keep" || changedLook(p.presentation, presentation.value));
});
const missingTheme = computed(() => draft.themeId && !catalog.value?.themes.some(t => t.id === draft.themeId));
function reset(value: SpaceMyResult) {
  profile.value = value;
  presentation.value = normalize(value.presentation);
  draft.bio = value.bio;
  draft.members = value.members;
  draft.themeId = value.themeId;
  draft.picture = "keep";
  hint.value = "";
  picker.value = false;
  updatePreference(value.themeId);
}
function load(manual = false) {
  confirmReload.value = false;
  if (manual) { refresh(); notice.value = ""; write.cancel(); }
  profile.value = undefined;
  void read.run(signal => api.spaceMy({ signal }), reset);
}
function choose(item: LibraryFile) {
  if (!avatarCandidate(item)) {
    hint.value = avatarHelp;
    return;
  }
  draft.picture = item;
  hint.value = "";
  picker.value = false;
}
function save() {
  const p = profile.value;
  if (!p || busy.value || !changed.value || length.value > 300 || overLimit(presentation.value) || picker.value) return;
  const body = command(prepare(p, { ...draft, presentation: normalize(presentation.value) }));
  notice.value = "";
  void write.run(signal => api.spaceSave(body, { signal }), () => {
    notice.value = "已保存个人主页";
    load();
  });
}
onMounted(() => load());
</script>
<template>
  <div class="space">
    <PageCrumb current="个人中心"><RouterLink to="/">校园社区</RouterLink></PageCrumb>
    <header>
      <h1 ref="title" tabindex="-1">{{ visitor ? "访客预览" : "我的主页" }}</h1>
      <div class="actions">
        <button class="secondary" :disabled="busy || picker" @click="switchView">{{ visitor ? "返回设置" : "访客预览" }}</button>
        <button v-if="!visitor" class="secondary" :disabled="busy" @click="changed ? confirmReload=true : load(true)">刷新主页</button>
      </div>
    </header>
    <DialogPanel v-if="confirmReload" title="刷新主页" :busy="busy" @close="confirmReload=false">
      <p>刷新会丢弃还没有保存的主页修改。</p>
      <div class="actions"><button class="secondary" autofocus @click="confirmReload=false">继续编辑</button><button class="primary" @click="load(true)">确认刷新</button></div>
    </DialogPanel>
    <p v-if="notice" class="success" role="status">{{ notice }}</p>
    <p v-if="read.error.value" class="notice" role="alert">{{ read.error.value }}</p>
    <p v-if="read.loading.value" class="status" role="status">正在读取主页…</p>
    <p v-if="visitor" class="hint" role="status">{{ draft.members ? "成员打开链接时可见的内容，尚未保存的更改只在此预览。" : "当前设置仅自己可见。以下为开启分享后的效果，不会自动公开。" }}</p>
    <div v-if="profile && preview" class="layout" :class="{ visitor }">
      <div class="display">
        <ProfileCard own :profile="preview" :pack="pack" @expired="expire" @stale="hint='资料已变更，请刷新后核对。'">
          <template v-if="!visitor" #default>
            <div class="access">{{ profile.members ? "校园成员可见" : "仅自己可见" }}</div>
            <RouterLink v-if="profile.members" class="share" :to="'/people/' + profile.id">打开成员主页</RouterLink>
            <p v-if="profile.members" class="muted">复制成员主页的链接即可分享，访问者需登录。</p>
          </template>
        </ProfileCard>
        <p v-if="!visitor && changed" class="hint" role="status">预览中，修改尚未保存。{{ typeof draft.picture!=='string' ? "新头像保存后显示。" : "" }}</p>
      </div>
      <section v-show="!visitor" class="panel settings">
        <div class="views" role="group" aria-label="个人设置">
          <button type="button" :disabled="busy" :aria-pressed="!designing" @click="designing=false">基本资料</button>
          <button type="button" :disabled="busy || picker" :aria-pressed="designing" @click="designing=true">主页装扮</button>
        </div>
        <div v-show="!designing" class="field">
          <strong>头像</strong>
          <p class="muted">{{ avatarHelp }} 保存时裁剪为方形，只展示缩略图。</p>
          <p v-if="typeof draft.picture !== 'string'">已选择 {{ draft.picture.name }}</p>
          <p v-else-if="draft.picture === 'remove'">保存后移除头像</p>
          <div class="actions">
            <button class="secondary" :disabled="busy" :aria-expanded="picker" @click="picker=!picker; hint=''">{{ picker ? "收起文件库" : "选择头像" }}</button>
            <button v-if="draft.picture !== 'keep'" class="secondary" :disabled="busy" @click="draft.picture='keep'">撤销选择</button>
            <button v-else-if="profile.hasAvatar" class="secondary" :disabled="busy" @click="draft.picture='remove'; picker=false">移除头像</button>
          </div>
          <p v-if="hint" role="alert" class="notice">{{ hint }}</p>
          <FileLibrary v-if="picker" picker @expired="expire" @pick="choose" />
        </div>
        <form @submit.prevent="save">
          <div v-show="!designing" class="field">
            <label for="bio">个人简介</label>
            <textarea id="bio" v-model="draft.bio" :disabled="busy" rows="4" placeholder="说说你感兴趣的课程、社团或爱好"></textarea>
            <small :class="{ notice: length > 300 }">{{ length }} / 300</small>
          </div>
          <fieldset v-show="designing" :disabled="busy" class="look">
            <PresentationFields v-model="presentation" :templates="templates" :pack="pack" :loading="pendingStyle" />
          </fieldset>
          <div v-show="!designing" class="field">
            <label class="share-option"><input v-model="draft.members" type="checkbox" :disabled="busy" />向校园成员展示主页</label>
            <p class="muted">开启后，已登录的校园成员可通过链接看到昵称、头像和勾选展示的区域。文件库、文档和个人全站主题偏好保持私密。</p>
          </div>
          <div v-show="!designing" class="field">
            <label for="preference">个人主题</label>
            <select id="preference" v-model="draft.themeId" :disabled="busy">
              <option value="">跟随站点</option>
              <option v-if="missingTheme" :value="draft.themeId" disabled>原主题暂不可用</option>
              <option v-for="t in catalog?.themes.filter(t => !t.target || t.target === 'web')" :key="t.id" :value="t.id">{{ t.name }}</option>
            </select>
            <p v-if="missingTheme || catalogError" class="muted">已使用默认样式，原选择会保留。可刷新主页重新加载目录。</p>
          </div>
          <p v-if="designing && length > 300" class="notice" role="alert">基本资料的个人简介最多 300 字。</p>
          <p v-if="overLimit(presentation)" class="notice" role="alert">留言最多 160 字，兴趣最多 100 字。</p>
          <p v-if="write.error.value" class="notice" role="alert">{{ write.error.value }}</p>
          <div class="actions save">
            <button class="primary" :disabled="busy || !changed || length > 300 || overLimit(presentation) || picker">保存主页</button>
            <button v-if="designing" type="button" class="secondary" :disabled="busy" @click="switchView">查看效果</button>
            <button type="button" class="secondary" :disabled="busy || !changed" @click="reset(profile); write.cancel()">取消修改</button>
          </div>
        </form>
      </section>
    </div>
  </div>
</template>
<style scoped>
.space { max-width: 1180px; margin-inline: auto }
nav, .muted, small { font-size: .9rem; color: var(--muted) }
header, .actions, .share-option { display: flex; flex-wrap: wrap; align-items: center; gap: 10px }
header { margin: 18px 0 24px; justify-content: space-between }
.layout { display: grid; gap: 20px; grid-template-columns: minmax(0, 1.15fr) minmax(365px, 1fr); align-items: start }
.access { margin-block: 14px; color: var(--brand); background: var(--pale); border-radius: var(--control-radius); padding: 4px 10px; font-size: .9rem; display: table }
.share { font-weight: 650 }
.settings { padding: clamp(16px, 3vw, 30px); min-width: 0 }
.views { display: flex; gap: .3rem; background: var(--canvas); padding: .27rem; border-radius: var(--control-radius) }
.views button { flex: auto; border-radius: var(--control-radius); background: transparent; color: var(--muted); font-weight: 650; padding: .5rem .6rem; min-height: 44px }
.views button[aria-pressed=true] { background: var(--paper); color: var(--brand); box-shadow: var(--shadow) }
h1 { scroll-margin-top: 1rem }
.look { min-width: 0; margin: 0; padding: 0; border: 0 }
.layout.visitor { grid-template-columns: minmax(0,1fr) }
.display { min-width: 0 }
.hint { margin: .8rem 0; color: var(--muted); font-size: .9rem }
dialog .actions { margin-top: 1rem }
@media(min-width: 821px) and (min-height: 660px) {
  .layout:not(.visitor) .display { position: sticky; top: 1rem; max-height: calc(100dvh - 2rem); overflow-y: auto }
}
.field strong { font-size: .9rem }
textarea { resize: vertical }
small { justify-self: end }
.share-option input { width: 20px; height: 20px; min-height: 20px; accent-color: var(--brand) }
.save { margin-top: 22px }
.success { color: var(--brand); margin-bottom: 14px }
@media(max-width: 820px) { .layout { grid-template-columns: minmax(0,1fr) } }
</style>
