<template>
  <div class="version-list">
    <el-card>
      <template #header>
        <span>版本列表</span>
      </template>
      <el-empty description="功能开发中..." />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()

onMounted(() => {
  appStore.setPageTitle('版本列表')
})
</script>

<style scoped lang="scss">
.version-list {
  padding: 20px;
}
</style>
