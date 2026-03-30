import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { Device } from '@/types/device'
import { getDeviceList, getDeviceDetail } from '@/api/device'

export const useDeviceStore = defineStore('device', () => {
  const devices = ref<Device[]>([])
  const currentDevice = ref<Device | null>(null)
  const loading = ref(false)
  const total = ref(0)

  /**
   * 获取设备列表
   */
  async function fetchDevices() {
    loading.value = true
    try {
      const res = await getDeviceList()
      devices.value = res.devices || []
      total.value = res.total || 0
    } finally {
      loading.value = false
    }
  }

  /**
   * 获取设备详情
   */
  async function fetchDeviceDetail(deviceId: string) {
    loading.value = true
    try {
      currentDevice.value = await getDeviceDetail(deviceId)
    } finally {
      loading.value = false
    }
  }

  /**
   * 获取在线设备数量
   */
  function getOnlineCount() {
    return devices.value.filter(d => d.status === 'running').length
  }

  /**
   * 获取离线设备数量
   */
  function getOfflineCount() {
    return devices.value.filter(d => d.status === 'offline').length
  }

  /**
   * 获取升级中设备数量
   */
  function getUpgradingCount() {
    return devices.value.filter(d => d.status === 'upgrading').length
  }

  return {
    devices,
    currentDevice,
    loading,
    total,
    fetchDevices,
    fetchDeviceDetail,
    getOnlineCount,
    getOfflineCount,
    getUpgradingCount
  }
})
