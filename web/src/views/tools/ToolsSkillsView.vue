<script setup lang="ts">
import { ref } from 'vue'
import {
  HiOutlineArrowPath as Loader2,
  HiOutlineArrowUpTray as FileUp,
  HiOutlineTrash as Trash2,
} from 'vue-icons-plus/hi2'
import WorkspaceLayout from '@/components/layout/WorkspaceLayout.vue'
import { setupService } from '@/services/setup.service'
import { useLanguageStore } from '@/stores/languageStore'
import { useSetupStore } from '@/stores/setupStore'

const setupStore = useSetupStore()
const { language } = useLanguageStore()

const fileInputRef = ref<HTMLInputElement | null>(null)
const importing = ref(false)
const importError = ref('')

async function handleFileSelect(event: Event) {
  const target = event.target as HTMLInputElement
  const files = target.files ? Array.from(target.files) : []
  if (!files.length) return
  importing.value = true
  importError.value = ''
  try {
    await setupService.importFiles(files)
    const refreshed = await setupService.getStatus()
    setupStore.status = refreshed
  } catch (err) {
    importError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    importing.value = false
    target.value = ''
  }
}

async function handleDelete(slug?: string) {
  if (!slug) return
  try {
    await setupService.deleteImport(slug)
    const refreshed = await setupService.getStatus()
    setupStore.status = refreshed
  } catch {
    // ignore non-blocking error
  }
}
</script>

<template>
  <WorkspaceLayout :top-title="language('workspace.tools.title')">
    <main class="flex-1 overflow-y-auto px-6 py-6">
      <div class="mx-auto max-w-3xl space-y-5">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h1 class="text-xl font-extrabold tracking-tight text-slate-800 dark:text-slate-100">
              {{ language('workspace.tools.title') }}
            </h1>
            <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
              {{ language('workspace.tools.subtitle') }}
            </p>
          </div>

          <div>
            <input
              ref="fileInputRef"
              type="file"
              accept=".zip,.md,.markdown"
              multiple
              class="hidden"
              @change="handleFileSelect"
            />
            <button
              type="button"
              :disabled="importing"
              class="inline-flex items-center gap-2 rounded-xl bg-[#1d63dc] px-3.5 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc] disabled:opacity-55"
              @click="fileInputRef?.click()"
            >
              <Loader2 v-if="importing" class="size-3.5 animate-spin" />
              <FileUp v-else class="size-3.5" />
              <span>{{ language('workspace.tools.upload_hint') }}</span>
            </button>
          </div>
        </div>

        <p v-if="importError" class="text-xs font-semibold text-red-600 dark:text-red-400">
          {{ importError }}
        </p>

        <div
          v-if="setupStore.status?.imported_items?.length"
          class="space-y-2.5"
        >
          <div
            v-for="(item, idx) in setupStore.status.imported_items"
            :key="`${item.slug || item.filename}-${idx}`"
            class="flex items-start justify-between gap-3 rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-4 py-3 dark:border-slate-800 dark:bg-slate-900/75"
          >
            <div class="min-w-0 flex-1 space-y-1">
              <div class="flex flex-wrap items-center gap-1.5">
                <span
                  class="rounded bg-sky-100/80 px-2 py-0.5 text-[10px] font-bold text-[#1d63dc] uppercase dark:bg-slate-800 dark:text-sky-300"
                >
                  {{ item.kind }}
                </span>
                <span class="truncate text-xs font-bold text-slate-800 dark:text-slate-100">
                  {{ item.name }}
                </span>
                <span
                  v-if="item.file_count && item.file_count > 1"
                  class="rounded bg-slate-200/70 px-1.5 py-0.5 text-[10px] font-medium text-slate-600 dark:bg-slate-800 dark:text-slate-300"
                >
                  {{ language('onboarding.import.files_count', { count: item.file_count }) }}
                </span>
                <span
                  v-if="item.vector_synced"
                  class="rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 text-[10px] font-medium text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
                >
                  {{ language('onboarding.import.vector_synced') }}
                </span>
              </div>
              <p v-if="item.description" class="text-xs leading-relaxed text-slate-600 dark:text-slate-300">
                {{ item.description }}
              </p>
              <p class="truncate font-mono text-[10px] text-slate-400 dark:text-slate-500">
                {{ item.storage_path || item.filename }}
              </p>
            </div>
            <button
              v-if="item.slug"
              type="button"
              :aria-label="language('chat.aria.remove_item')"
              class="rounded-lg p-1.5 text-slate-400 transition hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40"
              @click="handleDelete(item.slug)"
            >
              <Trash2 class="size-4" />
            </button>
          </div>
        </div>

        <div
          v-else
          class="rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-6 text-center text-xs text-slate-500 dark:border-slate-800 dark:bg-slate-900/75 dark:text-slate-400"
        >
          {{ language('workspace.tools.empty') }}
        </div>
      </div>
    </main>
  </WorkspaceLayout>
</template>
