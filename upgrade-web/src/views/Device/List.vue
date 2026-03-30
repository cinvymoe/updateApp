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
      </div>

      <el-table :data="filteredDevices" v-loading="deviceStore.loading" style="margin-top: 20px">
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
        <el-table-column label="操作" width="200" fixed="right">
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
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Search } from '@element-plus/icons-vue'
import { useDeviceStore } from '@/stores/device'
import { useAppStore } from '@/stores/app'
import { sendUpgradeCommand, sendRestartCommand } from '@/api/command'
import { formatTime } from '@/utils/format'
import { DEVICE_STATUS_LABELS, DEVICE_STATUS_COLORS, POLLING_INTERVAL } from '@/utils/constants'
import type { Device } from '@/types/device'

const router = useRouter()
const deviceStore = useDeviceStore()
const appStore = useAppStore()

const searchText = ref('')
const statusFilter = ref('')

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

function getStatusLabel(status: string) {
  return DEVICE_STATUS_LABELS[status] || status
}

function getStatusType(status: string) {
  return DEVICE_STATUS_COLORS[status] || ''
}

function viewDetail(deviceId: string) {
  router.push(`/device/detail/${deviceId}`)
}

async function handleUpgrade(device: Device) {
  try {
    await ElMessageBox.prompt('请输入目标版本号', '升级设备', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputPattern: /^.+$/,
      inputErrorMessage: '版本号不能为空'
    })
    
    await sendUpgradeCommand(device.device_id, '1.0.1') // 这里应该使用用户输入的版本号
    ElMessage.success('升级命令已下发')
  } catch (error) {
    // 用户取消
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
