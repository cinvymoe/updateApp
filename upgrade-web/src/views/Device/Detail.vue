<template>
  <div class="device-detail">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>设备详情</span>
          <el-button @click="goBack">返回</el-button>
        </div>
      </template>
      <el-descriptions :column="2" border>
        <el-descriptions-item label="设备ID">{{ device?.device_id }}</el-descriptions-item>
        <el-descriptions-item label="设备名称">{{ device?.device_name }}</el-descriptions-item>
        <el-descriptions-item label="产品ID">{{ device?.product_id }}</el-descriptions-item>
        <el-descriptions-item label="当前版本">{{ device?.current_version }}</el-descriptions-item>
        <el-descriptions-item label="当前分区">{{ device?.current_partition }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="getStatusType(device?.status || '')">
            {{ getStatusLabel(device?.status || '') }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="IP地址">{{ device?.network_info?.ip_address || device?.ip_address }}</el-descriptions-item>
        <el-descriptions-item label="最后心跳">{{ formatTime(device?.last_heartbeat || '') }}</el-descriptions-item>
      </el-descriptions>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useDeviceStore } from '@/stores/device'
import { formatTime } from '@/utils/format'
import { DEVICE_STATUS_LABELS, DEVICE_STATUS_COLORS } from '@/utils/constants'
import type { Device } from '@/types/device'

const route = useRoute()
const router = useRouter()
const deviceStore = useDeviceStore()
const device = ref<Device | null>(null)

onMounted(async () => {
  const deviceId = route.params.id as string
  await deviceStore.fetchDeviceDetail(deviceId)
  device.value = deviceStore.currentDevice
})

function getStatusLabel(status: string) {
  return DEVICE_STATUS_LABELS[status] || status
}

function getStatusType(status: string) {
  return DEVICE_STATUS_COLORS[status] || ''
}

function goBack() {
  router.back()
}
</script>

<style scoped lang="scss">
.device-detail {
  padding: 20px;

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
}
</style>
