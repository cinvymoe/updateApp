import request from '@/utils/request'
import type { 
  Product, 
  ProductListResponse, 
  ProductVersionListResponse,
  Version,
  CreateProductRequest,
  UpdateProductRequest,
  CreateProductVersionRequest
} from '@/types/version'

/**
 * 获取产品列表（仅启用的）
 */
export function getProductList() {
  return request.get<ProductListResponse>('/products')
}

/**
 * 获取所有产品列表（包括禁用的）
 */
export function getAllProducts() {
  return request.get<ProductListResponse>('/products/all')
}

/**
 * 获取产品详情
 */
export function getProduct(productId: string) {
  return request.get<{ product: Product }>(`/products/${productId}`)
}

/**
 * 创建产品
 */
export function createProduct(data: CreateProductRequest) {
  return request.post<{ success: boolean; product: Product }>('/products', data)
}

/**
 * 更新产品
 */
export function updateProduct(productId: string, data: UpdateProductRequest) {
  return request.put<{ success: boolean; product: Product }>(`/products/${productId}`, data)
}

/**
 * 删除产品
 */
export function deleteProduct(productId: string) {
  return request.delete<{ success: boolean; message: string }>(`/products/${productId}`)
}

/**
 * 上传产品二进制文件
 */
export function uploadProductBinary(productId: string, version: string, file: File) {
  const formData = new FormData()
  formData.append('file', file)
  formData.append('version', version)
  
  return request.post<{ success: boolean; file_path: string; file_size: number }>(
    `/products/${productId}/upload`,
    formData,
    {
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    }
  )
}

/**
 * 创建产品版本记录
 */
export function createProductVersion(productId: string, data: CreateProductVersionRequest) {
  return request.post(`/products/${productId}/versions`, data)
}

/**
 * 获取产品的所有版本
 */
export function getProductVersions(productId: string) {
  return request.get<ProductVersionListResponse>(`/products/${productId}/versions`)
}

/**
 * 删除产品版本
 */
export function deleteProductVersion(productId: string, version: string) {
  return request.delete<{ success: boolean; message: string }>(
    `/products/${productId}/versions/${version}`
  )
}

/**
 * 获取版本信息
 */
export function getVersionInfo(productId: string, version: string) {
  return request.get<Version>('/version', {
    params: { product_id: productId, version }
  })
}

/**
 * 下载应用程序
 */
export function downloadBinary(productId: string, version: string) {
  return request.get('/download/bin', {
    params: { product_id: productId, version },
    responseType: 'blob'
  })
}

/**
 * 下载数据库
 */
export function downloadDatabase(productId: string, version: string) {
  return request.get('/download/db', {
    params: { product_id: productId, version },
    responseType: 'blob'
  })
}

