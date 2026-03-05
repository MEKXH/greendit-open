import { createApp } from 'vue'
import { createPinia } from 'pinia'
import './index.css'
import './styles/highlight.css'
import App from './App.vue'
import router from './router'
import { useAuthStore } from './stores/auth'
import { usePerformanceOptimization } from './composables/usePerformanceOptimization'
import { logger } from './utils/logger'

const app = createApp(App)
const pinia = createPinia()

app.use(pinia)
app.use(router)

// Global error handler for better error catching
app.config.errorHandler = (err, _instance, info) => {
  logger.error('Vue Error', { component: 'App' }, err)
  logger.error('Component Error', { component: 'App' })
  logger.error('Error Info', { component: 'App', metadata: { info } })

  // Don't rethrow the error to prevent page crashes
  if (err instanceof TypeError && err.message.includes('vnode')) {
    logger.warn('Caught vnode error during component unmounting, continuing...')
    return
  }
}

// Initialize performance optimizations
const { initPerformanceOptimization } = usePerformanceOptimization()
initPerformanceOptimization()

// Initialize auth store asynchronously
const authStore = useAuthStore()
authStore.initializeAuth()

app.mount('#app')
