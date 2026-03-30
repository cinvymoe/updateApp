// 版本相关类型定义

export interface Product {
  id: string
  name: string
  description?: string
  versions: string[]
  latest_version: string
  enabled: boolean
}

export interface Version {
  product_id: string
  name: string
  version: string
  files: {
    [key: string]: FileInfo
  }
}

export interface FileInfo {
  size: number
  checksum?: string
}

export interface ProductListResponse {
  products: Product[]
}

export interface UpgradeHistory {
  id: string
  device_id: string
  product_id: string
  from_version: string
  to_version: string
  status: 'success' | 'failed' | 'in_progress'
  started_at: string
  completed_at?: string
  error_message?: string
}
