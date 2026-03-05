<template>
  <Dialog :open="isOpen" @update:open="$emit('update:isOpen', $event)">
    <DialogContent class="sm:max-w-106.25">
      <DialogHeader>
        <DialogTitle>{{ title }}</DialogTitle>
        <DialogDescription>
          {{ description }}
        </DialogDescription>
      </DialogHeader>
      <DialogFooter>
        <Button variant="outline" @click="$emit('update:isOpen', false)" :disabled="isLoading">
          取消
        </Button>
        <Button variant="destructive" @click="handleConfirm" :disabled="isLoading">
          <span v-if="isLoading" class="flex items-center">
            <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-current mr-2"></div>
            删除中...
          </span>
          <span v-else>{{ confirmText }}</span>
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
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
  title: string
  description: string
  confirmText?: string
  isLoading?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  confirmText: '删除',
  isLoading: false,
})

const emit = defineEmits<{
  'update:isOpen': [value: boolean]
  confirm: []
}>()

const handleConfirm = () => {
  if (!props.isLoading) {
    emit('confirm')
  }
}
</script>