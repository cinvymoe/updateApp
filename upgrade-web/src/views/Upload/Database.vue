<template>
  <div class="upload-database">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>数据库文件</span>
          <el-button @click="handleRefresh" :loading="loading" :disabled="!selectedDeviceId">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </template>

      <el-form :inline="true" class="filter-form">
        <el-form-item label="选择设备">
          <el-select
            v-model="selectedDeviceId"
            placeholder="请选择设备"
            filterable
            @change="handleDeviceChange"
            style="width: 300px"
          >
            <el-option
              v-for="device in devices"
              :key="device.device_id"
              :label="`${device.device_name} (${device.device_id})`"
              :value="device.device_id"
            />
          </el-select>
        </el-form-item>
        <el-form-item v-if="selectedDeviceId">
          <el-button type="warning" @click="handleRequestDb" :loading="requesting">
            <el-icon><Upload /></el-icon>
            获取数据库
          </el-button>
        </el-form-item>
      </el-form>

      <template v-if="selectedDeviceId">
        <el-empty v-if="!loading && history.length === 0" description="暂无数据库上传记录" />
        <el-collapse v-else v-model="expandedItem" accordion v-loading="loading">
          <el-collapse-item
            v-for="entry in history"
            :key="entry.timestamp"
            :name="entry.timestamp"
          >
            <template #title>
              <div class="history-title">
                <el-icon><Clock /></el-icon>
                <span style="margin-left: 8px">{{ formatTimestamp(entry.timestamp) }}</span>
                <el-tag size="small" style="margin-left: 12px">{{ (entry.files || []).length }} 个文件</el-tag>
                <el-button
                  size="small"
                  type="danger"
                  style="margin-left: 12px"
                  @click.stop="handleDeleteHistory(entry.timestamp)"
                >
                  <el-icon><Delete /></el-icon>
                  删除
                </el-button>
              </div>
            </template>
            <el-table :data="entry.files || []" size="small" style="width: 100%">
              <el-table-column prop="name" label="文件名" />
              <el-table-column prop="size" label="大小" width="120">
                <template #default="{ row }">{{ formatFileSize(row.size) }}</template>
              </el-table-column>
              <el-table-column prop="modified_at" label="上传时间" width="180">
                <template #default="{ row }">{{ formatDateTime(row.modified_at) }}</template>
              </el-table-column>
              <el-table-column label="操作" width="100" fixed="right">
                <template #default="{ row }">
                  <el-button size="small" type="primary" @click="handleDownload(entry.timestamp, row.name)">
                    <el-icon><Download /></el-icon>
                    下载
                  </el-button>
                </template>
              </el-table-column>
            </el-table>
          </el-collapse-item>
        </el-collapse>
      </template>
      <el-empty v-else description="请选择设备查看数据库" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Upload, Download, Clock, Delete } from '@element-plus/icons-vue'
import { listDevices } from '@/api/device'
import { getUploadHistory, getUploadFileDownloadUrl, requestUploadDatabase, deleteUploadHistory } from '@/api/upload'
import { formatFileSize, formatDateTime } from '@/utils/format'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()
const loading = ref(false)
const requesting = ref(false)
const devices = ref<any[]>([])
const selectedDeviceId = ref('')
const history = ref<any[]>([])
const expandedItem = ref('')

onMounted(() => {
  appStore.setPageTitle('数据库文件')
  loadDevices()
})

const loadDevices = async () => {
  try {
    const res = await listDevices()
    devices.value = res.devices || []
  } catch (e: any) {
    ElMessage.error(e.message || '加载设备列表失败')
  }
}

const loadHistory = async () => {
  if (!selectedDeviceId.value) return
  loading.value = true
  try {
    const res = await getUploadHistory(selectedDeviceId.value, 'database')
    history.value = res.history || []
    if (history.value.length > 0) expandedItem.value = history.value[0].timestamp
  } catch (e: any) {
    ElMessage.error(e.message || '加载数据库历史失败')
  } finally {
    loading.value = false
  }
}

const handleDeviceChange = () => loadHistory()
const handleRefresh = () => loadHistory()

const handleRequestDb = async () => {
  try {
    await ElMessageBox.confirm('将向设备发送命令，设备会在下次心跳时上传数据库文件。', '获取数据库', {
      confirmButtonText: '确定', cancelButtonText: '取消', type: 'info'
    })
    requesting.value = true
    await requestUploadDatabase(selectedDeviceId.value)
    ElMessage.success('获取数据库命令已发送，请等待设备上传')
  } catch (e: any) {
    if (e !== 'cancel') ElMessage.error(e.message || '发送命令失败')
  } finally {
    requesting.value = false
  }
}

const handleDownload = (timestamp: string, filename: string) => {
  const url = getUploadFileDownloadUrl(selectedDeviceId.value, 'database', timestamp, filename)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
}

const handleDeleteHistory = async (timestamp: string) => {
  try {
    await ElMessageBox.confirm(`确定删除 ${formatTimestamp(timestamp)} 的所有数据库文件吗？`, '删除确认', {
      confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning'
    })
    await deleteUploadHistory(selectedDeviceId.value, 'database', timestamp)
    ElMessage.success('删除成功')
    loadHistory()
  } catch (e: any) {
    if (e !== 'cancel') ElMessage.error(e.message || '删除失败')
  }
}

const formatTimestamp = (ts: string) => {
  const m = ts.match(/^(\d{4})-(\d{2})-(\d{2})-(\d{2})(\d{2})(\d{2})$/)
  if (m) return `${m[1]}-${m[2]}-${m[3]} ${m[4]}:${m[5]}:${m[6]}`
  return ts
}
</script>

<style scoped lang="scss">
.upload-database {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.filter-form {
  margin-bottom: 16px;
}
.history-title {
  display: flex;
  align-items: center;
}
</style>
