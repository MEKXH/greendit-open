import path from 'node:path'
import tailwindcss from '@tailwindcss/vite'
import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'

// https://vite.dev/config/
export default defineConfig(({ command }) => {
  // Load .env file (without mode suffix) in the current working directory.
  const env = loadEnv('', process.cwd(), '')

  return {
    plugins: [vue(), tailwindcss()],
    resolve: {
      alias: {
        '@': path.resolve(__dirname, './src'),
      },
    },
    server: {
      host: '0.0.0.0',
      proxy: {
        '/api': {
          target: env.VITE_API_PROXY_TARGET || 'http://localhost:8080',
          changeOrigin: true,
          secure: false,
        },
      },
    },
    build: {
      // Remove console statements in production
      minify: 'esbuild',
      rollupOptions: {
        output: {
          // Better chunk splitting for optimal loading
          manualChunks: {
            vendor: ['vue', 'vue-router', 'pinia'],
            ui: ['lucide-vue-next', '@vueuse/core'],
          },
        },
      },
    },
    esbuild: {
      // Remove console statements in production builds
      drop: command === 'build' ? ['console', 'debugger'] : [],
    },
  }
})