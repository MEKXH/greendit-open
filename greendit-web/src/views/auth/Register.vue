<template>
  <div
    class="min-h-screen flex items-center justify-center py-12 px-4 sm:px-6 lg:px-8 relative overflow-hidden bg-background">
    <!-- 社区主题背景 (Greendit) -->
    <div class="absolute inset-0 z-0 pointer-events-none overflow-hidden bg-green-50/40 dark:bg-background">

      <!-- 动态飘落的代表性图标 (点赞、话题、收藏、通知、聊天等) -->
      <div class="absolute inset-0 w-full h-full">
        <!-- 基础层: 原有 4 个 -->
        <!-- 喜欢/点赞 (Heart) -->
        <svg
          class="absolute top-[-10%] left-[10%] animate-fall animation-delay-0 text-green-500/20 dark:text-green-500/10 w-12 h-12"
          xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"
          stroke-linecap="round" stroke-linejoin="round">
          <path
            d="M19 14c1.49-1.46 3-3.21 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.76 0-3 .5-4.5 2-1.5-1.5-2.74-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4.05 3 5.5l7 7Z" />
        </svg>
        <!-- 标签/话题 (Hash) -->
        <svg
          class="absolute top-[-10%] left-[40%] animate-fall-slow animation-delay-2000 text-green-600/15 dark:text-green-400/10 w-10 h-10 opacity-70"
          xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"
          stroke-linecap="round" stroke-linejoin="round">
          <line x1="4" x2="20" y1="9" y2="9" />
          <line x1="4" x2="20" y1="15" y2="15" />
          <line x1="10" x2="8" y1="3" y2="21" />
          <line x1="16" x2="14" y1="3" y2="21" />
        </svg>
        <!-- 收藏 (Bookmark) -->
        <svg
          class="absolute top-[-10%] left-[70%] animate-fall animation-delay-4000 text-primary/20 dark:text-primary/10 w-10 h-10"
          xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"
          stroke-linecap="round" stroke-linejoin="round">
          <path d="m19 21-7-4-7 4V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2v16z" />
        </svg>
        <!-- 通知 (Bell) -->
        <svg
          class="absolute top-[-10%] left-[85%] animate-fall-slow animation-delay-1000 text-green-500/15 dark:text-green-500/5 w-8 h-8 opacity-60"
          xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"
          stroke-linecap="round" stroke-linejoin="round">
          <path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9" />
          <path d="M10.3 21a1.94 1.94 0 0 0 3.4 0" />
        </svg>

        <!-- 增加层: 增加更多的图标以提升密度 -->
        <!-- 评论 (Message) -->
        <svg
          class="absolute top-[-10%] left-[25%] animate-fall-slow animation-delay-3000 text-green-500/20 dark:text-green-500/10 w-14 h-14 opacity-50"
          xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"
          stroke-linecap="round" stroke-linejoin="round">
          <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" />
        </svg>
        <!-- 分享 (Share) -->
        <svg
          class="absolute top-[-10%] left-[55%] animate-fall animation-delay-500 text-green-600/15 dark:text-green-400/10 w-8 h-8 opacity-80"
          xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"
          stroke-linecap="round" stroke-linejoin="round">
          <circle cx="18" cy="5" r="3" />
          <circle cx="6" cy="12" r="3" />
          <circle cx="18" cy="19" r="3" />
          <line x1="8.59" x2="15.42" y1="13.51" y2="17.49" />
          <line x1="15.41" x2="8.59" y1="6.51" y2="10.49" />
        </svg>
        <!-- 搜索 (Search) -->
        <svg
          class="absolute top-[-10%] left-[80%] animate-fall-slow animation-delay-4500 text-primary/10 dark:text-primary/10 w-12 h-12 opacity-40"
          xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"
          stroke-linecap="round" stroke-linejoin="round">
          <circle cx="11" cy="11" r="8" />
          <path d="m21 21-4.3-4.3" />
        </svg>
        <!-- 用户 (User) -->
        <svg
          class="absolute top-[-10%] left-[5%] animate-fall animation-delay-2500 text-green-500/15 dark:text-green-500/5 w-10 h-10 opacity-70"
          xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"
          stroke-linecap="round" stroke-linejoin="round">
          <path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2" />
          <circle cx="12" cy="7" r="4" />
        </svg>
        <!-- 小红心 (Heart Small) -->
        <svg
          class="absolute top-[-10%] left-[65%] animate-fall animation-delay-1500 text-green-500/25 dark:text-green-500/15 w-6 h-6 opacity-90"
          xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"
          stroke-linecap="round" stroke-linejoin="round">
          <path
            d="M19 14c1.49-1.46 3-3.21 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.76 0-3 .5-4.5 2-1.5-1.5-2.74-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4.05 3 5.5l7 7Z" />
        </svg>
        <!-- 书签小 (Bookmark Small) -->
        <svg
          class="absolute top-[-10%] left-[30%] animate-fall-slow animation-delay-3500 text-primary/15 dark:text-primary/10 w-7 h-7 opacity-60"
          xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"
          stroke-linecap="round" stroke-linejoin="round">
          <path d="m19 21-7-4-7 4V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2v16z" />
        </svg>
      </div>

      <!-- 抽象的帖子流与交流气泡 (象征 Reddit/论坛) -->
      <div class="absolute inset-x-0 bottom-0 h-[60vh] flex justify-center opacity-60 dark:opacity-30">
        <!-- 帖子骨架卡片 1 -->
        <div
          class="absolute bottom-[20%] left-[5%] transform -rotate-6 animate-float-up animation-delay-1000 w-64 h-32 bg-white/50 dark:bg-card/20 backdrop-blur-sm rounded-xl border border-green-600/10 dark:border-green-500/10 shadow-sm p-4 flex flex-col gap-3">
          <div class="flex items-center gap-2">
            <div class="w-8 h-8 rounded-full bg-green-600/10 dark:bg-green-500/20"></div>
            <div class="w-24 h-3 rounded bg-green-600/10 dark:bg-green-500/20"></div>
          </div>
          <div class="w-full h-4 rounded bg-foreground/5 dark:bg-foreground/10"></div>
          <div class="w-3/4 h-4 rounded bg-foreground/5 dark:bg-foreground/10"></div>
        </div>

        <!-- 帖子骨架卡片 2 -->
        <div
          class="absolute top-[10%] right-[8%] transform rotate-12 animate-float-up animation-delay-3000 w-56 h-40 bg-white/50 dark:bg-card/20 backdrop-blur-sm rounded-xl border border-green-600/10 dark:border-green-500/10 shadow-sm p-4 flex flex-col gap-3">
          <div class="w-full h-16 rounded bg-primary/5 dark:bg-primary/10"></div>
          <div class="w-full h-3 rounded bg-foreground/5 dark:bg-foreground/10 mt-2"></div>
          <div class="w-4/5 h-3 rounded bg-foreground/5 dark:bg-foreground/10"></div>
        </div>

        <!-- 对话气泡 -->
        <div class="absolute text-green-600/10 dark:text-green-500/10 animate-pulse-slow bottom-[40%] left-[25%]">
          <svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 24 24" fill="currentColor">
            <path d="M20 2H4c-1.1 0-2 .9-2 2v18l4-4h14c1.1 0 2-.9 2-2V4c0-1.1-.9-2-2-2z"></path>
          </svg>
        </div>
        <div
          class="absolute text-primary/10 dark:text-primary/5 animate-pulse-slow animation-delay-2000 top-[30%] right-[30%] -scale-x-100">
          <svg xmlns="http://www.w3.org/2000/svg" width="48" height="48" viewBox="0 0 24 24" fill="currentColor">
            <path d="M20 2H4c-1.1 0-2 .9-2 2v18l4-4h14c1.1 0 2-.9 2-2V4c0-1.1-.9-2-2-2z"></path>
          </svg>
        </div>
      </div>
    </div>

    <!-- 注册卡片 -->
    <Card class="w-full max-w-[420px] relative z-10 border shadow-sm dark:shadow-none bg-card/95 backdrop-blur-md">
      <CardHeader class="text-center pt-8 pb-4 px-6 md:px-8">
        <div
          class="mx-auto h-12 w-12 bg-green-50 dark:bg-green-500/10 rounded-xl flex items-center justify-center mb-4 ring-1 ring-green-500/20 dark:ring-green-500/30">
          <Sprout class="w-6 h-6 text-green-600 dark:text-green-500" />
        </div>
        <CardTitle class="text-2xl font-bold tracking-tight text-foreground mb-1.5">加入 Greendit</CardTitle>
        <CardDescription class="text-sm">
          创建一个新账号，连接世界
        </CardDescription>
      </CardHeader>

      <CardContent class="px-6 md:px-8 pb-8">
        <form class="space-y-4" @submit.prevent="handleSubmit">
          <div class="space-y-3">
            <div class="space-y-1.5">
              <Label for="username" class="text-sm font-medium">用户名</Label>
              <div class="relative group">
                <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                  <User class="h-4 w-4 text-muted-foreground group-focus-within:text-foreground transition-colors" />
                </div>
                <Input id="username" v-model="form.username" type="text" placeholder="设置您的用户名" required maxlength="21"
                  pattern="[a-zA-Z0-9_]+" class="pl-9 h-10 bg-background focus:bg-background transition-colors" />
              </div>
            </div>

            <div class="space-y-1.5">
              <Label for="email" class="text-sm font-medium">邮箱</Label>
              <div class="relative group">
                <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                  <Mail class="h-4 w-4 text-muted-foreground group-focus-within:text-foreground transition-colors" />
                </div>
                <Input id="email" v-model="form.email" type="email" placeholder="输入邮箱地址" required
                  class="pl-9 h-10 bg-background focus:bg-background transition-colors" />
              </div>
            </div>

            <div class="space-y-1.5">
              <Label for="password" class="text-sm font-medium">密码</Label>
              <div class="relative group">
                <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                  <Lock class="h-4 w-4 text-muted-foreground group-focus-within:text-foreground transition-colors" />
                </div>
                <Input id="password" v-model="form.password" :type="showPassword ? 'text' : 'password'"
                  placeholder="设置 8 位以上的密码" required minlength="8"
                  class="pl-9 pr-9 h-10 bg-background focus:bg-background transition-colors" />
                <Button type="button" variant="ghost" size="sm"
                  class="absolute right-1 top-1/2 -translate-y-1/2 h-8 w-8 p-0 text-muted-foreground hover:text-foreground"
                  @click="showPassword = !showPassword" :aria-label="showPassword ? '隐藏密码' : '显示密码'">
                  <Eye v-if="!showPassword" class="h-4 w-4" />
                  <EyeOff v-else class="h-4 w-4" />
                </Button>
              </div>
            </div>

            <div class="space-y-1.5">
              <Label for="confirmPassword" class="text-sm font-medium">确认密码</Label>
              <div class="relative group">
                <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                  <ShieldCheck
                    class="h-4 w-4 text-muted-foreground group-focus-within:text-foreground transition-colors" />
                </div>
                <Input id="confirmPassword" v-model="form.confirmPassword"
                  :type="showConfirmPassword ? 'text' : 'password'" placeholder="请再次输入密码确认" required
                  class="pl-9 pr-9 h-10 bg-background focus:bg-background transition-colors" />
                <Button type="button" variant="ghost" size="sm"
                  class="absolute right-1 top-1/2 -translate-y-1/2 h-8 w-8 p-0 text-muted-foreground hover:text-foreground"
                  @click="showConfirmPassword = !showConfirmPassword"
                  :aria-label="showConfirmPassword ? '隐藏确认密码' : '显示确认密码'">
                  <Eye v-if="!showConfirmPassword" class="h-4 w-4" />
                  <EyeOff v-else class="h-4 w-4" />
                </Button>
              </div>
            </div>
          </div>

          <div class="flex items-center space-x-2 pt-2">
            <Checkbox id="agree-terms" v-model="form.agreeTerms" required class="rounded-[4px]" />
            <Label for="agree-terms" class="text-sm text-muted-foreground cursor-pointer">
              我已阅读并同意
              <a href="/terms" class="text-foreground hover:text-green-600 transition-colors">用户协议</a>
              和
              <a href="/privacy-policy" class="text-foreground hover:text-green-600 transition-colors">隐私政策</a>
            </Label>
          </div>

          <Button type="submit" :disabled="isLoading || !isFormValid"
            class="w-full h-10 mt-2 bg-green-600 hover:bg-green-700 text-white rounded-lg transition-colors font-medium flex items-center justify-center disabled:opacity-70">
            <span v-if="isLoading" class="flex items-center">
              <Loader2 class="animate-spin h-4 w-4 mr-2" />
              注册中...
            </span>
            <span v-else class="flex items-center">
              创建账号
            </span>
          </Button>

          <Alert v-if="error" variant="destructive" class="mt-3 rounded-lg py-2.5">
            <AlertDescription class="text-sm flex items-center">
              <AlertCircle class="w-4 h-4 mr-2 shrink-0" />
              {{ error }}
            </AlertDescription>
          </Alert>

          <div class="pt-4 mt-4 border-t border-border text-center">
            <p class="text-sm text-muted-foreground">
              已有账号？
              <router-link to="/login"
                class="font-medium text-green-600 hover:text-green-700 dark:hover:text-green-500 transition-colors">
                立即登录
              </router-link>
            </p>
          </div>
        </form>
      </CardContent>
    </Card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Checkbox } from '@/components/ui/checkbox'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { useAuthStore } from '@/stores/auth'
import { Eye, EyeOff, Sprout, User, Lock, Mail, ShieldCheck, Loader2, AlertCircle } from 'lucide-vue-next'

const router = useRouter()
const authStore = useAuthStore()

const form = ref({
  username: '',
  email: '',
  password: '',
  confirmPassword: '',
  agreeTerms: false
})

const showPassword = ref(false)
const showConfirmPassword = ref(false)

const isLoading = ref(false)
const error = ref('')

const isFormValid = computed(() => {
  return form.value.username &&
    form.value.email &&
    form.value.password &&
    form.value.confirmPassword &&
    form.value.password === form.value.confirmPassword &&
    form.value.agreeTerms
})

const handleSubmit = async () => {
  if (form.value.password !== form.value.confirmPassword) {
    error.value = '密码不匹配'
    return
  }

  try {
    error.value = ''
    isLoading.value = true

    await authStore.register({
      username: form.value.username,
      email: form.value.email,
      password: form.value.password
    })

    router.push('/')

  } catch (err) {
    error.value = err instanceof Error ? err.message : '注册失败'
  } finally {
    isLoading.value = false
  }
}
</script>

<style scoped>
@keyframes float {
  0% {
    transform: translateY(0px) rotate(-12deg);
  }

  50% {
    transform: translateY(-20px) rotate(-10deg);
  }

  100% {
    transform: translateY(0px) rotate(-12deg);
  }
}

.animate-float {
  animation: float 20s ease-in-out infinite;
}

@keyframes pan-bg {
  0% {
    transform: scale(1) translate(0, 0);
  }

  50% {
    transform: scale(1.05) translate(-10px, 10px);
  }

  100% {
    transform: scale(1) translate(0, 0);
  }
}

.animate-pan-bg {
  animation: pan-bg 40s ease-in-out infinite;
  transform-origin: center;
}

.animation-delay-1000 {
  animation-delay: 1s;
}

.animation-delay-2000 {
  animation-delay: 2s;
}

.animation-delay-3000 {
  animation-delay: 3s;
}
</style>