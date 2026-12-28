<script setup lang="ts">
import { computed, nextTick, ref, watch, type CSSProperties } from 'vue'
import { HiOutlineCheck as Check, HiOutlineMagnifyingGlass as Search } from 'vue-icons-plus/hi2'
import { cn } from '@/lib/utils'
import { useLanguageStore } from '@/stores/languageStore'

const { language } = useLanguageStore()

export interface SearchableSelectOption {
  value: string
  label: string
  disabled?: boolean
  tooltip?: string
  badge?: string
  badgeTone?: 'recommended' | 'compatible' | 'tight' | 'insufficient'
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
    searchPlaceholder: undefined,
    emptyText: undefined,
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
const hoveredOption = ref<SearchableSelectOption | null>(null)

function badgeClass(tone?: SearchableSelectOption['badgeTone']): string {
  switch (tone) {
    case 'recommended':
      return 'border border-sky-200 bg-sky-50 text-[#1d63dc] dark:border-sky-900 dark:bg-sky-950/60 dark:text-sky-400'
    case 'compatible':
    case 'tight':
      return 'border border-slate-200 bg-slate-100 text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300'
    case 'insufficient':
      return 'border border-red-200 bg-red-50 text-red-700 dark:border-red-900/60 dark:bg-red-950/40 dark:text-red-400'
    default:
      return 'border border-slate-200 bg-slate-100 text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300'
  }
}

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
        :placeholder="searchPlaceholder || language('common.action.search')"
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
        :title="opt.tooltip"
        :class="
          cn(
            'flex w-full items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-left text-xs transition',
            opt.value === value
              ? 'bg-sky-50 font-bold text-[#1d63dc] dark:bg-sky-950/60 dark:text-sky-400'
              : 'text-slate-700 hover:bg-slate-100 dark:text-slate-200 dark:hover:bg-slate-800',
            opt.disabled ? 'cursor-not-allowed opacity-50' : '',
          )
        "
        @mouseenter="hoveredOption = opt"
        @mouseleave="hoveredOption = null"
        @click="emit('select', opt.value)"
      >
        <span class="truncate font-mono">{{ opt.label }}</span>
        <span class="flex shrink-0 items-center gap-1.5">
          <span
            v-if="opt.badge"
            :class="cn('rounded-full px-1.5 py-0.5 text-[10px] font-semibold', badgeClass(opt.badgeTone))"
          >
            {{ opt.badge }}
          </span>
          <Check
            v-if="opt.value === value"
            class="size-3.5 shrink-0 text-[#1d63dc] dark:text-sky-400"
          />
        </span>
      </button>

      <div
        v-if="filteredOptions.length === 0"
        class="px-3 py-4 text-center text-xs text-slate-400"
      >
        {{ emptyText || language('common.empty.no_matches') }}
      </div>
    </div>

    <div
      v-if="hoveredOption?.tooltip"
      class="border-t border-slate-100 bg-slate-50 px-3 py-2 text-[11px] leading-relaxed text-slate-600 dark:border-slate-800 dark:bg-slate-950/80 dark:text-slate-300"
    >
      <span class="font-semibold text-slate-800 dark:text-slate-100">{{ hoveredOption.value }}:</span>
      {{ hoveredOption.tooltip }}
    </div>
  </div>
</template>
