import { ref, reactive } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { componentLogger } from '@/utils/logger'

// WebSocket消息类型
export const MessageType = {
  CHAT: 'chat',
  NOTIFICATION: 'notification',
  ONLINE_STATUS: 'online_status',
  TYPING: 'typing',
  READ: 'read',
  REVOKE: 'revoke',
  PING: 'ping',
  PONG: 'pong'
} as const

export type MessageType = typeof MessageType[keyof typeof MessageType]

// WebSocket消息接口
export interface WSMessage {
  type: MessageType
  from?: number
  to?: number
  message_id?: number
  content?: string
  timestamp: number
  data?: any
}

// 连接状态
export const ConnectionStatus = {
  DISCONNECTED: 'disconnected',
  CONNECTING: 'connecting',
  CONNECTED: 'connected',
  RECONNECTING: 'reconnecting',
  ERROR: 'error'
} as const

export type ConnectionStatus = typeof ConnectionStatus[keyof typeof ConnectionStatus]

// WebSocket管理器类
class WebSocketManager {
  private ws: WebSocket | null = null
  private reconnectTimer: number | null = null
  private heartbeatTimer: number | null = null
  private messageQueue: WSMessage[] = []
  private subscribers = new Map<string, Set<(message: WSMessage) => void>>()
  private reconnectAttempts = 0
  private maxReconnectAttempts = 5
  private reconnectDelay = 1000
  private isManualClose = false

  // 响应式状态
  status = ref<ConnectionStatus>(ConnectionStatus.DISCONNECTED)
  lastError = ref<string>('')
  connectionInfo = reactive({
    url: '',
    connectedAt: '',
    userId: 0
  })

  // 获取WebSocket URL
  private getWebSocketUrl(): string {
    // 从环境变量获取API服务器地址
    const apiUrl = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'
    const url = new URL(apiUrl)
    const wsProtocol = url.protocol === 'https:' ? 'wss:' : 'ws:'

    const wsUrl = `${wsProtocol}//${url.host}/api/v1/messages/connect`
    return wsUrl
  }

  
  // 获取认证Token
  private getAuthToken(): string {
    try {
      const authStore = useAuthStore()
      const token = authStore.accessToken

      if (!token) {
        componentLogger.error('No authentication token found', {
          userId: String(this.connectionInfo.userId),
          action: 'no_auth_token'
        })
      }

      return token || ''
    } catch (error) {
      componentLogger.error('Failed to access auth store', {
        action: 'auth_store_access_error'
      }, error)
      return ''
    }
  }

  // 连接WebSocket
  connect(): Promise<void> {
    return new Promise((resolve, reject) => {
      if (this.ws && this.ws.readyState === WebSocket.OPEN) {
        resolve()
        return
      }

      const token = this.getAuthToken()
      if (!token) {
        const error = 'No authentication token available'
        this.lastError.value = error
        this.status.value = ConnectionStatus.ERROR
        reject(new Error(error))
        return
      }

      // 使用环境变量配置的服务器地址
      const wsUrl = this.getWebSocketUrl()
      const url = `${wsUrl}?token=${encodeURIComponent(token)}`
      this.connectionInfo.url = url

      try {
        this.status.value = ConnectionStatus.CONNECTING
        this.isManualClose = false

        componentLogger.info('Connecting to WebSocket', {
          action: 'websocket_connect_start',
          metadata: { url }
        })

        // 创建WebSocket连接
        this.ws = new WebSocket(url)
        this.setupWebSocketEvents(resolve, reject)

      } catch (error) {
        this.status.value = ConnectionStatus.ERROR
        this.lastError.value = `WebSocket connection failed: ${wsUrl}`
        componentLogger.error('WebSocket connection failed', {
          userId: String(this.connectionInfo.userId),
          action: 'websocket_connect_failed',
          metadata: { wsUrl }
        }, error)
        reject(error)
      }
    })
  }


  // 断开连接
  disconnect() {
    this.isManualClose = true
    this.clearReconnectTimer()
    this.stopHeartbeat()

    if (this.ws) {
      this.ws.close(1000, 'Manual disconnect')
      this.ws = null
    }

    this.status.value = ConnectionStatus.DISCONNECTED
    this.connectionInfo.connectedAt = ''
    this.messageQueue = []

    componentLogger.info('WebSocket manually disconnected', {
      userId: String(this.connectionInfo.userId),
      action: 'websocket_manual_disconnect'
    })
  }

  // 发送消息
  send(message: Omit<WSMessage, 'timestamp'>): boolean {
    const wsMessage: WSMessage = {
      ...message,
      timestamp: Date.now()
    }

    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      try {
        this.ws.send(JSON.stringify(wsMessage))
        componentLogger.debug('WebSocket message sent', {
          userId: String(this.connectionInfo.userId),
          action: 'websocket_message_sent',
          metadata: { type: message.type, to: message.to }
        })
        return true
      } catch (error) {
        componentLogger.error('Failed to send WebSocket message', {
          userId: String(this.connectionInfo.userId),
          action: 'websocket_send_error',
          metadata: { type: message.type }
        }, error)
        return false
      }
    } else {
      // 连接未就绪，将消息加入队列
      this.messageQueue.push(wsMessage)
      componentLogger.debug('WebSocket message queued', {
        userId: String(this.connectionInfo.userId),
        action: 'websocket_message_queued',
        metadata: { type: message.type, queueLength: this.messageQueue.length }
      })
      return false
    }
  }

  // 订阅消息
  subscribe(type: MessageType, callback: (message: WSMessage) => void) {
    const key = type.toString()
    if (!this.subscribers.has(key)) {
      this.subscribers.set(key, new Set())
    }
    this.subscribers.get(key)!.add(callback)

    // 返回取消订阅函数
    return () => {
      const subscribers = this.subscribers.get(key)
      if (subscribers) {
        subscribers.delete(callback)
        if (subscribers.size === 0) {
          this.subscribers.delete(key)
        }
      }
    }
  }

  // 订阅所有消息
  subscribeAll(callback: (message: WSMessage) => void) {
    const key = '*'
    if (!this.subscribers.has(key)) {
      this.subscribers.set(key, new Set())
    }
    this.subscribers.get(key)!.add(callback)

    return () => {
      const subscribers = this.subscribers.get(key)
      if (subscribers) {
        subscribers.delete(callback)
        if (subscribers.size === 0) {
          this.subscribers.delete(key)
        }
      }
    }
  }

  // 处理接收到的消息
  private handleMessage(message: WSMessage) {
    componentLogger.debug('WebSocket message received', {
      userId: String(this.connectionInfo.userId),
      action: 'websocket_message_received',
      metadata: { type: message.type, from: message.from }
    })

    // 处理心跳消息
    if (message.type === MessageType.PING) {
      this.send({
        type: MessageType.PONG,
        content: 'pong'
      })
      return
    }

    // 通知订阅者
    this.notifySubscribers(message)
  }

  // 通知订阅者
  private notifySubscribers(message: WSMessage) {
    // 通知特定类型的订阅者
    const typeKey = message.type.toString()
    const typeSubscribers = this.subscribers.get(typeKey)
    if (typeSubscribers) {
      typeSubscribers.forEach(callback => {
        try {
          callback(message)
        } catch (error) {
          componentLogger.error('Subscriber callback error', {
            userId: String(this.connectionInfo.userId),
            action: 'websocket_subscriber_error',
            metadata: { type: message.type }
          }, error)
        }
      })
    }

    // 通知所有消息的订阅者
    const allSubscribers = this.subscribers.get('*')
    if (allSubscribers) {
      allSubscribers.forEach(callback => {
        try {
          callback(message)
        } catch (error) {
          componentLogger.error('All-subscriber callback error', {
            userId: String(this.connectionInfo.userId),
            action: 'websocket_all_subscriber_error',
            metadata: { type: message.type }
          }, error)
        }
      })
    }
  }

  // 发送队列中的消息
  private flushMessageQueue() {
    while (this.messageQueue.length > 0 && this.ws && this.ws.readyState === WebSocket.OPEN) {
      const message = this.messageQueue.shift()
      if (message) {
        try {
          this.ws.send(JSON.stringify(message))
        } catch (error) {
          componentLogger.error('Failed to send queued message', {
            userId: String(this.connectionInfo.userId),
            action: 'websocket_queue_send_error'
          }, error)
          // 将消息重新放回队列
          this.messageQueue.unshift(message)
          break
        }
      }
    }
  }

  // 安排重连
  private scheduleReconnect() {
    if (this.reconnectAttempts >= this.maxReconnectAttempts) {
      componentLogger.error('Max reconnect attempts reached', {
        userId: String(this.connectionInfo.userId),
        action: 'websocket_reconnect_failed',
        metadata: { attempts: this.reconnectAttempts }
      })
      this.status.value = ConnectionStatus.ERROR
      this.lastError.value = 'Failed to reconnect after maximum attempts'
      return
    }

    this.status.value = ConnectionStatus.RECONNECTING
    const delay = this.reconnectDelay * Math.pow(2, this.reconnectAttempts)

    componentLogger.info('Scheduling WebSocket reconnect', {
      userId: String(this.connectionInfo.userId),
      action: 'websocket_schedule_reconnect',
      metadata: {
        attempt: this.reconnectAttempts + 1,
        delay
      }
    })

    this.reconnectTimer = window.setTimeout(() => {
      this.reconnectAttempts++
      this.connect().catch(error => {
        componentLogger.error('WebSocket reconnect failed', {
          userId: String(this.connectionInfo.userId),
          action: 'websocket_reconnect_error',
          metadata: { attempt: this.reconnectAttempts }
        }, error)
      })
    }, delay)
  }

  // 清除重连定时器
  private clearReconnectTimer() {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer)
      this.reconnectTimer = null
    }
  }

  // 启动心跳
  private startHeartbeat() {
    this.stopHeartbeat()
    this.heartbeatTimer = window.setInterval(() => {
      if (this.ws && this.ws.readyState === WebSocket.OPEN) {
        this.send({
          type: MessageType.PING,
          content: 'ping'
        })
      }
    }, 30000) // 每30秒发送一次心跳
  }

  // 停止心跳
  private stopHeartbeat() {
    if (this.heartbeatTimer) {
      clearInterval(this.heartbeatTimer)
      this.heartbeatTimer = null
    }
  }

  // 检查连接是否活跃
  isConnected(): boolean {
    return this.status.value === ConnectionStatus.CONNECTED &&
      this.ws?.readyState === WebSocket.OPEN
  }

  // 获取连接状态
  getStatus(): ConnectionStatus {
    return this.status.value
  }

  // 请求推送离线消息
  private requestOfflineMessages(): void {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      const requestMessage = {
        type: 'request_offline_messages',
        timestamp: Date.now()
      }
      this.ws.send(JSON.stringify(requestMessage))
      componentLogger.debug('Requested offline messages', {
        userId: String(this.connectionInfo.userId),
        action: 'request_offline_messages'
      })
    }
  }

  // 设置WebSocket事件处理器
  private setupWebSocketEvents(resolve: (value: void | PromiseLike<void>) => void, reject: (reason?: any) => void): void {
    this.ws!.onopen = () => {
      this.status.value = ConnectionStatus.CONNECTED
      this.connectionInfo.connectedAt = new Date().toISOString()
      this.reconnectAttempts = 0
      this.lastError.value = ''

      const authStore = useAuthStore()
      this.connectionInfo.userId = authStore.user?.id || 0

      componentLogger.info('WebSocket connected', {
        userId: String(this.connectionInfo.userId),
        action: 'websocket_connected',
        metadata: { url: this.connectionInfo.url }
      })

      // 发送队列中的消息
      this.flushMessageQueue()

      // 启动心跳
      this.startHeartbeat()

      // 请求推送离线消息
      this.requestOfflineMessages()

      resolve()
    }

    this.ws!.onmessage = (event) => {
      try {
        const message: WSMessage = JSON.parse(event.data)
        this.handleMessage(message)
      } catch (error) {
        componentLogger.error('Failed to parse WebSocket message', {
          userId: String(this.connectionInfo.userId),
          action: 'websocket_parse_error',
          metadata: { data: event.data }
        }, error)
      }
    }

    this.ws!.onclose = (event) => {
      this.status.value = ConnectionStatus.DISCONNECTED
      this.connectionInfo.connectedAt = ''

      componentLogger.info('WebSocket closed', {
        userId: String(this.connectionInfo.userId),
        action: 'websocket_closed',
        metadata: {
          code: event.code,
          reason: event.reason,
          wasClean: event.wasClean
        }
      })

      // 清理心跳
      this.stopHeartbeat()

      // 如果不是手动关闭，尝试重连
      if (!this.isManualClose) {
        this.scheduleReconnect()
      }


    }

    this.ws!.onerror = (error) => {
      this.status.value = ConnectionStatus.ERROR
      this.lastError.value = `WebSocket connection failed: ${this.connectionInfo.url}`

      componentLogger.error('WebSocket error', {
        userId: String(this.connectionInfo.userId),
        action: 'websocket_error',
        metadata: { url: this.connectionInfo.url }
      }, error)

      reject(error)
    }
  }
}

// 创建全局WebSocket管理器实例
export const wsManager = new WebSocketManager()

// 导出WebSocket管理器类以供扩展使用
export { WebSocketManager }

// 导出WebSocket连接的composable

export function useWebSocket() {
  return {
    status: wsManager.status,
    lastError: wsManager.lastError,
    connectionInfo: wsManager.connectionInfo,
    connect: () => wsManager.connect(),
    disconnect: () => wsManager.disconnect(),
    send: (message: Omit<WSMessage, 'timestamp'>) => wsManager.send(message),
    subscribe: (type: MessageType, callback: (message: WSMessage) => void) => wsManager.subscribe(type, callback),
    subscribeAll: (callback: (message: WSMessage) => void) => wsManager.subscribeAll(callback),
    isConnected: () => wsManager.isConnected()
  }
}

// 私信专用WebSocket composable
export function useMessageWebSocket() {
  const { status, lastError, connectionInfo, connect, disconnect, send, subscribe, subscribeAll, isConnected } = useWebSocket()

  // 发送私信
  const sendDirectMessage = (toUserId: number, content: string, subject?: string, messageType: string = 'text') => {
    return send({
      type: MessageType.CHAT,
      to: toUserId,
      content,
      data: {
        message_type: messageType,
        subject: subject || ''
      }
    })
  }

  // 发送正在输入状态
  const sendTyping = (toUserId: number, isTyping: boolean = true) => {
    return send({
      type: MessageType.TYPING,
      to: toUserId,
      content: isTyping ? 'typing' : 'stop_typing'
    })
  }

  // 发送已读回执
  const sendReadReceipt = (messageId: number, toUserId: number) => {
    return send({
      type: MessageType.READ,
      to: toUserId,
      message_id: messageId,
      content: 'read'
    })
  }

  // 订阅私信消息
  const onMessage = (callback: (message: WSMessage) => void) => {
    return subscribe(MessageType.CHAT, callback)
  }

  // 订阅正在输入状态
  const onTyping = (callback: (message: WSMessage) => void) => {
    return subscribe(MessageType.TYPING, callback)
  }

  // 订阅已读回执
  const onRead = (callback: (message: WSMessage) => void) => {
    return subscribe(MessageType.READ, callback)
  }

  // 订阅在线状态变化
  const onOnlineStatus = (callback: (message: WSMessage) => void) => {
    return subscribe(MessageType.ONLINE_STATUS, callback)
  }

  return {
    // 基础功能
    status,
    lastError,
    connectionInfo,
    connect,
    disconnect,
    isConnected,

    // 私信专用功能
    sendDirectMessage,
    sendTyping,
    sendReadReceipt,

    // 订阅方法
    onMessage,
    onTyping,
    onRead,
    onOnlineStatus,

    // 通用订阅
    subscribe,
    subscribeAll
  }
}