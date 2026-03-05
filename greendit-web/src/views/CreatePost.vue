<template>
  <div class="max-w-3xl mx-auto px-3 sm:px-4">
    <!-- Header -->
    <div class="mb-4">
      <h1 class="text-xl font-semibold text-foreground">创建帖子</h1>
    </div>

    <!-- Main Form -->
    <div class="bg-card rounded-lg border border-border">
      <form @submit.prevent="handleSubmit" class="p-3 sm:p-4 space-y-4">
        <!-- Community Selection -->
        <div>
          <Label class="text-sm font-medium text-foreground">发布到社区</Label>
          <Select v-model="selectedCommunity" @change="handleCommunityChange" :disabled="isLoadingCommunities">
            <SelectTrigger class="mt-1 h-9 border-border">
              <SelectValue placeholder="选择社区">
                <span v-if="selectedCommunity" class="flex items-center">
                  <span class="text-muted-foreground text-sm">g/</span><span class="font-medium">{{ selectedCommunity
                  }}</span>
                </span>
                <span v-else-if="isLoadingCommunities" class="flex items-center text-muted-foreground">
                  <div class="animate-spin rounded-full h-4 w-4 border border-current border-t-transparent mr-2"></div>
                  加载社区中...
                </span>
              </SelectValue>
            </SelectTrigger>
            <SelectContent>
              <!-- Loading State -->
              <div v-if="isLoadingCommunities" class="p-2 text-center text-sm text-muted-foreground">
                <div class="animate-spin rounded-full h-4 w-4 border border-current border-t-transparent mx-auto mb-2">
                </div>
                正在加载社区列表...
              </div>

              <!-- Empty State -->
              <div v-else-if="userCommunities.length === 0" class="p-2 text-center text-sm text-muted-foreground">
                暂无可用社区
              </div>

              <!-- Community List -->
              <template v-else>
                <SelectGroup v-if="createdCommunities.length > 0">
                  <SelectLabel class="text-xs text-muted-foreground">我创建的</SelectLabel>
                  <SelectItem v-for="community in createdCommunities" :key="community.name" :value="community.name">
                    <div class="flex items-center w-full">
                      <span class="flex items-center flex-1">
                        <span class="text-muted-foreground text-sm">g/</span>{{ community.name }}
                      </span>
                      <span class="text-xs text-primary ml-auto"> 创建者</span>
                    </div>
                  </SelectItem>
                </SelectGroup>
                <SelectGroup v-if="joinedCommunities.length > 0">
                  <SelectLabel class="text-xs text-muted-foreground">我加入的</SelectLabel>
                  <SelectItem v-for="community in joinedCommunities" :key="community.name" :value="community.name">
                    <span class="flex items-center">
                      <span class="text-muted-foreground text-sm">g/</span>{{ community.name }}
                    </span>
                  </SelectItem>
                </SelectGroup>
              </template>
            </SelectContent>
          </Select>
          <p v-if="!isLoadingCommunities && userCommunities.length === 0" class="mt-1 text-xs text-muted-foreground">
            你需要先加入或创建社区才能发布帖子
          </p>
        </div>

        <!-- Title -->
        <div>
          <Label for="title" class="text-sm font-medium text-foreground">
            标题 <span class="text-red-500 text-xs">*</span>
          </Label>
          <Input id="title" v-model="form.title" type="text" required maxlength="300" placeholder="输入一个吸引人的标题"
            class="mt-1 h-10 bg-background border border-border" />
          <div class="flex justify-end mt-1">
            <CharacterCount :current="form.title.length" :max="300" />
          </div>
        </div>

        <!-- Summary -->
        <div>
          <Label for="summary" class="text-sm font-medium text-foreground">
            摘要 <span class="text-muted-foreground text-xs">(可选)</span>
          </Label>
          <Textarea id="summary" v-model="form.summary" rows="3" maxlength="500" placeholder="简要描述帖子的内容..."
            class="mt-1 bg-background border border-border resize-y" />
          <div class="flex justify-end mt-1">
            <CharacterCount :current="form.summary.length" :max="500" />
          </div>
        </div>

        <!-- Dynamic Content Blocks -->
        <div>
          <div class="flex items-center justify-between mb-3">
            <Label class="text-sm font-medium text-foreground">内容</Label>
            <div class="flex gap-2 flex-wrap">
              <Button type="button" variant="outline" size="sm" @click="addContentBlock('text')"
                class="text-xs px-2 py-1 h-7">
                <FileText class="w-3 h-3 mr-1" />
                文本
              </Button>
              <Button type="button" variant="outline" size="sm" @click="addContentBlock('image')"
                class="text-xs px-2 py-1 h-7">
                <Image class="w-3 h-3 mr-1" />
                图片
              </Button>
              <Button type="button" variant="outline" size="sm" @click="addContentBlock('video')"
                class="text-xs px-2 py-1 h-7">
                <Video class="w-3 h-3 mr-1" />
                视频
              </Button>
              <Button type="button" variant="outline" size="sm" @click="addContentBlock('link')"
                class="text-xs px-2 py-1 h-7">
                <Link class="w-3 h-3 mr-1" />
                链接
              </Button>
              <Button type="button" variant="outline" size="sm" @click="addContentBlock('poll')"
                class="text-xs px-2 py-1 h-7">
                <BarChart3 class="w-3 h-3 mr-1" />
                投票
              </Button>
            </div>
          </div>

          <!-- Content Blocks -->
          <div class="space-y-3">
            <div v-for="(block, index) in contentBlocks" :key="index"
              class="relative border border-border rounded-lg p-2 sm:p-3 bg-muted/50">

              <!-- Block Header -->
              <div class="flex items-center justify-between mb-2">
                <div class="flex items-center gap-2">
                  <span class="text-xs font-medium text-muted-foreground capitalize">
                    {{ getBlockTypeLabel(block.type) }}
                  </span>
                  <Badge variant="secondary" class="text-xs">{{ index + 1 }}</Badge>
                </div>
                <div class="flex items-center gap-1">
                  <Button type="button" variant="ghost" size="sm" @click="moveBlockUp(index)" :disabled="index === 0"
                    class="h-6 w-6 p-0" :aria-label="`上移${getBlockTypeLabel(block.type)}块`">
                    <ChevronUp class="w-3 h-3" />
                  </Button>
                  <Button type="button" variant="ghost" size="sm" @click="moveBlockDown(index)"
                    :disabled="index === contentBlocks.length - 1" class="h-6 w-6 p-0"
                    :aria-label="`下移${getBlockTypeLabel(block.type)}块`">
                    <ChevronDown class="w-3 h-3" />
                  </Button>
                  <Button type="button" variant="ghost" size="sm" @click="removeContentBlock(index)"
                    class="h-6 w-6 p-0 text-red-500 hover:text-red-700"
                    :aria-label="`删除${getBlockTypeLabel(block.type)}块`">
                    <X class="w-3 h-3" />
                  </Button>
                </div>
              </div>

              <!-- Block Content -->
              <div v-if="block.type === 'text'" class="space-y-2">
                <Textarea v-model="block.content" rows="4" placeholder="输入文本内容..."
                  class="min-h-25 resize-y text-sm bg-background" aria-label="文本内容" />
              </div>

              <div v-else-if="block.type === 'image'" class="space-y-2">
                <div v-if="!block.imagePreview">
                  <label :for="`file-upload-${index}`" class="cursor-pointer block">
                    <div
                      class="border-2 border-dashed border-muted-foreground/30 rounded-lg p-4 text-center hover:border-muted-foreground/50 transition-colors focus-within:border-green-500 focus-within:ring-2 focus-within:ring-green-500/20">
                      <Upload class="mx-auto h-6 w-6 text-muted-foreground" />
                      <div class="mt-2">
                        <span class="text-xs font-medium text-green-600 hover:text-green-800 underline">选择图片</span>
                        <input :id="`file-upload-${index}`" type="file" accept="image/*" class="sr-only"
                          @change="(e) => handleBlockFileUpload(e, index)" />
                        <p class="mt-1 text-xs text-muted-foreground">PNG, JPG, GIF，最大 10MB</p>
                      </div>
                    </div>
                  </label>
                </div>
                <div v-else class="relative">
                  <img :src="block.imagePreview" alt="预览" class="max-h-32 rounded mx-auto" />
                  <div class="mt-2 flex items-center gap-2">
                    <Button type="button" variant="outline" size="sm" class="text-xs"
                      @click="block.imagePreview = ''; block.imageFile = null; block.uploadedUrl = ''"
                      :disabled="block.isUploading">
                      重新选择
                    </Button>
                    <div v-if="block.isUploading" class="flex items-center text-xs text-blue-600">
                      <div class="animate-spin rounded-full h-3 w-3 border border-blue-600 border-t-transparent mr-1">
                      </div>
                      上传中...
                    </div>
                    <div v-else-if="block.uploadedUrl" class="text-xs text-green-600">
                      ✓ 已上传
                    </div>
                  </div>
                </div>
              </div>

              <div v-else-if="block.type === 'video'" class="space-y-2">
                <Input v-model="block.url" type="url" placeholder="https://youtube.com/watch?v=..."
                  class="h-8 text-sm bg-background" aria-label="视频链接" />
                <p class="text-xs text-muted-foreground">支持 YouTube、Bilibili 等视频平台链接</p>
              </div>

              <div v-else-if="block.type === 'link'" class="space-y-2">
                <Input v-model="block.url" type="url" placeholder="https://example.com"
                  class="h-8 text-sm bg-background" aria-label="链接地址" />
                <Input v-model="block.linkText" placeholder="链接显示文本（可选）" class="h-8 text-sm bg-background"
                  aria-label="链接显示文本" />
              </div>

              <div v-else-if="block.type === 'poll'" class="space-y-3">
                <div>
                  <Label class="text-xs font-medium text-foreground">投票问题</Label>
                  <Input v-model="block.pollQuestion" placeholder="输入投票问题..." class="mt-1 h-8 text-sm bg-background"
                    aria-label="投票问题" />
                </div>
                <div>
                  <div class="flex items-center justify-between mb-2">
                    <Label class="text-xs font-medium text-foreground">投票选项</Label>
                    <Button type="button" variant="outline" size="sm" @click="addPollOption(index)"
                      class="text-xs px-2 py-1 h-6">
                      <Plus class="w-3 h-3 mr-1" />
                      添加选项
                    </Button>
                  </div>
                  <div class="space-y-2">
                    <div v-for="(option, optionIndex) in block.pollOptions" :key="option.id"
                      class="flex items-center gap-2">
                      <Input v-model="option.text" :placeholder="`选项 ${optionIndex + 1}`"
                        class="h-8 text-sm bg-background flex-1" :aria-label="`选项 ${optionIndex + 1}`" />
                      <Button type="button" variant="ghost" size="sm" @click="removePollOption(index, optionIndex)"
                        :disabled="block.pollOptions!.length <= 2" class="h-8 w-8 p-0 text-red-500 hover:text-red-700"
                        :aria-label="`删除选项 ${optionIndex + 1}`">
                        <X class="w-3 h-3" />
                      </Button>
                    </div>
                  </div>
                  <p class="text-xs text-muted-foreground">至少需要2个选项，最多10个选项</p>
                </div>
              </div>
            </div>
          </div>

          <!-- Empty State -->
          <div v-if="contentBlocks.length === 0"
            class="text-center py-8 border-2 border-dashed border-muted-foreground/30 rounded-lg">
            <FileText class="mx-auto h-8 w-8 text-muted-foreground" />
            <p class="mt-2 text-sm text-muted-foreground">点击上方按钮添加内容</p>
          </div>
        </div>

        <!-- Tags -->
        <div>
          <TagInput v-model="selectedTags" label="标签" placeholder="输入标签名称..." help-text="按回车或逗号添加标签，最多10个标签"
            :max-tags="10" />
        </div>

        <!-- Error Message -->
        <Alert v-if="error" variant="destructive" class="mt-4">
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>

        <!-- Actions -->
        <div class="flex items-center justify-between pt-4 border-t border-border">
          <Button type="button" variant="ghost" @click="$router.go(-1)" class="text-muted-foreground">
            取消
          </Button>

          <Button type="submit" :disabled="isSubmitting || !isFormValid"
            class="px-8 bg-primary hover:bg-primary/90 text-primary-foreground disabled:bg-gray-400">
            <span v-if="isSubmitting" class="flex items-center">
              <div class="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent mr-2"></div>
              发布中...
            </span>
            <span v-else-if="contentBlocks.some(block => block.type === 'image' && block.isUploading)">
              等待图片上传...
            </span>
            <span v-else>发布帖子</span>
          </Button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { FileText, Image, Video, Link, Upload, ChevronUp, ChevronDown, X, BarChart3, Plus } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Badge } from '@/components/ui/badge'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue, SelectGroup, SelectLabel } from '@/components/ui/select'
import TagInput from '@/components/common/TagInput.vue'
import CharacterCount from '@/components/common/CharacterCount.vue'
import { useAuthStore } from '@/stores/auth'
import { useCommunityStore } from '@/stores/community'
import { toast } from 'vue-sonner'
import * as postApi from '@/api/post'
import * as uploadApi from '@/api/upload'
import type { CreatePostRequest, ContentBlockRequest, Tag } from '@/types/api'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const communityStore = useCommunityStore()

const selectedCommunity = ref('')
const selectedCommunityId = ref<number | null>(null)
const userCommunities = ref<Array<{ id: number, name: string, memberCount?: number, isOwner?: boolean }>>([])
const isLoadingCommunities = ref(false)


const isSubmitting = ref(false)
const error = ref('')

// Content blocks system
type ContentBlock = {
  type: 'text' | 'image' | 'video' | 'link' | 'poll'
  content?: string
  url?: string
  linkText?: string
  imageFile?: File | null
  imagePreview?: string
  uploadedUrl?: string // 上传到服务器后的URL
  isUploading?: boolean // 上传状态
  // Poll specific fields
  pollQuestion?: string
  pollOptions?: Array<{ id: string; text: string }>
  // Video specific fields
  videoThumbnail?: string
  videoDuration?: string
}

const contentBlocks = ref<ContentBlock[]>([])

const form = ref({
  title: '',
  summary: ''
})

const selectedTags = ref<Tag[]>([])

// 计算标签名称数组用于提交
const tagNames = computed(() => {
  return selectedTags.value.map(tag => tag.name)
})

const isFormValid = computed(() => {
  const hasTitle = form.value.title.trim().length > 0
  const hasContent = contentBlocks.value.length > 0

  // 检查是否有正在上传的图片
  const hasUploadingImages = contentBlocks.value.some(block =>
    block.type === 'image' && block.isUploading
  )

  // 检查所有图片是否都已上传完成
  const allImagesUploaded = contentBlocks.value.every(block =>
    block.type !== 'image' || (block.imageFile && block.uploadedUrl) || !block.imageFile
  )

  // 验证视频内容块
  const allVideosValid = contentBlocks.value.every(block =>
    block.type !== 'video' || (block.url && block.url.trim().length > 0)
  )

  // 验证投票内容块
  const allPollsValid = contentBlocks.value.every(block => {
    if (block.type !== 'poll') return true

    const hasQuestion = block.pollQuestion && block.pollQuestion.trim().length > 0
    const validOptions = block.pollOptions?.filter(option => option.text && option.text.trim()) || []
    const hasEnoughOptions = validOptions.length >= 2

    return hasQuestion && hasEnoughOptions
  })

  return hasTitle && hasContent && !hasUploadingImages && allImagesUploaded && allVideosValid && allPollsValid
})

// Content block management functions
const addContentBlock = (type: 'text' | 'image' | 'video' | 'link' | 'poll') => {
  const newBlock: ContentBlock = { type }

  if (type === 'text') {
    newBlock.content = ''
  } else if (type === 'link') {
    newBlock.url = ''
    newBlock.linkText = ''
  } else if (type === 'video') {
    newBlock.url = ''
  } else if (type === 'poll') {
    newBlock.pollQuestion = ''
    newBlock.pollOptions = [
      { id: '1', text: '' },
      { id: '2', text: '' }
    ]
  }

  contentBlocks.value.push(newBlock)
}

const removeContentBlock = (index: number) => {
  contentBlocks.value.splice(index, 1)
}

const moveBlockUp = (index: number) => {
  if (index > 0) {
    const temp = contentBlocks.value[index]!
    contentBlocks.value[index] = contentBlocks.value[index - 1]!
    contentBlocks.value[index - 1] = temp
  }
}

const moveBlockDown = (index: number) => {
  if (index < contentBlocks.value.length - 1) {
    const temp = contentBlocks.value[index]!
    contentBlocks.value[index] = contentBlocks.value[index + 1]!
    contentBlocks.value[index + 1] = temp
  }
}

// Poll management functions
const addPollOption = (blockIndex: number) => {
  const block = contentBlocks.value[blockIndex]
  if (block && block.pollOptions && block.pollOptions.length < 10) {
    const newId = (Math.max(...block.pollOptions.map(o => parseInt(o.id))) + 1).toString()
    block.pollOptions.push({ id: newId, text: '' })
  }
}

const removePollOption = (blockIndex: number, optionIndex: number) => {
  const block = contentBlocks.value[blockIndex]
  if (block && block.pollOptions && block.pollOptions.length > 2) {
    block.pollOptions.splice(optionIndex, 1)
  }
}

const getBlockTypeLabel = (type: string) => {
  const labels = {
    text: '文本',
    image: '图片',
    video: '视频',
    link: '链接',
    poll: '投票'
  }
  return labels[type as keyof typeof labels] || type
}

const handleBlockFileUpload = async (event: Event, index: number) => {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]

  console.log('File selected:', file?.name, file?.size, file?.type)

  if (file) {
    // 验证图片文件
    const validation = uploadApi.validateImageFile(file)
    if (!validation.valid) {
      toast.error(validation.error || '图片验证失败')
      target.value = '' // 清空文件输入
      return
    }

    // 设置本地预览
    contentBlocks.value[index]!.imageFile = file
    contentBlocks.value[index]!.isUploading = true

    try {
      // 创建本地预览
      const previewUrl = await uploadApi.createImagePreview(file)
      contentBlocks.value[index]!.imagePreview = previewUrl

      // 上传图片到服务器
      const uploadResult = await uploadApi.uploadImage(file)
      contentBlocks.value[index]!.uploadedUrl = uploadResult.url
      contentBlocks.value[index]!.isUploading = false

      toast.success('图片上传成功')
    } catch (error) {
      console.error('图片上传失败:', error)
      contentBlocks.value[index]!.isUploading = false
      toast.error('图片上传失败，请重试')
      // 清除失败的图片
      contentBlocks.value[index]!.imageFile = null
      contentBlocks.value[index]!.imagePreview = ''
      contentBlocks.value[index]!.uploadedUrl = ''
      target.value = '' // 清空文件输入
    }
  }
}

// 计算用户创建的社区
const createdCommunities = computed(() => {
  return userCommunities.value.filter(community => community.isOwner)
})

// 计算用户加入的社区
const joinedCommunities = computed(() => {
  return userCommunities.value.filter(community => !community.isOwner)
})

// 加载用户加入的社区和创建的社区
const loadUserCommunities = async () => {
  try {
    isLoadingCommunities.value = true
    userCommunities.value = [] // 清空现有数据

    // 获取当前用户
    const user = authStore.user
    if (!user) {
      userCommunities.value = []
      return
    }

    // 从社区store获取订阅的社区
    await communityStore.fetchSubscribedCommunities()

    // 使用store中的数据
    const joinedCommunitiesList = communityStore.subscribedCommunities
    const createdCommunitiesList = communityStore.subscribedCommunities.filter(c => c.creator?.id === user.id)

    // 合并社区列表，去重（以社区名为准）
    const communityMap = new Map()

    // 先添加创建的社区（优先级更高）
    createdCommunitiesList.forEach(community => {
      communityMap.set(community.name, {
        id: community.id,
        name: community.name,
        memberCount: community.member_count,
        isOwner: true
      })
    })

    // 再添加加入的社区
    joinedCommunitiesList.forEach(community => {
      if (!communityMap.has(community.name)) {
        communityMap.set(community.name, {
          id: community.id,
          name: community.name,
          memberCount: community.member_count,
          isOwner: false
        })
      }
    })

    userCommunities.value = Array.from(communityMap.values())

    console.log('加载的用户社区:', {
      total: userCommunities.value.length,
      created: createdCommunitiesList.length,
      joined: joinedCommunitiesList.length - createdCommunitiesList.length
    })

    // 设置默认社区
    if (user) {
      // 如果从路由参数指定了社区，使用路由参数
      if (route.params.community) {
        selectedCommunity.value = route.params.community as string
        const community = userCommunities.value.find(c => c.name === selectedCommunity.value)
        selectedCommunityId.value = community ? community.id : null
      } else if (userCommunities.value.length > 0) {
        // 优先选择用户创建的第一个社区，如果没有则选择第一个加入的社区
        const ownedCommunity = userCommunities.value.find(c => c.isOwner)
        const defaultCommunity = ownedCommunity || userCommunities.value[0]
        if (defaultCommunity) {
          selectedCommunity.value = defaultCommunity.name
          selectedCommunityId.value = defaultCommunity.id
        }
      }
    }
  } catch (err) {
    console.error('加载用户社区失败:', err)
    // 如果所有API调用都失败，显示空列表
    userCommunities.value = []
  } finally {
    isLoadingCommunities.value = false
  }
}

const handleCommunityChange = (value: string) => {
  selectedCommunity.value = value
  const community = userCommunities.value.find(c => c.name === value)
  selectedCommunityId.value = community ? community.id : null
}

const handleSubmit = async () => {
  try {
    error.value = ''
    isSubmitting.value = true

    // 验证社区ID
    if (!selectedCommunityId.value) {
      throw new Error('请选择一个社区')
    }

    // Process content blocks into the format expected by the API
    const contentBlocksFormatted: ContentBlockRequest[] = contentBlocks.value.map((block, index) => {
      const baseBlock: ContentBlockRequest = {
        order: index,
        type: block.type as 'text' | 'image' | 'link'
      }

      if (block.type === 'text') {
        return {
          ...baseBlock,
          content: block.content?.trim() || ''
        }
      } else if (block.type === 'image') {
        // 检查图片是否已上传
        if (!block.uploadedUrl) {
          throw new Error('图片尚未上传完成，请等待上传完成后再发布')
        }
        return {
          ...baseBlock,
          url: block.uploadedUrl,
          metadata: { filename: block.imageFile?.name || '' }
        }
      } else if (block.type === 'video') {
        if (!block.url?.trim()) {
          throw new Error('视频链接不能为空')
        }
        return {
          ...baseBlock,
          url: block.url.trim(),
          title: '视频' // 视频块的默认标题
        }
      } else if (block.type === 'link') {
        return {
          ...baseBlock,
          url: block.url?.trim() || '',
          title: block.linkText?.trim() || ''
        }
      } else if (block.type === 'poll') {
        if (!block.pollQuestion?.trim()) {
          throw new Error('投票问题不能为空')
        }

        const validOptions = block.pollOptions?.filter(option => option.text?.trim()) || []
        if (validOptions.length < 2) {
          throw new Error('投票至少需要2个有效选项')
        }

        return {
          ...baseBlock,
          content: block.pollQuestion.trim(),
          metadata: {
            options: validOptions.map(option => ({
              id: option.id,
              text: option.text.trim()
            }))
          }
        }
      }
      return baseBlock
    })

    // 构建创建帖子请求
    const createPostRequest: CreatePostRequest = {
      title: form.value.title.trim(),
      summary: form.value.summary.trim() || undefined,
      content_blocks: contentBlocksFormatted,
      tags: tagNames.value,
      community_id: selectedCommunityId.value
    }

    // 调用真实API创建帖子
    const createdPost = await postApi.createPost(createPostRequest)

    toast.success('你的帖子已成功发布')

    // 跳转到新创建的帖子详情页
    router.push(`/post/${createdPost.id}`)

  } catch (err: any) {
    const errorMessage = err.response?.data?.message || err.message || '发布失败'
    error.value = errorMessage
    toast.error(errorMessage)
  } finally {
    isSubmitting.value = false
  }
}

// 组件挂载时加载用户社区
onMounted(() => {
  // 检查用户认证状态
  if (!authStore.isAuthenticated) {
    router.push('/auth/login')
    return
  }

  loadUserCommunities()
})
</script>