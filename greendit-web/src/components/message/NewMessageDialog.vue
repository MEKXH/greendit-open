<template>
    <Dialog :open="isOpen" @update:open="$emit('update:isOpen', $event)" v-if="!isInCreateMode">
        <DialogContent class="sm:max-w-md mx-4 rounded-lg">
            <DialogHeader>
                <DialogTitle class="text-base sm:text-lg">新建对话</DialogTitle>
                <DialogDescription class="text-sm text-gray-600">
                    输入用户名开始新的对话
                </DialogDescription>
            </DialogHeader>

            <div class="space-y-4">
                <div>
                    <Label for="recipient" class="text-sm font-medium">收件人</Label>
                    <Input id="recipient" v-model="recipient" placeholder="输入用户名" class="mt-1 text-sm sm:text-base"
                        @keydown.enter="handleCreate" />
                </div>

                <Alert v-if="errorMessage" variant="destructive">
                    <AlertDescription>{{ errorMessage }}</AlertDescription>
                </Alert>
            </div>

            <DialogFooter class="flex flex-col-reverse sm:flex-row gap-2 sm:gap-3">
                <Button variant="outline" @click="handleCancel" class="text-sm">
                    取消
                </Button>
                <Button @click="handleCreate" :disabled="!recipient || isCreating"
                    class="text-sm bg-primary hover:bg-primary/90 text-primary-foreground">
                    <span v-if="isCreating" class="flex items-center">
                        <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
                        创建中...
                    </span>
                    <span v-else>开始对话</span>
                </Button>
            </DialogFooter>
        </DialogContent>
    </Dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog'

interface Props {
    isOpen: boolean
    isInCreateMode: boolean
    isCreating: boolean
    errorMessage: string
}

interface Emits {
    (e: 'update:isOpen', value: boolean): void
    (e: 'create', recipient: string): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const recipient = ref('')

// 监听对话框打开状态，重置表单
watch(() => props.isOpen, (newValue) => {
    if (newValue) {
        recipient.value = ''
    }
})

const handleCreate = () => {
    if (recipient.value.trim()) {
        emit('create', recipient.value.trim())
    }
}

const handleCancel = () => {
    emit('update:isOpen', false)
}
</script>