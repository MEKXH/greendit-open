<template>
    <AlertDialog :open="isOpen" @update:open="$emit('update:isOpen', $event)">
        <AlertDialogContent class="sm:max-w-md">
            <AlertDialogHeader>
                <AlertDialogTitle>删除对话</AlertDialogTitle>
                <AlertDialogDescription class="text-sm">
                    确定要删除与{{ userToDelete?.username || '未知用户' }}的对话吗？此操作不可撤销。
                </AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter class="flex flex-col-reverse sm:flex-row gap-2 sm:gap-3">
                <AlertDialogCancel class="text-sm">取消</AlertDialogCancel>
                <AlertDialogAction @click="handleConfirm" class="bg-red-600 hover:bg-red-700 text-sm">
                    删除
                </AlertDialogAction>
            </AlertDialogFooter>
        </AlertDialogContent>
    </AlertDialog>
</template>

<script setup lang="ts">
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import type { User as UserType } from '@/types/entities'

interface Props {
    isOpen: boolean
    userToDelete: UserType | null
}

interface Emits {
    (e: 'update:isOpen', value: boolean): void
    (e: 'confirm'): void
}

defineProps<Props>()
const emit = defineEmits<Emits>()

const handleConfirm = () => {
    emit('confirm')
}
</script>