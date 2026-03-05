<template>
  <div class="flex items-center justify-between">
    <div>
      <h3 :id="`${id}-label`" class="text-sm font-medium text-foreground">{{ label }}</h3>
      <p v-if="description" :id="`${id}-desc`" class="text-sm text-muted-foreground">{{ description }}</p>
    </div>
    <Switch :model-value="modelValue" @update:model-value="updateValue" class="data-[state=checked]:bg-primary"
      :aria-labelledby="`${id}-label`" :aria-describedby="description ? `${id}-desc` : undefined" />
  </div>
</template>

<script setup lang="ts">
import { Switch } from '@/components/ui/switch'

defineProps<{
  id: string
  label: string
  description?: string
  modelValue: boolean
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
}>()

const updateValue = (value: boolean) => {
  emit('update:modelValue', value)
}
</script>
