<template>
  <div class="config-history">
    <el-card>
      <template #header>
        <div class="card-header">
          <div>
            <el-button @click="handleBack" :icon="ArrowLeft">返回</el-button>
            <span style="margin-left: 16px">配置历史</span>
          </div>
          <el-button @click="handleRefresh" :loading="loading">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </template>

      <el-descriptions :column="2" border style="margin-bottom: 20px">
        <el-descriptions-item label="设备ID">{{ deviceId }}</el-descriptions-item>
        <el-descriptions-item label="历史记录数">{{ historyList.length }}</el-descriptions-item>
      </el-descriptions>

      <el-table
        :data="historyList"
        v-loading="loading"
        style="width: 100%"
      >
        <el-table-column prop="name" label="文件名" min-width="300" />
        <el-table-column prop="size" label="文件大小" width="120">
          <template #default="{ row }">
            {{ formatFileSize(row.size) }}
          </template>
        </el-table-column>
        <el-table-column prop="modified_at" label="备份时间" width="180">
          <template #default="{ row }">
            {{ formatDateTime(row.modified_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" @click="handleView(row)">
              查看
            </el-button>
            <el-button size="small" type="success" @click="handleRestore(row)">
              恢复
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-empty v-if="!loading && historyList.length === 0" description="暂无历史记录" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowLeft, Refresh } from '@element-plus/icons-vue'
import { getConfigHistory } from '@/api/config'
import { formatFileSize, formatDateTime } from '@/utils/format'
import { useAppStore } from '@/stores/app'

const route = useRoute()
const router = useRouter()
const appStore = useAppStore()

const deviceId = ref(route.params.deviceId as string)
const loading = ref(false)
const historyList = ref<any[]>([])

// 加载历史记录
const loadHistory = async () => {
  loading.value = true
  try {
    const res = await getConfigHistory(deviceId.value)
    historyList.value = res.history || []
  } catch (error: any) {
    ElMessage.error(error.message || '加载历史记录失败')
  } finally {
    loading.value = false
  }
}

// 刷新
const handleRefresh = () => {
  loadHistory()
}

// 返回
const handleBack = () => {
  router.back()
}

// 查看历史配置
const handleView = (row: any) => {
  ElMessage.info('查看历史配置功能开发中')
}

// 恢复配置
const handleRestore = async (row: any) => {
  try {
    await ElMessageBox.confirm(
      `确定要恢复到此配置版本吗？\n${row.name}`,
      '确认恢复',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    ElMessage.info('恢复配置功能开发中')
  } catch (error) {
    // 用户取消
  }
}

onMounted(() => {
  appStore.setPageTitle('配置历史')
  loadHistory()
})
</script>

<style scoped lang="scss">
.config-history {
  padding: 20px;

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
}
</style>
