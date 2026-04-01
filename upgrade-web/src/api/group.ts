import request from '@/utils/request'
import type { DeviceGroup } from '@/types/device'

export function listGroups(productId?: string) {
  return request.get<{ groups: DeviceGroup[] }>('/groups', {
    params: productId ? { product_id: productId } : {}
  })
}

export function createGroup(data: Partial<DeviceGroup>) {
  return request.post<{ success: boolean; group: DeviceGroup }>('/groups', data)
}

export function getGroup(groupId: string) {
  return request.get<DeviceGroup>(`/groups/${groupId}`)
}

export function updateGroup(groupId: string, data: Partial<DeviceGroup>) {
  return request.put<{ success: boolean }>(`/groups/${groupId}`, data)
}

export function deleteGroup(groupId: string) {
  return request.delete<{ success: boolean }>(`/groups/${groupId}`)
}

export function setGroupDevices(groupId: string, deviceIds: string[]) {
  return request.put<{ success: boolean }>(`/groups/${groupId}/devices`, { device_ids: deviceIds })
}

export function groupBatchOperation(groupId: string, operation: string, params?: Record<string, any>) {
  return request.post(`/groups/${groupId}/batch`, { operation, params })
}
