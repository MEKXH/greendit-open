/**
 * 文件上传相关API
 * 包含图片、文档等文件的上传功能
 */

import apiClient from './client'
import type { ApiResponse } from '@/types/api'

// =================== 文件上传响应类型 ===================

/**
 * 文件上传响应
 */
export interface UploadResponse {
  url: string        // 文件访问URL
  filename: string   // 文件名
  size: number      // 文件大小（字节）
  file_type: string // 文件类型分类
}

/**
 * 支持的文件类型信息
 */
export interface SupportedTypes {
  extensions: string[]     // 支持的扩展名列表
  max_size: number        // 最大文件大小（字节）
  max_size_mb: string     // 最大文件大小（MB格式）
}

/**
 * 支持的文件类型响应
 */
export interface SupportedTypesResponse {
  supported_types: {
    image: SupportedTypes
    document: SupportedTypes
    video: SupportedTypes
    audio: SupportedTypes
    archive: SupportedTypes
  }
}

// =================== 文件上传API ===================

/**
 * 上传图片
 * @param file 图片文件
 * @returns 上传结果，包含文件URL和基本信息
 */
export async function uploadImage(file: File): Promise<UploadResponse> {
  const formData = new FormData()
  formData.append('file', file)

  const response = await apiClient.post<ApiResponse<UploadResponse>>('/upload/image', formData, {
    headers: {
      'Content-Type': 'multipart/form-data',
    },
  })

  if (!response.data.data) {
    throw new Error(`上传图片失败：服务器响应数据为空`)
  }
  return response.data.data
}

/**
 * 上传通用文件
 * @param file 要上传的文件
 * @returns 上传结果
 */
export async function uploadFile(file: File): Promise<UploadResponse> {
  const formData = new FormData()
  formData.append('file', file)

  const response = await apiClient.post<ApiResponse<UploadResponse>>('/upload/file', formData, {
    headers: {
      'Content-Type': 'multipart/form-data',
    },
  })

  if (!response.data.data) {
    throw new Error(`上传文件失败：服务器响应数据为空`)
  }
  return response.data.data
}

/**
 * 删除文件
 * @param url 文件URL
 */
export async function deleteFile(url: string): Promise<void> {
  await apiClient.delete('/upload/delete', { data: { url } })
}

/**
 * 获取支持的文件类型列表
 * @returns 系统支持的所有文件类型和大小限制
 */
export async function getSupportedTypes(): Promise<SupportedTypesResponse> {
  const response = await apiClient.get<ApiResponse<SupportedTypesResponse>>('/upload/supported-types')
  if (!response.data.data) {
    throw new Error(`获取支持的文件类型失败：服务器响应数据为空`)
  }
  return response.data.data
}

// =================== 图片处理工具函数 ===================

/**
 * 验证图片文件
 * @param file 文件对象
 * @param maxSizeMB 最大文件大小（MB）
 * @returns 验证结果
 */
export function validateImageFile(file: File, maxSizeMB: number = 10): { valid: boolean; error?: string } {
  // 检查文件类型
  const allowedTypes = ['image/jpeg', 'image/jpg', 'image/png', 'image/gif', 'image/webp', 'image/bmp', 'image/svg+xml']
  if (!allowedTypes.includes(file.type)) {
    return { valid: false, error: '不支持的图片格式，请使用 JPG、PNG、GIF、WebP、BMP 或 SVG 格式' }
  }

  // 检查文件大小
  const maxSizeBytes = maxSizeMB * 1024 * 1024
  if (file.size > maxSizeBytes) {
    return { valid: false, error: `图片大小不能超过 ${maxSizeMB}MB` }
  }

  return { valid: true }
}

/**
 * 创建图片预览URL
 * @param file 文件对象
 * @returns 图片预览URL
 */
export function createImagePreview(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = (e) => {
      const result = e.target?.result as string
      resolve(result)
    }
    reader.onerror = () => {
      reject(new Error('读取图片文件失败'))
    }
    reader.readAsDataURL(file)
  })
}

/**
 * 生成随机文件名
 * @param originalFilename 原始文件名
 * @returns 新的文件名（带时间戳）
 */
export function generateRandomFilename(originalFilename: string): string {
  const ext = originalFilename.substring(originalFilename.lastIndexOf('.'))
  const timestamp = Date.now()
  const random = Math.random().toString(36).substring(2, 8)
  return `${timestamp}_${random}${ext}`
}