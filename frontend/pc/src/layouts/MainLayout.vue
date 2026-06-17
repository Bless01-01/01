<script setup lang="ts">
import { computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { useAppStore } from '@/stores/index'
import { Menu as IconMenu, User, Setting } from '@element-plus/icons-vue'

const router = useRouter()
const route = useRoute()
const user = useUserStore()
const app = useAppStore()

user.restore()

const menuItems = [
  { path: '/dashboard', label: '首页', icon: IconMenu },
]

const activeMenu = computed(() => route.path)

function handleMenuSelect(index: string) {
  router.push(index)
}

function handleLogout() {
  user.logout()
  router.push({ name: 'Login' })
}
</script>

<template>
  <el-container class="layout-container">
    <!-- 侧边栏 -->
    <el-aside :width="app.sidebarCollapsed ? '64px' : '220px'" class="layout-aside">
      <div class="logo" :class="{ collapsed: app.sidebarCollapsed }">
        <span v-if="!app.sidebarCollapsed">乐龄旅居 · 管理端</span>
        <span v-else>乐</span>
      </div>
      <el-menu
        :default-active="activeMenu"
        :collapse="app.sidebarCollapsed"
        :collapse-transition="false"
        background-color="#001529"
        text-color="#ffffffaa"
        active-text-color="#fff"
        @select="handleMenuSelect"
      >
        <el-menu-item v-for="item in menuItems" :key="item.path" :index="item.path">
          <el-icon><component :is="item.icon" /></el-icon>
          <template #title>{{ item.label }}</template>
        </el-menu-item>
      </el-menu>
    </el-aside>

    <el-container>
      <!-- 顶部栏 -->
      <el-header class="layout-header">
        <div class="header-left">
          <el-icon class="collapse-btn" @click="app.toggleSidebar" :size="20">
            <component :is="app.sidebarCollapsed ? 'Expand' : 'Fold'" />
          </el-icon>
        </div>
        <div class="header-right">
          <el-dropdown trigger="click" @command="handleLogout">
            <span class="user-info">
              <el-icon><User /></el-icon>
              {{ user.userInfo?.name || '用户' }}
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">
                  <el-icon><Setting /></el-icon>个人设置
                </el-dropdown-item>
                <el-dropdown-item command="logout" divided>
                  <el-icon><User /></el-icon>退出登录
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>

      <!-- 内容区 -->
      <el-main class="layout-main">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<style scoped lang="scss">
.layout-container {
  height: 100vh;

  .layout-aside {
    background-color: #001529;
    overflow-y: auto;
    transition: width 0.3s;

    .logo {
      height: 60px;
      display: flex;
      align-items: center;
      justify-content: center;
      color: #fff;
      font-size: 18px;
      font-weight: 600;
      white-space: nowrap;
      overflow: hidden;

      &.collapsed {
        font-size: 22px;
      }
    }
  }

  .layout-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    background: #fff;
    border-bottom: 1px solid #e8e8e8;
    padding: 0 20px;

    .header-left {
      .collapse-btn {
        cursor: pointer;
        color: #333;
        &:hover {
          color: #409eff;
        }
      }
    }

    .header-right {
      .user-info {
        cursor: pointer;
        display: flex;
        align-items: center;
        gap: 6px;
        color: #333;
        font-size: 14px;
      }
    }
  }

  .layout-main {
    background: #f0f2f5;
    padding: 20px;
    overflow-y: auto;
  }
}
</style>
