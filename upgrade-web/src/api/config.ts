import request from '@/utils/request'

/**
 * 下载设备配置
 */
export function downloadDeviceConfig(deviceId: string, type: 'app_config' | 'client_config' = 'app_config') {
  return request.get('/download/config', {
    params: { device_id: deviceId, type }
  })
}

/**
 * 更新设备配置
 */
export function updateDeviceConfig(deviceId: string, config: string, type: 'app_config' | 'client_config' = 'app_config') {
  return request.post('/device/config', config, {
    params: { device_id: deviceId, type },
    headers: {
      'Content-Type': 'text/plain'
    }
  })
}

/**
 * 请求获取设备配置
 */
export function requestDeviceConfig(deviceId: string, type: 'app_config' | 'client_config' = 'app_config') {
  return request.post('/device/config/request', null, {
    params: { device_id: deviceId, type }
  })
}

/**
 * 获取配置历史
 */
export function getConfigHistory(deviceId: string) {
  return request.get('/device/config/history', {
    params: { device_id: deviceId }
  })
}

/**
 * 回滚配置
 */
export function rollbackConfig(deviceId: string, historyFile: string) {
  return request.post('/device/config/rollback', {
    history_file: historyFile
  }, {
    params: { device_id: deviceId }
  })
}
