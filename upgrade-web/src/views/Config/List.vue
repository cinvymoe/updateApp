<template>
  <div class="config-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>配置管理</span>
          <el-button type="primary" @click="handleRefresh" :loading="loading">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </template>

      <!-- 设备选择 -->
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
          <el-button type="warning" @click="handleFetchAllConfigs" :loading="fetchingConfigs">
            <el-icon><Download /></el-icon>
            获取配置
          </el-button>
        </el-form-item>
      </el-form>

      <el-empty v-if="!selectedDeviceId" description="请选择设备查看配置" />
    </el-card>

    <!-- 配置读取历史 -->
    <el-card v-if="selectedDeviceId" style="margin-top: 16px">
      <template #header>
        <div class="card-header">
          <span>配置读取历史</span>
          <el-button @click="loadConfigUploadHistory" :loading="historyLoading" size="small">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </template>

      <el-empty v-if="!historyLoading && configHistory.length === 0" description="暂无配置读取历史" />

      <el-collapse v-else v-model="expandedHistory" accordion>
        <el-collapse-item
          v-for="entry in configHistory"
          :key="entry.timestamp"
          :name="entry.timestamp"
        >
          <template #title>
            <div class="history-title">
              <el-icon><Clock /></el-icon>
              <span style="margin-left: 8px">{{ formatTimestamp(entry.timestamp) }}</span>
              <el-tag size="small" style="margin-left: 12px">{{ entry.files.length }} 个文件</el-tag>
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

          <el-table :data="entry.files" size="small" style="width: 100%">
            <el-table-column prop="name" label="文件名" />
            <el-table-column prop="size" label="大小" width="100">
              <template #default="{ row }">{{ formatFileSize(row.size) }}</template>
            </el-table-column>
            <el-table-column prop="modified_at" label="上传时间" width="180">
              <template #default="{ row }">{{ formatDateTime(row.modified_at) }}</template>
            </el-table-column>
            <el-table-column label="操作" width="200" fixed="right">
              <template #default="{ row }">
                <el-button size="small" @click="handleViewHistory(entry.timestamp, row.name)">
                  <el-icon><View /></el-icon>
                  查看
                </el-button>
                <el-button size="small" type="primary" @click="handleEditHistory(entry.timestamp, row.name)">
                  <el-icon><Edit /></el-icon>
                  编辑下发
                </el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-collapse-item>
      </el-collapse>
    </el-card>

    <!-- 历史配置编辑对话框 -->
    <el-dialog
      v-model="historyDialogVisible"
      :title="historyDialogTitle"
      width="800px"
      :close-on-click-modal="false"
    >
      <div v-loading="historyContentLoading">
        <el-input
          v-model="historyContent"
          type="textarea"
          :rows="20"
          :readonly="historyDialogReadonly"
          placeholder="配置内容（TOML格式）"
          style="font-family: 'Courier New', monospace; font-size: 13px"
        />
      </div>
      <template #footer>
        <el-button @click="historyDialogVisible = false">关闭</el-button>
        <el-button
          v-if="!historyDialogReadonly"
          type="primary"
          @click="handleSaveAndDeployHistory"
          :loading="deployingHistory"
        >
          保存并下发
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Clock, Delete } from '@element-plus/icons-vue'
import { listDevices } from '@/api/device'
import {
  requestUploadConfigs,
  getConfigUploadHistory,
  getUploadedConfigContent,
  saveDeviceConfig,
  downloadConfigToDevice,
  deleteConfigUploadHistory
} from '@/api/config'
import { formatFileSize, formatDateTime } from '@/utils/format'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()

const loading = ref(false)
const devices = ref<any[]>([])
const selectedDeviceId = ref('')

// 获取配置
const fetchingConfigs = ref(false)

// 历史记录
const historyLoading = ref(false)
const configHistory = ref<any[]>([])
const expandedHistory = ref('')

// 历史编辑对话框
const historyDialogVisible = ref(false)
const historyDialogTitle = ref('')
const historyDialogReadonly = ref(false)
const historyContentLoading = ref(false)
const historyContent = ref('')
const deployingHistory = ref(false)
const currentHistoryFilename = ref('')

// 加载设备列表
const loadDevices = async () => {
  try {
    const res = await listDevices()
    devices.value = res.devices || []
  } catch (error: any) {
    ElMessage.error(error.message || '加载设备列表失败')
  }
}

// 加载配置上传历史
const loadConfigUploadHistory = async () => {
  if (!selectedDeviceId.value) return

  historyLoading.value = true
  try {
    const res = await getConfigUploadHistory(selectedDeviceId.value)
    configHistory.value = res.history || []
  } catch (error: any) {
    ElMessage.error(error.message || '加载配置历史失败')
  } finally {
    historyLoading.value = false
  }
}

// 设备切换
const handleDeviceChange = () => {
  loadConfigUploadHistory()
}

// 刷新
const handleRefresh = () => {
  loadConfigUploadHistory()
}

// 获取配置（通知设备上传所有配置文件）
const handleFetchAllConfigs = async () => {
  try {
    await ElMessageBox.confirm(
      '将向设备发送命令，设备会在下次心跳时上传所有配置文件。',
      '获取配置',
      { confirmButtonText: '确定', cancelButtonText: '取消', type: 'info' }
    )
    fetchingConfigs.value = true
    const res = await requestUploadConfigs(selectedDeviceId.value)
    ElMessage.success(res.message || '获取配置命令已发送，请等待设备上传')
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '发送命令失败')
    }
  } finally {
    fetchingConfigs.value = false
  }
}

// 格式化时间戳目录名（如 2026-04-01-133040 -> 2026-04-01 13:30:40）
const formatTimestamp = (ts: string) => {
  const m = ts.match(/^(\d{4})-(\d{2})-(\d{2})-(\d{2})(\d{2})(\d{2})$/)
  if (m) return `${m[1]}-${m[2]}-${m[3]} ${m[4]}:${m[5]}:${m[6]}`
  return ts
}

// 查看历史配置
const handleViewHistory = async (timestamp: string, filename: string) => {
  historyDialogTitle.value = `查看配置 - ${filename} (${formatTimestamp(timestamp)})`
  historyDialogReadonly.value = true
  historyDialogVisible.value = true
  historyContentLoading.value = true
  currentHistoryFilename.value = filename
  try {
    const res = await getUploadedConfigContent(selectedDeviceId.value, timestamp, filename)
    historyContent.value = res.content || ''
  } catch (error: any) {
    ElMessage.error(error.message || '读取配置失败')
    historyDialogVisible.value = false
  } finally {
    historyContentLoading.value = false
  }
}

// 编辑历史配置并下发
const handleEditHistory = async (timestamp: string, filename: string) => {
  historyDialogTitle.value = `编辑并下发 - ${filename} (${formatTimestamp(timestamp)})`
  historyDialogReadonly.value = false
  historyDialogVisible.value = true
  historyContentLoading.value = true
  currentHistoryFilename.value = filename
  try {
    const res = await getUploadedConfigContent(selectedDeviceId.value, timestamp, filename)
    historyContent.value = res.content || ''
  } catch (error: any) {
    ElMessage.error(error.message || '读取配置失败')
    historyDialogVisible.value = false
  } finally {
    historyContentLoading.value = false
  }
}

// 保存并下发历史配置
const handleSaveAndDeployHistory = async () => {
  if (!historyContent.value.trim()) {
    ElMessage.warning('配置内容不能为空')
    return
  }

  // 从文件名推断配置类型
  const configType = currentHistoryFilename.value.replace('.toml', '') as 'app_config' | 'client_config'

  try {
    await ElMessageBox.confirm(
      '将保存配置并下发到设备，确认操作？',
      '确认下发',
      { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' }
    )

    deployingHistory.value = true
    await saveDeviceConfig(selectedDeviceId.value, historyContent.value, configType)
    const res = await downloadConfigToDevice(selectedDeviceId.value, configType)
    ElMessage.success(res.message || '配置已保存并下发')
    historyDialogVisible.value = false
    loadConfigUploadHistory()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '操作失败')
    }
  } finally {
    deployingHistory.value = false
  }
}

// 删除历史配置
const handleDeleteHistory = async (timestamp: string) => {
  try {
    await ElMessageBox.confirm(`确定删除 ${formatTimestamp(timestamp)} 的所有配置文件吗？`, '删除确认', {
      confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning'
    })
    await deleteConfigUploadHistory(selectedDeviceId.value, timestamp)
    ElMessage.success('删除成功')
    loadConfigUploadHistory()
  } catch (e: any) {
    if (e !== 'cancel') ElMessage.error(e.message || '删除失败')
  }
}

onMounted(() => {
  appStore.setPageTitle('配置管理')
  loadDevices()
})
</script>

<style scoped lang="scss">
.config-list {
  padding: 20px;

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .filter-form {
    margin-bottom: 20px;
  }

  .history-title {
    display: flex;
    align-items: center;
    font-size: 14px;
  }
}
</style>
