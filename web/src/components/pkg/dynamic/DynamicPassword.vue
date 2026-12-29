<script setup lang="ts">
import { ref } from 'vue'
import { HiOutlineEye as Eye, HiOutlineEyeSlash as EyeOff } from 'vue-icons-plus/hi2'
import { useLanguageStore } from '@/stores/languageStore'

const { language } = useLanguageStore()

const props = withDefaults(
  defineProps<{
    id?: string
    modelValue: string
    placeholder?: string
    disabled?: boolean
    disableAutofill?: boolean
  }>(),
  {
    id: undefined,
    placeholder: '',
    disabled: false,
    disableAutofill: false,
  },
)

const emit = defineEmits<{
  (e: 'update:modelValue', val: string): void
}>()

const visible = ref(false)
const unlocked = ref(!props.disableAutofill)

function unlockInput() {
  unlocked.value = true
}
</script>

<template>
  <div class="relative w-full">
    <input
      :id="id"
      :type="visible ? 'text' : 'password'"
      :value="modelValue"
      :placeholder="placeholder"
      :disabled="disabled"
      :readonly="disableAutofill && !unlocked"
      :autocomplete="disableAutofill ? 'new-password' : 'current-password'"
      data-lpignore="true"
      data-1p-ignore="true"
      data-form-type="other"
      class="w-full rounded-lg border border-slate-200 bg-white py-2 pr-9 pl-3 text-xs text-slate-900 outline-none focus:border-[#1d63dc] focus:ring-2 focus:ring-[#1d63dc]/15 disabled:opacity-60 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
      @pointerdown="unlockInput"
      @focus="unlockInput"
      @input="emit('update:modelValue', ($event.target as HTMLInputElement).value)"
    />
    <button
      type="button"
      tabindex="-1"
      :title="visible ? language('common.action.hide_password') : language('common.action.show_password')"
      :aria-label="visible ? language('common.action.hide_password') : language('common.action.show_password')"
      class="absolute inset-y-0 right-0 flex items-center pr-2.5 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200"
      @click="visible = !visible"
    >
      <EyeOff v-if="visible" class="size-3.5" />
      <Eye v-else class="size-3.5" />
    </button>
  </div>
</template>
