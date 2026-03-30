<template>
  <div class="sidebar" :class="{ collapsed: appStore.sidebarCollapsed }">
    <div class="logo">
      <span v-if="!appStore.sidebarCollapsed">设备升级管理</span>
      <span v-else>升级</span>
    </div>
    <el-menu
      :default-active="activeMenu"
      :collapse="appStore.sidebarCollapsed"
      :collapse-transition="false"
      router
    >
      <el-menu-item index="/dashboard">
        <el-icon><DataAnalysis /></el-icon>
        <template #title>仪表盘</template>
      </el-menu-item>

      <el-sub-menu index="/device">
        <template #title>
          <el-icon><Monitor /></el-icon>
          <span>设备管理</span>
        </template>
        <el-menu-item index="/device/list">设备列表</el-menu-item>
        <el-menu-item index="/device/group">设备分组</el-menu-item>
      </el-sub-menu>

      <el-sub-menu index="/version">
        <template #title>
          <el-icon><Box /></el-icon>
          <span>版本管理</span>
        </template>
        <el-menu-item index="/version/list">版本列表</el-menu-item>
        <el-menu-item index="/version/upload">版本上传</el-menu-item>
        <el-menu-item index="/version/history">升级历史</el-menu-item>
      </el-sub-menu>

      <el-sub-menu index="/config">
        <template #title>
          <el-icon><Setting /></el-icon>
          <span>配置管理</span>
        </template>
        <el-menu-item index="/config/list">配置列表</el-menu-item>
      </el-sub-menu>

      <el-sub-menu index="/upload">
        <template #title>
          <el-icon><Document /></el-icon>
          <span>文件管理</span>
        </template>
        <el-menu-item index="/upload/logs">日志文件</el-menu-item>
        <el-menu-item index="/upload/database">数据库文件</el-menu-item>
      </el-sub-menu>

      <el-sub-menu index="/command">
        <template #title>
          <el-icon><Operation /></el-icon>
          <span>命令管理</span>
        </template>
        <el-menu-item index="/command/queue">命令队列</el-menu-item>
        <el-menu-item index="/command/history">执行历史</el-menu-item>
      </el-sub-menu>
    </el-menu>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { DataAnalysis, Monitor, Box, Setting, Document, Operation } from '@element-plus/icons-vue'
import { useAppStore } from '@/stores/app'

const route = useRoute()
const appStore = useAppStore()

const activeMenu = computed(() => route.path)
</script>

<style scoped lang="scss">
.sidebar {
  width: 200px;
  background: #304156;
  transition: width 0.3s;
  overflow: hidden;

  &.collapsed {
    width: 64px;
  }

  .logo {
    height: 60px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #fff;
    font-size: 18px;
    font-weight: bold;
    border-bottom: 1px solid rgba(255, 255, 255, 0.1);
  }

  :deep(.el-menu) {
    border-right: none;
    background-color: #304156;

    .el-menu-item,
    .el-sub-menu__title {
      color: #bfcbd9;

      &:hover {
        background-color: #263445 !important;
        color: #fff;
      }

      &.is-active {
        background-color: #409eff !important;
        color: #fff;
      }
    }

    .el-sub-menu {
      .el-menu-item {
        background-color: #1f2d3d;

        &:hover {
          background-color: #001528 !important;
        }

        &.is-active {
          background-color: #409eff !important;
        }
      }
    }
  }
}
</style>
