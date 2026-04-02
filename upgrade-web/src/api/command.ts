import request from '@/utils/request'
import type { Command, CommandQueueResponse } from '@/types/command'

/**
 * 获取设备命令队列
 */
export function getDeviceCommands(deviceId: string) {
  return request.get<CommandQueueResponse>('/device/commands', {
    params: { device_id: deviceId }
  })
}

/**
 * 命令执行确认
 */
export function ackCommand(data: {
  device_id: string
  command_id: string
  status: 'success' | 'failed'
  message: string
  executed_at: string
}) {
  return request.post('/command/ack', data)
}

/**
 * 取消命令
 */
export function cancelCommand(commandId: string) {
  return request.delete(`/command/${commandId}`)
}

/**
 * 重试失败命令
 */
export function retryCommand(commandId: string) {
  return request.post(`/command/${commandId}/retry`)
}

/**
 * 清空设备命令队列
 */
export function clearDeviceCommands(deviceId: string) {
  return request.delete('/device/commands', {
    params: { device_id: deviceId }
  })
}

/**
 * 下发升级命令
 */
export function sendUpgradeCommand(deviceId: string, version: string) {
  return request.post('/device/upgrade', {
    device_id: deviceId,
    target_version: version
  })
}

/**
 * 下发重启命令
 */
export function sendRestartCommand(deviceId: string) {
  return request.post('/command/restart', {
    device_id: deviceId
  })
}

/**
 * 下发配置下载命令
 */
export function sendConfigDownloadCommand(deviceId: string, type: 'app_config' | 'client_config') {
  return request.post('/command/config_download', {
    device_id: deviceId,
    type
  })
}

/**
 * 批量操作
 */
export function batchOperation(data: {
  device_ids: string[]
  operation: 'upgrade' | 'restart' | 'app_config_download' | 'upload_databases' | 'upload_configs' | 'upload_logs'
  params?: Record<string, any>
}) {
  return request.post('/devices/batch', data)
}

/**
 * 获取命令历史列表
 */
export function getCommandHistory(params?: {
  device_id?: string
  status?: string
  page?: number
  page_size?: number
}) {
  return request.get('/commands/history', { params })
}

/**
 * 获取命令历史详情
 */
export function getCommandHistoryDetail(commandId: string) {
  return request.get(`/commands/history/${commandId}`)
}

/**
 * 删除命令历史
 */
export function deleteCommandHistory(commandId: string) {
  return request.delete(`/commands/history/${commandId}`)
}

/**
 * 获取命令统计
 */
export function getCommandStatistics(params?: {
  device_id?: string
  start_time?: string
  end_time?: string
}) {
  return request.get('/commands/statistics', { params })
}

/**
 * 清理旧的命令历史
 */
export function cleanupCommandHistory(days: number) {
  return request.post('/commands/cleanup', null, { params: { days } })
}

/**
 * 获取所有待处理命令
 */
export function getAllPendingCommands() {
  return request.get('/commands/pending')
}
