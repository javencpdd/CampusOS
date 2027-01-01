<script setup lang="ts">
import { computed, onScopeDispose, ref, watch } from "vue";
import type { SpaceProfileResult } from "@campusos/api-client/web";
import { useDisplay, useRequest } from "@campusos/ui";
import { ProfileSheet } from "@campusos/ui-web/profile";
import { ThemeScope } from "@campusos/theme-engine";
import { useAppearance } from "../../appearance";
import type { Pack } from "@campusos/theme-schema";
import { useClient } from "../../../shared/api";
import { palette } from "../model/presentation";

const props = defineProps<{ profile: SpaceProfileResult; own?: boolean; pack?: Pack }>();
const emit = defineEmits<{ expired: []; stale: [] }>();
const api = useClient();
const { layout: view } = useAppearance();
const display = useDisplay();
const mode = computed(() => {
  const preset = props.pack?.tokens.mode;
  if (display.preferred.value === "default" && preset === "system") return display.systemDark.value ? "dark" : "light";
  if (display.preferred.value === "default" && (preset === "light" || preset === "dark")) return preset;
  return display.mode.value;
});
const src = ref("");
const { run, error, cancel } = useRequest(() => emit("expired"), () => emit("stale"));
function clear() {
  cancel();
  if (src.value) URL.revokeObjectURL(src.value);
  src.value = "";
}
// Editing text, changing order and picking a design never re-read an avatar.
watch([() => props.profile.id, () => props.profile.revision, () => props.profile.hasAvatar], ([id, revision, visible]) => {
  clear();
  if (!visible) return;
  void run(signal => api.spaceAvatar({ id }, { revision: String(revision) }, { signal }),
    data => { src.value = URL.createObjectURL(new Blob([data], { type: "image/png" })); });
}, { immediate: true });
onScopeDispose(clear);
</script>
<template>
  <section :aria-label="own ? '当前个人资料' : '成员资料'">
    <ThemeScope v-slot="{ layout, pack: valid }" class="scope" target="personal-space" :pack="pack" :mode="mode"
      :device="view.device" :style="palette(profile.presentation.accent)">
      <ProfileSheet class="sheet" :preview="own" :layout="layout" :artwork="valid?.artwork" :name="profile.displayName"
        :avatar="src" :bio="profile.bio" :display="profile.presentation">
        <template #identity><p v-if="error" role="alert" class="notice">头像暂时不可用</p></template>
        <template v-if="$slots.default" #default><slot /></template>
      </ProfileSheet>
    </ThemeScope>
  </section>
</template>
<style scoped>
section { min-width: 0 }
.scope { container-type: inline-size; border-radius: var(--panel-radius); background-color: var(--canvas) }
.scope[data-pack] { padding: clamp(.6em,2vw,1.6em) }
.sheet { width: min(100%,var(--content) * .75); margin: auto }
</style>
