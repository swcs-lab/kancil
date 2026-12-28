<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import {
  HiOutlineArrowLeft as ArrowLeft,
  HiOutlineArrowPath as RefreshCw,
  HiOutlineArrowUp as ArrowUp,
  HiOutlineChevronDown as ChevronDown,
  HiOutlineChevronRight as ChevronRight,
  HiOutlineDocument as FileIcon,
  HiOutlineDocumentDuplicate as Files,
  HiOutlineFolder as Folder,
  HiOutlineFolderOpen as FolderOpen,
  HiOutlineMagnifyingGlass as Search,
  HiOutlineSparkles as Sparkles,
  HiOutlineXMark as X,
} from 'vue-icons-plus/hi2'
import { RiGitBranchLine as GitBranch } from 'vue-icons-plus/ri'
import {
  workspaceService,
  type FileContent,
  type GitStatus,
  type TreeEntry,
} from '@/services/workspace.service'
import { useLanguageStore } from '@/stores/languageStore'

export type SecondaryTab = 'explorer' | 'source-control'

interface FlatTreeRow {
  entry: TreeEntry
  depth: number
}

const props = defineProps<{
  open: boolean
  activeTab: SecondaryTab
}>()

const emit = defineEmits<{
  (e: 'update:activeTab', tab: SecondaryTab): void
  (e: 'close'): void
}>()

const { language } = useLanguageStore()

// Explorer state
const rootName = ref('workspace')
const treeByDir = ref<Record<string, TreeEntry[]>>({})
const expandedDirs = ref<Record<string, boolean>>({})
const loadingTree = ref(false)
const explorerFilter = ref('')
const previewFile = ref<FileContent | null>(null)
const loadingFile = ref(false)
const explorerError = ref('')

// Source Control state
const gitStatus = ref<GitStatus | null>(null)
const loadingGit = ref(false)
const commitMessage = ref('')
const committing = ref(false)
const generatingCommit = ref(false)
const gitError = ref('')
const gitFilter = ref('')

const flatTreeRows = computed<FlatTreeRow[]>(() => {
  const rows: FlatTreeRow[] = []
  const query = explorerFilter.value.trim().toLowerCase()

  function walk(dirPath: string, depth: number) {
    const entries = treeByDir.value[dirPath] ?? []
    for (const entry of entries) {
      if (query) {
        const matches =
          entry.name.toLowerCase().includes(query) || entry.path.toLowerCase().includes(query)
        if (matches || (entry.is_dir && expandedDirs.value[entry.path])) {
          rows.push({ entry, depth })
        }
      } else {
        rows.push({ entry, depth })
      }
      if (entry.is_dir && expandedDirs.value[entry.path]) {
        walk(entry.path, depth + 1)
      }
    }
  }

  walk('', 0)
  return rows
})

const filteredChanges = computed(() => {
  const changes = gitStatus.value?.changes ?? []
  const q = gitFilter.value.trim().toLowerCase()
  if (!q) return changes
  return changes.filter(
    (c) => c.name.toLowerCase().includes(q) || c.path.toLowerCase().includes(q),
  )
})

async function loadDir(dirPath = '') {
  loadingTree.value = dirPath === ''
  explorerError.value = ''
  try {
    const res = await workspaceService.getTree(dirPath)
    if (dirPath === '') {
      rootName.value = res.root
    }
    treeByDir.value = {
      ...treeByDir.value,
      [dirPath]: res.entries,
    }
  } catch (err) {
    explorerError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    loadingTree.value = false
  }
}

async function toggleEntry(entry: TreeEntry) {
  if (entry.is_dir) {
    const next = !expandedDirs.value[entry.path]
    expandedDirs.value = { ...expandedDirs.value, [entry.path]: next }
    if (next && !treeByDir.value[entry.path]) {
      await loadDir(entry.path)
    }
    return
  }

  loadingFile.value = true
  explorerError.value = ''
  try {
    previewFile.value = await workspaceService.readFile(entry.path)
  } catch (err) {
    explorerError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    loadingFile.value = false
  }
}

function collapseAll() {
  expandedDirs.value = {}
}

async function loadGitStatus() {
  loadingGit.value = true
  gitError.value = ''
  try {
    gitStatus.value = await workspaceService.getGitStatus()
  } catch (err) {
    gitError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    loadingGit.value = false
  }
}

async function handleGenerateCommit() {
  if (generatingCommit.value) return
  generatingCommit.value = true
  gitError.value = ''
  try {
    commitMessage.value = await workspaceService.generateCommitMessage()
  } catch (err) {
    gitError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    generatingCommit.value = false
  }
}

async function handleCommit() {
  const msg = commitMessage.value.trim()
  if (!msg || committing.value) return
  committing.value = true
  gitError.value = ''
  try {
    gitStatus.value = await workspaceService.commitChanges(msg)
    commitMessage.value = ''
  } catch (err) {
    gitError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    committing.value = false
  }
}

function statusLetterClass(status: string): string {
  switch (status) {
    case 'A':
    case 'U':
      return 'text-emerald-600 dark:text-emerald-400'
    case 'D':
      return 'text-red-600 dark:text-red-400'
    default:
      return 'text-amber-600 dark:text-amber-400'
  }
}

watch(
  () => [props.open, props.activeTab] as const,
  ([isOpen, tab]) => {
    if (!isOpen) return
    if (tab === 'explorer' && !treeByDir.value['']) {
      void loadDir('')
    }
    if (tab === 'source-control') {
      void loadGitStatus()
    }
  },
)

onMounted(() => {
  if (props.open) {
    void loadDir('')
    void loadGitStatus()
  }
})
</script>

<template>
  <aside
    v-if="props.open"
    class="fixed inset-y-0 end-0 z-50 flex w-80 flex-col border-s border-slate-200/90 bg-[#f8fafc] lg:static lg:w-84 dark:border-slate-800/80 dark:bg-[#0b1120]"
  >
    <!-- Top Tab Strip -->
    <div class="flex h-14 shrink-0 items-center justify-between border-b border-slate-200/80 px-2.5 dark:border-slate-800/80">
      <div class="flex items-center gap-1">
        <button
          type="button"
          :title="language('workspace.secondary.tab_explorer')"
          class="flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-semibold transition"
          :class="
            props.activeTab === 'explorer'
              ? 'bg-sky-100/70 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
              : 'text-slate-600 hover:bg-slate-200/60 dark:text-slate-400 dark:hover:bg-slate-800/70 dark:hover:text-slate-200'
          "
          @click="emit('update:activeTab', 'explorer')"
        >
          <Files class="size-4" />
          <span>{{ language('workspace.secondary.tab_explorer') }}</span>
        </button>

        <button
          type="button"
          :title="language('workspace.secondary.tab_source_control')"
          class="flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-semibold transition"
          :class="
            props.activeTab === 'source-control'
              ? 'bg-sky-100/70 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
              : 'text-slate-600 hover:bg-slate-200/60 dark:text-slate-400 dark:hover:bg-slate-800/70 dark:hover:text-slate-200'
          "
          @click="emit('update:activeTab', 'source-control')"
        >
          <GitBranch class="size-4" />
          <span>{{ language('workspace.secondary.tab_source_control') }}</span>
          <span
            v-if="gitStatus?.changes.length"
            class="rounded-full bg-slate-200 px-1.5 py-0.2 text-[10px] font-bold text-slate-700 dark:bg-slate-700 dark:text-slate-200"
          >
            {{ gitStatus.changes.length }}
          </span>
        </button>
      </div>

      <button
        type="button"
        :aria-label="language('common.action.close')"
        class="flex size-8 items-center justify-center rounded-lg text-slate-500 transition hover:bg-slate-200/70 lg:hidden dark:text-slate-400 dark:hover:bg-slate-800"
        @click="emit('close')"
      >
        <X class="size-4" />
      </button>
    </div>

    <!-- TAB 1: FILE EXPLORER -->
    <div v-if="props.activeTab === 'explorer'" class="flex min-h-0 flex-1 flex-col">
      <!-- File Preview View -->
      <div v-if="previewFile" class="flex min-h-0 flex-1 flex-col">
        <div class="flex items-center justify-between gap-2 border-b border-slate-200/80 px-3 py-2 dark:border-slate-800/80">
          <button
            type="button"
            class="inline-flex items-center gap-1.5 text-xs font-semibold text-[#1d63dc] hover:underline dark:text-sky-400"
            @click="previewFile = null"
          >
            <ArrowLeft class="size-3.5 rtl:rotate-180" />
            <span>{{ language('workspace.secondary.back_to_tree') }}</span>
          </button>
          <span class="truncate font-mono text-[11px] text-slate-500 dark:text-slate-400">
            {{ previewFile.path }}
          </span>
        </div>

        <div class="min-h-0 flex-1 overflow-auto p-3">
          <p v-if="previewFile.binary" class="text-xs text-slate-500 dark:text-slate-400">
            {{ language('workspace.secondary.binary_file') }}
          </p>
          <pre
            v-else
            class="font-mono text-[11px] leading-relaxed whitespace-pre-wrap break-words text-slate-700 dark:text-slate-300"
          >{{ previewFile.content }}</pre>
        </div>
      </div>

      <!-- Folder & File Tree -->
      <template v-else>
        <div class="flex items-center justify-between gap-2 border-b border-slate-200/80 px-3 py-2 dark:border-slate-800/80">
          <span class="truncate text-xs font-bold text-slate-700 dark:text-slate-200">
            {{ rootName }}
          </span>
          <div class="flex items-center gap-1">
            <button
              type="button"
              :title="language('workspace.secondary.collapse_all')"
              class="rounded p-1 text-slate-500 transition hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-800"
              @click="collapseAll"
            >
              <ChevronRight class="size-3.5" />
            </button>
            <button
              type="button"
              :title="language('workspace.secondary.refresh')"
              class="rounded p-1 text-slate-500 transition hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-800"
              @click="loadDir('')"
            >
              <RefreshCw class="size-3.5" :class="loadingTree ? 'animate-spin' : ''" />
            </button>
          </div>
        </div>

        <div class="border-b border-slate-200/70 px-2.5 py-2 dark:border-slate-800/70">
          <div class="flex items-center gap-2 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 dark:border-slate-700 dark:bg-slate-900">
            <Search class="size-3.5 shrink-0 text-slate-400" />
            <input
              v-model="explorerFilter"
              type="text"
              :placeholder="language('workspace.secondary.filter_placeholder')"
              class="w-full bg-transparent text-xs text-slate-800 outline-none placeholder:text-slate-400 dark:text-slate-100"
            />
          </div>
        </div>

        <p v-if="explorerError" class="px-3 pt-2 text-[11px] font-semibold text-red-600 dark:text-red-400">
          {{ explorerError }}
        </p>

        <div class="min-h-0 flex-1 overflow-y-auto px-1.5 py-2">
          <p v-if="loadingFile" class="px-2 py-1 text-[11px] text-slate-400">
            {{ language('common.status.loading') }}
          </p>
          <template v-if="flatTreeRows.length">
            <button
              v-for="row in flatTreeRows"
              :key="row.entry.path"
              type="button"
              :style="{ paddingInlineStart: `${8 + row.depth * 14}px` }"
              class="flex w-full items-center gap-1.5 rounded-lg pe-2 py-1 text-start text-xs transition hover:bg-slate-200/60 dark:hover:bg-slate-800/70"
              :class="
                row.entry.ignored
                  ? 'text-slate-400 dark:text-slate-500'
                  : 'text-slate-700 dark:text-slate-200'
              "
              @click="toggleEntry(row.entry)"
            >
              <template v-if="row.entry.is_dir">
                <ChevronDown
                  v-if="expandedDirs[row.entry.path]"
                  class="size-3.5 shrink-0 text-slate-400"
                />
                <ChevronRight v-else class="size-3.5 shrink-0 text-slate-400 rtl:rotate-180" />
                <FolderOpen
                  v-if="expandedDirs[row.entry.path]"
                  class="size-3.5 shrink-0 text-[#1d63dc] dark:text-sky-400"
                />
                <Folder v-else class="size-3.5 shrink-0 text-slate-400" />
              </template>
              <template v-else>
                <span class="w-3.5 shrink-0" />
                <FileIcon class="size-3.5 shrink-0 text-slate-400" />
              </template>
              <span class="truncate">{{ row.entry.name }}</span>
            </button>
          </template>
          <p v-else-if="!loadingTree" class="px-3 py-4 text-center text-xs text-slate-400">
            {{ language('workspace.secondary.empty_files') }}
          </p>
        </div>
      </template>
    </div>

    <!-- TAB 2: SOURCE CONTROL -->
    <div v-else class="flex min-h-0 flex-1 flex-col">
      <div class="flex items-center justify-between gap-2 border-b border-slate-200/80 px-3 py-2 dark:border-slate-800/80">
        <div class="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-200">
          <GitBranch class="size-3.5 text-[#1d63dc] dark:text-sky-400" />
          <span>{{ gitStatus?.branch || 'main' }}</span>
          <span
            v-if="gitStatus && gitStatus.ahead > 0"
            class="inline-flex items-center gap-0.5 text-[11px] font-medium text-slate-500 dark:text-slate-400"
          >
            <ArrowUp class="size-3" />{{ gitStatus.ahead }}
          </span>
        </div>

        <button
          type="button"
          :title="language('workspace.secondary.refresh')"
          class="rounded p-1 text-slate-500 transition hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-800"
          @click="loadGitStatus"
        >
          <RefreshCw class="size-3.5" :class="loadingGit ? 'animate-spin' : ''" />
        </button>
      </div>

      <!-- Commit Message Box -->
      <div class="space-y-2 border-b border-slate-200/80 p-3 dark:border-slate-800/80">
        <div class="relative">
          <textarea
            v-model="commitMessage"
            rows="2"
            :placeholder="language('workspace.secondary.commit_placeholder')"
            class="w-full resize-none rounded-lg border border-slate-200 bg-white py-1.5 ps-2.5 pe-8 text-xs text-slate-800 outline-none focus:border-[#1d63dc] focus:ring-2 focus:ring-[#1d63dc]/15 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
          />
          <button
            type="button"
            :title="language('workspace.secondary.generate_commit')"
            :disabled="generatingCommit || !gitStatus?.changes.length"
            class="absolute top-1.5 end-1.5 rounded p-1 text-[#1d63dc] transition hover:bg-sky-50 disabled:opacity-40 dark:text-sky-400 dark:hover:bg-slate-800"
            @click="handleGenerateCommit"
          >
            <Sparkles class="size-3.5" :class="generatingCommit ? 'animate-pulse' : ''" />
          </button>
        </div>

        <button
          type="button"
          :disabled="committing || !commitMessage.trim() || !gitStatus?.changes.length"
          class="w-full rounded-lg bg-[#1d63dc] py-1.5 text-xs font-bold text-white transition hover:bg-[#1552bc] disabled:opacity-45"
          @click="handleCommit"
        >
          {{
            committing
              ? language('workspace.secondary.committing')
              : language('workspace.secondary.commit_button')
          }}
        </button>

        <p v-if="gitError" class="text-[11px] font-semibold text-red-600 dark:text-red-400">
          {{ gitError }}
        </p>
      </div>

      <!-- Filter & Changes Header -->
      <div class="border-b border-slate-200/70 px-3 py-2 dark:border-slate-800/70">
        <div class="mb-2 flex items-center justify-between text-[11px] font-bold tracking-wide text-slate-500 uppercase dark:text-slate-400">
          <span>
            {{ language('workspace.secondary.changes_count', { count: filteredChanges.length }) }}
          </span>
        </div>
        <div class="flex items-center gap-2 rounded-lg border border-slate-200 bg-white px-2.5 py-1 dark:border-slate-700 dark:bg-slate-900">
          <Search class="size-3.5 shrink-0 text-slate-400" />
          <input
            v-model="gitFilter"
            type="text"
            :placeholder="language('workspace.secondary.filter_placeholder')"
            class="w-full bg-transparent text-xs text-slate-800 outline-none placeholder:text-slate-400 dark:text-slate-100"
          />
        </div>
      </div>

      <!-- Changed Files List -->
      <div class="min-h-0 flex-1 overflow-y-auto px-1.5 py-2">
        <template v-if="filteredChanges.length">
          <div
            v-for="ch in filteredChanges"
            :key="ch.path"
            class="flex items-center justify-between gap-2 rounded-lg px-2 py-1.5 text-xs hover:bg-slate-200/60 dark:hover:bg-slate-800/70"
          >
            <div class="flex min-w-0 flex-1 items-center gap-1.5">
              <FileIcon class="size-3.5 shrink-0 text-slate-400" />
              <span class="truncate font-medium text-slate-800 dark:text-slate-100">
                {{ ch.name }}
              </span>
              <span
                v-if="ch.dir"
                class="truncate text-[10px] text-slate-400 dark:text-slate-500"
              >
                {{ ch.dir }}
              </span>
            </div>
            <div class="flex shrink-0 items-center gap-1.5 font-mono text-[10px]">
              <span v-if="ch.additions > 0" class="text-emerald-600 dark:text-emerald-400">
                +{{ ch.additions }}
              </span>
              <span v-if="ch.deletions > 0" class="text-red-600 dark:text-red-400">
                -{{ ch.deletions }}
              </span>
              <span class="font-bold" :class="statusLetterClass(ch.status)">
                {{ ch.status }}
              </span>
            </div>
          </div>
        </template>
        <p v-else-if="!loadingGit" class="px-3 py-4 text-center text-xs text-slate-400">
          {{ language('workspace.secondary.empty_changes') }}
        </p>
      </div>
    </div>
  </aside>
</template>
