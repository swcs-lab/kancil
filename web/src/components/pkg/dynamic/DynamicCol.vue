<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    col?: number
    className?: string
  }>(),
  {
    col: 12,
    className: '',
  },
)

const colClass = computed(() => {
  const c = Math.min(12, Math.max(1, props.col || 12))
  const map: Record<number, string> = {
    1: 'col-span-12 sm:col-span-1',
    2: 'col-span-12 sm:col-span-2',
    3: 'col-span-12 sm:col-span-3',
    4: 'col-span-12 sm:col-span-4',
    5: 'col-span-12 sm:col-span-5',
    6: 'col-span-12 sm:col-span-6',
    7: 'col-span-12 sm:col-span-7',
    8: 'col-span-12 sm:col-span-8',
    9: 'col-span-12 sm:col-span-9',
    10: 'col-span-12 sm:col-span-10',
    11: 'col-span-12 sm:col-span-11',
    12: 'col-span-12',
  }
  return `${map[c] ?? 'col-span-12'} min-w-0 ${props.className}`.trim()
})
</script>

<template>
  <div :class="colClass">
    <slot />
  </div>
</template>
