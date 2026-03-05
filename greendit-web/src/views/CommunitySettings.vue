<template>
  <div class="max-w-4xl mx-auto px-3 sm:px-4">
    <div v-if="isLoading" class="flex justify-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-green-500"></div>
    </div>

    <div v-else-if="community">
      <div class="flex items-center justify-between mb-4">
        <div class="flex items-center gap-3">
          <Button variant="ghost" size="sm" @click="router.back()">
            <ArrowLeft class="w-4 h-4" />
          </Button>
          <h1 class="text-xl sm:text-2xl font-bold text-foreground">社区设置</h1>
        </div>
        <span class="text-sm text-muted-foreground">g/{{ communityName }}</span>
      </div>

      <div class="bg-card rounded-lg shadow-sm border">
        <!-- Basic Info -->
        <div class="p-4 sm:p-6">
          <h2 class="text-lg font-semibold text-foreground mb-4">基本信息</h2>
          <form @submit.prevent="handleSave" class="space-y-4">
            <div>
              <Label class="mb-2">社区名称</Label>
              <Input :value="community.name" disabled class="bg-muted text-muted-foreground" />
              <p class="text-sm text-muted-foreground mt-1">社区名称无法修改</p>
            </div>

            <div>
              <Label for="title" class="mb-2">显示名称</Label>
              <Input id="title" v-model="form.title" placeholder="社区显示名称" />
            </div>

            <div>
              <Label for="description" class="mb-2">社区描述</Label>
              <Textarea id="description" v-model="form.description" rows="3" placeholder="描述你的社区..." />
            </div>

            <div>
              <Label for="rules" class="mb-2">社区规则</Label>
              <Textarea id="rules" v-model="form.rules" rows="4" placeholder="每行一条规则..." />
              <p class="text-sm text-muted-foreground mt-1">每行一条规则</p>
            </div>
          </form>
        </div>

        <div class="border-t border-border"></div>

        <!-- Appearance -->
        <div class="p-4 sm:p-6">
          <h2 class="text-lg font-semibold text-foreground mb-4">外观设置</h2>
          <div class="space-y-4">
            <div>
              <Label class="mb-2">社区图标</Label>
              <div class="flex items-center gap-4">
                <div
                  class="w-16 h-16 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center overflow-hidden shrink-0">
                  <img v-if="form.icon" :src="form.icon" class="w-full h-full object-cover" />
                  <span v-else class="text-xl font-bold text-green-600">{{ community.name.charAt(0).toUpperCase()
                    }}</span>
                </div>
                <div>
                  <input ref="iconInput" type="file" accept="image/*" class="hidden" @change="handleIconUpload" />
                  <Button type="button" variant="outline" size="sm" @click="iconInput?.click()">
                    <Upload class="w-4 h-4 mr-2" />
                    上传图标
                  </Button>
                </div>
              </div>
            </div>

            <div>
              <Label class="mb-2">社区横幅</Label>
              <div class="space-y-2">
                <div v-if="form.banner" class="relative h-32 rounded-lg overflow-hidden bg-muted">
                  <img :src="form.banner" class="w-full h-full object-cover" />
                  <Button type="button" variant="destructive" size="sm" class="absolute top-2 right-2"
                    @click="form.banner = ''">
                    <X class="w-3 h-3" />
                  </Button>
                </div>
                <div>
                  <input ref="bannerInput" type="file" accept="image/*" class="hidden" @change="handleBannerUpload" />
                  <Button type="button" variant="outline" size="sm" @click="bannerInput?.click()">
                    <Upload class="w-4 h-4 mr-2" />
                    上传横幅
                  </Button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <div class="border-t border-border"></div>

        <!-- Advanced Settings (read-only info) -->
        <div class="p-4 sm:p-6">
          <h2 class="text-lg font-semibold text-foreground mb-4">高级设置</h2>
          <div class="space-y-3 text-sm">
            <div class="flex items-center justify-between py-2">
              <div>
                <p class="font-medium text-foreground">私有社区</p>
                <p class="text-muted-foreground">{{ community.is_private ? '是' : '否' }}</p>
              </div>
              <Lock v-if="community.is_private" class="w-4 h-4 text-muted-foreground" />
            </div>
            <div class="flex items-center justify-between py-2">
              <div>
                <p class="font-medium text-foreground">已归档</p>
                <p class="text-muted-foreground">{{ community.is_archived ? '是' : '否' }}</p>
              </div>
              <Archive v-if="community.is_archived" class="w-4 h-4 text-muted-foreground" />
            </div>
          </div>
        </div>

        <div class="border-t border-border"></div>

        <!-- Save -->
        <div class="p-4 sm:p-6 flex justify-end">
          <Button @click="handleSave" :disabled="isSaving"
            class="bg-primary hover:bg-primary/90 text-primary-foreground">
            {{ isSaving ? '保存中...' : '保存设置' }}
          </Button>
        </div>
      </div>
    </div>

    <div v-else class="text-center py-12">
      <AlertTriangle class="mx-auto h-12 w-12 text-gray-400 mb-4" />
      <h2 class="text-xl font-semibold text-foreground mb-2">社区不存在</h2>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, Upload, X, Lock, Archive, AlertTriangle } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { useCommunity } from '@/composables/useCommunity'
import { uploadImage } from '@/api/upload'
import { useAuthStore } from '@/stores/auth'
import { toast } from 'vue-sonner'
import type { Community } from '@/types/entities'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const { community: communityRef, isLoading, fetchCommunity, updateCommunity } = useCommunity()

const communityName = route.params.community as string
const community = ref<Community | null>(null)
const isSaving = ref(false)
const iconInput = ref<HTMLInputElement>()
const bannerInput = ref<HTMLInputElement>()

const form = ref({
  title: '',
  description: '',
  rules: '',
  icon: '',
  banner: '',
})

onMounted(async () => {
  try {
    await fetchCommunity(communityName)
    const data = communityRef.value
    if (!data) {
      community.value = null
      return
    }

    // Check ownership
    if (authStore.user?.id !== data.owner_id) {
      toast.error('只有社区创建者可以修改设置')
      router.replace(`/g/${communityName}`)
      return
    }

    community.value = data
    form.value = {
      title: data.title || '',
      description: data.description || '',
      rules: data.rules || '',
      icon: data.icon || '',
      banner: data.banner || '',
    }
  } catch {
    community.value = null
  }
})

const handleIconUpload = async (event: Event) => {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) return
  try {
    const result = await uploadImage(file)
    form.value.icon = result.url
    toast.success('图标上传成功')
  } catch {
    toast.error('图标上传失败')
  }
}

const handleBannerUpload = async (event: Event) => {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) return
  try {
    const result = await uploadImage(file)
    form.value.banner = result.url
    toast.success('横幅上传成功')
  } catch {
    toast.error('横幅上传失败')
  }
}

const handleSave = async () => {
  if (!community.value) return
  try {
    isSaving.value = true
    await updateCommunity(communityName, {
      title: form.value.title || undefined,
      description: form.value.description || undefined,
      rules: form.value.rules || undefined,
      icon: form.value.icon || undefined,
      banner: form.value.banner || undefined,
    })
    toast.success('社区设置已保存')
  } catch (error: any) {
    toast.error(error.response?.data?.message || '保存失败')
  } finally {
    isSaving.value = false
  }
}
</script>
