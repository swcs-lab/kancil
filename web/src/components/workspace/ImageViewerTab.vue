<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  HiOutlineMagnifyingGlassMinus as ZoomOut,
  HiOutlineMagnifyingGlassPlus as ZoomIn,
} from 'vue-icons-plus/hi2'
import { workspaceService } from '@/services/workspace.service'
import { useLanguageStore } from '@/stores/languageStore'
import { useToastStore } from '@/stores/toastStore'
import { getMaterialFileIconUrl } from '@/utils/materialIcons'

const props = defineProps<{
  rootPath: string
  filePath: string
}>()

const { language } = useLanguageStore()
const { showToast } = useToastStore()

const zoom = ref(100)
const dimensions = ref('')

const fullPath = computed(() => {
  const r = props.rootPath.replace(/\/+$/, '')
  const f = props.filePath.replace(/^\/+/, '')
  return r ? `${r}/${f}` : props.filePath
})

const rawUrl = computed(() => workspaceService.getRawFileUrl(props.rootPath, props.filePath))

async function copyFullPath() {
  try {
    await navigator.clipboard.writeText(fullPath.value)
    showToast(language('common.status.copied_path'), fullPath.value)
  } catch {
    // ignore clipboard error
  }
}

function onImageLoad(event: Event) {
  const img = event.target as HTMLImageElement
  if (img.naturalWidth && img.naturalHeight) {
    dimensions.value = `${img.naturalWidth} × ${img.naturalHeight}`
  }
}
</script>

<template>
  <div class="flex flex-1 flex-col overflow-hidden bg-[#f8fafc] dark:bg-[#0b1120]">
    <div
      class="flex h-9 shrink-0 items-center justify-between border-b border-slate-200/80 px-4 text-xs dark:border-slate-800/80"
    >
      <div class="flex min-w-0 items-center gap-2">
        <img
          :src="getMaterialFileIconUrl(props.filePath)"
          alt=""
          class="size-4 shrink-0"
        />
        <button
          type="button"
          :title="language('common.action.copy_path')"
          class="truncate text-left font-mono text-[11px] text-slate-600 transition hover:text-[#1d63dc] dark:text-slate-300 dark:hover:text-sky-400"
          @click="copyFullPath"
        >
          {{ fullPath }}
        </button>
        <span
          v-if="dimensions"
          class="shrink-0 rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
        >
          {{ dimensions }}
        </span>
      </div>

      <div class="flex items-center gap-1">
        <button
          type="button"
          :title="language('common.action.zoom_out')"
          :aria-label="language('common.action.zoom_out')"
          class="rounded-md p-1 text-slate-500 transition hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-800"
          @click="zoom = Math.max(25, zoom - 25)"
        >
          <ZoomOut class="size-3.5" />
        </button>
        <button
          type="button"
          class="rounded-md px-1.5 py-0.5 font-mono text-[11px] text-slate-600 hover:bg-slate-200/70 dark:text-slate-300 dark:hover:bg-slate-800"
          @click="zoom = 100"
        >
          {{ zoom }}%
        </button>
        <button
          type="button"
          :title="language('common.action.zoom_in')"
          :aria-label="language('common.action.zoom_in')"
          class="rounded-md p-1 text-slate-500 transition hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-800"
          @click="zoom = Math.min(300, zoom + 25)"
        >
          <ZoomIn class="size-3.5" />
        </button>
      </div>
    </div>

    <div class="flex flex-1 items-center justify-center overflow-auto p-6">
      <img
        :src="rawUrl"
        :alt="filePath"
        :style="{ transform: `scale(${zoom / 100})`, transformOrigin: 'center center' }"
        class="max-h-full max-w-full rounded-lg border border-slate-200/70 object-contain transition-transform dark:border-slate-800"
        @load="onImageLoad"
      />
    </div>
  </div>
</template>
