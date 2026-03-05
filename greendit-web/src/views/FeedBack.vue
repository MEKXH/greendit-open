<template>
    <div class="max-w-4xl mx-auto px-3 sm:px-4">
        <h1 class="text-xl sm:text-2xl md:text-3xl font-bold text-foreground mb-4">意见反馈</h1>

        <!-- 反馈表单卡片 -->
        <div class="bg-card rounded-lg shadow-sm border">
            <div class="p-4 sm:p-6">
                <div class="mb-6">
                    <h2 class="text-lg sm:text-xl font-semibold text-foreground mb-2">分享您的反馈</h2>
                    <p class="text-sm text-muted-foreground">我们非常重视您的意见和建议，这将帮助我们改进产品体验。</p>
                </div>

                <form @submit.prevent="submitFeedback" class="space-y-4">
                    <div>
                        <Label for="feedback-text" class="mb-2">反馈内容</Label>
                        <Textarea id="feedback-text" v-model="feedbackText" placeholder="请详细描述您的反馈、建议或遇到的问题..." rows="6"
                            required />
                    </div>

                    <div>
                        <Label for="feedback-type" class="mb-2">反馈类型</Label>
                        <Select v-model="feedbackType">
                            <SelectTrigger>
                                <SelectValue placeholder="请选择反馈类型" />
                            </SelectTrigger>
                            <SelectContent>
                                <SelectItem value="general">一般反馈</SelectItem>
                                <SelectItem value="bug">问题报告</SelectItem>
                                <SelectItem value="feature">功能建议</SelectItem>
                                <SelectItem value="improvement">改进建议</SelectItem>
                            </SelectContent>
                        </Select>
                    </div>

                    <div class="flex justify-end pt-4">
                        <Button type="submit" :disabled="!feedbackText.trim() || isSubmitting"
                            class="bg-primary hover:bg-primary/90 text-primary-foreground">
                            <span v-if="isSubmitting">提交中...</span>
                            <span v-else>提交反馈</span>
                        </Button>
                    </div>
                </form>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import {
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue
} from '@/components/ui/select'

const feedbackText = ref('')
const feedbackType = ref('general')
const isSubmitting = ref(false)

const submitFeedback = async () => {
    if (!feedbackText.value.trim()) return

    try {
        isSubmitting.value = true

        // 这里应该发送反馈到后端
        console.log('反馈提交:', {
            text: feedbackText.value,
            type: feedbackType.value
        })

        // 模拟API调用
        await new Promise(resolve => setTimeout(resolve, 1000))

        // 重置表单
        feedbackText.value = ''
        feedbackType.value = 'general'

        // 显示成功消息
        alert('感谢您的反馈！我们会认真考虑您的建议。')

    } catch (error) {
        console.error('提交反馈错误:', error)
        alert('提交失败，请稍后重试。')
    } finally {
        isSubmitting.value = false
    }
}
</script>

<style scoped>
/* 移除所有自定义样式，使用Tailwind和组件默认样式 */
</style>