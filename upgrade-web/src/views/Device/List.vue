<template>
  <div class="device-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>设备列表</span>
          <el-button type="primary" @click="handleRefresh">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </template>

      <div class="toolbar">
        <el-input
          v-model="searchText"
          placeholder="搜索设备ID或名称"
          style="width: 300px"
          clearable
          @input="handleSearch"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>

        <el-select v-model="statusFilter" placeholder="状态筛选" clearable style="width: 150px" @change="handleFilter">
          <el-option label="在线" value="online" />
          <el-option label="离线" value="offline" />
          <el-option label="升级中" value="upgrading" />
          <el-option label="异常" value="error" />
        </el-select>

        <div style="flex: 1"></div>

        <!-- 批量操作按钮 -->
        <el-dropdown v-if="selectedDevices.length > 0" @command="handleBatchCommand">
          <el-button type="primary">
            批量操作 ({{ selectedDevices.length }})
            <el-icon class="el-icon--right"><arrow-down /></el-icon>
          </el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="collect_logs">批量收集日志</el-dropdown-item>
              <el-dropdown-item command="db_upload">批量上传数据库</el-dropdown-item>
              <el-dropdown-item command="upload_configs">批量获取配置</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>

      <el-table 
        :data="filteredDevices" 
        v-loading="deviceStore.loading" 
        style="margin-top: 20px"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="device_id" label="设备ID" width="150" />
        <el-table-column prop="device_name" label="设备名称" min-width="150" />
        <el-table-column prop="product_id" label="产品ID" width="120" />
        <el-table-column prop="current_version" label="当前版本" width="120" />
        <el-table-column prop="current_partition" label="当前分区" width="100" align="center" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <span class="status-dot" :class="row.status"></span>
            <el-tag :type="getStatusType(row.status)" size="small">
              {{ getStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="IP地址" width="150">
          <template #default="{ row }">
            {{ row.network_info?.ip_address || row.ip_address }}
          </template>
        </el-table-column>
        <el-table-column prop="last_heartbeat" label="最后心跳" width="180">
          <template #default="{ row }">
            {{ formatTime(row.last_heartbeat) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="230" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" size="small" link @click="viewDetail(row.device_id)">
              详情
            </el-button>
            <el-button type="success" size="small" link @click="handleUpgrade(row)">
              升级
            </el-button>
            <el-button type="warning" size="small" link @click="handleRestart(row)">
              重启
            </el-button>
            <el-button type="danger" size="small" link @click="handleDelete(row)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 升级对话框 -->
    <el-dialog
      v-model="upgradeDialogVisible"
      title="升级设备"
      width="500px"
    >
      <el-form :model="upgradeForm" label-width="100px">
        <el-form-item label="设备ID">
          <el-input v-model="upgradeForm.deviceId" disabled />
        </el-form-item>
        <el-form-item label="设备名称">
          <el-input v-model="upgradeForm.deviceName" disabled />
        </el-form-item>
        <el-form-item label="当前版本">
          <el-input v-model="upgradeForm.currentVersion" disabled />
        </el-form-item>
        <el-form-item label="产品ID">
          <el-input v-model="upgradeForm.productId" disabled />
        </el-form-item>
        <el-form-item label="目标版本" required>
          <el-select
            v-model="upgradeForm.targetVersion"
            placeholder="请选择目标版本"
            style="width: 100%"
            v-loading="loadingVersions"
          >
            <el-option
              v-for="version in availableVersions"
              :key="version.version"
              :label="`${version.version} (${formatFileSize(version.file_size)})`"
              :value="version.version"
            >
              <div style="display: flex; justify-content: space-between; align-items: center;">
                <span>{{ version.version }}</span>
                <span style="color: #8492a6; font-size: 13px;">{{ formatFileSize(version.file_size) }}</span>
              </div>
            </el-option>
          </el-select>
          <div v-if="availableVersions.length === 0 && !loadingVersions" style="color: #909399; font-size: 12px; margin-top: 8px;">
            暂无可用的更高版本
          </div>
        </el-form-item>
        <el-form-item label="发布说明" v-if="selectedVersionInfo">
          <el-input
            v-model="selectedVersionInfo.release_notes"
            type="textarea"
            :rows="3"
            disabled
            placeholder="无发布说明"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="upgradeDialogVisible = false">取消</el-button>
        <el-button
          type="primary"
          @click="confirmUpgrade"
          :disabled="!upgradeForm.targetVersion || loadingVersions"
        >
          确认升级
        </el-button>
      </template>
    </el-dialog>

  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Search, ArrowDown } from '@element-plus/icons-vue'
import { useDeviceStore } from '@/stores/device'
import { useAppStore } from '@/stores/app'
import { sendUpgradeCommand, sendRestartCommand, batchOperation } from '@/api/command'
import { deleteDevice } from '@/api/device'
import { getProductVersions } from '@/api/version'
import { formatTime } from '@/utils/format'
import { DEVICE_STATUS_LABELS, DEVICE_STATUS_COLORS, POLLING_INTERVAL } from '@/utils/constants'
import type { Device } from '@/types/device'
import type { ProductVersion } from '@/types/version'

const router = useRouter()
const deviceStore = useDeviceStore()
const appStore = useAppStore()

const searchText = ref('')
const statusFilter = ref('')
const selectedDevices = ref<Device[]>([])
const batchOperating = ref(false)

// 升级对话框相关
const upgradeDialogVisible = ref(false)
const loadingVersions = ref(false)
const upgradeForm = ref({
  deviceId: '',
  deviceName: '',
  currentVersion: '',
  productId: '',
  targetVersion: ''
})
const allVersions = ref<ProductVersion[]>([])

// 可用版本列表（大于当前版本）
const availableVersions = computed(() => {
  if (!upgradeForm.value.currentVersion) {
    return allVersions.value
  }
  
  return allVersions.value.filter(v => 
    compareVersions(v.version, upgradeForm.value.currentVersion) > 0
  )
})

// 选中版本的详细信息
const selectedVersionInfo = computed(() => {
  if (!upgradeForm.value.targetVersion) {
    return null
  }
  return allVersions.value.find(v => v.version === upgradeForm.value.targetVersion)
})

// 监听目标版本变化
watch(() => upgradeForm.value.targetVersion, (newVersion) => {
  if (newVersion && selectedVersionInfo.value) {
    console.log('选中版本:', selectedVersionInfo.value)
  }
})

onMounted(() => {
  appStore.setPageTitle('设备列表')
  fetchData()
})

onUnmounted(() => {
  // 已移除自动轮询
})

const filteredDevices = computed(() => {
  let devices = deviceStore.devices

  if (searchText.value) {
    const search = searchText.value.toLowerCase()
    devices = devices.filter(
      d => d.device_id.toLowerCase().includes(search) || d.device_name.toLowerCase().includes(search)
    )
  }

  if (statusFilter.value) {
    devices = devices.filter(d => d.status === statusFilter.value)
  }

  return devices
})

function fetchData() {
  deviceStore.fetchDevices()
}

function handleRefresh() {
  fetchData()
  ElMessage.success('刷新成功')
}

function handleSearch() {
  // 搜索逻辑已在 computed 中处理
}

function handleFilter() {
  // 筛选逻辑已在 computed 中处理
}

function handleSelectionChange(selection: Device[]) {
  selectedDevices.value = selection
}

function getStatusLabel(status: string) {
  return DEVICE_STATUS_LABELS[status] || status
}

function getStatusType(status: string) {
  return DEVICE_STATUS_COLORS[status] || ''
}

function viewDetail(deviceId: string) {
  router.push(`/device/detail/${deviceId}`)
}

// 版本比较函数
function compareVersions(v1: string, v2: string): number {
  const parts1 = v1.split('.').map(Number)
  const parts2 = v2.split('.').map(Number)
  
  const maxLength = Math.max(parts1.length, parts2.length)
  
  for (let i = 0; i < maxLength; i++) {
    const num1 = parts1[i] || 0
    const num2 = parts2[i] || 0
    
    if (num1 > num2) return 1
    if (num1 < num2) return -1
  }
  
  return 0
}

// 格式化文件大小
function formatFileSize(bytes: number): string {
  if (!bytes || bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i]
}

async function handleUpgrade(device: Device) {
  // 检查产品ID
  if (!device.product_id) {
    ElMessage.warning('设备未关联产品，无法升级')
    return
  }
  
  // 重置表单
  upgradeForm.value = {
    deviceId: device.device_id,
    deviceName: device.device_name,
    currentVersion: device.current_version || '未知',
    productId: device.product_id,
    targetVersion: ''
  }
  
  // 先加载版本列表
  loadingVersions.value = true
  upgradeDialogVisible.value = true
  
  try {
    await loadProductVersions(device.product_id)
  } catch (error) {
    // 如果加载失败，关闭对话框
    upgradeDialogVisible.value = false
  }
}

async function loadProductVersions(productId: string) {
  if (!productId) {
    throw new Error('设备未关联产品')
  }
  
  console.log('Loading versions for product:', productId)
  
  loadingVersions.value = true
  try {
    const res = await getProductVersions(productId)
    console.log('Versions loaded:', res)
    allVersions.value = res.versions || []
    
    if (allVersions.value.length === 0) {
      ElMessage.warning('该产品暂无版本记录')
    } else if (availableVersions.value.length === 0) {
      ElMessage.info('暂无可用的更高版本')
    }
  } catch (error: any) {
    console.error('Failed to load versions:', error)
    const message = error.response?.data?.error || error.message || '加载版本列表失败'
    ElMessage.error(message)
    allVersions.value = []
    throw error
  } finally {
    loadingVersions.value = false
  }
}

async function confirmUpgrade() {
  if (!upgradeForm.value.targetVersion) {
    ElMessage.warning('请选择目标版本')
    return
  }
  
  try {
    await sendUpgradeCommand(upgradeForm.value.deviceId, upgradeForm.value.targetVersion)
    ElMessage.success('升级命令已下发')
    upgradeDialogVisible.value = false
  } catch (error: any) {
    ElMessage.error(error.message || '升级命令下发失败')
  }
}

async function handleRestart(device: Device) {
  try {
    await ElMessageBox.confirm(`确定要重启设备 ${device.device_name} 吗？`, '重启设备', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await sendRestartCommand(device.device_id)
    ElMessage.success('重启命令已下发')
  } catch (error) {
    // 用户取消
  }
}

async function handleDelete(device: Device) {
  try {
    await ElMessageBox.confirm(`确定要删除设备 ${device.device_name} 吗？`, '删除设备', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await deleteDevice(device.device_id)
    ElMessage.success('删除成功')
    fetchData()
  } catch (error) {
    // 用户取消
  }
}

async function handleBatchCommand(command: string) {
  if (selectedDevices.value.length === 0) {
    ElMessage.warning('请先选择设备')
    return
  }

  switch (command) {
    case 'collect_logs':
      await handleBatchCollectLogs()
      break
    case 'db_upload':
      await handleBatchDbUpload()
      break
    case 'upload_configs':
      await handleBatchUploadConfigs()
      break
  }
}

async function handleBatchCollectLogs() {
  try {
    await ElMessageBox.confirm(
      `确定要收集选中的 ${selectedDevices.value.length} 个设备的日志吗？`,
      '批量收集日志',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'info'
      }
    )

    const deviceIds = selectedDevices.value.map(d => d.device_id)
    const response = await batchOperation({
      device_ids: deviceIds,
      operation: 'collect_logs'
    })

    ElMessage.success(response.message || `批量收集日志命令已下发：成功 ${response.success_count} 个，失败 ${response.failed_count} 个`)
  } catch (error) {
    // 用户取消
  }
}

async function handleBatchDbUpload() {
  try {
    await ElMessageBox.confirm(
      `确定要上传选中的 ${selectedDevices.value.length} 个设备的数据库吗？`,
      '批量上传数据库',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'info'
      }
    )

    const deviceIds = selectedDevices.value.map(d => d.device_id)
    const response = await batchOperation({
      device_ids: deviceIds,
      operation: 'upload_databases'
    })

    ElMessage.success(response.message || `批量上传数据库命令已下发：成功 ${response.success_count} 个，失败 ${response.failed_count} 个`)
  } catch (error) {
    // 用户取消
  }
}

async function handleBatchUploadConfigs() {
  try {
    await ElMessageBox.confirm(
      `确定要获取选中的 ${selectedDevices.value.length} 个设备的配置文件吗？`,
      '批量获取配置',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'info'
      }
    )

    const deviceIds = selectedDevices.value.map(d => d.device_id)
    const response = await batchOperation({
      device_ids: deviceIds,
      operation: 'upload_configs'
    })

    ElMessage.success(response.message || `批量获取配置命令已下发：成功 ${response.success_count} 个，失败 ${response.failed_count} 个`)
  } catch (error) {
    // 用户取消
  }
}
</script>

<style scoped lang="scss">
.device-list {
  padding: 20px;

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .toolbar {
    display: flex;
    gap: 16px;
    align-items: center;
  }

  .status-dot {
    display: inline-block;
    width: 8px;
    height: 8px;
    border-radius: 50%;
    margin-right: 6px;

    &.online {
      background-color: #67c23a;
    }

    &.offline {
      background-color: #909399;
    }

    &.upgrading {
      background-color: #e6a23c;
    }

    &.error {
      background-color: #f56c6c;
    }
  }
}
</style>
