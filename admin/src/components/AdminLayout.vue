<template>
  <div class="admin-layout" :data-layout-mode="layoutMode">
    <el-container style="height: 100vh">
      <div
        v-if="isMobile && mobileNavOpen"
        class="nav-scrim"
        @click="mobileNavOpen = false"
      />
      <el-aside
        :width="asideWidth"
        class="admin-aside"
        :class="{ 'is-open': mobileNavOpen, 'is-collapsed': menuCollapsed }"
      >
        <div class="admin-logo">
          <el-icon aria-hidden="true"><Tools /></el-icon>
          <strong v-if="!menuCollapsed">管理后台</strong>
        </div>
        <el-menu
          :default-active="activeMenu"
          :default-openeds="['identity', 'content', 'extensions', 'operations']"
          :collapse="menuCollapsed"
          :collapse-transition="false"
          router
          background-color="#304156"
          text-color="#bfcbd9"
          active-text-color="#409eff"
          @select="closeMobileNav"
        >
          <el-menu-item index="/">
            <el-icon><DataAnalysis /></el-icon>
            <span>仪表盘</span>
          </el-menu-item>
          <el-sub-menu index="identity">
            <template #title
              ><el-icon><User /></el-icon><span>用户与权限</span></template
            >
            <el-menu-item index="/users">用户管理</el-menu-item>
            <el-menu-item v-if="adminStore.isAdmin" index="/moderators"
              >版主管理</el-menu-item
            >
            <el-menu-item v-if="adminStore.isAdmin" index="/permissions"
              >角色与权限</el-menu-item
            >
            <el-menu-item v-if="adminStore.isAdmin" index="/admin-admission"
              >管理员准入</el-menu-item
            >
            <el-menu-item v-if="adminStore.isAdmin" index="/mfa-policy"
              >管理员 MFA 策略</el-menu-item
            >
            <el-menu-item v-if="adminStore.isAdmin" index="/account-recovery"
              >账号恢复</el-menu-item
            >
            <el-menu-item v-if="adminStore.isAdmin" index="/challenge-policy"
              >验证码策略</el-menu-item
            >
            <el-menu-item v-if="adminStore.isAdmin" index="/academic-terms"
              >学期治理</el-menu-item
            >
          </el-sub-menu>
          <el-sub-menu index="content">
            <template #title
              ><el-icon><Document /></el-icon><span>内容治理</span></template
            >
            <el-menu-item index="/threads">帖子治理</el-menu-item>
            <el-menu-item index="/reviews">内容审核</el-menu-item>
            <el-menu-item index="/categories">版块管理</el-menu-item>
            <el-menu-item
              v-if="
                adminStore.profile?.permission_codes.includes(
                  'knowledge.collection.read',
                )
              "
              index="/knowledge"
              >知识来源管理</el-menu-item
            >
          </el-sub-menu>
          <el-sub-menu index="extensions">
            <template #title
              ><el-icon><Connection /></el-icon
              ><span>扩展与集成</span></template
            >
            <el-menu-item index="/extensions">扩展总览</el-menu-item>
            <el-menu-item index="/features">内置功能</el-menu-item>
            <el-menu-item index="/appearance">外观与风格包</el-menu-item>
            <el-menu-item index="/plugins">外部插件运行管理</el-menu-item>
            <el-menu-item index="/plugin-config">插件系统配置</el-menu-item>
            <el-menu-item index="/plugin-center">用户目录与授权</el-menu-item>
            <el-menu-item index="/integrations">集成中心</el-menu-item>
          </el-sub-menu>
          <el-sub-menu index="operations">
            <template #title
              ><el-icon><SetUp /></el-icon><span>系统与运维</span></template
            >
            <el-menu-item index="/architecture">数据架构</el-menu-item>
            <el-menu-item index="/events">事件日志</el-menu-item>
            <el-menu-item index="/platform-logs">平台日志</el-menu-item>
            <el-menu-item v-if="adminStore.profile?.permission_codes.includes('platform.runtime_config.read')" index="/runtime-config">运行配置</el-menu-item>
            <el-menu-item v-if="adminStore.profile?.permission_codes.includes('platform.database_backup.read')" index="/database-backups">数据库备份</el-menu-item>
            <el-menu-item v-if="adminStore.isAdmin" index="/reliability"
              >可靠任务</el-menu-item
            >
            <el-menu-item v-if="adminStore.isAdmin" index="/asset-governance"
              >附件治理</el-menu-item
            >
            <el-menu-item index="/docs">相关资料</el-menu-item>
          </el-sub-menu>
        </el-menu>
      </el-aside>
      <el-container>
        <el-header class="admin-header">
          <div class="header-left">
            <el-button
              v-if="isMobile"
              text
              aria-label="打开导航"
              @click="mobileNavOpen = !mobileNavOpen"
            >
              <el-icon><Menu /></el-icon>
            </el-button>
            <el-tooltip
              v-else
              :content="menuCollapsed ? '展开侧边栏' : '收起侧边栏'"
              placement="bottom"
            >
              <el-button
                text
                circle
                :aria-label="menuCollapsed ? '展开侧边栏' : '收起侧边栏'"
                @click="toggleDesktopSidebar"
              >
                <el-icon
                  ><Expand v-if="menuCollapsed" /><Fold v-else
                /></el-icon>
              </el-button>
            </el-tooltip>
            <span v-if="isMobile" class="mobile-page-title">{{
              currentPageTitle || "管理后台"
            }}</span>
            <el-breadcrumb v-else separator="/">
              <el-breadcrumb-item :to="{ path: '/' }"
                >管理后台</el-breadcrumb-item
              >
              <el-breadcrumb-item v-if="currentPageTitle">{{
                currentPageTitle
              }}</el-breadcrumb-item>
            </el-breadcrumb>
          </div>
          <div class="header-right">
            <span class="user-info">
              <el-icon><UserFilled /></el-icon>
              <span class="user-name">{{
                adminStore.user?.display_name || adminStore.user?.username || "管理员"
              }}</span>
            </span>
            <el-button text @click="router.push('/account/security')">修改密码</el-button>
            <el-button
              v-if="adminStore.profile?.mfa_required !== false"
              text
              @click="mfaStepUpOpen = true"
              >管理员认证</el-button
            >
            <el-button v-else text @click="router.push('/mfa-policy')"
              >MFA 已关闭</el-button
            >
            <el-button text @click="handleLogout">
              <el-icon><SwitchButton /></el-icon>
              退出
            </el-button>
          </div>
        </el-header>
        <el-main class="admin-main">
          <el-alert
            v-if="
              adminStore.profile &&
              adminStore.profile.mfa_required !== false &&
              !adminStore.profile.mfa_enrolled
            "
            type="info"
            :closable="false"
            title="管理员MFA已开启：可先配置认证器；修改运行配置也可使用管理员密码验证。"
          >
            <el-button text @click="mfaStepUpOpen = true"
              >查看配置引导</el-button
            >
          </el-alert>
          <router-view />
        </el-main>
      </el-container>
    </el-container>
    <AdminSelfMFA v-model="mfaStepUpOpen" />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ElMessage } from "element-plus";
import { useAdminStore } from "@/modules/identity/store";
import AdminSelfMFA from "./AdminSelfMFA.vue";
import { useLayoutCapability } from "@/shared/layout/useLayoutCapability";
import {
  DataAnalysis,
  User,
  UserFilled,
  Document,
  Connection,
  Expand,
  Fold,
  SetUp,
  Menu,
  SwitchButton,
  Tools,
} from "@element-plus/icons-vue";

const route = useRoute();
const router = useRouter();
const adminStore = useAdminStore();
const { mode: layoutMode, isCompact } = useLayoutCapability();
const isMobile = computed(() => isCompact.value);
const mobileNavOpen = ref(false);
const desktopNavCollapsed = ref(false);
const menuCollapsed = computed(
  () => !isMobile.value && desktopNavCollapsed.value,
);
const asideWidth = computed(() =>
  isMobile.value ? "220px" : menuCollapsed.value ? "64px" : "220px",
);
const mfaStepUpOpen = ref(false);
const closeMobileNav = () => {
  if (isMobile.value) mobileNavOpen.value = false;
};
watch(isMobile, (mobile) => {
  if (!mobile) mobileNavOpen.value = false;
});

const toggleDesktopSidebar = () => {
  desktopNavCollapsed.value = !desktopNavCollapsed.value;
  window.localStorage.setItem(
    "campusos.admin.sidebar-collapsed",
    String(desktopNavCollapsed.value),
  );
};

const activeMenu = computed(() => route.path);

const currentPageTitle = computed(() => {
  if (route.meta?.title) return route.meta.title as string;
  const titles: Record<string, string> = {
    "/": "仪表盘",
    "/users": "用户管理",
    "/moderators": "版主管理",
    "/permissions": "角色与权限",
    "/admin-admission": "管理员准入",
    "/mfa-policy": "管理员 MFA 策略",
    "/account/security": "修改管理员密码",
    "/account-recovery": "账号恢复",
    "/challenge-policy": "验证码策略",
    "/academic-terms": "学期治理",
    "/threads": "帖子治理",
    "/categories": "版块管理",
    "/docs": "相关资料",
    "/architecture": "数据架构",
    "/extensions": "扩展与集成",
    "/plugins": "外部插件运行管理",
    "/plugin-config": "插件系统配置",
    "/plugin-center": "用户目录与授权",
    "/features": "内置功能",
    "/appearance": "外观与风格包",
    "/integrations": "集成中心",
    "/reviews": "帖子审核",
    "/events": "事件日志",
    "/platform-logs": "平台日志",
    "/runtime-config": "运行配置",
    "/database-backups": "数据库备份",
    "/reliability": "可靠任务",
    "/asset-governance": "附件治理",
  };
  return titles[route.path] || "";
});

const handleLogout = async () => {
  try {
    await adminStore.logout();
  } catch (error: any) {
    ElMessage.warning(
      error?.msg || error?.message || "服务器退出未完成，本地会话已清除",
    );
  } finally {
    await router.push("/login");
  }
};
const openMFAStepUp = async () => {
  // A deployment restart can re-enable MFA while this tab still has old facts.
  if (adminStore.profile?.mfa_required === false) {
    try {
      if (!(await adminStore.restore())) return;
    } catch {
      ElMessage.warning("管理员认证配置已变化，请刷新页面后重试");
      return;
    }
  }
  if (adminStore.profile?.mfa_required !== false) mfaStepUpOpen.value = true;
};

onMounted(() => {
  desktopNavCollapsed.value =
    window.localStorage.getItem("campusos.admin.sidebar-collapsed") === "true";
  window.addEventListener("campusos:admin-mfa-step-up-required", openMFAStepUp);
});
onBeforeUnmount(() =>
  window.removeEventListener(
    "campusos:admin-mfa-step-up-required",
    openMFAStepUp,
  ),
);
</script>

<style scoped>
.admin-aside {
  background-color: #304156;
  overflow-y: auto;
  transition:
    width 160ms ease,
    transform 160ms ease;
}

.nav-scrim {
  display: none;
}

.admin-aside::-webkit-scrollbar {
  width: 0;
}

.admin-logo {
  min-height: 60px;
  padding: 0 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  color: #fff;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
}

.admin-logo strong {
  font-size: 18px;
  white-space: nowrap;
}

.admin-logo .el-icon {
  flex: 0 0 auto;
  font-size: 20px;
}

.admin-aside :deep(.el-menu) {
  border-right: 0;
}

.admin-aside.is-collapsed .admin-logo {
  padding: 0;
}

.admin-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid #ebeef5;
  background: #fff;
  box-shadow: 0 1px 4px rgba(0, 21, 41, 0.08);
}

.header-left {
  display: flex;
  align-items: center;
  min-width: 0;
  gap: 6px;
}

.mobile-page-title {
  overflow: hidden;
  color: #303133;
  font-size: 14px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 4px;
  color: #606266;
  font-size: 14px;
}

.user-info .el-icon {
  flex: none;
}

.admin-main {
  background: #f5f7fa;
  min-height: calc(100vh - 60px);
  padding: 20px;
}
@media (max-width: 800px) {
  .admin-aside {
    position: fixed;
    inset: 0 auto 0 0;
    z-index: 1002;
    height: 100vh;
    transform: translateX(-100%);
    transition: transform 160ms ease;
    box-shadow: 3px 0 14px rgba(0, 21, 41, 0.2);
  }
  .admin-aside.is-open {
    transform: translateX(0);
  }
  .nav-scrim {
    display: block;
    position: fixed;
    inset: 0;
    z-index: 1001;
    background: rgba(20, 30, 44, 0.36);
  }
  .admin-header {
    padding: 0 12px;
    gap: 4px;
  }
  .admin-main {
    padding: 12px;
  }
  .header-right {
    min-width: 0;
    gap: 4px;
  }
  .header-left > .el-button,
  .header-right > .el-button {
    flex: none;
    margin-inline-start: 0;
    padding-inline: 6px;
  }
  .user-info {
    min-width: 0;
    max-width: 130px;
  }
  .user-name {
    min-width: 0;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
}
@media (max-width: 360px) {
  .user-info {
    max-width: 104px;
  }
  .mobile-page-title {
    max-width: 82px;
  }
}
@media (max-height: 540px) and (max-width: 1000px) {
  .admin-aside {
    position: fixed;
    inset: 0 auto 0 0;
    z-index: 1002;
    height: 100vh;
    transform: translateX(-100%);
    transition: transform 160ms ease;
    box-shadow: 3px 0 14px rgba(0, 21, 41, 0.2);
  }
  .admin-aside.is-open {
    transform: translateX(0);
  }
  .nav-scrim {
    display: block;
    position: fixed;
    inset: 0;
    z-index: 1001;
    background: rgba(20, 30, 44, 0.36);
  }
  .admin-header {
    padding: 0 12px;
  }
  .admin-main {
    padding: 12px;
  }
}
</style>
