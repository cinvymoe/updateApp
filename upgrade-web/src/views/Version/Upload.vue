<template>
  <div class="version-upload">
    <el-card>
      <template #header>
        <span>版本上传</span>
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
  appStore.setPageTitle('版本上传')
})
</script>

<style scoped lang="scss">
.version-upload {
  padding: 20px;
}
</style>
