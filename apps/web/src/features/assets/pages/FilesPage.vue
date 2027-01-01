<script setup lang="ts">
import { PageCrumb } from "@campusos/ui-web/shell";
import FileLibrary from "../components/FileLibrary.vue";
defineProps<{ generation: number }>();
defineEmits<{ expired: [generation: number] }>();
</script>

<template>
  <div class="files">
    <PageCrumb current="个人中心"><RouterLink to="/">校园社区</RouterLink></PageCrumb>
    <h1>我的文件</h1>
    <p>上传的原件默认仅自己可见。用于文章后，读者可通过获准的文章引用下载。</p>
    <FileLibrary @expired="$emit('expired', generation)" />
  </div>
</template>

<style scoped>
.files { max-width: 900px; margin-inline: auto }
nav, p { color: var(--muted); font-size: .94rem }
h1 { margin: 19px 0 8px }
p { margin-bottom: 24px }
</style>
