/**
 * logging system
 * Provides structured, contextual logging with proper error tracking
 */

const LogLevel = {
  TRACE: 0,
  DEBUG: 1,
  INFO: 2,
  WARN: 3,
  ERROR: 4,
  FATAL: 5,
} as const

type LogLevel = typeof LogLevel[keyof typeof LogLevel]

export interface LogContext {
  // 基础标识
  userId?: string
  sessionId?: string
  requestId?: string
  traceId?: string

  // 技术层面
  component?: string
  module?: string
  action?: string
  functionName?: string
  componentName?: string

  // API相关
  httpMethod?: string
  httpUrl?: string
  httpStatus?: number
  apiEndpoint?: string
  userAgent?: string
  ipAddress?: string
  duration?: number

  // 用户行为相关
  userAction?: string
  targetType?: 'post' | 'comment' | 'community' | 'user' | 'message' | 'conversation' | 'vote' | 'save'
  targetId?: string | number
  source?: 'web' | 'mobile' | 'api' | 'service'
  page?: string
  referrer?: string

  // 业务相关
  entityType?: string
  entityId?: string | number
  communityId?: string | number
  isAuthenticated?: boolean
  permission?: string

  // 技术细节
  errorType?: string
  errorCode?: string | number
  retryCount?: number
  cacheHit?: boolean
  isRetry?: boolean

  // 性能相关
  operationType?: string
  executionTime?: number
  memoryUsage?: number
  networkLatency?: number

  // 兼容性 - 保持向后兼容
  metadata?: Record<string, any>
}

export interface LogEntry {
  timestamp: string
  level: LogLevel
  levelName: string
  message: string
  context?: LogContext
  error?: {
    name: string
    message: string
    stack?: string
    code?: string | number
  }
  data?: any
  tags?: string[]
}

class Logger {
  private static instance: Logger
  private currentLevel: LogLevel
  private globalContext: LogContext = {}
  private readonly levelNames = {
    [LogLevel.TRACE]: 'TRACE',
    [LogLevel.DEBUG]: 'DEBUG',
    [LogLevel.INFO]: 'INFO',
    [LogLevel.WARN]: 'WARN',
    [LogLevel.ERROR]: 'ERROR',
    [LogLevel.FATAL]: 'FATAL',
  }

  private constructor() {
    const isDev = import.meta.env.DEV
    const configLevel = import.meta.env.VITE_LOG_LEVEL as string

    // Map string levels to enum
    const levelMap: Record<string, LogLevel> = {
      trace: LogLevel.TRACE,
      debug: LogLevel.DEBUG,
      info: LogLevel.INFO,
      warn: LogLevel.WARN,
      error: LogLevel.ERROR,
      fatal: LogLevel.FATAL,
    }

    this.currentLevel = levelMap[configLevel?.toLowerCase()] ?? (isDev ? LogLevel.DEBUG : LogLevel.WARN)
  }

  static getInstance(): Logger {
    if (!Logger.instance) {
      Logger.instance = new Logger()
    }
    return Logger.instance
  }

  setGlobalContext(context: Partial<LogContext>): void {
    this.globalContext = { ...this.globalContext, ...context }
  }

  clearGlobalContext(): void {
    this.globalContext = {}
  }

  private shouldLog(level: LogLevel): boolean {
    return level >= this.currentLevel
  }

  private createLogEntry(
    level: LogLevel,
    message: string,
    context?: LogContext,
    data?: any,
    error?: Error | any,
    tags?: string[]
  ): LogEntry {
    const entry: LogEntry = {
      timestamp: new Date().toISOString(),
      level,
      levelName: this.levelNames[level],
      message,
      context: { ...this.globalContext, ...context },
      data,
      tags,
    }

    if (error) {
      entry.error = {
        name: error.name || 'Error',
        message: error.message || String(error),
        stack: error.stack,
        code: error.code,
      }
    }

    return entry
  }

  private formatForConsole(entry: LogEntry): any[] {
    const { timestamp, levelName, message, context, data, error } = entry
    const prefix = `[${timestamp}] ${levelName}`
    const contextStr = context?.component ? `[${context.component}]` : ''

    const logMessage = `${prefix} ${contextStr} ${message}`
    const logData: any[] = [logMessage]

    if (data !== undefined) {
      logData.push(data)
    }

    if (error) {
      logData.push({ error })
    }

    if (context && Object.keys(context).length > 0) {
      logData.push({ context })
    }

    return logData
  }

  private output(entry: LogEntry): void {
    if (!this.shouldLog(entry.level)) return

    const consoleArgs = this.formatForConsole(entry)

    switch (entry.level) {
      case LogLevel.TRACE:
      case LogLevel.DEBUG:
        console.debug(...consoleArgs)
        break
      case LogLevel.INFO:
        console.info(...consoleArgs)
        break
      case LogLevel.WARN:
        console.warn(...consoleArgs)
        break
      case LogLevel.ERROR:
      case LogLevel.FATAL:
        console.error(...consoleArgs)
        break
    }

    // In production, you might want to send logs to external service
    if (entry.level >= LogLevel.ERROR && !import.meta.env.DEV) {
      this.sendToErrorTracking(entry)
    }
  }

  private sendToErrorTracking(_entry: LogEntry): void {
    // Placeholder for error tracking service integration
    // e.g., Sentry, LogRocket, etc.
  }

  trace(message: string, context?: LogContext, data?: any): void {
    this.output(this.createLogEntry(LogLevel.TRACE, message, context, data))
  }

  debug(message: string, context?: LogContext, data?: any): void {
    this.output(this.createLogEntry(LogLevel.DEBUG, message, context, data))
  }

  info(message: string, context?: LogContext, data?: any): void {
    this.output(this.createLogEntry(LogLevel.INFO, message, context, data))
  }

  warn(message: string, context?: LogContext, data?: any): void {
    this.output(this.createLogEntry(LogLevel.WARN, message, context, data))
  }

  error(message: string, context?: LogContext, error?: Error | any, data?: any): void {
    this.output(this.createLogEntry(LogLevel.ERROR, message, context, data, error))
  }

  fatal(message: string, context?: LogContext, error?: Error | any, data?: any): void {
    this.output(this.createLogEntry(LogLevel.FATAL, message, context, data, error))
  }

  // Performance logging
  time(label: string, context?: LogContext): void {
    console.time(label)
    this.debug(`Timer started: ${label}`, context)
  }

  timeEnd(label: string, context?: LogContext): void {
    console.timeEnd(label)
    this.debug(`Timer ended: ${label}`, context)
  }

  // Module-specific logger factory
  createModuleLogger(module: string): ModuleLogger {
    return new ModuleLogger(this, module)
  }
}

class ModuleLogger {
  private logger: Logger
  private module: string

  constructor(logger: Logger, module: string) {
    this.logger = logger
    this.module = module
  }

  private getContext(context?: LogContext): LogContext {
    return { ...context, module: this.module }
  }

  trace(message: string, context?: LogContext, data?: any): void {
    this.logger.trace(message, this.getContext(context), data)
  }

  debug(message: string, context?: LogContext, data?: any): void {
    this.logger.debug(message, this.getContext(context), data)
  }

  info(message: string, context?: LogContext, data?: any): void {
    this.logger.info(message, this.getContext(context), data)
  }

  warn(message: string, context?: LogContext, data?: any): void {
    this.logger.warn(message, this.getContext(context), data)
  }

  error(message: string, context?: LogContext, error?: Error | any, data?: any): void {
    this.logger.error(message, this.getContext(context), error, data)
  }

  fatal(message: string, context?: LogContext, error?: Error | any, data?: any): void {
    this.logger.fatal(message, this.getContext(context), error, data)
  }

  time(label: string, context?: LogContext): void {
    this.logger.time(`${this.module}:${label}`, this.getContext(context))
  }

  timeEnd(label: string, context?: LogContext): void {
    this.logger.timeEnd(`${this.module}:${label}`, this.getContext(context))
  }
}

// Create singleton logger instance
const loggerInstance = Logger.getInstance()

// Export main logger instance
export const logger = loggerInstance

// Export pre-configured module loggers for common use cases
export const apiLogger = loggerInstance.createModuleLogger('API')
export const routerLogger = loggerInstance.createModuleLogger('Router')
export const storeLogger = loggerInstance.createModuleLogger('Store')
export const authLogger = loggerInstance.createModuleLogger('Auth')
export const componentLogger = loggerInstance.createModuleLogger('Component')

// Utility functions for common logging patterns

// 便捷函数：创建API相关日志上下文
export const createApiContext = (options: {
  method: string
  url: string
  status?: number
  duration?: number
  userId?: string
  requestId?: string
}): LogContext => ({
  httpMethod: options.method,
  httpUrl: options.url,
  httpStatus: options.status,
  duration: options.duration,
  userId: options.userId,
  requestId: options.requestId,
  apiEndpoint: new URL(options.url, window.location.origin).pathname,
  source: 'web'
})

// 便捷函数：创建用户行为日志上下文
export const createUserActionContext = (options: {
  userId: string
  action: string
  targetType?: LogContext['targetType']
  targetId?: string | number
  communityId?: string | number
  page?: string
  metadata?: Record<string, any>
}): LogContext => ({
  userId: options.userId,
  userAction: options.action,
  targetType: options.targetType,
  targetId: options.targetId,
  communityId: options.communityId,
  page: options.page,
  isAuthenticated: true,
  source: 'web',
  metadata: options.metadata
})

// 便捷函数：创建错误日志上下文
export const createErrorContext = (options: {
  userId?: string
  errorType?: string
  errorCode?: string | number
  componentName?: string
  functionName?: string
  isRetry?: boolean
  retryCount?: number
  metadata?: Record<string, any>
}): LogContext => ({
  userId: options.userId,
  errorType: options.errorType,
  errorCode: options.errorCode,
  componentName: options.componentName,
  functionName: options.functionName,
  isRetry: options.isRetry,
  retryCount: options.retryCount,
  metadata: options.metadata
})

// 便捷函数：创建性能日志上下文
export const createPerformanceContext = (options: {
  operation: string
  executionTime: number
  userId?: string
  operationType?: string
  memoryUsage?: number
  cacheHit?: boolean
  metadata?: Record<string, any>
}): LogContext => ({
  userId: options.userId,
  operationType: options.operationType,
  executionTime: options.executionTime,
  memoryUsage: options.memoryUsage,
  cacheHit: options.cacheHit,
  metadata: options.metadata
})

// 更新现有函数以使用新的上下文结构
export const logApiRequest = (method: string, url: string, context?: LogContext) => {
  const apiContext = createApiContext({ method, url })
  apiLogger.info(`${method} ${url}`, { ...apiContext, ...context, action: 'api_request' })
}

export const logApiResponse = (method: string, url: string, status: number, duration?: number, context?: LogContext) => {
  const level = status >= 400 ? 'error' : status >= 300 ? 'warn' : 'info'
  const message = `${method} ${url} - ${status}`
  const apiContext = createApiContext({ method, url, status, duration })
  const logContext = { ...apiContext, ...context, action: 'api_response' }

  switch (level) {
    case 'error':
      apiLogger.error(message, logContext)
      break
    case 'warn':
      apiLogger.warn(message, logContext)
      break
    case 'info':
    default:
      apiLogger.info(message, logContext)
      break
  }
}

export const logApiError = (method: string, url: string, error: Error, context?: LogContext) => {
  const apiContext = createApiContext({ method, url })
  const errorContext = createErrorContext({
    errorType: error.name,
    componentName: context?.componentName,
    metadata: { ...context?.metadata, url, method }
  })

  apiLogger.error(`${method} ${url} - API Error`, {
    ...apiContext,
    ...errorContext,
    ...context,
    action: 'api_error'
  }, error)
}

export const logUserAction = (action: string, userId?: string, targetType?: LogContext['targetType'], targetId?: string | number, metadata?: Record<string, any>) => {
  if (!userId) {
    logger.warn(`User action without userId: ${action}`, { action, targetType, targetId, metadata })
    return
  }

  const userContext = createUserActionContext({
    userId,
    action,
    targetType,
    targetId,
    page: window.location.pathname,
    metadata
  })

  logger.info(`User action: ${action}`, userContext)
}

export const logPerformance = (operation: string, duration: number, context?: LogContext) => {
  const perfContext = createPerformanceContext({
    operation,
    executionTime: duration,
    operationType: 'performance',
    userId: context?.userId,
    cacheHit: context?.cacheHit
  })

  logger.info(`Performance: ${operation} took ${duration}ms`, { ...perfContext, ...context })
}

// 新增：业务操作日志函数
export const logBusinessOperation = (operation: string, entityType: string, entityId: string | number, userId?: string, additionalData?: Record<string, any>) => {
  const businessContext: LogContext = {
    userId,
    userAction: operation,
    entityType,
    entityId,
    source: 'web',
    page: window.location.pathname,
    isAuthenticated: !!userId,
    metadata: additionalData
  }

  logger.info(`Business operation: ${operation} ${entityType}:${entityId}`, businessContext)
}

// 新增：缓存操作日志函数
export const logCacheOperation = (operation: 'hit' | 'miss' | 'set' | 'delete', key: string, entityType?: string, userId?: string) => {
  const cacheContext: LogContext = {
    userId,
    userAction: `cache_${operation}`,
    entityType,
    cacheHit: operation === 'hit',
    targetId: key,
    metadata: { cacheKey: key, operation }
  }

  const level = operation === 'miss' ? 'debug' : operation === 'hit' ? 'debug' : 'info'
  logger[level](`Cache ${operation}: ${key}`, cacheContext)
}

// Export types and enums for external use
export { LogLevel }