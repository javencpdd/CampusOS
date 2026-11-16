<template>
  <section class="backup-page" aria-labelledby="backup-title">
    <div class="backup-heading"><div><h2 id="backup-title">数据库备份</h2><p>手动或定时更新本地备份，保留当前与上一份成功版本。</p></div><el-button :disabled="busy" @click="refresh">刷新状态</el-button></div>
    <el-alert v-if="failure" :title="failure" type="error" :closable="false" role="alert" />
    <el-alert v-if="!canRead" title="当前管理员没有数据库备份查看权限。" type="warning" :closable="false" />
    <p v-else-if="!snapshot" role="status">正在读取备份状态…</p>
    <template v-else>
      <el-alert v-if="!snapshot.available" title="备份服务未就绪：请检查服务器备份目录的持久化挂载、写权限及 PostgreSQL 客户端主版本。" type="warning" :closable="false" />
      <el-alert v-if="snapshot.schedule_paused" title="定时备份已暂停：审批管理员的权限或实例恢复状态发生变化，请核对后重新保存策略。" type="warning" :closable="false" />
      <el-card header="覆盖备份策略">
        <form @submit.prevent="save">
          <fieldset :disabled="!canManage || !snapshot.available || busy || snapshot.status.running">
            <label>执行方式<select v-model="draft.mode" aria-label="执行方式"><option value="manual">仅手动</option><option value="interval">按间隔定时</option><option value="daily">每天定时</option></select></label>
            <label v-if="draft.mode === 'interval'">间隔（分钟）<input v-model.number="draft.interval_minutes" aria-label="间隔分钟" type="number" min="60" max="10080" required /><small>60 分钟至 7 天；上次任务开始后计算下一次。</small></label>
            <template v-if="draft.mode === 'daily'"><label>每天执行时间<input v-model="draft.daily_at" aria-label="每天执行时间" type="time" required /></label><label>时区<input v-model="draft.timezone" aria-label="备份时区" maxlength="80" required placeholder="Asia/Shanghai" /><small>使用 IANA 时区，例如 Asia/Shanghai 或 UTC。</small></label></template>
            <div class="backup-actions"><el-button native-type="submit" type="primary" :loading="busy" :disabled="!canManage || !snapshot.available || busy || snapshot.status.running">保存策略</el-button><el-button :disabled="!canManage || !snapshot.available || busy || snapshot.status.running || dirty" @click="run">立即覆盖备份</el-button><el-button :disabled="busy" @click="reloadPolicy">重载已保存策略</el-button><span v-if="dirty">先保存策略，再执行备份；重载会丢弃当前草稿。</span></div>
          </fieldset>
        </form>
        <p class="backup-note">默认仅手动。新备份完成格式与 SHA-256 校验后原子替换当前文件，上一份成功文件保留。定时任务由系统按已审批策略执行，管理员账号或相关权限变化后需要重新审批。</p>
      </el-card>
      <el-card header="运行状态">
        <dl class="backup-status"><dt>当前状态</dt><dd role="status">{{ snapshot.status.running ? '正在备份，请稍候…' : statusText }}</dd><dt>最近尝试</dt><dd>{{ when(snapshot.status.last_attempt) }}</dd><dt>最近成功</dt><dd>{{ when(snapshot.status.last_success) }}</dd><dt>下次执行</dt><dd>{{ snapshot.schedule_paused ? '暂停，等待重新审批' : when(snapshot.status.next_run, '仅手动 / 尚未安排') }}</dd></dl>
        <div class="backup-archives"><article v-for="item in archives" :key="item.slot"><h3>{{ item.label }}</h3><template v-if="item.manifest"><p>{{ when(item.manifest.created_at) }} · {{ size(item.manifest.dump_bytes) }}</p><el-button :disabled="!canExport || busy || item.manifest.dump_bytes > browserLimit" @click="download(item.slot, item.manifest)">下载备份</el-button><p v-if="item.manifest.dump_bytes > browserLimit" class="backup-note">大于 256 MiB，请由运维直接复制服务器备份文件。</p></template><p v-else>尚无成功备份</p></article></div>
      </el-card>
      <el-card header="保存位置与恢复范围"><p>标准部署保存到宿主机 <code>backups/database/dev/</code>（开发）或 <code>backups/database/deploy/</code>（正式）。当前文件为 <code>database-backup.tar</code>，上一份为 <code>database-backup.previous.tar</code>；自定义目录由部署管理员设置。</p><p>备份包含 PostgreSQL 的表结构和全部表数据，不包含附件、插件磁盘文件、部署配置或加密主密钥。这些内容仍需通过整站备份及独立密钥保管恢复。数据库备份不是整站一致性快照。</p><p>覆盖的是备份文件。恢复数据需运维停写，使用离线工具恢复到空数据库，再完成授权复核；定时任务不会导入或覆盖正在使用的数据库。</p><p><a :href="recoveryURL" target="_blank" rel="noopener">查看备份与离线恢复说明</a></p></el-card>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from "vue";
import { ElMessage } from "element-plus";
import { useAdminStore } from "@/modules/identity/store";
import { resolveCompanionUrl } from "@/shared/runtime/companionUrl";
import { databaseBackupApi, type BackupManifest, type BackupPolicy, type DatabaseBackupSnapshot } from "../database-backup";

const admin = useAdminStore();
const recoveryURL = `${resolveCompanionUrl(import.meta.env.VITE_DOCS_URL, 3002)}/operations/recovery`;
const canRead = computed(() => admin.profile?.permission_codes.includes("platform.database_backup.read") === true);
const canManage = computed(() => admin.profile?.permission_codes.includes("platform.database_backup.manage") === true);
const canExport = computed(() => admin.profile?.permission_codes.includes("platform.database_backup.export") === true);
const snapshot = ref<DatabaseBackupSnapshot | null>(null), failure = ref(""), busy = ref(false);
const draft = reactive<BackupPolicy>({ revision: "initial", mode: "manual", interval_minutes: 1440, daily_at: "02:00", timezone: "Asia/Shanghai" });
const dirty = computed(() => snapshot.value !== null && JSON.stringify(draft) !== JSON.stringify(snapshot.value.policy));
const browserLimit = 256 * 1024 * 1024;
let disposed = false, poll: ReturnType<typeof setTimeout> | undefined, reading = false;
const archives = computed(() => [ { slot: "latest" as const, label: "当前备份", manifest: snapshot.value?.latest }, { slot: "previous" as const, label: "上一份成功备份", manifest: snapshot.value?.previous } ]);
const statusText = computed(() => ({ backup_failed: "本次备份失败；请检查服务器，上一份成功备份保留", approval_required: "审批已失效，请重新保存策略", authorization_changed: "执行期间权限或会话变化，备份未发布", interrupted: "上次任务中断，未自动重试", publication_unconfirmed: "文件已生成，完成状态未确认，请离线校验", start_failed: "任务启动失败，请检查审计和数据库服务" }[snapshot.value?.status.error_code || ""] || "空闲"));
function when(value?: string, empty = "暂无") { return value ? new Date(value).toLocaleString() : empty; }
function size(value: number) { return `${(value / 1024 / 1024).toFixed(2)} MiB`; }
function message(error: unknown) { return (error as { message?: string })?.message || "操作未确认，请刷新状态后检查。"; }
function accept(value: DatabaseBackupSnapshot, reset: boolean) { snapshot.value = value; if (reset) Object.assign(draft, value.policy); }
async function load(reset = false) {
  if (disposed || !canRead.value || reading) return;
  reading = true;
  try { const res = await databaseBackupApi.read(); if (!disposed) accept(res.data, reset || snapshot.value === null); }
  catch (error) { if (!disposed) failure.value = message(error); }
  finally { reading = false; }
}
async function refresh() { failure.value = ""; await load(false); }
async function reloadPolicy() { failure.value = ""; await load(true); }
async function save() {
  if (!canManage.value || busy.value || snapshot.value?.status.running || !snapshot.value?.available) return;
  busy.value = true; failure.value = "";
  try { const res = await databaseBackupApi.update({ ...draft }); if (!disposed) { accept(res.data, true); ElMessage.success("备份策略已保存"); } }
  catch (error) { if (!disposed) failure.value = message(error); }
  finally { busy.value = false; }
}
async function run() {
  if (!canManage.value || busy.value || dirty.value || snapshot.value?.status.running || !snapshot.value?.available) return;
  busy.value = true; failure.value = "";
  const key = Array.from(crypto.getRandomValues(new Uint8Array(16)), b => b.toString(16).padStart(2, "0")).join("");
  try { const res = await databaseBackupApi.run(snapshot.value.policy.revision, key); if (!disposed) accept(res.data, false); }
  catch (error) { if (!disposed) { failure.value = message(error); await load(false); } }
  finally { busy.value = false; }
}
async function download(slot: "latest" | "previous", manifest: BackupManifest) {
  if (!canExport.value || busy.value || manifest.dump_bytes > browserLimit) return;
  busy.value = true; failure.value = "";
  try {
    const blob = await databaseBackupApi.download(slot, manifest.job_id) as unknown as Blob;
    if (disposed) return;
    const url = URL.createObjectURL(blob), link = document.createElement("a");
    link.href = url; link.download = slot === "latest" ? "database-backup.tar" : "database-backup.previous.tar";
    document.body.appendChild(link); link.click(); link.remove(); setTimeout(() => URL.revokeObjectURL(url), 1000);
  } catch (error) { if (!disposed) failure.value = message(error); }
  finally { busy.value = false; }
}
async function repeat() { await load(false); if (!disposed) poll = setTimeout(repeat, snapshot.value?.status.running ? 2000 : 15000); }
onMounted(repeat);
onBeforeUnmount(() => { disposed = true; if (poll) clearTimeout(poll); });
</script>

<style scoped>
.backup-page { display: grid; gap: 20px; max-width: 1100px; }
.backup-heading { display: flex; justify-content: space-between; align-items: center; gap: 16px; }
h2 { margin: 0; } h3 { font-size: 16px; }
.backup-heading p,.backup-note,small { color: var(--el-text-color-secondary); font-size: 13px; line-height: 1.7; }
fieldset { border: 0; padding: 0; margin: 0; display: grid; gap: 16px; }
label { display: grid; gap: 8px; max-width: 420px; }
input,select { box-sizing: border-box; min-height: 36px; padding: 6px 10px; border: 1px solid var(--el-border-color); border-radius: 4px; color: var(--el-text-color-primary); background: var(--el-bg-color); font: inherit; }
.backup-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; }
.backup-actions .el-button + .el-button { margin-left: 0; }
.backup-status { display: grid; grid-template-columns: 110px 1fr; gap: 12px; } dd { margin: 0; }
.backup-archives { display: grid; grid-template-columns: repeat(auto-fit,minmax(230px,1fr)); gap: 16px; }
.backup-archives article { padding: 16px; background: var(--el-fill-color-light); border-radius: 6px; }
p { line-height: 1.7; overflow-wrap: anywhere; } code { overflow-wrap: anywhere; }
@media(max-width:600px) { .backup-heading { align-items: flex-start; } .backup-status { grid-template-columns: 1fr; gap: 8px; } dd { margin-bottom: 8px; } }
</style>
