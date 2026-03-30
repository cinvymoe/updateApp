// API 响应类型定义

export interface ApiResponse<T = any> {
  success?: boolean
  data?: T
  error?: string
  message?: string
}

export interface PaginationParams {
  page?: number
  limit?: number
}

export interface PaginationResponse<T> {
  total: number
  page: number
  limit: number
  data: T[]
}

export interface UploadFile {
  name: string
  path: string
  size: number
  uploaded_at: string
  modified_at?: string
}

export interface UploadFileListResponse {
  device_id: string
  type: 'logs' | 'database'
  total: number
  page: number
  limit: number
  files: UploadFile[]
}
