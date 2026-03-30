<template>
  <div class="dashboard">
    <el-row :gutter="20">
      <el-col :xs="24" :sm="12" :md="6">
        <el-card class="stat-card" :class="{ active: statusFilter === 'running' }" @click="filterByStatus('running')">
          <div class="stat-content">
            <div class="stat-icon online">
              <el-icon><Monitor /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ deviceStore.getOnlineCount() }}</div>
              <div class="stat-label">在线设备</div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :xs="24" :sm="12" :md="6">
        <el-card class="stat-card" :class="{ active: statusFilter === 'offline' }" @click="filterByStatus('offline')">
          <div class="stat-content">
            <div class="stat-icon offline">
              <el-icon><Monitor /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ deviceStore.getOfflineCount() }}</div>
              <div class="stat-label">离线设备</div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :xs="24" :sm="12" :md="6">
        <el-card class="stat-card" :class="{ active: statusFilter === 'upgrading' }" @click="filterByStatus('upgrading')">
          <div class="stat-content">
            <div class="stat-icon upgrading">
              <el-icon><Upload /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ deviceStore.getUpgradingCount() }}</div>
              <div class="stat-label">升级中</div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :xs="24" :sm="12" :md="6">
        <el-card class="stat-card" :class="{ active: statusFilter === 'all' }" @click="filterByStatus('all')">
          <div class="stat-content">
            <div class="stat-icon total">
              <el-icon><DataAnalysis /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ deviceStore.total }}</div>
              <div class="stat-label">设备总数</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :span="24">
        <el-card>
          <template #header>
            <div style="display: flex; justify-content: space-between; align-items: center;">
              <span>设备列表</span>
              <el-button type="primary" @click="handleRefresh">
                <el-icon><Refresh /></el-icon>
                刷新
              </el-button>
            </div>
          </template>
          <el-table :data="filteredDevices" v-loading="deviceStore.loading">
            <el-table-column prop="device_id" label="设备ID" width="150" />
            <el-table-column prop="device_name" label="设备名称" />
            <el-table-column prop="current_version" label="当前版本" width="120" />
            <el-table-column prop="status" label="状态" width="100">
              <template #default="{ row }">
                <el-tag :type="getStatusType(row.status)">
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
            <el-table-column label="操作" width="150" fixed="right">
              <template #default="{ row }">
                <el-button type="primary" size="small" link @click="viewDetail(row.device_id)">
                  详情
                </el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Monitor, Upload, DataAnalysis, Refresh } from '@element-plus/icons-vue'
import { useDeviceStore } from '@/stores/device'
import { useAppStore } from '@/stores/app'
import { ElMessage } from 'element-plus'
import { formatTime } from '@/utils/format'
import { DEVICE_STATUS_LABELS, DEVICE_STATUS_COLORS, POLLING_INTERVAL } from '@/utils/constants'

const router = useRouter()
const deviceStore = useDeviceStore()
const appStore = useAppStore()

const statusFilter = ref<string>('running')

const filteredDevices = computed(() => {
  if (statusFilter.value === 'all') {
    return deviceStore.devices
  }
  return deviceStore.devices.filter(d => d.status === statusFilter.value)
})

onMounted(() => {
  appStore.setPageTitle('仪表盘')
  fetchData()
})

onUnmounted(() => {
  // 已移除自动轮询
})

function fetchData() {
  deviceStore.fetchDevices()
}

function handleRefresh() {
  fetchData()
  ElMessage.success('刷新成功')
}

function filterByStatus(status: string) {
  statusFilter.value = status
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
</script>

<style scoped lang="scss">
.dashboard {
  padding: 20px;

  .stat-card {
    cursor: pointer;
    transition: all 0.3s ease;

    &:hover {
      transform: translateY(-4px);
      box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
    }

    &.active {
      border: 2px solid #409eff;
      box-shadow: 0 4px 12px rgba(64, 158, 255, 0.3);
    }

    .stat-content {
      display: flex;
      align-items: center;
      gap: 20px;

      .stat-icon {
        width: 60px;
        height: 60px;
        border-radius: 8px;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: 28px;
        color: #fff;

        &.online {
          background: linear-gradient(135deg, #67c23a 0%, #85ce61 100%);
        }

        &.offline {
          background: linear-gradient(135deg, #909399 0%, #a6a9ad 100%);
        }

        &.upgrading {
          background: linear-gradient(135deg, #e6a23c 0%, #ebb563 100%);
        }

        &.total {
          background: linear-gradient(135deg, #409eff 0%, #66b1ff 100%);
        }
      }

      .stat-info {
        flex: 1;

        .stat-value {
          font-size: 28px;
          font-weight: bold;
          color: #303133;
          margin-bottom: 4px;
        }

        .stat-label {
          font-size: 14px;
          color: #909399;
        }
      }
    }
  }
}
</style>
