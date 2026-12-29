<script setup lang="ts">
import { storeToRefs } from 'pinia'
import { HiOutlineCheckCircle as CheckCircle, HiOutlineXMark as X } from 'vue-icons-plus/hi2'
import { useLanguageStore } from '@/stores/languageStore'
import { useToastStore } from '@/stores/toastStore'

const toastStore = useToastStore()
const { toasts } = storeToRefs(toastStore)
const { dismissToast } = toastStore
const { language } = useLanguageStore()
</script>

<template>
  <div
    v-if="toasts.length"
    class="pointer-events-none fixed bottom-4 left-4 z-[110] flex max-w-sm flex-col gap-2"
  >
    <div
      v-for="item in toasts"
      :key="item.id"
      class="pointer-events-auto flex items-start gap-2.5 rounded-xl border border-slate-200 bg-white px-3.5 py-2.5 text-xs shadow-lg dark:border-slate-700 dark:bg-slate-900"
    >
      <CheckCircle class="mt-0.5 size-4 shrink-0 text-emerald-600 dark:text-emerald-400" />
      <div class="min-w-0 flex-1">
        <p class="font-semibold text-slate-800 dark:text-slate-100">{{ item.message }}</p>
        <p
          v-if="item.detail"
          class="mt-0.5 truncate font-mono text-[11px] text-slate-500 dark:text-slate-400"
        >
          {{ item.detail }}
        </p>
      </div>
      <button
        type="button"
        :title="language('common.action.close')"
        :aria-label="language('common.action.close')"
        class="rounded p-0.5 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200"
        @click="dismissToast(item.id)"
      >
        <X class="size-3.5" />
      </button>
    </div>
  </div>
</template>
