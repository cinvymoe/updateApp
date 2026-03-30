import request from '@/utils/request'
import type { UploadFileListResponse, PaginationParams } from '@/types/api'

/**
 * 获取设备上传文件列表
 */
export function getUploadFiles(deviceId: string, type: 'logs' | 'database', params?: PaginationParams) {
  return request.get<UploadFileListResponse>('/device/uploads', {
    params: {
      device_id: deviceId,
      type,
      ...params
    }
  })
}

/**
 * 下载上传的文件
 */
export function downloadUploadFile(deviceId: string, filePath: string) {
  return request.get('/device/uploads/download', {
    params: {
      device_id: deviceId,
      file_path: filePath
    },
    responseType: 'blob'
  })
}

/**
 * 删除上传的文件
 */
export function deleteUploadFile(deviceId: string, filePath: string) {
  return request.delete('/device/uploads/file', {
    params: {
      device_id: deviceId,
      file_path: filePath
    }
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
  return request.post('/device/db/request', null, {
    params: { device_id: deviceId }
  })
}
