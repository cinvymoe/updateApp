<template>
  <div class="config-history">
    <el-card>
      <template #header>
        <span>配置历史</span>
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
  appStore.setPageTitle('配置历史')
})
</script>

<style scoped lang="scss">
.config-history {
  padding: 20px;
}
</style>
