/**
 * 类型转换工具函数
 * 用于在不同类型之间进行安全的转换，避免使用 as any
 */

import type { PrivacySettings } from '@/types/entities'
import type { UpdatePrivacySettingsRequest } from '@/types/api'
import type { AxiosError } from 'axios'

/**
 * 将 UpdatePrivacySettingsRequest (可选字段) 转换为 PrivacySettings (必填字段)
 * 使用默认值填充缺失的字段
 */
export function convertPrivacySettingsDTO(
  dto: UpdatePrivacySettingsRequest | undefined
): PrivacySettings {
  // 默认的隐私设置
  const defaults: PrivacySettings = {
    // 个人信息可见性
    is_profile_public: true,
    show_bio: true,
    show_online_status: true,
    show_email: false,
    show_created_at: true,

    // 个人详细信息
    show_age: false,
    show_gender: false,
    show_address: false,
    show_birthday: false,
    show_website: true,
    show_occupation: false,
    show_interests: true,

    // 内容可见性
    is_posts_public: true,
    is_comments_public: true,
    is_saved_posts_public: false,

    // 交互设置
    is_vote_history_public: false,
    allow_private_messages: true,
  }

  if (!dto) {
    return defaults
  }

  // 合并DTO和默认值，DTO中的字段会覆盖默认值
  return {
    // 个人信息可见性
    is_profile_public: dto.is_profile_public ?? defaults.is_profile_public,
    show_bio: dto.show_bio ?? defaults.show_bio,
    show_online_status: dto.show_online_status ?? defaults.show_online_status,
    show_email: dto.show_email ?? defaults.show_email,
    show_created_at: dto.show_created_at ?? defaults.show_created_at,

    // 个人详细信息
    show_age: dto.show_age ?? defaults.show_age,
    show_gender: dto.show_gender ?? defaults.show_gender,
    show_address: dto.show_address ?? defaults.show_address,
    show_birthday: dto.show_birthday ?? defaults.show_birthday,
    show_website: dto.show_website ?? defaults.show_website,
    show_occupation: dto.show_occupation ?? defaults.show_occupation,
    show_interests: dto.show_interests ?? defaults.show_interests,

    // 内容可见性
    is_posts_public: dto.is_posts_public ?? defaults.is_posts_public,
    is_comments_public: dto.is_comments_public ?? defaults.is_comments_public,
    is_saved_posts_public: dto.is_saved_posts_public ?? defaults.is_saved_posts_public,

    // 交互设置
    is_vote_history_public: dto.is_vote_history_public ?? defaults.is_vote_history_public,
    allow_private_messages: dto.allow_private_messages ?? defaults.allow_private_messages,
  }
}

/**
 * 检查错误是否为 Axios 错误
 */
export function isAxiosError(error: unknown): error is AxiosError {
  return (
    typeof error === 'object' &&
    error !== null &&
    'isAxiosError' in error &&
    (error as Record<string, unknown>).isAxiosError === true
  )
}

/**
 * 从错误对象中安全地获取响应状态码
 */
export function getErrorStatusCode(error: unknown): number | null {
  if (isAxiosError(error)) {
    return error.response?.status ?? null
  }
  return null
}

/**
 * 从错误对象中安全地获取错误消息
 */
export function getErrorMessage(error: unknown): string {
  if (isAxiosError(error)) {
    const data = error.response?.data as Record<string, unknown> | undefined
    const dataMessage = data?.message
    return typeof dataMessage === 'string' ? dataMessage : (error.message || '请求失败')
  }

  if (error instanceof Error) {
    return error.message
  }

  if (typeof error === 'string') {
    return error
  }

  return '未知错误'
}

/**
 * 检查错误是否为特定的 HTTP 状态码
 */
export function isErrorWithStatus(error: unknown, status: number): boolean {
  const statusCode = getErrorStatusCode(error)
  return statusCode === status
}

/**
 * 检查错误是否为 401 未授权错误
 */
export function isUnauthorizedError(error: unknown): boolean {
  return isErrorWithStatus(error, 401)
}

/**
 * 检查错误是否为 403 禁止访问错误
 */
export function isForbiddenError(error: unknown): boolean {
  return isErrorWithStatus(error, 403)
}

/**
 * 检查错误是否为认证相关错误 (401 or 403)
 */
export function isAuthError(error: unknown): boolean {
  return isUnauthorizedError(error) || isForbiddenError(error)
}

/**
 * 安全地将未知类型转换为数字
 */
export function toNumber(value: unknown, defaultValue = 0): number {
  if (typeof value === 'number') {
    return value
  }

  if (typeof value === 'string') {
    const parsed = Number(value)
    return isNaN(parsed) ? defaultValue : parsed
  }

  return defaultValue
}

/**
 * 安全地将未知类型转换为字符串
 */
export function toString(value: unknown, defaultValue = ''): string {
  if (value === null || value === undefined) {
    return defaultValue
  }

  if (typeof value === 'string') {
    return value
  }

  if (typeof value === 'number' || typeof value === 'boolean') {
    return String(value)
  }

  return defaultValue
}

/**
 * 安全地将未知类型转换为布尔值
 */
export function toBoolean(value: unknown, defaultValue = false): boolean {
  if (typeof value === 'boolean') {
    return value
  }

  if (typeof value === 'string') {
    const lower = value.toLowerCase()
    if (lower === 'true' || lower === '1' || lower === 'yes') {
      return true
    }
    if (lower === 'false' || lower === '0' || lower === 'no') {
      return false
    }
  }

  if (typeof value === 'number') {
    return value !== 0
  }

  return defaultValue
}
