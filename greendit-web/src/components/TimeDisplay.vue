<template>
  <Tooltip>
    <TooltipTrigger as-child>
      <time :datetime="isoDate"
        class="cursor-help whitespace-nowrap focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:outline-none rounded-sm"
        tabindex="0">
        {{ relativeTime }}
      </time>
    </TooltipTrigger>
    <TooltipContent>
      <p>{{ fullDate }}</p>
    </TooltipContent>
  </Tooltip>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { formatRelativeTime, formatFullDate } from '@/lib/utils'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'

interface Props {
  date: string | Date
}

const props = defineProps<Props>()

const dateObj = computed(() => new Date(props.date))
const isoDate = computed(() => dateObj.value.toISOString())
const fullDate = computed(() => formatFullDate(props.date))
const relativeTime = computed(() => formatRelativeTime(props.date))
</script>
