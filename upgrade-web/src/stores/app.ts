import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useAppStore = defineStore('app', () => {
  const sidebarCollapsed = ref(false)
  const pageTitle = ref('仪表盘')

  /**
   * 切换侧边栏折叠状态
   */
  function toggleSidebar() {
    sidebarCollapsed.value = !sidebarCollapsed.value
  }

  /**
   * 设置页面标题
   */
  function setPageTitle(title: string) {
    pageTitle.value = title
    document.title = `${title} - 设备升级管理系统`
  }

  return {
    sidebarCollapsed,
    pageTitle,
    toggleSidebar,
    setPageTitle
  }
})
