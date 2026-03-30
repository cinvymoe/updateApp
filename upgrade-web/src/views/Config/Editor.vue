<template>
  <div class="config-editor">
    <el-card>
      <template #header>
        <span>配置编辑</span>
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
  appStore.setPageTitle('配置编辑')
})
</script>

<style scoped lang="scss">
.config-editor {
  padding: 20px;
}
</style>
