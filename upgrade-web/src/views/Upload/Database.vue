<template>
  <div class="upload-database">
    <el-card>
      <template #header>
        <span>数据库文件</span>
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
  appStore.setPageTitle('数据库文件')
})
</script>

<style scoped lang="scss">
.upload-database {
  padding: 20px;
}
</style>
