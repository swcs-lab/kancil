<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  HiOutlineArrowPath as Loader2,
  HiOutlineArrowUpTray as FileUp,
  HiOutlineCheckCircle as CheckCircle,
  HiOutlineGlobeAlt as Globe,
  HiOutlineMagnifyingGlass as Search,
  HiOutlineTrash as Trash2,
} from 'vue-icons-plus/hi2'
import WorkspaceLayout from '@/components/layout/WorkspaceLayout.vue'
import { setupService } from '@/services/setup.service'
import { useLanguageStore } from '@/stores/languageStore'
import { useSetupStore } from '@/stores/setupStore'

type SkillsSection = 'explorer' | 'installed'

const setupStore = useSetupStore()
const { language } = useLanguageStore()

const activeSection = ref<SkillsSection>('installed')
const fileInputRef = ref<HTMLInputElement | null>(null)
const importing = ref(false)
const importError = ref('')
const searchQuery = ref('')

const installedItems = computed(() => setupStore.status?.imported_items ?? [])

const filteredInstalled = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return installedItems.value
  return installedItems.value.filter(
    (item) =>
      (item.name || '').toLowerCase().includes(q) ||
      (item.slug || '').toLowerCase().includes(q) ||
      (item.description || '').toLowerCase().includes(q) ||
      (item.tags || []).join(' ').toLowerCase().includes(q),
  )
})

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
    activeSection.value = 'installed'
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
  <WorkspaceLayout :top-title="language('workspace.skills.title')">
    <div class="flex min-h-0 flex-1 overflow-hidden">
      <!-- Skills Left Sub-Sidebar -->
      <aside
        class="w-52 shrink-0 border-e border-slate-200/90 bg-[#f8fafc] p-2.5 dark:border-slate-800/80 dark:bg-[#0b1120]"
      >
        <p class="px-2.5 pb-2 text-[11px] font-bold tracking-wider text-slate-400 uppercase dark:text-slate-500">
          {{ language('workspace.skills.title') }}
        </p>
        <div class="space-y-1">
          <button
            type="button"
            class="flex w-full items-center gap-2 rounded-xl px-3 py-2 text-left text-xs font-semibold transition"
            :class="
              activeSection === 'explorer'
                ? 'border-s-2 border-[#1d63dc] bg-sky-100/80 text-[#1d63dc] dark:border-sky-400 dark:bg-slate-800/90 dark:text-sky-300'
                : 'border-s-2 border-transparent text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70'
            "
            @click="activeSection = 'explorer'"
          >
            <Globe class="size-4" />
            <span>{{ language('workspace.skills.nav_explorer') }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center justify-between gap-2 rounded-xl px-3 py-2 text-left text-xs font-semibold transition"
            :class="
              activeSection === 'installed'
                ? 'border-s-2 border-[#1d63dc] bg-sky-100/80 text-[#1d63dc] dark:border-sky-400 dark:bg-slate-800/90 dark:text-sky-300'
                : 'border-s-2 border-transparent text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70'
            "
            @click="activeSection = 'installed'"
          >
            <span class="flex items-center gap-2">
              <CheckCircle class="size-4" />
              <span>{{ language('workspace.skills.nav_installed') }}</span>
            </span>
            <span
              class="rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
            >
              {{ installedItems.length }}
            </span>
          </button>
        </div>
      </aside>

      <!-- Skills Content -->
      <main class="flex-1 overflow-y-auto px-6 py-6">
        <div class="mx-auto max-w-3xl space-y-5">
          <input
            ref="fileInputRef"
            type="file"
            accept=".zip,.md,.markdown"
            multiple
            class="hidden"
            @change="handleFileSelect"
          />

          <!-- Explorer Section -->
          <template v-if="activeSection === 'explorer'">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h1 class="text-xl font-extrabold tracking-tight text-slate-800 dark:text-slate-100">
                  {{ language('workspace.skills.explorer_title') }}
                </h1>
                <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                  {{ language('workspace.skills.explorer_subtitle') }}
                </p>
              </div>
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

            <p v-if="importError" class="text-xs font-semibold text-red-600 dark:text-red-400">
              {{ importError }}
            </p>

            <div class="rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-5 dark:border-slate-800 dark:bg-slate-900/75">
              <p class="text-xs font-semibold text-slate-700 dark:text-slate-200">
                {{ language('workspace.skills.package_drop_title') }}
              </p>
              <p class="mt-1 text-xs leading-relaxed text-slate-500 dark:text-slate-400">
                {{ language('workspace.skills.package_drop_desc') }}
              </p>
            </div>
          </template>

          <!-- Installed Section -->
          <template v-else>
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h1 class="text-xl font-extrabold tracking-tight text-slate-800 dark:text-slate-100">
                  {{ language('workspace.skills.installed_title') }}
                </h1>
                <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                  {{ language('workspace.skills.installed_subtitle') }}
                </p>
              </div>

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

            <div class="flex items-center gap-2 rounded-xl border border-slate-200 bg-white px-3 py-2 dark:border-slate-800 dark:bg-slate-900">
              <Search class="size-4 text-slate-400" />
              <input
                v-model="searchQuery"
                type="text"
                :placeholder="language('workspace.secondary.filter_placeholder')"
                class="w-full bg-transparent text-xs text-slate-800 outline-none placeholder:text-slate-400 dark:text-slate-100"
              />
            </div>

            <div v-if="filteredInstalled.length" class="space-y-2.5">
              <div
                v-for="(item, idx) in filteredInstalled"
                :key="`${item.slug || item.filename}-${idx}`"
                class="flex items-start justify-between gap-3 rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-4 py-3 dark:border-slate-800 dark:bg-slate-900/75"
              >
                <div class="min-w-0 flex-1 space-y-1">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span class="text-xs font-bold text-slate-800 dark:text-slate-100">
                      {{ item.name }}
                    </span>
                    <span
                      class="rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 text-[10px] font-semibold text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
                    >
                      {{ item.kind }}
                    </span>
                    <span
                      v-if="item.vector_synced"
                      class="rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 text-[10px] text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
                    >
                      vector
                    </span>
                  </div>
                  <p v-if="item.description" class="text-xs text-slate-500 dark:text-slate-400">
                    {{ item.description }}
                  </p>
                </div>

                <button
                  type="button"
                  :aria-label="language('common.action.delete')"
                  class="rounded-lg p-1.5 text-slate-400 transition hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40 dark:hover:text-red-400"
                  @click="handleDelete(item.slug || item.filename)"
                >
                  <Trash2 class="size-3.5" />
                </button>
              </div>
            </div>

            <div
              v-else
              class="rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-4 py-8 text-center text-xs text-slate-500 dark:border-slate-800 dark:bg-slate-900/75 dark:text-slate-400"
            >
              {{ language('workspace.tools.empty') }}
            </div>
          </template>
        </div>
      </main>
    </div>
  </WorkspaceLayout>
</template>
