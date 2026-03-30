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
  return request.post('/command/upgrade', {
    device_id: deviceId,
    version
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
