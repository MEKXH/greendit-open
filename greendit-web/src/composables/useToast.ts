/**
 * Toast 通知 Composable
 * 提供统一的 toast 通知接口，封装 vue-sonner
 */

import { toast as sonnerToast } from 'vue-sonner'

/**
 * Toast 类型
 */
export type ToastType = 'success' | 'error' | 'warning' | 'info' | 'loading'

/**
 * Toast 选项
 */
export interface ToastOptions {
  /**
   * Toast 的唯一标识（可用于更新或关闭特定 toast）
   */
  id?: string | number

  /**
   * 显示时长（毫秒），默认 4000ms
   */
  duration?: number

  /**
   * 描述文本（副标题）
   */
  description?: string

  /**
   * 是否可关闭
   */
  dismissible?: boolean

  /**
   * 自定义操作按钮
   */
  action?: {
    label: string
    onClick: () => void
  }

  /**
   * 关闭回调
   */
  onDismiss?: () => void

  /**
   * 自动关闭回调
   */
  onAutoClose?: () => void
}

/**
 * Toast Promise 选项
 */
export interface ToastPromiseOptions<T> {
  loading: string
  success: string | ((data: T) => string)
  error: string | ((error: any) => string)
}

/**
 * Toast 通知 Hook
 *
 * @example
 * ```ts
 * const { success, error, warning } = useToast()
 *
 * // 成功提示
 * success('操作成功')
 *
 * // 错误提示
 * error('操作失败，请重试')
 *
 * // 带描述的提示
 * warning('警告', { description: '这是一个警告信息' })
 *
 * // 异步操作提示
 * promise(
 *   fetchData(),
 *   {
 *     loading: '加载中...',
 *     success: '加载成功',
 *     error: '加载失败'
 *   }
 * )
 * ```
 */
export function useToast() {
  /**
   * 显示成功提示
   */
  const success = (message: string, options?: ToastOptions): string | number => {
    return sonnerToast.success(message, options)
  }

  /**
   * 显示错误提示
   */
  const error = (message: string, options?: ToastOptions): string | number => {
    return sonnerToast.error(message, options)
  }

  /**
   * 显示警告提示
   */
  const warning = (message: string, options?: ToastOptions): string | number => {
    return sonnerToast.warning(message, options)
  }

  /**
   * 显示信息提示
   */
  const info = (message: string, options?: ToastOptions): string | number => {
    return sonnerToast.info(message, options)
  }

  /**
   * 显示加载提示
   */
  const loading = (message: string, options?: ToastOptions): string | number => {
    return sonnerToast.loading(message, options)
  }

  /**
   * 显示普通提示
   */
  const message = (msg: string, options?: ToastOptions): string | number => {
    return sonnerToast(msg, options)
  }

  /**
   * 异步操作提示
   *
   * @example
   * ```ts
   * const { promise } = useToast()
   *
   * promise(
   *   apiClient.post('/api/posts', data),
   *   {
   *     loading: '提交中...',
   *     success: '提交成功',
   *     error: (err) => err.message || '提交失败'
   *   }
   * )
   * ```
   */
  const promise = <T>(
    promiseOrFunction: Promise<T> | (() => Promise<T>),
    options: ToastPromiseOptions<T>
  ): void => {
    sonnerToast.promise<T>(promiseOrFunction, options)
  }

  /**
   * 关闭指定的 toast
   */
  const dismiss = (toastId?: string | number): void => {
    sonnerToast.dismiss(toastId)
  }

  /**
   * 更新指定的 toast
   */
  const update = (
    toastId: string | number,
    type: ToastType,
    msg: string,
    options?: ToastOptions
  ): void => {
    // vue-sonner 不直接支持 update，需要先关闭再显示新的
    dismiss(toastId)

    switch (type) {
      case 'success':
        success(msg, { ...options, id: toastId })
        break
      case 'error':
        error(msg, { ...options, id: toastId })
        break
      case 'warning':
        warning(msg, { ...options, id: toastId })
        break
      case 'info':
        info(msg, { ...options, id: toastId })
        break
      case 'loading':
        loading(msg, { ...options, id: toastId })
        break
      default:
        message(msg, { ...options, id: toastId })
    }
  }

  return {
    success,
    error,
    warning,
    info,
    loading,
    message,
    promise,
    dismiss,
    update,
  }
}

/**
 * 快捷方法：直接导出 toast 函数供非组件使用
 *
 * @example
 * ```ts
 * import { showSuccess, showError } from '@/composables/useToast'
 *
 * showSuccess('操作成功')
 * showError('操作失败')
 * ```
 */
export const showSuccess = (message: string, options?: ToastOptions): string | number => {
  return sonnerToast.success(message, options)
}

export const showError = (message: string, options?: ToastOptions): string | number => {
  return sonnerToast.error(message, options)
}

export const showWarning = (message: string, options?: ToastOptions): string | number => {
  return sonnerToast.warning(message, options)
}

export const showInfo = (message: string, options?: ToastOptions): string | number => {
  return sonnerToast.info(message, options)
}

export const showLoading = (message: string, options?: ToastOptions): string | number => {
  return sonnerToast.loading(message, options)
}

export const showMessage = (message: string, options?: ToastOptions): string | number => {
  return sonnerToast(message, options)
}

export const dismissToast = (toastId?: string | number): void => {
  sonnerToast.dismiss(toastId)
}

/**
 * 显示异步操作提示（快捷方法）
 */
export const showPromiseToast = <T>(
  promiseOrFunction: Promise<T> | (() => Promise<T>),
  options: ToastPromiseOptions<T>
): void => {
  sonnerToast.promise<T>(promiseOrFunction, options)
}
