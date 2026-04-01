// 设备相关类型定义

export interface Device {
  device_id: string
  product_id: string
  group_id?: string
  device_name: string
  current_version: string
  current_partition: 'A' | 'B'
  status: 'online' | 'offline' | 'upgrading' | 'error'
  ip_address: string
  last_heartbeat: string
  boot_time: string
  uptime: number
  registered_at: string
  hardware_info?: HardwareInfo
  os_info?: OSInfo
  network_info?: NetworkInfo
}

export interface HardwareInfo {
  cpu: string
  memory_total: number
  storage_total: number
}

export interface OSInfo {
  name: string
  version: string
  kernel: string
}

export interface NetworkInfo {
  mac_address: string
  ip_address: string
}

export interface DeviceListResponse {
  total: number
  devices: Device[]
}

export interface DeviceGroup {
  group_id: string
  name: string
  description?: string
  product_id: string
  target_version: string
  auto_upgrade: boolean
  devices: string[]
  created_at?: string
  updated_at?: string
}
