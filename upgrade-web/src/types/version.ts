// 版本相关类型定义

export interface Product {
  id: string
  name: string
  description?: string
  version: string // 当前版本
  latest_version?: string // 最新版本（兼容旧接口）
  enabled: boolean
  auto_upgrade: boolean
  created_at?: string
  updated_at?: string
}

export interface ProductVersion {
  id: number
  product_id: string
  version: string
  file_path: string
  file_size: number
  checksum?: string
  release_notes?: string
  created_at: string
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

export interface ProductVersionListResponse {
  versions: ProductVersion[]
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

export interface CreateProductRequest {
  id: string
  name: string
  description?: string
}

export interface UpdateProductRequest {
  name?: string
  description?: string
  version?: string
  enabled?: boolean
  auto_upgrade?: boolean
}

export interface CreateProductVersionRequest {
  version: string
  release_notes?: string
}

