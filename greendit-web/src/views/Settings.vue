<template>
  <div class="max-w-4xl mx-auto px-3 sm:px-4">
    <h1 class="text-xl sm:text-2xl md:text-3xl font-bold text-foreground mb-4">账户设置</h1>

    <!-- 合并的设置卡片 -->
    <div class="bg-card rounded-lg shadow-sm border">
      <!-- 个人资料 -->
      <div class="p-4 sm:p-6">
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-lg sm:text-xl font-semibold text-foreground">个人资料</h2>
          <Button @click="refreshProfile" :disabled="isRefreshingProfile" variant="outline" size="sm">
            <span v-if="isRefreshingProfile" class="flex items-center">
              <div class="animate-spin rounded-full h-4 w-4 border-2 border-current border-t-transparent mr-2"></div>
              刷新中...
            </span>
            <span v-else>刷新</span>
          </Button>
        </div>

        <!-- 头像设置 -->
        <div class="flex flex-col sm:flex-row items-center gap-4 mb-4">
          <div class="relative">
            <Avatar class="w-20 h-20">
              <AvatarImage :src="profileForm.avatar" :alt="profileForm.username" />
              <AvatarFallback class="bg-green-100 text-green-600 text-xl font-bold">
                {{ profileForm.username.charAt(0).toUpperCase() }}
              </AvatarFallback>
            </Avatar>
            <input ref="avatarInput" type="file" accept="image/*" class="hidden" @change="handleAvatarChange" />
            <Button type="button" size="sm" variant="outline"
              class="absolute -bottom-2 -right-2 rounded-full w-8 h-8 p-0 border-green-600 text-green-600 hover:bg-green-50 hover:border-green-700 hover:text-green-700"
              @click="avatarInput?.click()" aria-label="上传头像">
              <Camera class="w-4 h-4" />
            </Button>
          </div>
          <div>
            <h3 class="font-medium text-foreground">头像</h3>
            <p class="text-sm text-muted-foreground">点击相机图标更换头像</p>
          </div>
        </div>

        <form @submit.prevent="updateProfile" class="space-y-3">
          <div>
            <Label for="username" class="mb-2">用户名</Label>
            <Input id="username" v-model="profileForm.username" type="text" disabled class="bg-gray-50 text-gray-500" />
            <p class="text-sm text-muted-foreground mt-1">用户名无法修改</p>
          </div>

          <div>
            <Label for="email" class="mb-2">邮箱地址</Label>
            <Input id="email" v-model="profileForm.email" type="email" />
          </div>

          <div>
            <Label for="bio" class="mb-2">个人简介</Label>
            <Textarea id="bio" v-model="profileForm.bio" rows="3" maxlength="200" placeholder="介绍一下你自己..." />
            <p class="text-sm text-muted-foreground mt-1">{{ (profileForm.bio || '').length }}/200</p>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <Label class="mb-2">年龄</Label>
              <Input :value="ageString || '未设置生日'" readonly class="bg-gray-50 text-gray-500" />
              <p class="text-sm text-muted-foreground mt-1">年龄根据生日自动计算</p>
            </div>

            <div>
              <Label class="mb-2">性别</Label>
              <Select v-model="profileForm.gender">
                <SelectTrigger class="border-border">
                  <SelectValue placeholder="请选择性别" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="male">男</SelectItem>
                  <SelectItem value="female">女</SelectItem>
                  <SelectItem value="other">其他</SelectItem>
                  <SelectItem value="prefer_not_to_say">不便透露</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>

          <div>
            <Label for="address" class="mb-2">地址</Label>
            <Input id="address" v-model="profileForm.address" type="text" placeholder="城市或地区" />
          </div>

          <div>
            <Label class="mb-2">生日</Label>
            <Popover>
              <PopoverTrigger as-child>
                <Button variant="outline" :class="cn(
                  'w-full justify-start text-left font-normal',
                  !birthdayDate && 'text-muted-foreground'
                )">
                  <CalendarIcon class="mr-2 h-4 w-4" />
                  {{ birthdayDate ? formatDate(birthdayDate) : '选择生日' }}
                </Button>
              </PopoverTrigger>
              <PopoverContent class="w-auto p-0">
                <Calendar v-model="birthdayDate" :min-value="minDate" :max-value="today" />
              </PopoverContent>
            </Popover>
          </div>

          <div>
            <Label for="website" class="mb-2">个人网站</Label>
            <Input id="website" v-model="profileForm.website" type="url" placeholder="https://example.com" />
          </div>

          <div>
            <Label for="occupation" class="mb-2">职业</Label>
            <Input id="occupation" v-model="profileForm.occupation" type="text" placeholder="你的职业" />
          </div>

          <div>
            <Label for="interests" class="mb-2">兴趣爱好</Label>
            <Textarea id="interests" v-model="profileForm.interests" rows="2" maxlength="500"
              placeholder="编程, 音乐, 旅行..." />
            <p class="text-sm text-muted-foreground mt-1">{{ (profileForm.interests || '').length }}/500</p>
          </div>

          <div class="flex justify-end mt-3">
            <Button type="submit" :disabled="isUpdatingProfile"
              class="bg-primary hover:bg-primary/90 text-primary-foreground">
              <span v-if="isUpdatingProfile" class="flex items-center">
                <div class="animate-spin rounded-full h-4 w-4 border-2 border-current border-t-transparent mr-2"></div>
                保存中...
              </span>
              <span v-else>保存更改</span>
            </Button>
          </div>
        </form>
      </div>

      <!-- 分隔线 -->
      <div class="border-t border-border"></div>

      <!-- 隐私设置 -->
      <div class="p-4 sm:p-6">
        <h2 class="text-lg sm:text-xl font-semibold text-foreground mb-4">隐私设置</h2>

        <div class="space-y-3">
          <SettingToggle id="privacy-profile-public" label="公开个人资料" description="让其他用户可以查看你的个人资料"
            v-model="privacySettings.is_profile_public" />

          <SettingToggle id="privacy-show-bio" label="显示个人简介" description="在个人资料中显示你的简介"
            v-model="privacySettings.show_bio" />

          <SettingToggle id="privacy-online-status" label="显示在线状态" description="让其他用户看到你是否在线"
            v-model="privacySettings.show_online_status" />

          <SettingToggle id="privacy-show-email" label="显示邮箱" description="在个人资料中显示你的邮箱"
            v-model="privacySettings.show_email" />

          <SettingToggle id="privacy-show-created-at" label="显示注册时间" description="在个人资料中显示账号创建时间"
            v-model="privacySettings.show_created_at" />

          <!-- 个人详细信息隐私设置 -->
          <div class="border-t border-border pt-3 mt-3">
            <h3 class="text-sm font-semibold text-foreground mb-3">个人信息可见性</h3>
          </div>

          <SettingToggle id="privacy-show-age" label="显示年龄" description="在个人资料中显示你的年龄"
            v-model="privacySettings.show_age" />

          <SettingToggle id="privacy-show-gender" label="显示性别" description="在个人资料中显示你的性别"
            v-model="privacySettings.show_gender" />

          <SettingToggle id="privacy-show-address" label="显示地址" description="在个人资料中显示你的地址"
            v-model="privacySettings.show_address" />

          <SettingToggle id="privacy-show-birthday" label="显示生日" description="在个人资料中显示你的生日"
            v-model="privacySettings.show_birthday" />

          <SettingToggle id="privacy-show-website" label="显示个人网站" description="在个人资料中显示你的网站链接"
            v-model="privacySettings.show_website" />

          <SettingToggle id="privacy-show-occupation" label="显示职业" description="在个人资料中显示你的职业"
            v-model="privacySettings.show_occupation" />

          <SettingToggle id="privacy-show-interests" label="显示兴趣爱好" description="在个人资料中显示你的兴趣"
            v-model="privacySettings.show_interests" />

          <!-- 内容隐私设置 -->
          <div class="border-t border-border pt-3 mt-3">
            <h3 class="text-sm font-semibold text-foreground mb-3">内容可见性</h3>
          </div>

          <SettingToggle id="privacy-is-posts-public" label="公开帖子" description="让其他用户可以查看你发布的帖子"
            v-model="privacySettings.is_posts_public" />

          <SettingToggle id="privacy-is-comments-public" label="公开评论" description="让其他用户可以查看你的评论"
            v-model="privacySettings.is_comments_public" />

          <SettingToggle id="privacy-is-saved-posts-public" label="公开收藏" description="让其他用户可以查看你收藏的帖子"
            v-model="privacySettings.is_saved_posts_public" />

          <SettingToggle id="privacy-is-vote-history-public" label="公开投票记录" description="让其他用户可以查看你的投票历史"
            v-model="privacySettings.is_vote_history_public" />

          <SettingToggle id="privacy-allow-private-messages" label="允许私信" description="允许其他用户给你发送私信"
            v-model="privacySettings.allow_private_messages" />
        </div>

        <div class="flex justify-end mt-3">
          <Button @click="updatePrivacySettings" :disabled="isUpdatingPrivacy"
            class="bg-primary hover:bg-primary/90 text-primary-foreground">
            <span v-if="isUpdatingPrivacy" class="flex items-center">
              <div class="animate-spin rounded-full h-4 w-4 border-2 border-current border-t-transparent mr-2"></div>
              保存中...
            </span>
            <span v-else>保存设置</span>
          </Button>
        </div>
      </div>

      <!-- 分隔线 -->
      <div class="border-t border-border"></div>

      <!-- 通知设置 -->
      <div class="p-4 sm:p-6">
        <h2 class="text-lg sm:text-xl font-semibold text-foreground mb-4">通知设置</h2>

        <div class="space-y-3">
          <SettingToggle id="notification-comments" label="评论通知" description="当有人回复你的帖子或评论时通知"
            v-model="notificationSettings.comments" />

          <SettingToggle id="notification-votes" label="点赞通知" description="当有人点赞你的内容时通知"
            v-model="notificationSettings.votes" />

          <SettingToggle id="notification-messages" label="私信通知" description="当收到新私信时通知"
            v-model="notificationSettings.messages" />
        </div>

        <div class="flex justify-end mt-3">
          <Button @click="updateNotificationSettings" :disabled="isUpdatingNotifications"
            class="bg-primary hover:bg-primary/90 text-primary-foreground">
            <span v-if="isUpdatingNotifications" class="flex items-center">
              <div class="animate-spin rounded-full h-4 w-4 border-2 border-current border-t-transparent mr-2"></div>
              保存中...
            </span>
            <span v-else>保存设置</span>
          </Button>
        </div>
      </div>

      <!-- 分隔线 -->
      <div class="border-t border-border"></div>

      <!-- 修改密码 -->
      <div class="p-4 sm:p-6">
        <h2 class="text-lg sm:text-xl font-semibold text-foreground mb-4">修改密码</h2>

        <form @submit.prevent="changePassword" class="space-y-3">
          <div>
            <Label for="currentPassword" class="mb-2">当前密码</Label>
            <div class="relative">
              <Input id="currentPassword" v-model="passwordForm.currentPassword"
                :type="showCurrentPassword ? 'text' : 'password'" required class="pr-10" />
              <Button type="button" variant="ghost" size="sm"
                class="absolute right-0 top-1/2 -translate-y-1/2 h-8 px-3 hover:bg-transparent"
                @click="showCurrentPassword = !showCurrentPassword" :aria-label="showCurrentPassword ? '隐藏密码' : '显示密码'">
                <Eye v-if="!showCurrentPassword" class="h-4 w-4 text-gray-500" />
                <EyeOff v-else class="h-4 w-4 text-gray-500" />
              </Button>
            </div>
          </div>

          <div>
            <Label for="newPassword" class="mb-2">新密码</Label>
            <div class="relative">
              <Input id="newPassword" v-model="passwordForm.newPassword" :type="showNewPassword ? 'text' : 'password'"
                required minlength="8" class="pr-10" />
              <Button type="button" variant="ghost" size="sm"
                class="absolute right-0 top-1/2 -translate-y-1/2 h-8 px-3 hover:bg-transparent"
                @click="showNewPassword = !showNewPassword" :aria-label="showNewPassword ? '隐藏密码' : '显示密码'">
                <Eye v-if="!showNewPassword" class="h-4 w-4 text-gray-500" />
                <EyeOff v-else class="h-4 w-4 text-gray-500" />
              </Button>
            </div>
          </div>

          <div>
            <Label for="confirmPassword" class="mb-2">确认新密码</Label>
            <div class="relative">
              <Input id="confirmPassword" v-model="passwordForm.confirmPassword"
                :type="showConfirmPassword ? 'text' : 'password'" required class="pr-10" />
              <Button type="button" variant="ghost" size="sm"
                class="absolute right-0 top-1/2 -translate-y-1/2 h-8 px-3 hover:bg-transparent"
                @click="showConfirmPassword = !showConfirmPassword" :aria-label="showConfirmPassword ? '隐藏密码' : '显示密码'">
                <Eye v-if="!showConfirmPassword" class="h-4 w-4 text-gray-500" />
                <EyeOff v-else class="h-4 w-4 text-gray-500" />
              </Button>
            </div>
          </div>

          <div class="flex justify-end mt-3">
            <Button type="submit"
              :disabled="isChangingPassword || passwordForm.newPassword !== passwordForm.confirmPassword"
              class="bg-primary hover:bg-primary/90 text-primary-foreground">
              <span v-if="isChangingPassword">修改中...</span>
              <span v-else>修改密码</span>
            </Button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import SettingToggle from '@/components/common/SettingToggle.vue'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Calendar } from '@/components/ui/calendar'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { useAuthStore } from '@/stores/auth'
import { Eye, EyeOff, Camera, Calendar as CalendarIcon } from 'lucide-vue-next'
import { parseDate, getLocalTimeZone, today as getToday } from '@internationalized/date'
import type { DateValue } from '@internationalized/date'
import { cn } from '@/lib/utils'
import * as userApi from '@/api/user'
import { updateNotificationSettings as updateNotificationSettingsApi } from '@/api/notification'
import { uploadImage } from '@/api/upload'
import { toast } from 'vue-sonner'
import { convertPrivacySettingsDTO } from '@/utils/typeConverters'

const authStore = useAuthStore()

const isUpdatingProfile = ref(false)
const isUpdatingPrivacy = ref(false)
const isUpdatingNotifications = ref(false)
const isChangingPassword = ref(false)
const isRefreshingProfile = ref(false)

const showCurrentPassword = ref(false)
const showNewPassword = ref(false)
const showConfirmPassword = ref(false)

const avatarInput = ref()

// 根据生日计算年龄
const calculatedAge = computed(() => {
  if (!profileForm.value.birthday) return undefined
  const birthDate = new Date(profileForm.value.birthday)
  const today = new Date()
  let age = today.getFullYear() - birthDate.getFullYear()
  const monthDiff = today.getMonth() - birthDate.getMonth()
  if (monthDiff < 0 || (monthDiff === 0 && today.getDate() < birthDate.getDate())) {
    age--
  }
  return age
})

// 年龄的字符串形式（用于显示，优先使用用户年龄，否则自动计算）
const ageString = computed(() => {
  if (profileForm.value.age) {
    return String(profileForm.value.age)
  }
  return calculatedAge.value ? String(calculatedAge.value) : ''
})


const profileForm = ref({
  username: '',
  email: '',
  bio: '',
  avatar: '',
  age: undefined as number | undefined,
  gender: '',
  address: '',
  birthday: '',
  website: '',
  occupation: '',
  interests: ''
})

const privacySettings = ref({
  show_online_status: true,
  allow_private_messages: true,
  is_profile_public: true,
  show_bio: true,
  show_email: false,
  show_created_at: true,
  // 个人详细信息
  show_age: true,
  show_gender: true,
  show_address: false,
  show_birthday: true,
  show_website: true,
  show_occupation: true,
  show_interests: true,
  // 内容
  is_posts_public: true,
  is_comments_public: true,
  is_saved_posts_public: false,
  is_vote_history_public: false
})

const notificationSettings = ref({
  comments: true,
  votes: true,
  messages: true
})

const passwordForm = ref({
  currentPassword: '',
  newPassword: '',
  confirmPassword: ''
})

// 生日日期对象（用于Calendar组件）
// NOTE: 使用 any 绕过 CalendarDate #private 字段与 reka-ui DateValue 的类型不兼容问题
const birthdayDate = ref<any>()

// 今天的日期（用于Calendar的最大值限制）
// NOTE: 使用 any 绕过 CalendarDate #private 字段与 reka-ui DateValue 的类型不兼容问题
const today: any = getToday(getLocalTimeZone())

// 最小日期（1900年1月1日，用于Calendar的最小值限制）
const minDate: any = parseDate('1900-01-01')

// 格式化日期显示
const formatDate = (date: DateValue) => {
  return `${date.year}-${String(date.month).padStart(2, '0')}-${String(date.day).padStart(2, '0')}`
}

onMounted(async () => {
  // 确保获取最新的用户信息
  await authStore.refreshUserInfo()
  loadUserData()
})

// 监听生日变化，自动计算年龄和更新生日字符串
watch(birthdayDate, (newBirthday) => {
  if (newBirthday) {
    // 更新生日字符串
    profileForm.value.birthday = `${newBirthday.year}-${String(newBirthday.month).padStart(2, '0')}-${String(newBirthday.day).padStart(2, '0')}`

    // 计算年龄
    const birthDate = new Date(newBirthday.year, newBirthday.month - 1, newBirthday.day)
    const today = new Date()
    let age = today.getFullYear() - birthDate.getFullYear()
    const monthDiff = today.getMonth() - birthDate.getMonth()
    if (monthDiff < 0 || (monthDiff === 0 && today.getDate() < birthDate.getDate())) {
      age--
    }
    profileForm.value.age = age
  } else {
    profileForm.value.birthday = ''
    profileForm.value.age = undefined
  }
})

const loadUserData = () => {
  if (authStore.user) {
    profileForm.value.username = authStore.user.username
    profileForm.value.email = authStore.user.email || ''
    profileForm.value.bio = authStore.user.bio || ''
    profileForm.value.avatar = authStore.user.avatar || ''
    profileForm.value.age = authStore.user.age
    profileForm.value.gender = authStore.user.gender || ''
    profileForm.value.address = authStore.user.address || ''
    profileForm.value.birthday = authStore.user.birthday ? new Date(authStore.user.birthday).toISOString().split('T')[0] ?? '' : ''
    profileForm.value.website = authStore.user.website || ''
    profileForm.value.occupation = authStore.user.occupation || ''
    profileForm.value.interests = authStore.user.interests || ''

    // 设置生日日期对象（从字符串解析）
    if (profileForm.value.birthday) {
      birthdayDate.value = parseDate(profileForm.value.birthday)
    } else {
      birthdayDate.value = undefined
    }

    // 加载隐私设置
    if (authStore.user.privacy_settings) {
      Object.assign(privacySettings.value, authStore.user.privacy_settings)
    }
  }
}

const refreshProfile = async () => {
  try {
    isRefreshingProfile.value = true
    await authStore.refreshUserInfo()
    loadUserData()
  } catch (error) {
    console.error('Refresh profile error:', error)
  } finally {
    isRefreshingProfile.value = false
  }
}

const handleAvatarChange = async (event: Event) => {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) return

  // 文件大小限制（2MB），可以从后端获取更准确的限制
  if (file.size > 2 * 1024 * 1024) {
    toast.error('文件大小不能超过2MB')
    return
  }

  // 立即显示本地预览
  const reader = new FileReader()
  reader.onload = (e) => {
    // 这是一个临时的本地预览URL
    profileForm.value.avatar = e.target?.result as string
  }
  reader.readAsDataURL(file)

  const uploadToast = toast.loading('正在上传头像...')

  try {
    // 调用API上传图片
    const response = await uploadImage(file)

    // 上传成功后，使用返回的真实URL更新
    profileForm.value.avatar = response.url

    toast.success('头像上传成功！点击"保存更改"以生效。', {
      id: uploadToast
    })

  } catch (error: any) {
    console.error('Upload avatar error:', error)
    toast.error('头像上传失败: ' + (error.response?.data?.message || error.message), {
      id: uploadToast
    })
    // 可选：如果上传失败，恢复到旧头像
    // loadUserData()
  }
}

const updateProfile = async () => {
  try {
    isUpdatingProfile.value = true

    // 调用API更新用户资料
    await userApi.updateProfile({
      bio: profileForm.value.bio || undefined,
      avatar: profileForm.value.avatar || undefined,
      age: profileForm.value.age || undefined,
      gender: profileForm.value.gender || undefined,
      address: profileForm.value.address || undefined,
      birthday: profileForm.value.birthday || undefined,
      website: profileForm.value.website || undefined,
      occupation: profileForm.value.occupation || undefined,
      interests: profileForm.value.interests || undefined
    })

    // 从服务器获取最新的用户信息,确保多端同步
    await authStore.refreshUserInfo()
    loadUserData()

    toast.success('个人资料更新成功')
  } catch (error: any) {
    console.error('Update profile error:', error)
    toast.error('更新失败: ' + (error.response?.data?.message || error.message))
  } finally {
    isUpdatingProfile.value = false
  }
}

const updatePrivacySettings = async () => {
  try {
    isUpdatingPrivacy.value = true

    // 调用API更新隐私设置，并直接获取返回的最新用户数据
    const updatedUser = await userApi.updatePrivacySettings(privacySettings.value)

    // 转换隐私设置并更新store
    const convertedUser = {
      ...updatedUser,
      privacy_settings: convertPrivacySettingsDTO(updatedUser.privacy_settings)
    }
    authStore.updateUser(convertedUser)

    toast.success('隐私设置更新成功')
  } catch (error: any) {
    console.error('Update privacy settings error:', error)
    toast.error('更新失败: ' + (error.response?.data?.message || error.message))
  } finally {
    isUpdatingPrivacy.value = false
  }
}

const updateNotificationSettings = async () => {
  try {
    isUpdatingNotifications.value = true

    // 调用API更新通知设置
    await updateNotificationSettingsApi({ settings: notificationSettings.value })

    // 刷新用户信息
    await authStore.refreshUserInfo()

    toast.success('通知设置更新成功')
  } catch (error: any) {
    console.error('Update notification settings error:', error)
    toast.error('更新失败: ' + (error.response?.data?.message || error.message))
  } finally {
    isUpdatingNotifications.value = false
  }
}

const changePassword = async () => {
  toast.info('修改密码功能暂未开放')
  return;
  /*
  try {
    isChangingPassword.value = true

    // 调用API修改密码
    await userApi.changePassword({
      current_password: passwordForm.value.currentPassword,
      new_password: passwordForm.value.newPassword
    })

    // Clear form
    passwordForm.value = {
      currentPassword: '',
      newPassword: '',
      confirmPassword: ''
    }

    toast.success('密码修改成功')
  } catch (error: any) {
    console.error('Change password error:', error)
    toast.error('修改失败: ' + (error.response?.data?.message || error.message))
  } finally {
    isChangingPassword.value = false
  }
  */
}
</script>
