<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { storeToRefs } from 'pinia'
import DOMPurify from 'dompurify'
import gsap from 'gsap'
import {
  HiOutlineArrowLeft as ArrowLeft,
  HiOutlineArrowPath as RefreshCw,
  HiOutlineArrowUp as ArrowUp,
  HiOutlineChevronDown as ChevronDown,
  HiOutlineChevronRight as ChevronRight,
  HiOutlineDocument as FileIcon,
  HiOutlineDocumentDuplicate as Files,
  HiOutlineDocumentDuplicate as Copy,
  HiOutlineDocumentText as ArtifactIcon,
  HiOutlineMagnifyingGlass as Search,
  HiOutlinePlay as Play,
  HiOutlineSparkles as Sparkles,
  HiOutlineTrash as Trash,
  HiOutlineXMark as X,
} from 'vue-icons-plus/hi2'
import { RiGitBranchLine as GitBranch } from 'vue-icons-plus/ri'
import ChatMarkdownRenderer from '@/components/chat/ChatMarkdownRenderer.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import SkeletonShimmer from '@/components/common/SkeletonShimmer.vue'
import { type ChatArtifact, chatService } from '@/services/chat.service'
import { useChatStore } from '@/stores/chatStore'
import { highlightCodeHtml } from '@/utils/highlightCode'
import { getMaterialFileIconUrl, getMaterialFolderIconUrl } from '@/utils/materialIcons'
import {
  workspaceService,
  type FileContent,
  type GitGraphCommit,
  type GitStatus,
  type TreeEntry,
} from '@/services/workspace.service'
import { useContextMenuStore } from '@/stores/contextMenuStore'
import { useLanguageStore } from '@/stores/languageStore'
import { useSidebarStore } from '@/stores/sidebarStore'
import { useToastStore } from '@/stores/toastStore'

export type SecondaryTab = 'explorer' | 'source-control' | 'artifact'
export type SourceControlSubTab = 'changes' | 'graph'
export type ArtifactSubTab = 'plan' | 'review'

interface FlatTreeRow {
  entry: TreeEntry
  depth: number
}

const LANE_COLORS = ['#60a5fa', '#f59e0b', '#ec4899', '#34d399', '#a78bfa']

const props = defineProps<{
  open: boolean
  activeTab: SecondaryTab
  rootPath: string
}>()

const emit = defineEmits<{
  (e: 'update:activeTab', tab: SecondaryTab): void
  (e: 'close'): void
  (e: 'openFile', payload: { path: string; name: string }): void
}>()

const { language } = useLanguageStore()
const { showMenu } = useContextMenuStore()
const { showToast } = useToastStore()
const chatStore = useChatStore()

const artifactSubTab = ref<ArtifactSubTab>('plan')
const selectedArtifact = ref<ChatArtifact | null>(null)
const pendingDeleteArtifact = ref<ChatArtifact | null>(null)

const filteredArtifacts = computed(() =>
  chatStore.artifacts.filter((a) => a.kind === artifactSubTab.value),
)

async function confirmDeleteArtifact() {
  const target = pendingDeleteArtifact.value
  if (!target) return
  pendingDeleteArtifact.value = null
  try {
    await chatService.deleteArtifact(target.id)
    chatStore.artifacts = chatStore.artifacts.filter((a) => a.id !== target.id)
    if (selectedArtifact.value?.id === target.id) {
      selectedArtifact.value = null
    }
  } catch {
    // ignore non-blocking error
  }
}
const sidebarStore = useSidebarStore()
const { secondarySidebarWidth } = storeToRefs(sidebarStore)
const { setSecondarySidebarWidth, resetSecondarySidebarWidth } = sidebarStore
const isResizingSecondary = ref(false)
const isDesktop = ref(typeof window !== 'undefined' ? window.innerWidth >= 1024 : true)

function updateDesktopFlag() {
  if (typeof window !== 'undefined') {
    isDesktop.value = window.innerWidth >= 1024
  }
}

function onSecondaryMouseMove(e: MouseEvent) {
  if (!isResizingSecondary.value || typeof window === 'undefined') return
  const nextWidth = window.innerWidth - e.clientX
  if (nextWidth < 160) {
    emit('close')
    stopSecondaryResize()
    return
  }
  setSecondarySidebarWidth(nextWidth)
}

function stopSecondaryResize() {
  if (!isResizingSecondary.value) return
  isResizingSecondary.value = false
  if (typeof document !== 'undefined') {
    document.body.style.cursor = ''
    document.body.style.userSelect = ''
  }
  if (typeof window !== 'undefined') {
    window.removeEventListener('mousemove', onSecondaryMouseMove)
    window.removeEventListener('mouseup', stopSecondaryResize)
  }
}

function startSecondaryResize(e: MouseEvent) {
  e.preventDefault()
  isResizingSecondary.value = true
  if (typeof document !== 'undefined') {
    document.body.style.cursor = 'col-resize'
    document.body.style.userSelect = 'none'
  }
  if (typeof window !== 'undefined') {
    window.addEventListener('mousemove', onSecondaryMouseMove)
    window.addEventListener('mouseup', stopSecondaryResize)
  }
}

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
const scSubTab = ref<SourceControlSubTab>('changes')
const gitStatus = ref<GitStatus | null>(null)
const loadingGit = ref(false)
const commitMessage = ref('')
const committing = ref(false)
const generatingCommit = ref(false)
const gitError = ref('')
const gitFilter = ref('')

// Graph state
const graphCommits = ref<GitGraphCommit[]>([])
const loadingGraph = ref(false)
const selectedCommit = ref<GitGraphCommit | null>(null)
const copiedHash = ref('')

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

function laneIndexForCommit(commit: GitGraphCommit, idx: number): number {
  const parentCount = commit.parents?.length ?? 0
  if (parentCount > 1) return 1
  if (idx % 7 === 3) return 1
  return 0
}

function laneColor(lane: number): string {
  return LANE_COLORS[lane % LANE_COLORS.length] ?? '#60a5fa'
}

async function loadDir(dirPath = '') {
  if (!props.rootPath) return
  loadingTree.value = dirPath === ''
  explorerError.value = ''
  try {
    const res = await workspaceService.getTree(props.rootPath, dirPath)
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
    if (next) {
      await loadDir(entry.path)
    }
    return
  }

  emit('openFile', { path: entry.path, name: entry.name })
}

function collapseAll() {
  expandedDirs.value = {}
}

async function loadGitStatus() {
  if (!props.rootPath) return
  loadingGit.value = true
  gitError.value = ''
  try {
    gitStatus.value = await workspaceService.getGitStatus(props.rootPath)
  } catch (err) {
    gitError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    loadingGit.value = false
  }
}

async function loadGitGraph() {
  if (!props.rootPath) return
  loadingGraph.value = true
  gitError.value = ''
  try {
    const res = await workspaceService.getGitGraph(props.rootPath)
    graphCommits.value = res.commits
  } catch (err) {
    gitError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    loadingGraph.value = false
  }
}

async function handleGenerateCommit() {
  if (generatingCommit.value || !props.rootPath) return
  generatingCommit.value = true
  gitError.value = ''
  try {
    commitMessage.value = await workspaceService.generateCommitMessage(props.rootPath)
  } catch (err) {
    gitError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    generatingCommit.value = false
  }
}

async function handleCommit() {
  const msg = commitMessage.value.trim()
  if (!msg || committing.value || !props.rootPath) return
  committing.value = true
  gitError.value = ''
  try {
    gitStatus.value = await workspaceService.commitChanges(props.rootPath, msg)
    commitMessage.value = ''
    if (scSubTab.value === 'graph') {
      await loadGitGraph()
    }
  } catch (err) {
    gitError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    committing.value = false
  }
}

async function copyHash(hash: string) {
  try {
    await navigator.clipboard.writeText(hash)
    copiedHash.value = hash
    setTimeout(() => {
      copiedHash.value = ''
    }, 1500)
  } catch {
    // ignore clipboard error
  }
}

function copyRelativePath(relPath: string) {
  const r = props.rootPath.replace(/\/+$/, '')
  const f = relPath.replace(/^\/+/, '')
  const full = r ? `${r}/${f}` : relPath
  void navigator.clipboard.writeText(full)
  showToast(language('common.status.copied_path'), full)
}

const explorerModalMode = ref<'new-file' | 'new-folder' | 'rename' | null>(null)
const explorerModalValue = ref('')
const explorerModalSource = ref('')
const explorerModalSubmitting = ref(false)
const explorerModalError = ref('')
const pendingDeleteEntry = ref<TreeEntry | null>(null)
const deletingEntry = ref(false)

function parentDirOf(relPath: string): string {
  const idx = relPath.lastIndexOf('/')
  return idx > 0 ? relPath.slice(0, idx) : ''
}

function openCreateModal(mode: 'new-file' | 'new-folder', baseDir: string) {
  explorerModalMode.value = mode
  explorerModalSource.value = ''
  explorerModalValue.value = baseDir ? `${baseDir}/` : ''
  explorerModalError.value = ''
}

function openRenameModal(entry: TreeEntry) {
  explorerModalMode.value = 'rename'
  explorerModalSource.value = entry.path
  explorerModalValue.value = entry.path
  explorerModalError.value = ''
}

async function reloadVisibleTreeDirs() {
  await loadDir('')
  const openDirs = Object.keys(expandedDirs.value).filter((d) => expandedDirs.value[d])
  await Promise.all(openDirs.map((d) => loadDir(d)))
}

async function submitExplorerModal() {
  const mode = explorerModalMode.value
  const val = explorerModalValue.value.trim().replace(/^\/+|\/+$/g, '')
  if (!mode || !val) {
    explorerModalError.value = language('common.validation.required')
    return
  }
  explorerModalSubmitting.value = true
  explorerModalError.value = ''
  try {
    if (mode === 'rename') {
      await workspaceService.renameEntry(props.rootPath, explorerModalSource.value, val)
    } else {
      await workspaceService.createEntry(props.rootPath, val, mode === 'new-folder')
    }
    explorerModalMode.value = null
    await reloadVisibleTreeDirs()
    if (mode === 'new-file') {
      const fileName = val.split('/').pop() || val
      emit('openFile', { path: val, name: fileName })
    }
  } catch (err) {
    explorerModalError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    explorerModalSubmitting.value = false
  }
}

async function confirmDeleteEntry() {
  const target = pendingDeleteEntry.value
  if (!target) return
  deletingEntry.value = true
  try {
    await workspaceService.deleteEntry(props.rootPath, target.path)
    pendingDeleteEntry.value = null
    await reloadVisibleTreeDirs()
  } catch (err) {
    explorerError.value = err instanceof Error ? err.message : language('common.status.error')
    pendingDeleteEntry.value = null
  } finally {
    deletingEntry.value = false
  }
}

function openExplorerRootContextMenu(e: MouseEvent) {
  showMenu(e, [
    {
      id: 'new-file',
      label: language('workspace.context_menu.new_file'),
      action: () => openCreateModal('new-file', ''),
    },
    {
      id: 'new-folder',
      label: language('workspace.context_menu.new_folder'),
      action: () => openCreateModal('new-folder', ''),
    },
    {
      id: 'refresh',
      label: language('workspace.secondary.refresh'),
      action: () => void reloadVisibleTreeDirs(),
    },
  ])
}

function openExplorerContextMenu(e: MouseEvent, entry: TreeEntry) {
  const baseDir = entry.is_dir ? entry.path : parentDirOf(entry.path)
  showMenu(e, [
    ...(entry.is_dir
      ? []
      : [
          {
            id: 'open',
            label: language('workspace.context_menu.open'),
            action: () => emit('openFile', { path: entry.path, name: entry.name }),
          },
        ]),
    {
      id: 'new-file',
      label: language('workspace.context_menu.new_file'),
      action: () => openCreateModal('new-file', baseDir),
    },
    {
      id: 'new-folder',
      label: language('workspace.context_menu.new_folder'),
      action: () => openCreateModal('new-folder', baseDir),
    },
    {
      id: 'rename-move',
      label: language('workspace.context_menu.rename_move'),
      action: () => openRenameModal(entry),
    },
    {
      id: 'copy-path',
      label: language('common.action.copy_path'),
      action: () => copyRelativePath(entry.path),
    },
    {
      id: 'refresh',
      label: language('workspace.secondary.refresh'),
      action: () => void reloadVisibleTreeDirs(),
    },
    {
      id: 'delete',
      label: language('common.action.delete'),
      danger: true,
      action: () => {
        pendingDeleteEntry.value = entry
      },
    },
  ])
}

function openSourceControlContextMenu(e: MouseEvent, ch: { path: string; name: string }) {
  showMenu(e, [
    {
      id: 'open',
      label: language('workspace.context_menu.open'),
      action: () => emit('openFile', { path: ch.path, name: ch.name }),
    },
    {
      id: 'copy-path',
      label: language('common.action.copy_path'),
      action: () => copyRelativePath(ch.path),
    },
    {
      id: 'refresh',
      label: language('workspace.secondary.refresh'),
      action: () => void loadGitStatus(),
    },
  ])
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

let workspaceWs: WebSocket | null = null
let workspaceWsTimer: number | null = null

function closeWorkspaceSocket() {
  if (workspaceWsTimer !== null) {
    window.clearTimeout(workspaceWsTimer)
    workspaceWsTimer = null
  }
  if (workspaceWs) {
    workspaceWs.onclose = null
    workspaceWs.close()
    workspaceWs = null
  }
}

function sendWatchRoot() {
  if (workspaceWs && workspaceWs.readyState === WebSocket.OPEN) {
    workspaceWs.send(JSON.stringify({ type: 'watch', root: props.rootPath || '' }))
  }
}

function syncWorkspaceSocket() {
  if (!props.rootPath) {
    closeWorkspaceSocket()
    return
  }
  if (workspaceWs && workspaceWs.readyState === WebSocket.OPEN) {
    sendWatchRoot()
    return
  }
  if (workspaceWs && workspaceWs.readyState === WebSocket.CONNECTING) {
    return
  }
  const proto = window.location.protocol === 'https:' ? 'wss' : 'ws'
  const url = `${proto}://${window.location.host}/ws/workspace?root=${encodeURIComponent(props.rootPath)}`
  const ws = new WebSocket(url)
  workspaceWs = ws
  ws.onopen = () => {
    sendWatchRoot()
  }
  ws.onmessage = (ev) => {
    try {
      const data = JSON.parse(ev.data) as { type?: string; root?: string }
      if (data.type === 'workspace:changed') {
        void reloadVisibleTreeDirs()
        void loadGitStatus()
      }
    } catch {
      // ignore malformed ws frame
    }
  }
  ws.onclose = () => {
    if (workspaceWs === ws) {
      workspaceWs = null
    }
    if (props.rootPath) {
      workspaceWsTimer = window.setTimeout(() => {
        syncWorkspaceSocket()
      }, 2000)
    }
  }
}

watch(
  () => props.rootPath,
  () => {
    treeByDir.value = {}
    expandedDirs.value = {}
    previewFile.value = null
    graphCommits.value = []
    selectedCommit.value = null
    syncWorkspaceSocket()
    selectedArtifact.value = null
    if (props.open && props.rootPath) {
      void loadDir('')
      void loadGitStatus()
      void chatStore.loadArtifacts(chatStore.activeProjectId)
      if (scSubTab.value === 'graph') {
        void loadGitGraph()
      }
    }
  },
)

watch(
  () => [props.open, props.activeTab, scSubTab.value] as const,
  ([isOpen, tab, subTab]) => {
    if (!isOpen || !props.rootPath) return
    if (tab === 'explorer' && !treeByDir.value['']) {
      void loadDir('')
    }
    if (tab === 'artifact') {
      void chatStore.loadArtifacts(chatStore.activeProjectId)
    }
    if (tab === 'source-control') {
      void loadGitStatus()
      if (subTab === 'graph' && graphCommits.value.length === 0) {
        void loadGitGraph()
      }
    }
  },
)

onMounted(() => {
  updateDesktopFlag()
  window.addEventListener('resize', updateDesktopFlag)
  syncWorkspaceSocket()
  if (props.open && props.rootPath) {
    void loadDir('')
    void loadGitStatus()
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', updateDesktopFlag)
  stopSecondaryResize()
  closeWorkspaceSocket()
})
function onSecondaryEnter(el: Element, done: () => void) {
  const target = el as HTMLElement
  const targetWidth = window.innerWidth >= 1024 ? secondarySidebarWidth.value : 320
  gsap.fromTo(
    target,
    { width: 0, x: 24, opacity: 0, overflow: 'hidden' },
    {
      width: targetWidth,
      x: 0,
      opacity: 1,
      duration: 0.24,
      ease: 'power2.out',
      onComplete: () => {
        target.style.width = isDesktop.value ? `${secondarySidebarWidth.value}px` : ''
        target.style.overflow = ''
        done()
      },
    },
  )
}

function onSecondaryLeave(el: Element, done: () => void) {
  const target = el as HTMLElement
  gsap.to(target, {
    width: 0,
    x: 24,
    opacity: 0,
    overflow: 'hidden',
    duration: 0.2,
    ease: 'power2.in',
    onComplete: done,
  })
}
</script>

<template>
  <Transition :css="false" @enter="onSecondaryEnter" @leave="onSecondaryLeave">
    <aside
      v-if="props.open"
      :style="isDesktop ? { width: `${secondarySidebarWidth}px` } : undefined"
      class="fixed inset-y-0 end-0 z-50 flex w-80 shrink-0 flex-col border-s border-slate-200/90 bg-[#f8fafc] lg:relative lg:inset-auto dark:border-slate-800/80 dark:bg-[#0b1120]"
    >
      <!-- Left-edge Resize Handle (Desktop) -->
      <div
        role="separator"
        aria-orientation="vertical"
        :aria-label="language('workspace.sidebar.resize_hint')"
        :title="language('workspace.sidebar.resize_hint')"
        class="group absolute top-0 -left-1.5 bottom-0 z-40 hidden w-3 cursor-col-resize items-center justify-center transition-colors select-none lg:flex"
        :class="isResizingSecondary ? 'bg-[#1d63dc]/15' : 'hover:bg-[#1d63dc]/10'"
        @mousedown="startSecondaryResize"
        @dblclick="resetSecondarySidebarWidth"
      >
        <div
          class="h-full w-[2px] transition-colors"
          :class="isResizingSecondary ? 'bg-[#1d63dc] dark:bg-sky-400' : 'bg-transparent group-hover:bg-[#1d63dc]/60 dark:group-hover:bg-sky-400/60'"
        />
        <div
          class="absolute top-1/2 flex h-6 w-2.5 -translate-y-1/2 flex-col items-center justify-center gap-0.5 rounded-full border border-slate-300 bg-white opacity-0 shadow-xs transition-opacity group-hover:opacity-100 dark:border-slate-700 dark:bg-slate-800"
          :class="isResizingSecondary ? 'border-[#1d63dc] opacity-100 dark:border-sky-400' : ''"
        >
          <span class="h-0.5 w-1 rounded-full bg-slate-400" />
          <span class="h-0.5 w-1 rounded-full bg-slate-400" />
        </div>
      </div>

    <!-- Top Icon-Only Tab Strip -->
    <div class="flex h-12 shrink-0 items-center justify-between border-b border-slate-200/80 px-2.5 dark:border-slate-800/80">
      <div class="flex items-center gap-1">
        <button
          type="button"
          :title="language('workspace.secondary.tab_explorer')"
          :aria-label="language('workspace.secondary.tab_explorer')"
          class="flex size-9 items-center justify-center rounded-lg transition"
          :class="
            props.activeTab === 'explorer'
              ? 'bg-sky-100/80 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
              : 'text-slate-500 hover:bg-slate-200/60 dark:text-slate-400 dark:hover:bg-slate-800/70 dark:hover:text-slate-200'
          "
          @click="emit('update:activeTab', 'explorer')"
        >
          <Files class="size-4" />
        </button>

        <button
          type="button"
          :title="language('workspace.secondary.tab_source_control')"
          :aria-label="language('workspace.secondary.tab_source_control')"
          class="relative flex size-9 items-center justify-center rounded-lg transition"
          :class="
            props.activeTab === 'source-control'
              ? 'bg-sky-100/80 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
              : 'text-slate-500 hover:bg-slate-200/60 dark:text-slate-400 dark:hover:bg-slate-800/70 dark:hover:text-slate-200'
          "
          @click="emit('update:activeTab', 'source-control')"
        >
          <GitBranch class="size-4" />
          <span
            v-if="gitStatus?.changes.length"
            class="absolute -top-0.5 -end-0.5 flex h-4 min-w-4 items-center justify-center rounded-full bg-[#1d63dc] px-1 text-[9px] font-bold text-white"
          >
            {{ gitStatus.changes.length }}
          </span>
        </button>

        <button
          type="button"
          :title="language('workspace.secondary.tab_artifact')"
          :aria-label="language('workspace.secondary.tab_artifact')"
          class="flex size-9 items-center justify-center rounded-lg transition"
          :class="
            props.activeTab === 'artifact'
              ? 'bg-sky-100/80 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
              : 'text-slate-500 hover:bg-slate-200/60 dark:text-slate-400 dark:hover:bg-slate-800/70 dark:hover:text-slate-200'
          "
          @click="emit('update:activeTab', 'artifact')"
        >
          <ArtifactIcon class="size-4" />
        </button>
      </div>

      <button
        type="button"
        :title="language('common.action.close')"
        :aria-label="language('common.action.close')"
        class="flex size-8 items-center justify-center rounded-lg text-slate-500 transition hover:bg-slate-200/70 lg:hidden dark:text-slate-400 dark:hover:bg-slate-800"
        @click="emit('close')"
      >
        <X class="size-4" />
      </button>
    </div>

    <!-- TAB 1: FILE EXPLORER -->
    <div v-if="props.activeTab === 'explorer'" class="flex min-h-0 flex-1 flex-col">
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
            class="font-mono text-[11px] leading-relaxed whitespace-pre-wrap break-words text-slate-800 dark:text-slate-200"
          ><code
            class="hljs block bg-transparent p-0 font-mono text-[11px] leading-relaxed"
            v-html="DOMPurify.sanitize(highlightCodeHtml(previewFile.content, previewFile.path))"
          /></pre>
        </div>
      </div>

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

        <div
          class="min-h-0 flex-1 overflow-y-auto px-1.5 py-2"
          @contextmenu.prevent="openExplorerRootContextMenu($event)"
        >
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
              @contextmenu.prevent.stop="openExplorerContextMenu($event, row.entry)"
            >
              <template v-if="row.entry.is_dir">
                <ChevronDown
                  v-if="expandedDirs[row.entry.path]"
                  class="size-3.5 shrink-0 text-slate-400"
                />
                <ChevronRight v-else class="size-3.5 shrink-0 text-slate-400 rtl:rotate-180" />
                <img
                  :src="getMaterialFolderIconUrl(row.entry.name, Boolean(expandedDirs[row.entry.path]))"
                  alt=""
                  class="size-4 shrink-0"
                />
              </template>
              <template v-else>
                <span class="w-3.5 shrink-0" />
                <img
                  :src="getMaterialFileIconUrl(row.entry.name)"
                  alt=""
                  class="size-4 shrink-0"
                />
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

    <!-- TAB 2: ARTIFACT (Plan & Review) -->
    <div v-else-if="props.activeTab === 'artifact'" class="flex min-h-0 flex-1 flex-col">
      <!-- Reader View -->
      <template v-if="selectedArtifact">
        <div class="flex h-10 shrink-0 items-center justify-between gap-2 border-b border-slate-200/80 px-3 dark:border-slate-800/80">
          <button
            type="button"
            class="inline-flex items-center gap-1 rounded-lg px-2 py-1 text-xs font-semibold text-slate-600 transition hover:bg-slate-200/70 dark:text-slate-300 dark:hover:bg-slate-800"
            @click="selectedArtifact = null"
          >
            <ArrowLeft class="size-3.5 rtl:rotate-180" />
            <span>{{ language('common.action.back') }}</span>
          </button>

          <div class="flex items-center gap-1.5">
            <button
              v-if="selectedArtifact.kind === 'plan'"
              type="button"
              class="inline-flex items-center gap-1 rounded-lg bg-[#1d63dc] px-2.5 py-1 text-[11px] font-bold text-white transition hover:bg-[#1552bc]"
              @click="chatStore.proceedPlan(selectedArtifact.id, selectedArtifact.title)"
            >
              <Play class="size-3" />
              <span>{{ language('chat.plan.proceed') }}</span>
            </button>
            <button
              v-else
              type="button"
              class="inline-flex items-center gap-1 rounded-lg bg-[#1d63dc] px-2.5 py-1 text-[11px] font-bold text-white transition hover:bg-[#1552bc]"
              @click="chatStore.sendMessage(`/plan Create an implementation plan based on review: ${selectedArtifact.title}`)"
            >
              <Sparkles class="size-3" />
              <span>{{ language('chat.review.create_plan') }}</span>
            </button>
          </div>
        </div>
        <div class="min-h-0 flex-1 overflow-y-auto p-3.5">
          <ChatMarkdownRenderer :content="selectedArtifact.content" />
        </div>
      </template>

      <!-- List View -->
      <template v-else>
        <div class="flex items-center gap-1 border-b border-slate-200/80 px-3 py-2 dark:border-slate-800/80">
          <button
            type="button"
            class="rounded-lg px-2.5 py-1 text-xs font-semibold transition"
            :class="
              artifactSubTab === 'plan'
                ? 'bg-sky-100/80 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
                : 'text-slate-500 hover:bg-slate-200/60 dark:text-slate-400 dark:hover:bg-slate-800/70'
            "
            @click="artifactSubTab = 'plan'"
          >
            {{ language('workspace.secondary.artifact_plan') }}
          </button>
          <button
            type="button"
            class="rounded-lg px-2.5 py-1 text-xs font-semibold transition"
            :class="
              artifactSubTab === 'review'
                ? 'bg-sky-100/80 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
                : 'text-slate-500 hover:bg-slate-200/60 dark:text-slate-400 dark:hover:bg-slate-800/70'
            "
            @click="artifactSubTab = 'review'"
          >
            {{ language('workspace.secondary.artifact_review') }}
          </button>
        </div>

        <div class="min-h-0 flex-1 space-y-1.5 overflow-y-auto p-2.5">
          <div
            v-for="art in filteredArtifacts"
            :key="art.id"
            class="group flex items-start justify-between gap-2 rounded-xl border border-slate-200/80 bg-white p-2.5 text-start transition hover:border-[#1d63dc]/50 dark:border-slate-800 dark:bg-slate-900"
          >
            <button
              type="button"
              class="min-w-0 flex-1 text-start"
              @click="selectedArtifact = art"
            >
              <p class="truncate text-xs font-bold text-slate-800 dark:text-slate-100">
                {{ art.title }}
              </p>
              <p class="mt-0.5 line-clamp-2 text-[11px] text-slate-500 dark:text-slate-400">
                {{ art.content }}
              </p>
            </button>
            <button
              type="button"
              :title="language('common.action.delete')"
              :aria-label="language('common.action.delete')"
              class="shrink-0 rounded-lg p-1 text-slate-400 opacity-0 transition group-hover:opacity-100 hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40"
              @click="pendingDeleteArtifact = art"
            >
              <Trash class="size-3.5" />
            </button>
          </div>
          <p v-if="!filteredArtifacts.length" class="py-6 text-center text-xs text-slate-400">
            {{ language('workspace.secondary.artifact_empty') }}
          </p>
        </div>
      </template>
    </div>

    <!-- TAB 3: SOURCE CONTROL -->
    <div v-else class="flex min-h-0 flex-1 flex-col">
      <!-- Loading Skeleton (GSAP Shimmer, prevents Changes/Graph flicker on Refresh) -->
      <div
        v-if="loadingGit && (!gitStatus || !gitStatus.is_repo)"
        class="flex flex-1 flex-col space-y-3 p-3"
      >
        <SkeletonShimmer class-name="h-4 w-24" />
        <SkeletonShimmer class-name="h-14 w-full rounded-lg" />
        <SkeletonShimmer class-name="h-8 w-full rounded-lg" />
        <div class="flex flex-col space-y-2 pt-2">
          <SkeletonShimmer class-name="h-5 w-full" />
          <SkeletonShimmer class-name="h-5 w-4/5" />
          <SkeletonShimmer class-name="h-5 w-3/4" />
        </div>
      </div>

      <!-- No .git repository initialized -->
      <div
        v-else-if="gitStatus && !gitStatus.is_repo"
        class="flex flex-1 flex-col items-center justify-center gap-3 px-5 text-center"
      >
        <GitBranch class="size-6 text-slate-400 dark:text-slate-500" />
        <p class="text-xs leading-relaxed text-slate-500 dark:text-slate-400">
          {{ language('workspace.secondary.no_git_repo') }}
        </p>
        <button
          type="button"
          class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 px-3 py-1.5 text-xs font-semibold text-slate-600 transition hover:bg-slate-100 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
          @click="loadGitStatus"
        >
          <RefreshCw class="size-3.5" />
          <span>{{ language('workspace.secondary.refresh') }}</span>
        </button>
      </div>

      <template v-else>
        <!-- Text-Only Sub-Tabs: Changes | Graph -->
        <div class="flex items-center gap-4 border-b border-slate-200/80 px-3 pt-1.5 dark:border-slate-800/80">
        <button
          type="button"
          class="border-b-2 pb-1.5 text-xs font-semibold transition"
          :class="
            scSubTab === 'changes'
              ? 'border-[#1d63dc] text-[#1d63dc] dark:border-sky-400 dark:text-sky-300'
              : 'border-transparent text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
          "
          @click="scSubTab = 'changes'"
        >
          {{ language('workspace.secondary.subtab_changes') }}
        </button>
        <button
          type="button"
          class="border-b-2 pb-1.5 text-xs font-semibold transition"
          :class="
            scSubTab === 'graph'
              ? 'border-[#1d63dc] text-[#1d63dc] dark:border-sky-400 dark:text-sky-300'
              : 'border-transparent text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
          "
          @click="scSubTab = 'graph'"
        >
          {{ language('workspace.secondary.subtab_graph') }}
        </button>
      </div>

      <!-- SUB-TAB: CHANGES -->
      <template v-if="scSubTab === 'changes'">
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

        <div
          class="min-h-0 flex-1 overflow-y-auto px-1.5 py-2"
          @contextmenu.prevent="openExplorerRootContextMenu($event)"
        >
          <template v-if="filteredChanges.length">
            <button
              v-for="ch in filteredChanges"
              :key="ch.path"
              type="button"
              class="flex w-full items-center justify-between gap-2 rounded-lg px-2 py-1.5 text-left text-xs hover:bg-slate-200/60 dark:hover:bg-slate-800/70"
              @click="emit('openFile', { path: ch.path, name: ch.name })"
              @contextmenu.prevent.stop="openSourceControlContextMenu($event, ch)"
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
            </button>
          </template>
          <p v-else-if="!loadingGit" class="px-3 py-4 text-center text-xs text-slate-400">
            {{ language('workspace.secondary.empty_changes') }}
          </p>
        </div>
      </template>

      <!-- SUB-TAB: GRAPH -->
      <template v-else>
        <div class="flex items-center justify-between border-b border-slate-200/80 px-3 py-2 dark:border-slate-800/80">
          <span class="text-xs font-bold text-slate-700 dark:text-slate-200">
            {{ rootName }}
          </span>
          <button
            type="button"
            :title="language('workspace.secondary.refresh')"
            class="rounded p-1 text-slate-500 transition hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-800"
            @click="loadGitGraph"
          >
            <RefreshCw class="size-3.5" :class="loadingGraph ? 'animate-spin' : ''" />
          </button>
        </div>

        <div class="min-h-0 flex-1 overflow-y-auto px-2 py-2">
          <p v-if="loadingGraph" class="px-3 py-4 text-center text-xs text-slate-400">
            {{ language('common.status.loading') }}
          </p>
          <template v-else-if="graphCommits.length">
            <button
              v-for="(commit, idx) in graphCommits"
              :key="commit.hash"
              type="button"
              class="flex w-full items-center gap-2 rounded-lg px-1.5 py-1 text-start text-xs transition hover:bg-slate-200/60 dark:hover:bg-slate-800/70"
              :class="selectedCommit?.hash === commit.hash ? 'bg-sky-100/70 dark:bg-slate-800' : ''"
              @click="selectedCommit = selectedCommit?.hash === commit.hash ? null : commit"
            >
              <!-- Graph lane rail + dot -->
              <svg width="24" height="24" viewBox="0 0 24 24" class="shrink-0">
                <line x1="8" y1="0" x2="8" y2="24" stroke="#60a5fa" stroke-width="1.6" />
                <line
                  v-if="laneIndexForCommit(commit, idx) === 1"
                  x1="18"
                  y1="0"
                  x2="18"
                  y2="24"
                  stroke="#f59e0b"
                  stroke-width="1.6"
                />
                <circle
                  :cx="laneIndexForCommit(commit, idx) === 1 ? 18 : 8"
                  cy="12"
                  r="3.5"
                  :fill="laneColor(laneIndexForCommit(commit, idx))"
                />
              </svg>

              <span class="min-w-0 flex-1 truncate text-slate-700 dark:text-slate-200">
                {{ commit.subject }}
              </span>
              <span
                v-if="commit.refs?.length"
                class="shrink-0 rounded border border-slate-300 px-1.5 py-0.2 font-mono text-[9px] font-semibold text-slate-600 dark:border-slate-700 dark:text-slate-300"
              >
                {{ commit.refs[0] }}
              </span>
            </button>
          </template>
          <p v-else class="px-3 py-4 text-center text-xs text-slate-400">
            {{ language('workspace.secondary.graph_empty') }}
          </p>
        </div>

        <!-- Selected Commit Detail Card -->
        <div
          v-if="selectedCommit"
          class="space-y-1.5 border-t border-slate-200/90 bg-white p-3 text-xs dark:border-slate-800 dark:bg-slate-900"
        >
          <div class="flex items-center justify-between gap-2 text-[11px] text-slate-500 dark:text-slate-400">
            <span class="font-semibold text-slate-700 dark:text-slate-200">
              {{ selectedCommit.author }}
            </span>
            <span class="truncate">{{ selectedCommit.relative_date }}</span>
          </div>
          <p class="text-xs font-medium text-slate-800 dark:text-slate-100">
            {{ selectedCommit.subject }}
          </p>
          <div class="flex items-center justify-between gap-2 pt-1 text-[11px]">
            <span class="font-mono text-slate-500 dark:text-slate-400">
              {{
                language('workspace.secondary.files_changed_summary', {
                  files: selectedCommit.files_changed,
                  add: selectedCommit.additions,
                  del: selectedCommit.deletions,
                })
              }}
            </span>
            <button
              type="button"
              class="inline-flex items-center gap-1 font-mono text-[#1d63dc] hover:underline dark:text-sky-400"
              @click="copyHash(selectedCommit.short_hash)"
            >
              <span>{{ selectedCommit.short_hash }}</span>
              <Copy class="size-3" />
              <span v-if="copiedHash === selectedCommit.short_hash" class="text-[10px]">
                {{ language('common.status.copied') }}
              </span>
            </button>
          </div>
        </div>
      </template>
      </template>
    </div>

    <!-- Custom Explorer Create / Rename / Move Modal -->
    <Teleport to="body">
      <div
        v-if="explorerModalMode"
        class="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 p-4"
      >
        <form
          class="w-full max-w-sm rounded-2xl border border-slate-200 bg-[#f8fafc] p-5 shadow-xl dark:border-slate-800 dark:bg-[#0b1120]"
          @submit.prevent="submitExplorerModal"
        >
          <h3 class="text-sm font-extrabold text-slate-800 dark:text-slate-100">
            {{
              explorerModalMode === 'new-file'
                ? language('workspace.explorer_modal.new_file_title')
                : explorerModalMode === 'new-folder'
                  ? language('workspace.explorer_modal.new_folder_title')
                  : language('workspace.explorer_modal.rename_title')
            }}
          </h3>
          <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
            {{ language('workspace.explorer_modal.path_hint') }}
          </p>
          <input
            v-model="explorerModalValue"
            type="text"
            autofocus
            :placeholder="language('workspace.explorer_modal.path_placeholder')"
            class="mt-3 w-full rounded-xl border border-slate-300 bg-white px-3 py-2 text-xs text-slate-800 outline-none focus:border-[#1d63dc] focus:ring-2 focus:ring-[#1d63dc]/15 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 dark:focus:border-sky-500"
          />
          <p v-if="explorerModalError" class="mt-2 text-xs font-semibold text-red-600 dark:text-red-400">
            {{ explorerModalError }}
          </p>
          <div class="mt-4 flex items-center justify-end gap-2">
            <button
              type="button"
              class="rounded-xl border border-slate-200 px-3 py-1.5 text-xs font-semibold text-slate-600 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
              @click="explorerModalMode = null"
            >
              {{ language('common.action.cancel') }}
            </button>
            <button
              type="submit"
              :disabled="explorerModalSubmitting"
              class="rounded-xl bg-[#1d63dc] px-3.5 py-1.5 text-xs font-bold text-white transition hover:bg-[#1552bc] disabled:opacity-50"
            >
              {{
                explorerModalSubmitting
                  ? language('common.action.saving')
                  : language('common.action.save')
              }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <ConfirmDialog
      :open="Boolean(pendingDeleteEntry)"
      :title="language('workspace.explorer_modal.delete_title')"
      :message="
        language('workspace.explorer_modal.delete_message', {
          name: pendingDeleteEntry?.path ?? '',
        })
      "
      :confirm-label="language('common.action.delete')"
      :loading="deletingEntry"
      @confirm="confirmDeleteEntry"
      @cancel="pendingDeleteEntry = null"
    />

    <ConfirmDialog
      :open="Boolean(pendingDeleteArtifact)"
      :title="language('workspace.secondary.artifact_delete_title')"
      :message="
        language('workspace.secondary.artifact_delete_message', {
          name: pendingDeleteArtifact?.title ?? '',
        })
      "
      :confirm-label="language('common.action.delete')"
      @confirm="confirmDeleteArtifact"
      @cancel="pendingDeleteArtifact = null"
    />
  </aside>
  </Transition>
</template>
