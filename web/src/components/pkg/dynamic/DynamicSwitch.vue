<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    id?: string
    modelValue: boolean
    disabled?: boolean
    title?: string
  }>(),
  {
    id: undefined,
    disabled: false,
    title: undefined,
  },
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'toggle'): void
}>()

function handleClick() {
  if (props.disabled) return
  emit('update:modelValue', !props.modelValue)
  emit('toggle')
}
</script>

<template>
  <button
    :id="id"
    type="button"
    role="switch"
    :aria-checked="modelValue"
    :disabled="disabled"
    :title="title"
    class="relative inline-flex h-6 w-11 min-w-[44px] shrink-0 cursor-pointer items-center rounded-full border-2 border-transparent transition-colors duration-200 disabled:cursor-not-allowed disabled:opacity-50"
    :class="modelValue ? 'bg-[#1d63dc]' : 'bg-slate-300 dark:bg-slate-700'"
    @click="handleClick"
  >
    <span
      class="pointer-events-none inline-block size-5 transform rounded-full bg-white shadow-xs transition duration-200"
      :class="modelValue ? 'translate-x-5' : 'translate-x-0'"
    />
  </button>
</template>
