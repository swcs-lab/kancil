<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  HiOutlineMagnifyingGlassMinus as ZoomOut,
  HiOutlineMagnifyingGlassPlus as ZoomIn,
  HiOutlinePhoto as PhotoIcon,
} from 'vue-icons-plus/hi2'
import { workspaceService } from '@/services/workspace.service'

const props = defineProps<{
  rootPath: string
  filePath: string
}>()

const zoom = ref(100)
const dimensions = ref('')

const rawUrl = computed(() => workspaceService.getRawFileUrl(props.rootPath, props.filePath))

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
        <PhotoIcon class="size-3.5 shrink-0 text-slate-400" />
        <span class="truncate font-mono text-[11px] text-slate-600 dark:text-slate-300">
          {{ filePath }}
        </span>
        <span
          v-if="dimensions"
          class="rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
        >
          {{ dimensions }}
        </span>
      </div>

      <div class="flex items-center gap-1">
        <button
          type="button"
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
