import request from '@/utils/request'
import type { Device, DeviceListResponse, DeviceGroup } from '@/types/device'

/**
 * 获取设备列表
 */
export function getDeviceList() {
  return request.get<DeviceListResponse>('/devices')
}

/**
 * 获取设备列表（别名）
 */
export function listDevices() {
  return request.get<DeviceListResponse>('/devices')
}

/**
 * 获取设备详情
 */
export function getDeviceDetail(deviceId: string) {
  return request.get<Device>(`/device/${deviceId}`)
}

/**
 * 删除设备
 */
export function deleteDevice(deviceId: string) {
  return request.delete(`/device/${deviceId}`)
}

/**
 * 设备注册
 */
export function registerDevice(data: any) {
  return request.post('/device/register', data)
}

/**
 * 获取设备分组列表
 */
export function getDeviceGroups() {
  return request.get<{ groups: DeviceGroup[] }>('/groups')
}

/**
 * 创建设备分组
 */
export function createDeviceGroup(data: Partial<DeviceGroup>) {
  return request.post('/groups', data)
}

/**
 * 更新设备分组
 */
export function updateDeviceGroup(groupId: string, data: Partial<DeviceGroup>) {
  return request.put(`/groups/${groupId}`, data)
}

/**
 * 删除设备分组
 */
export function deleteDeviceGroup(groupId: string) {
  return request.delete(`/groups/${groupId}`)
}

/**
 * 添加设备到分组
 */
export function addDevicesToGroup(groupId: string, deviceIds: string[]) {
  return request.post(`/groups/${groupId}/devices`, { device_ids: deviceIds })
}

/**
 * 从分组移除设备
 */
export function removeDevicesFromGroup(groupId: string, deviceIds: string[]) {
  return request.delete(`/groups/${groupId}/devices`, { data: { device_ids: deviceIds } })
}

/**
 * 批量升级分组设备
 */
export function upgradeGroupDevices(groupId: string, version: string) {
  return request.post(`/groups/${groupId}/upgrade`, { version })
}

/**
 * 批量下发配置
 */
export function pushGroupConfig(groupId: string, config: string) {
  return request.post(`/groups/${groupId}/config`, { config })
}
