import request from '@/utils/request'

/**
 * 列出设备所有配置
 */
export function listDeviceConfigs(deviceId: string) {
  return request.get('/device/configs', {
    params: { device_id: deviceId }
  })
}

/**
 * 获取设备配置内容
 */
export function getDeviceConfig(deviceId: string, type: 'app_config' | 'client_config' = 'app_config') {
  return request.get('/device/config', {
    params: { device_id: deviceId, type }
  })
}

/**
 * 保存设备配置（不下发）
 */
export function saveDeviceConfig(deviceId: string, content: string, type: 'app_config' | 'client_config' = 'app_config') {
  return request.post('/device/config/save', content, {
    params: { device_id: deviceId, type },
    headers: {
      'Content-Type': 'application/toml'
    }
  })
}

/**
 * 下发配置到设备
 */
export function downloadConfigToDevice(deviceId: string, type: 'app_config' | 'client_config' = 'app_config') {
  return request.post('/device/config/download', null, {
    params: { device_id: deviceId, type }
  })
}

/**
 * 从设备获取配置
 */
export function requestConfigFromDevice(deviceId: string, type: 'app_config' | 'client_config' = 'app_config') {
  return request.post('/device/config/request', null, {
    params: { device_id: deviceId, type }
  })
}

/**
 * 下载设备配置文件
 */
export function downloadDeviceConfigFile(deviceId: string, type: 'app_config' | 'client_config' = 'app_config') {
  return request.get('/download/config', {
    params: { device_id: deviceId, type },
    responseType: 'blob'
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
 * 更新设备配置（旧接口，保持兼容）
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
 * 请求设备上传所有配置文件
 */
export function requestUploadConfigs(deviceId: string) {
  return request.post('/device/config/upload-request', null, {
    params: { device_id: deviceId }
  })
}

/**
 * 获取配置上传历史（按时间戳目录）
 */
export function getConfigUploadHistory(deviceId: string) {
  return request.get('/device/config/upload-history', {
    params: { device_id: deviceId }
  })
}

/**
 * 删除配置上传历史
 */
export function deleteConfigUploadHistory(deviceId: string, timestamp: string) {
  return request.delete('/device/config/upload-history', {
    params: { device_id: deviceId, timestamp }
  })
}

/**
 * 读取历史上传配置文件内容
 */
export function getUploadedConfigContent(deviceId: string, timestamp: string, filename: string) {
  return request.get('/device/config/upload-content', {
    params: { device_id: deviceId, timestamp, filename }
  })
}
