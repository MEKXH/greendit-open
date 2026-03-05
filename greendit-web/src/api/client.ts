/**
 * API 客户端配置
 * 统一的 axios 实例,包含请求/响应拦截器
 */

import axios, { type AxiosInstance, type InternalAxiosRequestConfig, type AxiosResponse } from 'axios'
import type { ApiResponse } from '@/types/api'

// 从环境变量获取API基础URL
const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1'

/**
 * 创建axios实例
 */
const apiClient: AxiosInstance = axios.create({
  baseURL: API_BASE_URL,
  timeout: 15000, // 15秒超时
  headers: {
    'Content-Type': 'application/json',
  },
})

/**
 * 请求拦截器
 * 在发送请求前添加认证token
 */
apiClient.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const accessToken = localStorage.getItem('auth_access_token')

    if (accessToken && config.headers) {
      config.headers.Authorization = `Bearer ${accessToken}`
    }

    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

/**
 * Token 刷新队列
 * 确保同一时间只有一个刷新请求，其他 401 请求排队等待
 */
let isRefreshing = false
let refreshSubscribers: ((token: string) => void)[] = []

function onTokenRefreshed(token: string) {
  refreshSubscribers.forEach(cb => cb(token))
  refreshSubscribers = []
}

function addRefreshSubscriber(cb: (token: string) => void) {
  refreshSubscribers.push(cb)
}

/**
 * 响应拦截器
 * 统一处理响应和错误
 */
apiClient.interceptors.response.use(
  (response: AxiosResponse<ApiResponse>) => {
    return response
  },
  async (error) => {
    const originalRequest = error.config

    // 如果是401错误且不是刷新token的请求,尝试刷新token
    if (error.response?.status === 401 && !originalRequest._retry) {
      originalRequest._retry = true

      // 如果已经在刷新中，排队等待
      if (isRefreshing) {
        return new Promise((resolve) => {
          addRefreshSubscriber((newToken: string) => {
            originalRequest.headers.Authorization = `Bearer ${newToken}`
            resolve(apiClient(originalRequest))
          })
        })
      }

      isRefreshing = true

      try {
        const refreshToken = localStorage.getItem('auth_refresh_token')

        if (!refreshToken) {
          handleLogout()
          return Promise.reject(error)
        }

        const response = await axios.post<ApiResponse<{ access_token: string }>>(
          `${API_BASE_URL}/auth/refresh`,
          { refresh_token: refreshToken }
        )

        const newAccessToken = response.data.data?.access_token

        if (newAccessToken) {
          localStorage.setItem('auth_access_token', newAccessToken)
          originalRequest.headers.Authorization = `Bearer ${newAccessToken}`

          // 通知所有排队的请求使用新 token
          onTokenRefreshed(newAccessToken)

          return apiClient(originalRequest)
        } else {
          handleLogout()
          return Promise.reject(error)
        }
      } catch (refreshError) {
        handleLogout()
        return Promise.reject(refreshError)
      } finally {
        isRefreshing = false
      }
    }

    return Promise.reject(error)
  }
)

/**
 * 处理登出逻辑
 */
function handleLogout() {
  // 清除本地存储
  localStorage.removeItem('auth_access_token')
  localStorage.removeItem('auth_refresh_token')
  localStorage.removeItem('auth_user')

  // 重定向到登录页
  // 注意: 这里使用window.location而不是router.push,因为这是一个独立的模块
  if (!window.location.pathname.includes('/login')) {
    window.location.href = '/login'
  }
}

export default apiClient
