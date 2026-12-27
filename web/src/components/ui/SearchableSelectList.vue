<script setup lang="ts">
import { computed, nextTick, ref, watch, type CSSProperties } from 'vue'
import { Check, Search } from 'lucide-vue-next'
import { cn } from '@/lib/utils'

export interface SearchableSelectOption {
  value: string
  label: string
  disabled?: boolean
}

const props = withDefaults(
  defineProps<{
    options: SearchableSelectOption[]
    value: string
    searchPlaceholder?: string
    emptyText?: string
    hideSearch?: boolean
    fixedStyle?: CSSProperties
  }>(),
  {
    searchPlaceholder: 'Search model...',
    emptyText: 'No matching options found',
    hideSearch: false,
    fixedStyle: undefined,
  },
)

const emit = defineEmits<{
  (e: 'select', val: string): void
}>()

const rootRef = ref<HTMLDivElement | null>(null)
const searchQuery = ref('')
const searchInputRef = ref<HTMLInputElement | null>(null)

defineExpose({ rootRef })

const filteredOptions = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return props.options
  return props.options.filter(
    (opt) => opt.label.toLowerCase().includes(q) || opt.value.toLowerCase().includes(q),
  )
})

watch(
  () => props.options,
  async () => {
    await nextTick()
    if (!props.hideSearch) {
      searchInputRef.value?.focus()
    }
  },
  { immediate: true },
)
</script>

<template>
  <div
    ref="rootRef"
    :style="fixedStyle"
    :class="
      cn(
        'fixed z-[9999] overflow-hidden rounded-xl border border-slate-200 bg-white shadow-xl dark:border-slate-700 dark:bg-slate-900',
      )
    "
  >
    <div
      v-if="!hideSearch"
      class="flex items-center gap-2 border-b border-slate-100 px-3 py-2 dark:border-slate-800"
    >
      <Search class="size-3.5 shrink-0 text-slate-400" />
      <input
        ref="searchInputRef"
        v-model="searchQuery"
        type="text"
        :placeholder="searchPlaceholder"
        class="w-full bg-transparent text-xs text-slate-900 outline-none placeholder:text-slate-400 dark:text-slate-100"
        @keydown.stop
      />
    </div>

    <div class="max-h-52 overflow-y-auto p-1">
      <button
        v-for="opt in filteredOptions"
        :key="opt.value"
        type="button"
        :disabled="opt.disabled"
        :class="
          cn(
            'flex w-full items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-left text-xs transition',
            opt.value === value
              ? 'bg-sky-50 font-bold text-[#1d63dc] dark:bg-sky-950/60 dark:text-sky-400'
              : 'text-slate-700 hover:bg-slate-100 dark:text-slate-200 dark:hover:bg-slate-800',
            opt.disabled ? 'cursor-not-allowed opacity-50' : '',
          )
        "
        @click="emit('select', opt.value)"
      >
        <span class="truncate font-mono">{{ opt.label }}</span>
        <Check
          v-if="opt.value === value"
          class="size-3.5 shrink-0 text-[#1d63dc] dark:text-sky-400"
        />
      </button>

      <div
        v-if="filteredOptions.length === 0"
        class="px-3 py-4 text-center text-xs text-slate-400"
      >
        {{ emptyText }}
      </div>
    </div>
  </div>
</template>
