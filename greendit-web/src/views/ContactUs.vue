<template>
    <div class="container max-w-4xl mx-auto px-3 sm:px-4 py-8">
        <div class="mb-8">
            <h1 class="text-3xl font-bold mb-2">联系我们</h1>
            <p class="text-muted-foreground">我们随时准备为您提供帮助</p>
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-2 gap-8 mb-8">
            <!-- 联系方式卡片 -->
            <Card>
                <CardHeader>
                    <CardTitle class="flex items-center gap-2">
                        <Mail class="h-5 w-5" />
                        联系方式
                    </CardTitle>
                    <CardDescription>
                        通过以下方式与我们取得联系
                    </CardDescription>
                </CardHeader>
                <CardContent class="space-y-4">
                    <div class="flex items-center gap-3">
                        <div class="w-10 h-10 bg-primary/10 rounded-full flex items-center justify-center">
                            <Mail class="h-5 w-5 text-primary" />
                        </div>
                        <div>
                            <p class="font-medium">邮箱支持</p>
                            <p class="text-sm text-muted-foreground">support@greendit.com</p>
                        </div>
                    </div>

                    <div class="flex items-center gap-3">
                        <div class="w-10 h-10 bg-primary/10 rounded-full flex items-center justify-center">
                            <MessageCircle class="h-5 w-5 text-primary" />
                        </div>
                        <div>
                            <p class="font-medium">在线客服</p>
                            <p class="text-sm text-muted-foreground">工作日 9:00-18:00</p>
                        </div>
                    </div>

                    <div class="flex items-center gap-3">
                        <div class="w-10 h-10 bg-primary/10 rounded-full flex items-center justify-center">
                            <MapPin class="h-5 w-5 text-primary" />
                        </div>
                        <div>
                            <p class="font-medium">办公地址</p>
                            <p class="text-sm text-muted-foreground">中国大陆</p>
                        </div>
                    </div>

                    <div class="flex items-center gap-3">
                        <div class="w-10 h-10 bg-primary/10 rounded-full flex items-center justify-center">
                            <Clock class="h-5 w-5 text-primary" />
                        </div>
                        <div>
                            <p class="font-medium">服务时间</p>
                            <p class="text-sm text-muted-foreground">周一至周五 9:00-18:00</p>
                        </div>
                    </div>
                </CardContent>
            </Card>

            <!-- 快速帮助卡片 -->
            <Card>
                <CardHeader>
                    <CardTitle class="flex items-center gap-2">
                        <HelpCircle class="h-5 w-5" />
                        快速帮助
                    </CardTitle>
                    <CardDescription>
                        常见问题和快速解决方案
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <div class="space-y-3">
                        <div class="border rounded-lg p-3 hover:bg-accent/50 transition-colors cursor-pointer">
                            <h4 class="font-medium mb-1">如何注册账户？</h4>
                            <p class="text-sm text-muted-foreground">点击右上角注册按钮，填写必要信息即可</p>
                        </div>
                        <div class="border rounded-lg p-3 hover:bg-accent/50 transition-colors cursor-pointer">
                            <h4 class="font-medium mb-1">忘记密码怎么办？</h4>
                            <p class="text-sm text-muted-foreground">使用忘记密码功能，通过邮箱重置</p>
                        </div>
                        <div class="border rounded-lg p-3 hover:bg-accent/50 transition-colors cursor-pointer">
                            <h4 class="font-medium mb-1">如何发布内容？</h4>
                            <p class="text-sm text-muted-foreground">进入社区后点击"发布"按钮</p>
                        </div>
                        <div class="border rounded-lg p-3 hover:bg-accent/50 transition-colors cursor-pointer">
                            <h4 class="font-medium mb-1">举报违规内容</h4>
                            <p class="text-sm text-muted-foreground">点击内容下方的举报按钮</p>
                        </div>
                    </div>
                </CardContent>
            </Card>
        </div>

        <!-- 联系表单 -->
        <Card class="mb-6">
            <CardHeader>
                <CardTitle class="flex items-center gap-2">
                    <Send class="h-5 w-5" />
                    发送消息
                </CardTitle>
                <CardDescription>
                    填写下面的表单，我们会尽快回复您
                </CardDescription>
            </CardHeader>
            <CardContent>
                <form @submit.prevent="submitForm" class="space-y-4">
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <div class="space-y-2">
                            <Label for="name">姓名</Label>
                            <Input id="name" v-model="form.name" placeholder="请输入您的姓名" required />
                        </div>
                        <div class="space-y-2">
                            <Label for="email">邮箱</Label>
                            <Input id="email" v-model="form.email" type="email" placeholder="请输入您的邮箱" required />
                        </div>
                    </div>

                    <div class="space-y-2">
                        <Label for="subject">主题</Label>
                        <Select v-model="form.subject">
                            <SelectTrigger>
                                <SelectValue placeholder="请选择主题" />
                            </SelectTrigger>
                            <SelectContent>
                                <SelectItem value="general">一般咨询</SelectItem>
                                <SelectItem value="technical">技术支持</SelectItem>
                                <SelectItem value="bug">报告问题</SelectItem>
                                <SelectItem value="feature">功能建议</SelectItem>
                                <SelectItem value="business">商务合作</SelectItem>
                                <SelectItem value="other">其他</SelectItem>
                            </SelectContent>
                        </Select>
                    </div>

                    <div class="space-y-2">
                        <Label for="message">消息内容</Label>
                        <Textarea id="message" v-model="form.message" placeholder="请详细描述您的问题或建议..." rows="5" required />
                    </div>

                    <div class="flex items-center space-x-2">
                        <Checkbox id="privacy" v-model:checked="form.agreePrivacy" />
                        <Label for="privacy" class="text-sm">
                            我已阅读并同意
                            <router-link to="/privacy-policy" class="text-primary hover:underline">
                                隐私政策
                            </router-link>
                        </Label>
                    </div>

                    <Button type="submit" :disabled="!canSubmit || isSubmitting" class="w-full">
                        <span v-if="isSubmitting" class="flex items-center">
                            发送中...
                        </span>
                        <span v-else class="flex items-center">
                            <Send class="h-4 w-4 mr-2" />
                            发送消息
                        </span>
                    </Button>
                </form>
            </CardContent>
        </Card>

        <!-- 其他资源 -->
        <Card>
            <CardHeader>
                <CardTitle class="flex items-center gap-2">
                    <BookOpen class="h-5 w-5" />
                    其他资源
                </CardTitle>
                <CardDescription>
                    了解更多关于我们的信息
                </CardDescription>
            </CardHeader>
            <CardContent>
                <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
                    <router-link to="/terms" class="block">
                        <div class="border rounded-lg p-4 hover:bg-accent/50 transition-colors text-center">
                            <FileText class="h-8 w-8 mx-auto mb-2 text-primary" />
                            <h4 class="font-medium">服务条款</h4>
                            <p class="text-sm text-muted-foreground">了解使用规则</p>
                        </div>
                    </router-link>

                    <router-link to="/privacy-policy" class="block">
                        <div class="border rounded-lg p-4 hover:bg-accent/50 transition-colors text-center">
                            <Shield class="h-8 w-8 mx-auto mb-2 text-primary" />
                            <h4 class="font-medium">隐私政策</h4>
                            <p class="text-sm text-muted-foreground">保护您的隐私</p>
                        </div>
                    </router-link>

                    <router-link to="/help" class="block">
                        <div class="border rounded-lg p-4 hover:bg-accent/50 transition-colors text-center">
                            <HelpCircle class="h-8 w-8 mx-auto mb-2 text-primary" />
                            <h4 class="font-medium">帮助中心</h4>
                            <p class="text-sm text-muted-foreground">常见问题解答</p>
                        </div>
                    </router-link>
                </div>
            </CardContent>
        </Card>

        <div class="flex flex-col sm:flex-row gap-4 justify-center mt-8">
            <Button @click="$router.go(-1)" variant="outline">
                <ArrowLeft class="h-4 w-4 mr-2" />
                返回
            </Button>
            <Button @click="scrollToTop" variant="secondary">
                <ArrowUp class="h-4 w-4 mr-2" />
                回到顶部
            </Button>
        </div>
    </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { Card, CardHeader, CardTitle, CardDescription, CardContent } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Checkbox } from '@/components/ui/checkbox'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import {
    Mail,
    MessageCircle,
    MapPin,
    Clock,
    HelpCircle,
    Send,
    BookOpen,
    FileText,
    Shield,
    ArrowLeft,
    ArrowUp
} from 'lucide-vue-next'

const isSubmitting = ref(false)

const form = ref({
    name: '',
    email: '',
    subject: '',
    message: '',
    agreePrivacy: false
})

const canSubmit = computed(() => {
    return form.value.name &&
        form.value.email &&
        form.value.subject &&
        form.value.message &&
        form.value.agreePrivacy
})

const submitForm = async () => {
    // 这里可以添加表单提交逻辑
    isSubmitting.value = true
    try {
        console.log('Form submitted:', form.value)
        await new Promise(resolve => setTimeout(resolve, 1000))
        // 显示成功消息或重定向
        alert('消息已发送！我们会尽快回复您。')
        // 重置表单
        form.value = {
            name: '',
            email: '',
            subject: '',
            message: '',
            agreePrivacy: false
        }
    } finally {
        isSubmitting.value = false
    }
}

const scrollToTop = () => {
    window.scrollTo({ top: 0, behavior: 'smooth' })
}
</script>

<style scoped>
/* 响应式设计 */
@media (max-width: 768px) {
    .grid-cols-1.md\\:grid-cols-2 {
        grid-template-columns: 1fr;
    }

    .grid-cols-1.md\\:grid-cols-3 {
        grid-template-columns: 1fr;
    }
}
</style>