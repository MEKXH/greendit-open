/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_API_BASE_URL: string
  readonly VITE_API_PROXY_TARGET: string
  readonly VITE_APP_TITLE: string
  readonly VITE_APP_VERSION: string
  readonly VITE_APP_DESCRIPTION: string
  readonly VITE_DEBUG_ENABLED: string
  readonly VITE_LOG_LEVEL: 'debug' | 'info' | 'warn' | 'error'
  readonly VITE_FEATURE_NOTIFICATIONS: string
  readonly VITE_FEATURE_MESSAGES: string
  readonly VITE_FEATURE_COMMUNITIES: string
  readonly VITE_ENABLE_PERFORMANCE_MONITORING: string
  readonly VITE_SHOW_DEBUG_INFO: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
