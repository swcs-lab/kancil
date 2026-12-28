<script setup lang="ts">
import { computed } from 'vue'
import {
  HiOutlineArrowPath as Loader2,
  HiOutlineCheckCircle as CheckCircle2,
  HiOutlineSparkles as Sparkles,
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

async function handleActionButtonClick() {
  const act = props.field.actionButton
  if (!act || act.disabled || act.loading || props.disabled || props.field.disabled) return
  await act.onClick(props.formData)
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

      <div v-else-if="field.type === 'textarea'" class="space-y-1.5">
        <div class="relative overflow-hidden rounded-lg">
          <textarea
            :id="field.key"
            :value="stringValue"
            :rows="field.rows ?? 4"
            :placeholder="field.placeholder"
            :disabled="disabled || field.disabled"
            class="w-full rounded-lg border bg-white px-3 py-2 text-xs text-slate-900 outline-none focus:border-[#1d63dc] focus:ring-2 focus:ring-[#1d63dc]/15 disabled:opacity-60 dark:bg-slate-900 dark:text-slate-100"
            :class="
              field.sparkleLoading
                ? 'border-[#1d63dc]/60 ring-2 ring-[#1d63dc]/15 dark:border-sky-500/60'
                : 'border-slate-200 dark:border-slate-700'
            "
            @input="handleInput"
          />
          <div
            v-if="field.sparkleLoading"
            aria-hidden="true"
            class="pointer-events-none absolute inset-0 overflow-hidden rounded-lg"
          >
            <div
              class="kancil-sparkle-sweep absolute inset-0 bg-gradient-to-r from-transparent via-[#1d63dc]/12 to-transparent dark:via-sky-400/12"
            />
            <Sparkles
              class="kancil-sparkle-twinkle absolute top-2.5 end-3 size-3.5 text-[#1d63dc] dark:text-sky-400"
            />
            <Sparkles
              class="kancil-sparkle-twinkle absolute top-1/2 end-1/4 size-3 -translate-y-1/2 text-[#1d63dc]/80 dark:text-sky-400/80"
              style="animation-delay: 220ms"
            />
            <Sparkles
              class="kancil-sparkle-twinkle absolute bottom-2.5 end-8 size-3 text-[#1d63dc]/70 dark:text-sky-400/70"
              style="animation-delay: 440ms"
            />
          </div>
        </div>
        <div
          v-if="field.hintText || field.actionButton"
          class="flex items-center justify-between gap-2"
        >
          <span class="text-[11px] text-slate-500 dark:text-slate-400">
            {{ field.hintText }}
          </span>
          <button
            v-if="field.actionButton"
            type="button"
            :title="field.actionButton.title"
            :disabled="
              disabled ||
              field.disabled ||
              field.actionButton.disabled ||
              field.actionButton.loading
            "
            class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1 text-[11px] font-bold text-slate-700 transition hover:border-[#1d63dc]/50 hover:bg-sky-50 hover:text-[#1d63dc] disabled:cursor-not-allowed disabled:opacity-45 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:border-sky-500/50 dark:hover:bg-slate-800 dark:hover:text-sky-400"
            @click="handleActionButtonClick"
          >
            <Sparkles
              class="size-3.5 text-[#1d63dc] dark:text-sky-400"
              :class="field.actionButton.loading ? 'kancil-sparkle-twinkle' : ''"
            />
            <span v-if="field.actionButton.label">{{ field.actionButton.label }}</span>
          </button>
        </div>
      </div>

      <div v-else class="relative overflow-hidden rounded-lg">
        <input
          :id="field.key"
          :type="field.type === 'url' ? 'url' : 'text'"
          :value="stringValue"
          :placeholder="field.placeholder"
          :disabled="disabled || field.disabled"
          class="w-full rounded-lg border bg-white px-3 py-2 text-xs text-slate-900 outline-none focus:border-[#1d63dc] focus:ring-2 focus:ring-[#1d63dc]/15 disabled:opacity-60 dark:bg-slate-900 dark:text-slate-100"
          :class="[
            field.actionButton ? 'pe-9' : '',
            field.sparkleLoading
              ? 'border-[#1d63dc]/60 ring-2 ring-[#1d63dc]/15 dark:border-sky-500/60'
              : 'border-slate-200 dark:border-slate-700',
          ]"
          @input="handleInput"
        />
        <div
          v-if="field.sparkleLoading"
          aria-hidden="true"
          class="pointer-events-none absolute inset-0 overflow-hidden rounded-lg"
        >
          <div
            class="kancil-sparkle-sweep absolute inset-0 bg-gradient-to-r from-transparent via-[#1d63dc]/12 to-transparent dark:via-sky-400/12"
          />
          <Sparkles
            class="kancil-sparkle-twinkle absolute inset-y-0 end-10 my-auto size-3.5 text-[#1d63dc] dark:text-sky-400"
          />
          <Sparkles
            class="kancil-sparkle-twinkle absolute inset-y-0 end-16 my-auto size-2.5 text-[#1d63dc]/75 dark:text-sky-400/75"
            style="animation-delay: 260ms"
          />
        </div>
        <button
          v-if="field.actionButton"
          type="button"
          :title="field.actionButton.title"
          :disabled="
            disabled ||
            field.disabled ||
            field.actionButton.disabled ||
            field.actionButton.loading
          "
          class="absolute inset-y-0 end-1.5 my-auto flex size-7 items-center justify-center rounded-md text-[#1d63dc] transition hover:bg-sky-50 disabled:cursor-not-allowed disabled:opacity-45 dark:text-sky-400 dark:hover:bg-slate-800"
          @click="handleActionButtonClick"
        >
          <Sparkles
            class="size-4"
            :class="field.actionButton.loading ? 'kancil-sparkle-twinkle' : ''"
          />
        </button>
      </div>

      <p
        v-if="errorMessage && field.type !== 'select'"
        class="text-[11px] font-semibold text-red-600 dark:text-red-400"
      >
        {{ errorMessage }}
      </p>
    </div>
  </DynamicCol>
</template>
