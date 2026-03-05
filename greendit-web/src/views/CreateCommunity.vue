<template>
  <div class="container max-w-4xl mx-auto px-3 sm:px-4 py-4">
    <!-- 页面标题 -->
    <div class="mb-3">
      <h1 class="text-xl md:text-2xl font-bold mb-1 text-foreground">创建新社区</h1>
      <p class="text-sm text-muted-foreground">建立你的专属社区空间</p>
    </div>

    <!-- 预览卡片 - 置顶 -->
    <Card class="mb-4 shadow-sm">
      <CardContent class="p-3 sm:p-4">
        <h3 class="text-sm font-semibold text-foreground mb-2 flex items-center gap-1">
          <Eye class="h-3 w-3" />
          实时预览
        </h3>

        <div class="border rounded-lg overflow-hidden bg-muted/20">
          <!-- Banner Preview -->
          <div v-if="form.banner" class="relative h-20 bg-cover bg-center"
            :style="{ backgroundImage: `url(${form.banner})` }">
          </div>
          <div v-else
            class="h-20 bg-linear-to-r from-green-100 to-green-200 dark:from-green-900/30 dark:to-green-800/30"></div>

          <!-- Community Info -->
          <div class="p-4">
            <div class="flex items-center space-x-3 mb-2">
              <div
                class="relative w-12 h-12 rounded-full overflow-hidden bg-green-100 dark:bg-green-900/30 flex items-center justify-center shrink-0">
                <img v-if="form.avatar" :src="form.avatar" alt="Community avatar" class="w-full h-full object-cover" />
                <span v-else class="text-lg font-bold text-primary">
                  {{ form.name ? form.name.charAt(0).toUpperCase() : 'C' }}
                </span>
              </div>
              <div class="min-w-0 flex-1">
                <div class="font-medium text-lg truncate">
                  g/{{ form.name || 'communityname' }}
                </div>
                <div class="text-sm text-muted-foreground truncate">
                  {{ form.name ? form.name.charAt(0).toUpperCase() + form.name.slice(1) + '社区' : '社区标题' }}
                </div>
              </div>
            </div>

            <p class="text-sm text-muted-foreground mb-2 leading-relaxed">
              {{ form.description || '社区描述将显示在这里...' }}
            </p>

            <div class="flex flex-wrap items-center gap-2">
              <Badge variant="secondary" class="text-xs">
                <Globe class="h-3 w-3 mr-1" />公开
              </Badge>
            </div>
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- 表单 -->
    <Card>
      <form @submit.prevent="handleSubmit">
        <CardContent class="p-3 sm:p-4 md:p-6 space-y-3">
          <!-- Basic Info -->
          <div class="space-y-3">
            <h3 class="text-sm font-semibold text-foreground border-b pb-2">基本信息</h3>

            <!-- Images Upload -->
            <div class="grid sm:grid-cols-2 gap-4 mb-3">
              <!-- Avatar Upload -->
              <div class="space-y-2">
                <Label class="text-xs font-medium flex items-center gap-1">
                  <User class="h-3 w-3" />
                  社区头像
                </Label>
                <div class="flex items-center gap-3">
                  <div class="relative">
                    <div
                      class="w-12 h-12 rounded-full overflow-hidden bg-green-100 dark:bg-green-900/30 flex items-center justify-center">
                      <img v-if="form.avatar" :src="form.avatar" alt="Avatar" class="w-full h-full object-cover" />
                      <span v-else class="text-sm font-bold text-primary">
                        {{ form.name ? form.name.charAt(0).toUpperCase() : 'C' }}
                      </span>
                    </div>
                    <input ref="avatarInput" type="file" accept="image/*" class="hidden" @change="handleAvatarChange" />
                    <Button type="button" size="sm" variant="outline"
                      class="absolute -bottom-1 -right-1 rounded-full w-6 h-6 p-0 border-green-600 text-green-600 hover:bg-green-50"
                      @click="($refs.avatarInput as HTMLInputElement)?.click()">
                      <Camera class="w-3 h-3" />
                    </Button>
                  </div>
                  <div class="flex-1">
                    <p class="text-xs text-muted-foreground">点击相机图标上传头像</p>
                    <p class="text-xs text-muted-foreground">推荐 256x256 像素，最大5MB</p>
                  </div>
                </div>
              </div>

              <!-- Banner Upload -->
              <div class="space-y-2">
                <Label class="text-xs font-medium flex items-center gap-1">
                  <Image class="h-3 w-3" />
                  社区横幅
                </Label>
                <div class="space-y-2">
                  <div
                    class="relative h-16 rounded-lg overflow-hidden border-2 border-dashed border-muted-foreground/25 hover:border-muted-foreground/50 cursor-pointer"
                    @click="($refs.bannerInput as HTMLInputElement)?.click()">
                    <div v-if="form.banner" class="h-full bg-cover bg-center"
                      :style="{ backgroundImage: `url(${form.banner})` }">
                      <div class="absolute inset-0 bg-black/20 flex items-center justify-center">
                        <Camera class="w-4 h-4 text-white" />
                      </div>
                    </div>
                    <div v-else class="h-full flex items-center justify-center bg-muted/30">
                      <div class="text-center">
                        <Camera class="w-4 h-4 mx-auto text-muted-foreground mb-1" />
                        <p class="text-xs text-muted-foreground">点击上传横幅图片</p>
                      </div>
                    </div>
                    <input ref="bannerInput" type="file" accept="image/*" class="hidden" @change="handleBannerChange" />
                  </div>
                  <p class="text-xs text-muted-foreground">推荐 1200x300 像素，最大10MB</p>
                </div>
              </div>
            </div>

            <div class="space-y-2">
              <Label for="name" class="text-xs font-medium flex items-center gap-1">
                <Hash class="h-3 w-3" />
                社区名称 <span class="text-red-500">*</span>
              </Label>
              <div class="relative">
                <span class="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground text-xs">g/</span>
                <Input id="name" v-model="form.name" class="pl-8 h-9 text-sm" placeholder="输入社区名称" maxlength="50"
                  required @input="validateName" />
              </div>
              <div class="flex justify-between text-xs text-muted-foreground">
                <CharacterCount :current="form.name.length" :max="50" />
                <span v-if="nameError" class="text-destructive">{{ nameError }}</span>
              </div>
            </div>

            <div class="space-y-2">
              <Label for="description" class="text-xs font-medium flex items-center gap-1">
                <FileText class="h-3 w-3" />
                社区描述 <span class="text-red-500">*</span>
              </Label>
              <Textarea id="description" v-model="form.description" class="text-sm min-h-20"
                placeholder="简要描述社区的主题和目标..." maxlength="500" required />
              <div class="flex justify-end">
                <CharacterCount :current="form.description.length" :max="500" />
              </div>
            </div>
          </div>

          <!-- 注意事项 -->
          <div class="space-y-3">
            <h3 class="text-sm font-semibold text-foreground border-b pb-1">注意事项</h3>
            <div class="p-3 bg-muted/20 rounded-lg">
              <div class="text-xs text-muted-foreground space-y-1">
                <p>• 社区创建后将自动设置为公开状态</p>
                <p>• 创建者将成为社区管理员</p>
                <p>• 创建成功后将自动订阅该社区</p>
              </div>
            </div>
          </div>

          <!-- Rules -->
          <div class="space-y-3">
            <Label for="rules" class="text-xs font-medium flex items-center gap-1">
              <BookOpen class="h-3 w-3" />
              社区规则 (可选)
            </Label>
            <Textarea id="rules" v-model="rulesText" class="text-sm min-h-25"
              placeholder="1. 保持友善和尊重&#10;2. 发布相关内容&#10;3. 不要发布垃圾信息" />
            <p class="text-xs text-muted-foreground">每行一条规则</p>
          </div>

          <!-- Terms Agreement -->
          <div class="flex items-start space-x-2 p-3 bg-muted/20 rounded-lg border">
            <Checkbox id="agree-terms" v-model="form.agreeTerms" required class="mt-0.5 shrink-0" />
            <div class="text-xs leading-relaxed">
              <span class="whitespace-nowrap">我同意遵守</span>
              <a href="/terms" class="text-primary hover:underline whitespace-nowrap">服务条款</a>
              <span class="whitespace-nowrap">和</span>
              <a href="/community-guidelines" class="text-primary hover:underline whitespace-nowrap">社区准则</a>
              <span>，并承诺负责任地管理这个社区。</span>
            </div>
          </div>
        </CardContent>

        <CardFooter class="px-4 md:px-6 py-3 flex flex-col sm:flex-row gap-2 sm:justify-between">
          <Button variant="ghost" type="button" @click="$router.push('/communities')" size="sm"
            class="w-full sm:w-auto">
            取消
          </Button>
          <Button type="submit" :disabled="isSubmitting || !isFormValid" size="sm"
            class="w-full sm:w-auto bg-primary hover:bg-primary/90 text-primary-foreground">
            <div v-if="isSubmitting" class="flex items-center">
              <div class="animate-spin rounded-full h-3 w-3 border-2 border-transparent border-t-current mr-2"></div>
              创建中...
            </div>
            <span v-else>创建社区</span>
          </Button>
        </CardFooter>
      </form>
    </Card>

    <!-- 错误提示 -->
    <div v-if="error" class="mt-4">
      <Card class="border-destructive">
        <CardContent class="pt-4">
          <div class="text-sm text-destructive flex items-center gap-2">
            <AlertTriangle class="h-4 w-4" />
            {{ error }}
          </div>
        </CardContent>
      </Card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Checkbox } from '@/components/ui/checkbox'
import { Card, CardContent, CardFooter } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Hash, FileText, Globe, AlertTriangle, BookOpen, Eye, Camera, User, Image } from 'lucide-vue-next'
import CharacterCount from '@/components/common/CharacterCount.vue'
import { useCommunityStore } from '@/stores/community'
import { toast } from 'vue-sonner'
import * as uploadApi from '@/api/upload'
import { validateImageFile, createImagePreview } from '@/api/upload'

const router = useRouter()
const communityStore = useCommunityStore()

const isSubmitting = ref(false)
const error = ref('')
const nameError = ref('')
const rulesText = ref('')

const form = ref({
  name: '',
  description: '',
  agreeTerms: false,
  // 保留这些字段用于预览，但不会发送到后端
  title: '',
  avatar: '',
  banner: ''
})

const isFormValid = computed(() => {
  return form.value.name &&
    form.value.description &&
    form.value.agreeTerms &&
    !nameError.value
})

const validateName = () => {
  const name = form.value.name.toLowerCase()

  nameError.value = ''

  if (name.length < 3) {
    nameError.value = '社区名称至少需要3个字符'
    return
  }

  if (name.length > 50) {
    nameError.value = '社区名称不能超过50个字符'
    return
  }

  // 更新验证规则以匹配后端：支持字母、数字、下划线、连字符和中文字符
  if (!/^[a-z0-9_\-\u4e00-\u9fff]+$/.test(name)) {
    nameError.value = '只能包含字母、数字、下划线、连字符和中文字符'
    return
  }

  // 检查是否以字母或中文开头
  if (!/^[a-z\u4e00-\u9fff]/.test(name)) {
    nameError.value = '社区名称必须以字母或中文开头'
    return
  }

  // 更新保留名称列表以匹配后端
  const reservedNames = [
    'admin', 'api', 'www', 'mail', 'ftp', 'localhost', 'test',
    'user', 'users', 'post', 'posts', 'comment', 'comments',
    'community', 'communities', 'auth', 'login', 'register',
    'settings', 'help', 'about', 'contact', 'support', 'blog',
    'news', 'popular', 'hot', 'trending', 'new', 'top', 'all',
  ]
  if (reservedNames.includes(name)) {
    nameError.value = '社区名称不能使用保留字'
    return
  }
}

const handleAvatarChange = async (event: Event) => {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return

  try {
    // 验证图片文件 (最大 5MB)
    const validation = validateImageFile(file, 5)
    if (!validation.valid) {
      toast.error(validation.error || '图片验证失败')
      return
    }

    // 创建本地预览
    const previewUrl = await createImagePreview(file)
    form.value.avatar = previewUrl

    // 上传到服务器
    toast.loading('正在上传头像...', { id: 'avatar-upload' })
    const uploadResult = await uploadApi.uploadImage(file)

    // 使用上传后的URL替换本地预览
    form.value.avatar = uploadResult.url

    toast.success('头像上传成功！', { id: 'avatar-upload' })

  } catch (error: any) {
    console.error('头像上传失败:', error)
    toast.error(error.message || '头像上传失败，请重试')

    // 上传失败时清除预览
    form.value.avatar = ''
  }

  // 清空input以便重复选择同一文件
  target.value = ''
}

const handleBannerChange = async (event: Event) => {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return

  try {
    // 验证图片文件 (最大 10MB)
    const validation = validateImageFile(file, 10)
    if (!validation.valid) {
      toast.error(validation.error || '图片验证失败')
      return
    }

    // 创建本地预览
    const previewUrl = await createImagePreview(file)
    form.value.banner = previewUrl

    // 上传到服务器
    toast.loading('正在上传横幅...', { id: 'banner-upload' })
    const uploadResult = await uploadApi.uploadImage(file)

    // 使用上传后的URL替换本地预览
    form.value.banner = uploadResult.url

    toast.success('横幅上传成功！', { id: 'banner-upload' })

  } catch (error: any) {
    console.error('横幅上传失败:', error)
    toast.error(error.message || '横幅上传失败，请重试')

    // 上传失败时清除预览
    form.value.banner = ''
  }

  // 清空input以便重复选择同一文件
  target.value = ''
}

const handleSubmit = async () => {
  try {
    error.value = ''
    isSubmitting.value = true

    // 后端需要 name, description, rules, icon, banner
    const communityData = {
      name: form.value.name.toLowerCase(),
      description: form.value.description,
      rules: rulesText.value.trim() || undefined, // 后端期望字符串而非数组
      icon: form.value.avatar || undefined,       // 头像URL（可选）
      banner: form.value.banner || undefined,     // 横幅URL（可选）
    }

    const newCommunity = await communityStore.createCommunity(communityData)

    toast.success('社区创建成功！')
    router.push(`/g/${newCommunity.name}`)

  } catch (err: any) {
    const errorMessage = err.response?.data?.message || err.message || '创建社区失败'
    error.value = errorMessage
    toast.error(errorMessage)
  } finally {
    isSubmitting.value = false
  }
}
</script>