<script setup lang="ts">
import { ref, watch } from 'vue'
import {
  HiOutlineArrowUp as ArrowUp,
  HiOutlineFolder as Folder,
  HiOutlineHome as Home,
  HiOutlineXMark as X,
} from 'vue-icons-plus/hi2'
import { workspaceService, type BrowseDir } from '@/services/workspace.service'
import { useLanguageStore } from '@/stores/languageStore'

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'select', path: string): void
}>()

const { language } = useLanguageStore()

const dirData = ref<BrowseDir | null>(null)
const loading = ref(false)
const errorMsg = ref('')

async function loadPath(targetPath = '') {
  loading.value = true
  errorMsg.value = ''
  try {
    dirData.value = await workspaceService.browseDirs(targetPath)
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    loading.value = false
  }
}

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      void loadPath('')
    }
  },
)

function confirmSelection() {
  if (!dirData.value?.current) return
  emit('select', dirData.value.current)
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="props.open"
      class="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 px-4"
    >
      <div
        class="flex max-h-[80vh] w-full max-w-lg flex-col overflow-hidden rounded-2xl border border-slate-200 bg-[#f8fafc] shadow-xl dark:border-slate-800 dark:bg-slate-900"
      >
        <!-- Header -->
        <div class="flex items-center justify-between border-b border-slate-200/80 px-4 py-3 dark:border-slate-800">
          <h2 class="text-sm font-bold text-slate-800 dark:text-slate-100">
            {{ language('workspace.folder_picker.title') }}
          </h2>
          <button
            type="button"
            :title="language('common.action.close')"
            :aria-label="language('common.action.close')"
            class="rounded-lg p-1 text-slate-500 transition hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-800"
            @click="emit('close')"
          >
            <X class="size-4" />
          </button>
        </div>

        <!-- Current Path Bar -->
        <div class="flex items-center gap-1.5 border-b border-slate-200/70 bg-white px-3 py-2 dark:border-slate-800 dark:bg-slate-950/50">
          <button
            type="button"
            :disabled="!dirData?.parent || loading"
            :title="language('workspace.folder_picker.up')"
            :aria-label="language('workspace.folder_picker.up')"
            class="rounded-lg border border-slate-200 p-1.5 text-slate-600 transition hover:bg-slate-100 disabled:opacity-40 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
            @click="dirData?.parent && loadPath(dirData.parent)"
          >
            <ArrowUp class="size-3.5" />
          </button>
          <button
            type="button"
            :disabled="!dirData?.home || loading"
            :title="language('common.action.home')"
            :aria-label="language('common.action.home')"
            class="rounded-lg border border-slate-200 p-1.5 text-slate-600 transition hover:bg-slate-100 disabled:opacity-40 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
            @click="dirData?.home && loadPath(dirData.home)"
          >
            <Home class="size-3.5" />
          </button>
        <span class="min-w-0 flex-1 truncate font-mono text-xs text-slate-700 dark:text-slate-300">
          {{ dirData?.current || '...' }}
        </span>
      </div>

      <p v-if="errorMsg" class="px-4 pt-2 text-xs font-semibold text-red-600 dark:text-red-400">
        {{ errorMsg }}
      </p>

      <!-- Directory List -->
      <div class="min-h-0 flex-1 overflow-y-auto p-2">
        <p v-if="loading" class="px-3 py-4 text-center text-xs text-slate-400">
          {{ language('common.status.loading') }}
        </p>
        <template v-else-if="dirData?.entries.length">
          <button
            v-for="entry in dirData.entries"
            :key="entry.path"
            type="button"
            class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-start text-xs font-medium text-slate-700 transition hover:bg-slate-200/70 dark:text-slate-200 dark:hover:bg-slate-800"
            @click="loadPath(entry.path)"
          >
            <Folder class="size-4 shrink-0 text-[#1d63dc] dark:text-sky-400" />
            <span class="truncate">{{ entry.name }}</span>
          </button>
        </template>
        <p v-else class="px-3 py-6 text-center text-xs text-slate-400">
          {{ language('workspace.folder_picker.empty') }}
        </p>
      </div>

      <!-- Footer -->
      <div class="flex items-center justify-end gap-2 border-t border-slate-200/80 px-4 py-3 dark:border-slate-800">
        <button
          type="button"
          class="rounded-xl border border-slate-200 px-3.5 py-2 text-xs font-semibold text-slate-600 transition hover:bg-slate-100 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
          @click="emit('close')"
        >
          {{ language('common.action.cancel') }}
        </button>
        <button
          type="button"
          :disabled="!dirData?.current || loading"
          class="rounded-xl bg-[#1d63dc] px-4 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc] disabled:opacity-45"
          @click="confirmSelection"
        >
          {{ language('workspace.folder_picker.select') }}
        </button>
      </div>
      </div>
    </div>
  </Teleport>
</template>
