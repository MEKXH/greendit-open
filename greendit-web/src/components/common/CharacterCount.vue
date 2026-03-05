<template>
  <div :class="cn('flex items-center gap-2 text-xs transition-colors duration-300', colorClass, className)">
    <div class="relative w-4 h-4" aria-hidden="true">
      <svg class="w-full h-full -rotate-90" viewBox="0 0 24 24">
        <!-- Background circle -->
        <circle cx="12" cy="12" r="10" fill="none" stroke="currentColor" stroke-width="3" class="opacity-20" />
        <!-- Progress circle -->
        <circle cx="12" cy="12" r="10" fill="none" stroke="currentColor" stroke-width="3"
          :stroke-dasharray="circumference" :stroke-dashoffset="dashOffset" stroke-linecap="round"
          class="transition-all duration-300 ease-out" />
      </svg>
    </div>
    <span :aria-label="`${current} of ${max} characters used`">{{ current }}/{{ max }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { cn } from '@/lib/utils'

interface Props {
  current: number
  max: number
  className?: string
}

const props = withDefaults(defineProps<Props>(), {
  className: ''
})

const percentage = computed(() => Math.min((props.current / props.max) * 100, 100))
const radius = 10
const circumference = 2 * Math.PI * radius
const dashOffset = computed(() => circumference - (percentage.value / 100) * circumference)

const colorClass = computed(() => {
  if (props.current > props.max) return 'text-destructive font-medium'
  if (percentage.value >= 90) return 'text-orange-500 font-medium'
  if (percentage.value >= 80) return 'text-yellow-500'
  return 'text-muted-foreground'
})
</script>
