<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { ChevronDown, X } from 'lucide-vue-next'
import { cn } from '@/lib/utils'
import SearchableSelectList, {
  type SearchableSelectOption,
} from '@/components/ui/SearchableSelectList.vue'

export type { SearchableSelectOption }

const props = withDefaults(
  defineProps<{
    id?: string
    value: string
    options: SearchableSelectOption[]
    placeholder?: string
    disabled?: boolean
    loading?: boolean
    errorMessage?: string | null
    className?: string
    hideSearch?: boolean
    clearable?: boolean
  }>(),
  {
    id: undefined,
    placeholder: 'Select option...',
    disabled: false,
    loading: false,
    errorMessage: null,
    className: '',
    hideSearch: false,
    clearable: false,
  },
)

const emit = defineEmits<{
  (e: 'change', val: string): void
  (e: 'open'): void
}>()

const isOpen = ref(false)
const openUpward = ref(false)
const containerRef = ref<HTMLDivElement | null>(null)

const selectedLabel = computed(() => {
  const found = props.options.find((o) => o.value === props.value)
  return found ? found.label : props.value
})

function handleOutsideClick(event: MouseEvent) {
  if (containerRef.value?.contains(event.target as Node)) return
  isOpen.value = false
}

function handleEsc(event: KeyboardEvent) {
  if (event.key === 'Escape') isOpen.value = false
}

watch(isOpen, (val) => {
  if (val) {
    document.addEventListener('mousedown', handleOutsideClick)
    document.addEventListener('keydown', handleEsc)
  } else {
    document.removeEventListener('mousedown', handleOutsideClick)
    document.removeEventListener('keydown', handleEsc)
  }
})

onUnmounted(() => {
  document.removeEventListener('mousedown', handleOutsideClick)
  document.removeEventListener('keydown', handleEsc)
})

function toggleOpen() {
  if (props.disabled) return
  if (!isOpen.value && containerRef.value) {
    const rect = containerRef.value.getBoundingClientRect()
    const spaceBelow = window.innerHeight - rect.bottom
    openUpward.value = spaceBelow < 240 && rect.top > spaceBelow
    emit('open')
  }
  isOpen.value = !isOpen.value
}

function handleSelect(val: string) {
  emit('change', val)
  isOpen.value = false
}

function clearValue(e: MouseEvent) {
  e.stopPropagation()
  emit('change', '')
}
</script>

<template>
  <div ref="containerRef" class="relative w-full">
    <button
      :id="id"
      type="button"
      :disabled="disabled"
      :aria-expanded="isOpen"
      :class="
        cn(
          'flex w-full items-center justify-between gap-2 rounded-lg border border-slate-200 bg-white px-3 py-2 text-left text-xs text-slate-900 transition outline-none focus:border-[#1d63dc] focus:ring-2 focus:ring-[#1d63dc]/15 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100',
          disabled ? 'cursor-not-allowed opacity-60' : 'cursor-pointer hover:border-slate-300 dark:hover:border-slate-600',
          errorMessage ? 'border-red-500' : '',
          className,
        )
      "
      @click="toggleOpen"
    >
      <span
        class="truncate font-mono"
        :class="selectedLabel ? 'text-slate-900 dark:text-slate-100' : 'text-slate-400'"
      >
        {{ loading ? 'Loading models...' : selectedLabel || placeholder }}
      </span>

      <span class="flex shrink-0 items-center gap-1">
        <X
          v-if="clearable && value && !disabled"
          class="size-3.5 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200"
          @click="clearValue"
        />
        <ChevronDown
          class="size-3.5 text-slate-400 transition-transform"
          :class="isOpen ? 'rotate-180' : ''"
        />
      </span>
    </button>

    <SearchableSelectList
      v-if="isOpen"
      :options="options"
      :value="value"
      :hide-search="hideSearch"
      :open-upward="openUpward"
      @select="handleSelect"
    />

    <p v-if="errorMessage" class="mt-1 text-[11px] font-semibold text-red-600">
      {{ errorMessage }}
    </p>
  </div>
</template>
