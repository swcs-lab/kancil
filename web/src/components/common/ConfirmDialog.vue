<script setup lang="ts">
import { HiOutlineExclamationTriangle as AlertTriangle } from 'vue-icons-plus/hi2'
import { useLanguageStore } from '@/stores/languageStore'

defineProps<{
  open: boolean
  title: string
  message: string
  confirmLabel?: string
  cancelLabel?: string
  loading?: boolean
}>()

const emit = defineEmits<{
  (e: 'confirm'): void
  (e: 'cancel'): void
}>()

const { language } = useLanguageStore()
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-[120] flex items-center justify-center bg-slate-950/60 p-4"
    >
      <div
        role="alertdialog"
        aria-modal="true"
        class="w-full max-w-sm rounded-2xl border border-slate-200 bg-[#f8fafc] p-5 shadow-xl dark:border-slate-800 dark:bg-[#0b1120]"
      >
        <div class="flex items-start gap-3">
          <div
            class="flex size-9 shrink-0 items-center justify-center rounded-xl bg-red-100 text-red-600 dark:bg-red-950/60 dark:text-red-400"
          >
            <AlertTriangle class="size-5" />
          </div>
          <div class="min-w-0 flex-1">
            <h3 class="text-sm font-extrabold text-slate-800 dark:text-slate-100">
              {{ title }}
            </h3>
            <p class="mt-1 text-xs leading-relaxed text-slate-600 dark:text-slate-400">
              {{ message }}
            </p>
          </div>
        </div>

        <div class="mt-5 flex items-center justify-end gap-2">
          <button
            type="button"
            :disabled="loading"
            class="rounded-xl border border-slate-200 px-3.5 py-2 text-xs font-semibold text-slate-600 transition hover:bg-slate-100 disabled:opacity-50 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
            @click="emit('cancel')"
          >
            {{ cancelLabel || language('common.action.cancel') }}
          </button>
          <button
            type="button"
            :disabled="loading"
            class="rounded-xl bg-red-600 px-4 py-2 text-xs font-bold text-white transition hover:bg-red-700 disabled:opacity-50"
            @click="emit('confirm')"
          >
            {{ confirmLabel || language('common.action.delete') }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
