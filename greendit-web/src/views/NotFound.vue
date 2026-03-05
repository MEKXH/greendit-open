<template>
  <div class="min-h-screen bg-green-50 dark:bg-background flex items-center justify-center py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full text-center">
      <div class="mb-8">
        <div class="mx-auto h-24 w-24 text-primary mb-4">
          <AlertTriangle class="w-full h-full" />
        </div>
        <h1 class="text-6xl font-bold text-foreground mb-2">404</h1>
        <h2 class="text-2xl font-semibold text-card-foreground mb-4">页面未找到</h2>
        <p class="text-muted-foreground mb-8">
          抱歉，您访问的页面不存在或已被移动。
        </p>
      </div>

      <div class="space-y-4">
        <Button as-child class="bg-primary hover:bg-primary/90 text-primary-foreground">
          <router-link to="/">
            <Home class="w-5 h-5 mr-2" />
            返回首页
          </router-link>
        </Button>

        <div class="text-center">
          <Button @click="goBack" variant="link" class="p-0">
            或者返回上一页
          </Button>
        </div>
      </div>

      <div class="mt-12">
        <p class="text-sm text-muted-foreground">
          如果您认为这是一个错误，请
          <a href="/contact-us" class="text-primary hover:text-green-500 dark:hover:text-green-300">联系我们</a>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { AlertTriangle, Home } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'

const router = useRouter()

const goBack = () => {
  if (window.history.length > 1) {
    router.go(-1)
  } else {
    router.push('/')
  }
}
</script>