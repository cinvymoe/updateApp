<template>
  <div class="version-history">
    <el-card>
      <template #header>
        <span>升级历史</span>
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
  appStore.setPageTitle('升级历史')
})
</script>

<style scoped lang="scss">
.version-history {
  padding: 20px;
}
</style>
