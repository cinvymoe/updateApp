<template>
  <div class="command-queue">
    <el-card>
      <template #header>
        <span>命令队列</span>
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
  appStore.setPageTitle('命令队列')
})
</script>

<style scoped lang="scss">
.command-queue {
  padding: 20px;
}
</style>
