// 常量定义

// 设备状态
export const DEVICE_STATUS = {
  ONLINE: 'online',
  OFFLINE: 'offline',
  UPGRADING: 'upgrading',
  ERROR: 'error'
} as const

// 设备状态标签
export const DEVICE_STATUS_LABELS: Record<string, string> = {
  online: '在线',
  offline: '离线',
  upgrading: '升级中',
  error: '异常'
}

// 设备状态颜色
export const DEVICE_STATUS_COLORS: Record<string, string> = {
  online: 'success',
  offline: 'info',
  upgrading: 'warning',
  error: 'danger'
}

// 命令类型
export const COMMAND_TYPES: Record<string, string> = {
  upgrade: '升级',
  restart: '重启',
  client_config_download: '下载客户端配置',
  client_config_upload: '上传客户端配置',
  app_config_download: '下载应用配置',
  app_config_upload: '上传应用配置',
  db_upload: '上传数据库',
  collect_logs: '收集日志'
}

// 命令状态
export const COMMAND_STATUS_LABELS: Record<string, string> = {
  pending: '待执行',
  executing: '执行中',
  success: '成功',
  failed: '失败',
  cancelled: '已取消',
  expired: '已过期'
}

// 命令状态颜色
export const COMMAND_STATUS_COLORS: Record<string, string> = {
  pending: '',
  executing: 'warning',
  success: 'success',
  failed: 'danger',
  cancelled: 'info',
  expired: 'info'
}

// 分区
export const PARTITIONS = ['A', 'B'] as const

// 文件类型
export const FILE_TYPES = {
  LOGS: 'logs',
  DATABASE: 'database'
} as const

// 轮询间隔（毫秒）
export const POLLING_INTERVAL = 5000

// 心跳超时时间（秒）
export const HEARTBEAT_TIMEOUT = 120
