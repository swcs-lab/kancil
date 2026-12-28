<script setup lang="ts">
import { computed } from 'vue'
import {
  HiOutlineArrowPath as Loader2,
  HiOutlineCheckCircle as CheckCircle2,
  HiOutlineXCircle as XCircle,
} from 'vue-icons-plus/hi2'
import { RiPlugLine as PlugZap } from 'vue-icons-plus/ri'
import DynamicCol from '@/components/pkg/dynamic/DynamicCol.vue'
import DynamicPassword from '@/components/pkg/dynamic/DynamicPassword.vue'
import DynamicSelect from '@/components/pkg/dynamic/DynamicSelect.vue'
import type {
  DynamicFormField,
  DynamicFormFieldOption,
} from '@/components/pkg/dynamic/types'

const props = withDefaults(
  defineProps<{
    field: DynamicFormField
    formData: Record<string, unknown>
    onChange: (key: string, value: unknown, selectedOption?: DynamicFormFieldOption) => void
    errorMessage?: string | null
    disabled?: boolean
  }>(),
  {
    errorMessage: null,
    disabled: false,
  },
)

const stringValue = computed(() => {
  const val = props.formData[props.field.key]
  return typeof val === 'string' || typeof val === 'number' ? String(val) : ''
})

const boolValue = computed(() => Boolean(props.formData[props.field.key]))

function handleInput(event: Event) {
  const val = (event.target as HTMLInputElement | HTMLTextAreaElement).value
  props.onChange(props.field.key, val)
}

function handleToggle() {
  if (props.disabled || props.field.disabled) return
  props.onChange(props.field.key, !boolValue.value)
}

async function handleButtonClick() {
  if (props.disabled || props.field.disabled || props.field.buttonLoading) return
  if (typeof props.field.onButtonClick === 'function') {
    await props.field.onButtonClick(props.formData)
  }
}
</script>

<template>
  <DynamicCol :col="field.col ?? 12">
    <div v-if="field.type === 'switch'" class="flex items-center justify-between gap-3">
      <div>
        <label
          v-if="field.label"
          :for="field.key"
          class="block text-xs font-bold text-slate-900 dark:text-slate-100"
        >
          {{ field.label }}
        </label>
        <p v-if="field.placeholder" class="text-[11px] text-slate-500 dark:text-slate-400">
          {{ field.placeholder }}
        </p>
      </div>
      <button
        :id="field.key"
        type="button"
        role="switch"
        :aria-checked="boolValue"
        :disabled="disabled || field.disabled"
        class="relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200"
        :class="boolValue ? 'bg-[#1d63dc]' : 'bg-slate-300 dark:bg-slate-700'"
        @click="handleToggle"
      >
        <span
          class="pointer-events-none inline-block size-5 transform rounded-full bg-white shadow-xs transition duration-200"
          :class="boolValue ? 'translate-x-5' : 'translate-x-0'"
        />
      </button>
    </div>

    <div v-else-if="field.type === 'button'" class="space-y-2">
      <button
        :id="field.key"
        type="button"
        :disabled="disabled || field.disabled || field.buttonLoading"
        class="inline-flex w-full items-center justify-center gap-2 rounded-lg border border-slate-200 bg-white px-4 py-2 text-xs font-bold text-slate-700 transition hover:border-[#1d63dc]/50 hover:bg-sky-50 hover:text-[#1d63dc] disabled:cursor-not-allowed disabled:opacity-60 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:border-sky-500/50 dark:hover:bg-slate-800 dark:hover:text-sky-400"
        @click="handleButtonClick"
      >
        <Loader2 v-if="field.buttonLoading" class="size-3.5 animate-spin text-[#1d63dc]" />
        <PlugZap v-else class="size-3.5 text-[#1d63dc]" />
        <span>{{ field.buttonLabel || field.label || 'Action' }}</span>
      </button>
      <p
        v-if="field.buttonStatusText"
        class="flex items-center gap-1.5 text-[11px] font-semibold"
        :class="
          field.buttonStatusSuccess
            ? 'text-emerald-600 dark:text-emerald-400'
            : 'text-amber-600 dark:text-amber-400'
        "
      >
        <CheckCircle2 v-if="field.buttonStatusSuccess" class="size-3.5 shrink-0" />
        <XCircle v-else class="size-3.5 shrink-0" />
        <span>{{ field.buttonStatusText }}</span>
      </p>
    </div>

    <div v-else class="space-y-1">
      <label
        v-if="field.label"
        :for="field.key"
        class="block text-xs font-bold text-slate-700 dark:text-slate-300"
      >
        {{ field.label }}
        <span v-if="field.required" class="text-red-500">*</span>
      </label>

      <DynamicPassword
        v-if="field.type === 'password'"
        :id="field.key"
        :model-value="stringValue"
        :placeholder="field.placeholder"
        :disabled="disabled || field.disabled"
        :disable-autofill="field.disableAutofill"
        @update:model-value="(val) => onChange(field.key, val)"
      />

      <DynamicSelect
        v-else-if="field.type === 'select'"
        :id="field.key"
        :field="field"
        :form-data="formData"
        :disabled="disabled || field.disabled"
        :error-message="errorMessage"
        :on-change="(val, opt) => onChange(field.key, val, opt)"
      />

      <textarea
        v-else-if="field.type === 'textarea'"
        :id="field.key"
        :value="stringValue"
        :rows="field.rows ?? 4"
        :placeholder="field.placeholder"
        :disabled="disabled || field.disabled"
        class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs text-slate-900 outline-none focus:border-[#1d63dc] focus:ring-2 focus:ring-[#1d63dc]/15 disabled:opacity-60 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
        @input="handleInput"
      />

      <input
        v-else
        :id="field.key"
        :type="field.type === 'url' ? 'url' : 'text'"
        :value="stringValue"
        :placeholder="field.placeholder"
        :disabled="disabled || field.disabled"
        class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs text-slate-900 outline-none focus:border-[#1d63dc] focus:ring-2 focus:ring-[#1d63dc]/15 disabled:opacity-60 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
        @input="handleInput"
      />

      <p
        v-if="errorMessage && field.type !== 'select'"
        class="text-[11px] font-semibold text-red-600 dark:text-red-400"
      >
        {{ errorMessage }}
      </p>
    </div>
  </DynamicCol>
</template>
