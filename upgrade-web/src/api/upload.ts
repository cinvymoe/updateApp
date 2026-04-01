import request from '@/utils/request'
import type { PaginationParams } from '@/types/api'

/**
 * 获取设备上传文件列表（扁平）
 */
export function getUploadFiles(deviceId: string, type: 'logs' | 'database', params?: PaginationParams) {
  return request.get('/device/uploads', {
    params: { device_id: deviceId, type, ...params }
  })
}

/**
 * 获取设备上传历史（按时间戳目录分组）
 */
export function getUploadHistory(deviceId: string, type: 'logs' | 'database') {
  return request.get('/device/uploads/history', {
    params: { device_id: deviceId, type }
  })
}

/**
 * 下载指定时间戳目录下的上传文件（返回下载 URL）
 */
export function getUploadFileDownloadUrl(deviceId: string, type: string, timestamp: string, filename: string) {
  const base = import.meta.env.VITE_API_BASE_URL || '/api'
  return `${base}/device/uploads/download?device_id=${encodeURIComponent(deviceId)}&type=${type}&timestamp=${encodeURIComponent(timestamp)}&filename=${encodeURIComponent(filename)}`
}

/**
 * 删除指定时间戳目录的上传历史
 */
export function deleteUploadHistory(deviceId: string, type: 'logs' | 'database', timestamp: string) {
  return request.delete('/device/uploads/history', {
    params: { device_id: deviceId, type, timestamp }
  })
}

/**
 * 请求设备上传日志
 */
export function requestUploadLogs(deviceId: string) {
  return request.post('/device/logs/request', null, {
    params: { device_id: deviceId }
  })
}

/**
 * 请求设备上传数据库
 */
export function requestUploadDatabase(deviceId: string) {
  return request.post('/device/db/upload-request', null, {
    params: { device_id: deviceId }
  })
}
