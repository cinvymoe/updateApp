<template>
  <div class="device-group">
    <el-card>
      <template #header>
        <span>设备分组</span>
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
  appStore.setPageTitle('设备分组')
})
</script>

<style scoped lang="scss">
.device-group {
  padding: 20px;
}
</style>
