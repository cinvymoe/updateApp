import request from '@/utils/request'
import type { Product, ProductListResponse, Version } from '@/types/version'

/**
 * 获取产品列表
 */
export function getProductList() {
  return request.get<ProductListResponse>('/products')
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

/**
 * 上传版本文件
 */
export function uploadVersionFile(productId: string, version: string, file: File, type: 'bin' | 'db') {
  const formData = new FormData()
  formData.append('file', file)
  formData.append('product_id', productId)
  formData.append('version', version)
  formData.append('type', type)
  
  return request.post('/version/upload', formData, {
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
}
