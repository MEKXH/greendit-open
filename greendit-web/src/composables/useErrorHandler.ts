/**
 * 全局错误处理 Composable
 * 提供统一的错误处理和用户提示
 */

import { ref, type Ref } from 'vue'
import {
  withRetry,
  getFriendlyErrorMessage,
  isRetryableError,
  type RetryOptions,
} from '@/utils/errorRecovery'
import { isRequestCancelled } from '@/utils/requestCancellation'
import { apiLogger } from '@/utils/logger'
import { showError, showWarning, showSuccess } from './useToast'

/**
 * 错误处理选项
 */
export interface ErrorHandlerOptions {
  /**
   * 是否显示错误提示
   */
  showToast?: boolean

  /**
   * 是否记录日志
   */
  logError?: boolean

  /**
   * 自定义错误消息
   */
  customMessage?: string

  /**
   * 重试配置
   */
  retry?: Partial<RetryOptions>
}

/**
 * 全局错误处理 Hook
 */
export function useErrorHandler() {
  const error = ref<string | null>(null)
  const isRetrying = ref(false)

  /**
   * 处理错误
   */
  const handleError = (err: unknown, options: ErrorHandlerOptions = {}): void => {
    const {
      showToast = true,
      logError = true,
      customMessage,
    } = options

    // 如果是请求取消，忽略
    if (isRequestCancelled(err)) {
      return
    }

    // 获取友好的错误消息
    const message = customMessage || getFriendlyErrorMessage(err)
    error.value = message

    // 记录日志
    if (logError) {
      apiLogger.error('Error occurred', undefined, err)
    }

    // 显示错误提示
    if (showToast) {
      showError(message, {
        duration: 4000,
        dismissible: true,
      })
    }
  }

  /**
   * 清除错误
   */
  const clearError = (): void => {
    error.value = null
  }

  /**
   * 执行带错误处理的异步函数
   */
  const executeWithErrorHandling = async <T>(
    fn: () => Promise<T>,
    options: ErrorHandlerOptions = {}
  ): Promise<T | null> => {
    clearError()

    try {
      if (options.retry) {
        isRetrying.value = true
        const result = await withRetry(fn, {
          ...options.retry,
          onRetry: (err, attempt) => {
            apiLogger.info('Retrying request', {
              metadata: { attempt, maxRetries: options.retry?.maxRetries }
            })

            // 显示重试提示
            if (options.showToast !== false) {
              const maxRetries = options.retry?.maxRetries || 3
              showWarning(`请求失败，正在重试 (${attempt}/${maxRetries})...`, {
                duration: 2000,
                id: 'retry-toast',
              })
            }

            if (options.retry?.onRetry) {
              options.retry.onRetry(err, attempt)
            }
          },
        })
        isRetrying.value = false
        return result
      } else {
        return await fn()
      }
    } catch (err) {
      isRetrying.value = false
      handleError(err, options)
      return null
    }
  }

  /**
   * 检查错误是否可重试
   */
  const checkRetryable = (err: unknown): boolean => {
    return isRetryableError(err)
  }

  return {
    error,
    isRetrying,
    handleError,
    clearError,
    executeWithErrorHandling,
    checkRetryable,
  }
}

/**
 * 创建一个带错误处理的异步操作 Hook
 *
 * @example
 * ```ts
 * const { execute, isLoading, error } = useAsyncOperation(
 *   async (id: number) => {
 *     const response = await apiClient.get(`/api/posts/${id}`)
 *     return response.data
 *   },
 *   {
 *     retry: { maxRetries: 3 },
 *     showToast: true
 *   }
 * )
 *
 * // 使用
 * const data = await execute(123)
 * ```
 */
export function useAsyncOperation<T extends (...args: any[]) => Promise<any>>(
  fn: T,
  options: ErrorHandlerOptions = {}
) {
  const isLoading = ref(false)
  const { error, isRetrying, clearError, executeWithErrorHandling } = useErrorHandler()

  const execute = async (...args: Parameters<T>): Promise<Awaited<ReturnType<T>> | null> => {
    isLoading.value = true
    clearError()

    try {
      const result = await executeWithErrorHandling(
        () => fn(...args),
        options
      )
      return result as Awaited<ReturnType<T>> | null
    } finally {
      isLoading.value = false
    }
  }

  return {
    execute,
    isLoading,
    isRetrying,
    error,
    clearError,
  }
}

/**
 * 用于表单提交的错误处理 Hook
 *
 * @example
 * ```ts
 * const { submit, isSubmitting, error, fieldErrors } = useFormSubmit(
 *   async (data) => {
 *     const response = await apiClient.post('/api/posts', data)
 *     return response.data
 *   }
 * )
 *
 * const handleSubmit = async () => {
 *   const result = await submit(formData)
 *   if (result) {
 *     // 提交成功
 *   }
 * }
 * ```
 */
export function useFormSubmit<T extends (...args: any[]) => Promise<any>>(
  submitFn: T,
  options: ErrorHandlerOptions = {}
) {
  const isSubmitting = ref(false)
  const fieldErrors: Ref<Record<string, string>> = ref({})
  const { error, clearError } = useErrorHandler()

  const submit = async (...args: Parameters<T>): Promise<Awaited<ReturnType<T>> | null> => {
    isSubmitting.value = true
    clearError()
    fieldErrors.value = {}

    try {
      const result = await submitFn(...args)

      // 显示成功提示（如果配置了）
      if (options.showToast !== false && options.customMessage) {
        showSuccess(options.customMessage, {
          duration: 3000,
          dismissible: true,
        })
      }

      return result
    } catch (err: any) {
      // 处理验证错误（422）
      if (err.response?.status === 422 && err.response?.data?.errors) {
        fieldErrors.value = err.response.data.errors

        // 显示验证错误提示
        if (options.showToast !== false) {
          showError('表单验证失败，请检查输入', {
            duration: 4000,
            dismissible: true,
          })
        }
      } else {
        // 设置通用错误
        const message = getFriendlyErrorMessage(err)
        error.value = message

        if (options.logError !== false) {
          apiLogger.error('Form submit error', undefined, err)
        }

        // 显示错误提示
        if (options.showToast !== false) {
          showError(message, {
            duration: 4000,
            dismissible: true,
          })
        }
      }
      return null
    } finally {
      isSubmitting.value = false
    }
  }

  const clearFieldError = (field: string): void => {
    delete fieldErrors.value[field]
  }

  return {
    submit,
    isSubmitting,
    error,
    fieldErrors,
    clearError,
    clearFieldError,
  }
}
