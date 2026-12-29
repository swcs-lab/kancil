<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import gsap from 'gsap'
import { storeToRefs } from 'pinia'
import { useRoute, useRouter } from 'vue-router'
import {
  HiOutlineBars3 as Menu,
  HiOutlineChatBubbleLeft as MessageSquare,
  HiOutlineChatBubbleLeftRight as MessageSquarePlus,
  HiOutlineChevronDown as ChevronDown,
  HiOutlineChevronRight as ChevronRight,
  HiOutlineCog6Tooth as Settings,
  HiOutlineCpuChip as Cpu,
  HiOutlineFolder as Folder,
  HiOutlineLockClosed as Lock,
  HiOutlinePlus as Plus,
  HiOutlineSparkles as Sparkles,
  HiOutlineTrash as Trash2,
  HiOutlineWrenchScrewdriver as Wrench,
  HiOutlineXMark as X,
} from 'vue-icons-plus/hi2'
import {
  RiBrainLine as Brain,
  RiLayoutRightLine as PanelRight,
  RiSidebarFoldLine as PanelLeftClose,
  RiSidebarUnfoldLine as PanelLeftOpen,
} from 'vue-icons-plus/ri'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import SkeletonShimmer from '@/components/common/SkeletonShimmer.vue'
import ThemeToggleButton from '@/components/common/ThemeToggleButton.vue'
import ToastContainer from '@/components/common/ToastContainer.vue'
import FolderPickerModal from '@/components/layout/FolderPickerModal.vue'
import OnboardingStepper from '@/components/onboarding/OnboardingStepper.vue'
import SplashScreen from '@/components/onboarding/SplashScreen.vue'
import DynamicForm from '@/components/pkg/DynamicForm.vue'
import type { DynamicFormField } from '@/components/pkg/dynamic/types'
import CodeEditorTab from '@/components/workspace/CodeEditorTab.vue'
import ImageViewerTab from '@/components/workspace/ImageViewerTab.vue'
import MarkdownMermaidTab from '@/components/workspace/MarkdownMermaidTab.vue'
import { workspaceService } from '@/services/workspace.service'
import { useChatStore, type ProjectEntry } from '@/stores/chatStore'
import { useContextMenuStore } from '@/stores/contextMenuStore'
import { useLanguageStore } from '@/stores/languageStore'
import { useSetupStore } from '@/stores/setupStore'
import { useToastStore } from '@/stores/toastStore'
import {
  MIN_SIDEBAR_WIDTH,
  SIDEBAR_COLLAPSE_THRESHOLD,
  useSidebarStore,
} from '@/stores/sidebarStore'
import { useTabStore, type WorkspaceTab } from '@/stores/tabStore'
import { getMaterialFileIconUrl } from '@/utils/materialIcons'
import kancilLogoUrl from '@/assets/kancil-logo.svg'

const props = defineProps<{
  topTitle?: string
}>()

const route = useRoute()
const router = useRouter()
const chatStore = useChatStore()
const setupStore = useSetupStore()
const sidebarStore = useSidebarStore()
const { sidebarWidth, secondaryOpen } = storeToRefs(sidebarStore)
const {
  setSidebarWidth,
  resetSidebarWidth,
  setSecondaryOpen,
  toggleSecondary: toggleSecondaryState,
} = sidebarStore
const tabStore = useTabStore()
const { tabs, activeTabId, activeTab, pendingNewChatDraft } = storeToRefs(tabStore)
const {
  loadTabsForScope,
  switchScope,
  setPendingNewChatDraft,
  setActiveTab,
  addChatTab,
  ensureChatTabActive,
  openOrReuseNewChatTab,
  openOrFocusChatSessionTab,
  reorderTabs,
  closeTab,
  closeOtherTabs,
  closeAllTabs,
} = tabStore
const { language } = useLanguageStore()
const { showMenu } = useContextMenuStore()
const { showToast } = useToastStore()

const unlockFormData = reactive<Record<string, unknown>>({ password: '' })
const unlockFields = computed<DynamicFormField[]>(() => [
  {
    key: 'password',
    label: language('chat.unlock.password_label'),
    type: 'password',
    col: 12,
    placeholder: language('chat.unlock.password_placeholder'),
  },
])
const unlocking = ref(false)
const sidebarOpen = ref(true)
const sidebarRendered = ref(true)
const leftAsideRef = ref<HTMLElement | null>(null)
const mobileDrawerOpen = ref(false)
const folderPickerOpen = ref(false)
const pickingFolder = ref(false)
const isResizing = ref(false)
const draggedTabIndex = ref<number | null>(null)
const pendingRemoveProject = ref<ProjectEntry | null>(null)
const pendingDeleteSession = ref<{ id: string; title: string } | null>(null)
const tabsLoading = ref(route.name === 'home' || route.name === 'project')

const hasTargetFolder = computed(() => Boolean(chatStore.currentFolder))
const showWorkspaceTabs = computed(
  () => (route.name === 'home' || route.name === 'project') && !props.topTitle,
)

const activeNavClass =
  'border-s-2 border-[#1d63dc] bg-sky-100/80 text-[#1d63dc] dark:border-sky-400 dark:bg-slate-800/90 dark:text-sky-300'
const inactiveNavClass =
  'border-s-2 border-transparent text-slate-600 hover:bg-slate-200/60 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800/70 dark:hover:text-slate-100'

function onMouseMove(e: MouseEvent) {
  if (!isResizing.value) return
  const newWidth = e.clientX
  if (newWidth < SIDEBAR_COLLAPSE_THRESHOLD) {
    if (sidebarOpen.value) {
      sidebarOpen.value = false
    }
    return
  }
  if (!sidebarOpen.value && newWidth >= MIN_SIDEBAR_WIDTH) {
    sidebarOpen.value = true
  }
  setSidebarWidth(newWidth)
}

function stopResize() {
  if (!isResizing.value) return
  isResizing.value = false
  if (typeof document !== 'undefined') {
    document.body.style.cursor = ''
    document.body.style.userSelect = ''
  }
  if (typeof window !== 'undefined') {
    window.removeEventListener('mousemove', onMouseMove)
    window.removeEventListener('mouseup', stopResize)
  }
}

function startResize(e: MouseEvent) {
  e.preventDefault()
  isResizing.value = true
  if (typeof document !== 'undefined') {
    document.body.style.cursor = 'col-resize'
    document.body.style.userSelect = 'none'
  }
  if (typeof window !== 'undefined') {
    window.addEventListener('mousemove', onMouseMove)
    window.addEventListener('mouseup', stopResize)
  }
}

function handleResetSidebarWidth() {
  resetSidebarWidth()
  if (!sidebarOpen.value) {
    sidebarOpen.value = true
  }
}

function toggleSecondary() {
  if (!hasTargetFolder.value) return
  toggleSecondaryState()
}

watch(sidebarOpen, (open) => {
  const el = leftAsideRef.value
  if (!el || window.innerWidth < 1024) {
    sidebarRendered.value = open
    return
  }
  if (open) {
    sidebarRendered.value = true
    gsap.fromTo(
      el,
      { width: 0, x: -24, opacity: 0, overflow: 'hidden' },
      {
        width: sidebarWidth.value,
        x: 0,
        opacity: 1,
        duration: 0.24,
        ease: 'power2.out',
        onComplete: () => {
          el.style.overflow = ''
        },
      },
    )
  } else {
    gsap.to(el, {
      width: 0,
      x: -24,
      opacity: 0,
      overflow: 'hidden',
      duration: 0.2,
      ease: 'power2.in',
      onComplete: () => {
        sidebarRendered.value = false
      },
    })
  }
})

async function syncRouteWorkspace() {
  if (route.name !== 'project' && route.name !== 'home') {
    tabsLoading.value = false
    return
  }
  tabsLoading.value = true
  try {
    if (route.name === 'project') {
      const pid = String(route.params.projectId || '').trim()
      if (!pid) return
      let proj = chatStore.getProjectById(pid)
      if (!proj) {
        try {
          const fetched = await workspaceService.getProject(pid)
          proj = { id: fetched.id, path: fetched.path, name: fetched.name }
          if (!chatStore.projects.some((p) => p.id === proj!.id)) {
            chatStore.projects.push(proj)
          }
        } catch {
          await router.replace('/')
          return
        }
      }
      chatStore.activeProjectId = proj.id
      switchScope(proj.id)
      await loadTabsForScope(proj.id, proj.path)
      await chatStore.loadSessions(proj.id)
      if (tabs.value.length === 0) {
        ensureChatTabActive('')
      } else if (activeTab.value?.kind === 'chat' && activeTab.value.sessionId) {
        await chatStore.selectSession(activeTab.value.sessionId)
      } else if (activeTab.value?.kind === 'chat' && !activeTab.value.sessionId) {
        chatStore.activeSessionId = null
      }
      setSecondaryOpen(true)
      return
    }

    if (route.name === 'home') {
      chatStore.activeProjectId = null
      switchScope(null)
      await loadTabsForScope(null)
      await chatStore.loadSessions(null, !pendingNewChatDraft.value)
      if (pendingNewChatDraft.value) {
        setPendingNewChatDraft(false)
        openOrReuseNewChatTab()
        chatStore.startNewChat()
      } else if (activeTab.value?.kind === 'chat' && activeTab.value.sessionId) {
        await chatStore.selectSession(activeTab.value.sessionId)
      } else if (activeTab.value?.kind === 'chat' && !activeTab.value.sessionId) {
        chatStore.activeSessionId = null
      }
      setSecondaryOpen(false)
    }
  } finally {
    tabsLoading.value = false
  }
}

  watch(
    () => setupStore.initialized && !setupStore.needsUnlock,
    async (ready) => {
      if (ready) {
        await chatStore.loadProjects()
        await syncRouteWorkspace()
        if (route.name !== 'home') {
          await chatStore.loadSessions(null, false)
        }
        void setupStore.loadInstalledSkills()
      }
    },
    { immediate: true },
  )

watch(
  () => [route.name, route.params.projectId] as const,
  () => {
    if (setupStore.initialized && !setupStore.needsUnlock) {
      void syncRouteWorkspace()
    }
  },
)

onMounted(() => {
  if (!setupStore.status) {
    void setupStore.initBoot()
  }
})

onBeforeUnmount(() => {
  stopResize()
})

async function handleUnlock() {
  const pwd = String(unlockFormData.password || '')
  if (!pwd) return
  unlocking.value = true
  await setupStore.submitUnlock(pwd)
  unlocking.value = false
}

async function handleNewChat() {
  setPendingNewChatDraft(true)
  chatStore.startNewChat()
  await loadTabsForScope(null)
  await chatStore.loadSessions(null, false)
  openOrReuseNewChatTab()
  chatStore.startNewChat()
  mobileDrawerOpen.value = false
  if (route.path !== '/') {
    await router.push('/')
    return
  }
  setPendingNewChatDraft(false)
}

async function handleAddChatTab() {
  chatStore.activeSessionId = null
  addChatTab('')
  if (route.name !== 'home' && route.name !== 'project') {
    await router.push('/')
  }
}

async function handlePickFolder() {
  if (pickingFolder.value) return
  pickingFolder.value = true
  try {
    const res = await workspaceService.pickNativeFolder()
    if (res.unsupported) {
      folderPickerOpen.value = true
      return
    }
    if (!res.cancelled && res.path) {
      await handleFolderSelected(res.path)
    }
  } catch {
    folderPickerOpen.value = true
  } finally {
    pickingFolder.value = false
  }
}

async function handleFolderSelected(folderPath: string) {
  folderPickerOpen.value = false
  mobileDrawerOpen.value = false
  const proj = await chatStore.startFolderChat(folderPath)
  if (proj?.id) {
    if (route.path !== `/project/${proj.id}`) {
      await router.push(`/project/${proj.id}`)
      return
    }
    await syncRouteWorkspace()
  }
}

async function handleSelectProject(folderPath: string) {
  const proj = await chatStore.selectProject(folderPath)
  mobileDrawerOpen.value = false
  if (proj?.id) {
    expandedProjectIds.value.add(proj.id)
    if (route.path !== `/project/${proj.id}`) {
      await router.push(`/project/${proj.id}`)
      return
    }
    await syncRouteWorkspace()
  }
}

const expandedProjectIds = ref<Set<string>>(new Set())

async function toggleProjectAccordion(proj: ProjectEntry) {
  if (expandedProjectIds.value.has(proj.id)) {
    expandedProjectIds.value.delete(proj.id)
    return
  }
  expandedProjectIds.value.add(proj.id)
  await chatStore.loadSessions(proj.id, false)
}

async function handleOpenProjectSession(proj: ProjectEntry, sessionId: string, title: string) {
  chatStore.activeProjectId = proj.id
  if (route.path !== `/project/${proj.id}`) {
    await router.push(`/project/${proj.id}`)
  }
  openOrFocusChatSessionTab(sessionId, title, proj.id)
  await chatStore.selectSession(sessionId)
  mobileDrawerOpen.value = false
}

function confirmRemoveProject() {
  if (!pendingRemoveProject.value) return
  chatStore.removeProject(pendingRemoveProject.value.path)
  pendingRemoveProject.value = null
}

async function handleOpenNoProjectSession(sessionId: string, title: string) {
  openOrFocusChatSessionTab(sessionId, title, null)
  await chatStore.selectSession(sessionId)
  mobileDrawerOpen.value = false
  if (route.path !== '/') {
    await router.push('/')
  }
}

async function confirmDeleteSession() {
  if (!pendingDeleteSession.value) return
  const target = pendingDeleteSession.value
  pendingDeleteSession.value = null
  try {
    await chatStore.deleteSession(target.id)
  } catch {
    // ignore non-blocking error
  }
}

function syncActiveChatToTab() {
  const cur = activeTab.value
  if (cur?.kind === 'chat' && cur.sessionId) {
    void chatStore.selectSession(cur.sessionId)
  } else {
    chatStore.activeSessionId = null
  }
}

function handleSelectTab(tab: WorkspaceTab) {
  setActiveTab(tab.id)
  syncActiveChatToTab()
}

function handleCloseTab(tabId: string) {
  closeTab(tabId)
  syncActiveChatToTab()
}

function handleCloseOtherTabs(tabId: string) {
  closeOtherTabs(tabId)
  syncActiveChatToTab()
}

function handleCloseAllTabs() {
  closeAllTabs()
  syncActiveChatToTab()
}

function onTabDragStart(index: number) {
  draggedTabIndex.value = index
}

function onTabDrop(targetIndex: number) {
  if (draggedTabIndex.value !== null && draggedTabIndex.value !== targetIndex) {
    reorderTabs(draggedTabIndex.value, targetIndex)
  }
  draggedTabIndex.value = null
}

function openProjectContextMenu(e: MouseEvent, proj: ProjectEntry) {
  showMenu(e, [
    {
      id: 'open',
      label: language('workspace.context_menu.open'),
      action: () => void handleSelectProject(proj.path),
    },
    {
      id: 'copy-path',
      label: language('common.action.copy_path'),
      action: () => {
        void navigator.clipboard.writeText(proj.path)
        showToast(language('common.status.copied_path'), proj.path)
      },
    },
    { id: 'div-1', label: '', divider: true },
    {
      id: 'remove',
      label: language('common.action.delete'),
      danger: true,
      action: () => {
        pendingRemoveProject.value = proj
      },
    },
  ])
}

function openSessionContextMenu(
  e: MouseEvent,
  sess: { id: string; title: string },
  project?: ProjectEntry,
) {
  showMenu(e, [
    {
      id: 'open',
      label: language('workspace.context_menu.open'),
      action: () =>
        project
          ? void handleOpenProjectSession(project, sess.id, sess.title)
          : void handleOpenNoProjectSession(sess.id, sess.title),
    },
    { id: 'div-1', label: '', divider: true },
    {
      id: 'delete',
      label: language('common.action.delete'),
      danger: true,
      action: () => {
        pendingDeleteSession.value = sess
      },
    },
  ])
}

function openTabContextMenu(e: MouseEvent, tab: WorkspaceTab) {
  showMenu(e, [
    {
      id: 'close',
      label: language('workspace.context_menu.close_tab'),
      action: () => handleCloseTab(tab.id),
    },
    {
      id: 'close-others',
      label: language('workspace.context_menu.close_other_tabs'),
      disabled: tabs.value.length <= 1,
      action: () => handleCloseOtherTabs(tab.id),
    },
    {
      id: 'close-all',
      label: language('workspace.context_menu.close_all_tabs'),
      action: () => handleCloseAllTabs(),
    },
  ])
}

async function navigateTo(path: string) {
  mobileDrawerOpen.value = false
  if (route.path !== path) {
    await router.push(path)
  }
}
</script>

<template>
  <!-- 1. Boot Splash Screen -->
  <SplashScreen
    v-if="setupStore.showSplash"
    :exiting="setupStore.exitingSplash"
    @exited="setupStore.finishSplashExit()"
  />

  <!-- 2. First-Time Onboarding Stepper -->
  <OnboardingStepper
    v-else-if="!setupStore.initialized"
    :initial-status="setupStore.status"
    @completed="setupStore.markCompleted"
  />

  <!-- 3. Access Password Gate -->
  <div
    v-else-if="setupStore.needsUnlock"
    class="relative flex min-h-screen items-center justify-center bg-[#f1f5f9] px-4 text-slate-800 dark:bg-[#0f172a] dark:text-slate-100"
  >
    <div class="fixed top-4 right-4 z-50">
      <ThemeToggleButton />
    </div>
    <form
      class="w-full max-w-sm rounded-2xl border border-slate-200 bg-[#f8fafc] p-6 shadow-sm dark:border-slate-800 dark:bg-slate-900"
      @submit.prevent="handleUnlock"
    >
      <div class="mb-4 flex items-center gap-3">
        <div
          class="flex size-10 items-center justify-center rounded-xl bg-sky-50 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-400"
        >
          <Lock class="size-5" />
        </div>
        <div>
          <h2 class="text-base font-extrabold text-slate-800 dark:text-slate-100">
            {{ language('chat.unlock.title') }}
          </h2>
          <p class="text-xs text-slate-500 dark:text-slate-400">
            {{ language('chat.unlock.subtitle') }}
          </p>
        </div>
      </div>

      <DynamicForm
        :fields="unlockFields"
        :form-data="unlockFormData"
        :on-change="(k, v) => (unlockFormData[k] = v)"
      />
      <p v-if="setupStore.errorMessage" class="mt-2 text-xs font-semibold text-red-600 dark:text-red-400">
        {{ setupStore.errorMessage }}
      </p>

      <button
        type="submit"
        :disabled="unlocking || !String(unlockFormData.password || '')"
        class="mt-4 w-full rounded-xl bg-[#1d63dc] py-2.5 text-xs font-bold text-white transition hover:bg-[#1552bc] disabled:opacity-50"
      >
        {{ unlocking ? language('chat.unlock.unlocking') : language('chat.unlock.submit') }}
      </button>
    </form>
  </div>

  <!-- 4. Main Workspace Shell -->
  <div
    v-else
    class="flex h-full overflow-hidden bg-[#f1f5f9] text-slate-800 dark:bg-[#0f172a] dark:text-slate-100"
  >
    <!-- Mobile Drawer Overlay -->
    <div
      v-if="mobileDrawerOpen"
      class="fixed inset-0 z-40 bg-slate-900/50 lg:hidden"
      @click="mobileDrawerOpen = false"
    />

    <!-- Left Sidebar (Resizable + GSAP Slide) -->
    <aside
      ref="leftAsideRef"
      class="fixed inset-y-0 left-0 z-50 flex shrink-0 flex-col border-r border-slate-200/90 bg-[#f8fafc] transition-transform duration-200 lg:static lg:translate-x-0 dark:border-slate-800/80 dark:bg-[#0b1120]"
      :class="[
        mobileDrawerOpen ? 'w-68 translate-x-0' : '-translate-x-full',
        sidebarRendered ? '' : 'lg:hidden',
      ]"
      :style="sidebarRendered ? { width: `${sidebarWidth}px` } : undefined"
    >
      <div class="flex h-12 items-center justify-between border-b border-slate-200/80 px-3.5 dark:border-slate-800/80">
        <button
          type="button"
          class="flex items-center gap-2 text-left"
          @click="handleNewChat"
        >
          <img :src="kancilLogoUrl" alt="Kancil" class="size-7" />
          <span class="text-base font-black tracking-tight text-slate-800 dark:text-slate-100">
            Kancil <span class="text-[#1d63dc] dark:text-sky-400">AI</span>
          </span>
        </button>

        <div class="flex items-center gap-1">
          <button
            type="button"
            :title="language('chat.aria.close_sidebar')"
            :aria-label="language('chat.aria.close_sidebar')"
            class="hidden size-8 items-center justify-center rounded-lg text-slate-500 transition hover:bg-slate-200/70 hover:text-slate-900 lg:flex dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
            @click="sidebarOpen = false"
          >
            <PanelLeftClose class="size-4" />
          </button>
          <button
            type="button"
            :title="language('chat.aria.close_menu')"
            :aria-label="language('chat.aria.close_menu')"
            class="flex size-8 items-center justify-center rounded-lg text-slate-500 transition hover:bg-slate-200/70 lg:hidden dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
            @click="mobileDrawerOpen = false"
          >
            <X class="size-4" />
          </button>
        </div>
      </div>

      <div class="flex-1 overflow-y-auto px-2.5 py-3">
        <div class="space-y-1">
          <button
            type="button"
            class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-left text-xs font-bold transition"
            :class="inactiveNavClass"
            @click="handleNewChat"
          >
            <MessageSquarePlus class="size-4" />
            <span>{{ language('chat.nav.new_chat') }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-left text-xs font-semibold transition"
            :class="route.path === '/skills' ? activeNavClass : inactiveNavClass"
            @click="navigateTo('/skills')"
          >
            <Sparkles class="size-4" />
            <span>{{ language('chat.nav.skills') }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-left text-xs font-semibold transition"
            :class="route.path === '/tools' ? activeNavClass : inactiveNavClass"
            @click="navigateTo('/tools')"
          >
            <Wrench class="size-4" />
            <span>{{ language('chat.nav.tools') }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-left text-xs font-semibold transition"
            :class="route.path === '/models' || route.path.startsWith('/model/') ? activeNavClass : inactiveNavClass"
            @click="navigateTo('/models')"
          >
            <Cpu class="size-4" />
            <span>{{ language('chat.nav.models') }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-left text-xs font-semibold transition"
            :class="route.path === '/memories' ? activeNavClass : inactiveNavClass"
            @click="navigateTo('/memories')"
          >
            <Brain class="size-4" />
            <span>{{ language('chat.nav.memories') }}</span>
          </button>
        </div>

        <hr class="my-4 border-slate-200/80 dark:border-slate-800/80" />

        <!-- Projects Section -->
        <div>
          <div class="flex items-center justify-between px-3 pb-2">
            <p class="text-[11px] font-bold tracking-wider text-slate-400 uppercase dark:text-slate-500">
              {{ language('chat.nav.projects') }}
            </p>
            <button
              type="button"
              :disabled="pickingFolder"
              :title="language('workspace.folder_picker.add_folder_chat')"
              :aria-label="language('workspace.folder_picker.add_folder_chat')"
              class="rounded-md p-0.5 text-slate-400 transition hover:bg-slate-200/70 hover:text-[#1d63dc] disabled:opacity-40 dark:text-slate-500 dark:hover:bg-slate-800 dark:hover:text-sky-400"
              @click="handlePickFolder"
            >
              <Plus class="size-3.5" />
            </button>
          </div>
          <div v-if="chatStore.projects.length" class="space-y-0.5">
            <div v-for="proj in chatStore.projects" :key="proj.path" class="space-y-0.5">
              <div
                class="group flex items-center justify-between gap-1 rounded-xl px-2 py-2 text-xs transition"
                :class="
                  route.name === 'project' && chatStore.currentFolder === proj.path
                    ? activeNavClass
                    : inactiveNavClass
                "
                @contextmenu.prevent.stop="openProjectContextMenu($event, proj)"
              >
                <button
                  type="button"
                  :title="language('common.action.expand_collapse')"
                  :aria-label="language('common.action.expand_collapse')"
                  class="shrink-0 rounded p-0.5 text-slate-400 transition hover:bg-slate-200/70 hover:text-slate-700 dark:hover:bg-slate-800 dark:hover:text-slate-200"
                  @click.stop="toggleProjectAccordion(proj)"
                >
                  <ChevronDown
                    v-if="expandedProjectIds.has(proj.id)"
                    class="size-3.5"
                  />
                  <ChevronRight v-else class="size-3.5" />
                </button>
                <button
                  type="button"
                  class="flex min-w-0 flex-1 items-center gap-2 text-left"
                  :title="proj.path"
                  @click="handleSelectProject(proj.path)"
                >
                  <Folder class="size-3.5 shrink-0 text-[#1d63dc] dark:text-sky-400" />
                  <span class="truncate font-medium">{{ proj.name }}</span>
                </button>
                <button
                  type="button"
                  :title="language('common.action.delete')"
                  :aria-label="language('common.action.delete')"
                  class="shrink-0 rounded p-0.5 text-slate-400 opacity-0 transition group-hover:opacity-100 hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40 dark:hover:text-red-400"
                  @click.stop="pendingRemoveProject = proj"
                >
                  <Trash2 class="size-3" />
                </button>
              </div>
              <div
                v-if="expandedProjectIds.has(proj.id)"
                class="ms-5 space-y-0.5 border-s border-slate-200/80 ps-2 dark:border-slate-800"
              >
                <div
                  v-for="sess in chatStore.sessionsForProject(proj.id)"
                  :key="sess.id"
                  class="group flex items-center justify-between gap-1 rounded-lg px-2 py-1.5 text-[11px] transition"
                  :class="
                    chatStore.activeSessionId === sess.id && route.name === 'project'
                      ? 'bg-sky-100/70 font-semibold text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
                      : 'text-slate-500 hover:bg-slate-200/50 hover:text-slate-800 dark:text-slate-400 dark:hover:bg-slate-800/60 dark:hover:text-slate-200'
                  "
                  @contextmenu.prevent.stop="
                    openSessionContextMenu($event, { id: sess.id, title: sess.title }, proj)
                  "
                >
                  <button
                    type="button"
                    class="flex min-w-0 flex-1 items-center gap-1.5 text-left"
                    :title="sess.title"
                    @click="handleOpenProjectSession(proj, sess.id, sess.title)"
                  >
                    <MessageSquare class="size-3 shrink-0 opacity-70" />
                    <span class="truncate">{{ sess.title }}</span>
                  </button>
                  <button
                    type="button"
                    :title="language('common.action.delete')"
                    :aria-label="language('common.action.delete')"
                    class="shrink-0 rounded p-0.5 text-slate-400 opacity-0 transition group-hover:opacity-100 hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40 dark:hover:text-red-400"
                    @click.stop="pendingDeleteSession = { id: sess.id, title: sess.title }"
                  >
                    <Trash2 class="size-3" />
                  </button>
                </div>
                <p
                  v-if="!chatStore.sessionsForProject(proj.id).length"
                  class="px-2 py-1 text-[10px] text-slate-400 dark:text-slate-500"
                >
                  {{ language('chat.nav.no_sessions') }}
                </p>
              </div>
            </div>
          </div>
          <p v-else class="px-3 py-2 text-[11px] text-slate-400 dark:text-slate-500">
            {{ language('chat.nav.no_projects') }}
          </p>
        </div>

        <!-- NO FOLDER (Free Chat Sessions) Section -->
        <div class="mt-5">
          <p class="px-3 pb-2 text-[11px] font-bold tracking-wider text-slate-400 uppercase dark:text-slate-500">
            {{ language('chat.nav.no_folder') }}
          </p>
          <div v-if="chatStore.noProjectSessions.length" class="space-y-0.5">
            <div
              v-for="sess in chatStore.noProjectSessions"
              :key="sess.id"
              class="group flex items-center justify-between gap-1 rounded-xl px-3 py-2 text-xs transition"
              :class="
                route.path === '/' && !chatStore.currentFolder && chatStore.activeSessionId === sess.id
                  ? activeNavClass
                  : inactiveNavClass
              "
              @contextmenu.prevent.stop="openSessionContextMenu($event, { id: sess.id, title: sess.title })"
            >
              <button
                type="button"
                class="flex min-w-0 flex-1 items-center gap-2 text-left"
                :title="sess.title"
                @click="handleOpenNoProjectSession(sess.id, sess.title)"
              >
                <MessageSquarePlus class="size-3.5 shrink-0 text-slate-400 dark:text-slate-500" />
                <span class="truncate font-medium">{{ sess.title }}</span>
              </button>
              <button
                type="button"
                :title="language('common.action.delete')"
                :aria-label="language('common.action.delete')"
                class="shrink-0 rounded p-0.5 text-slate-400 opacity-0 transition group-hover:opacity-100 hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40 dark:hover:text-red-400"
                @click.stop="pendingDeleteSession = { id: sess.id, title: sess.title }"
              >
                <Trash2 class="size-3" />
              </button>
            </div>
          </div>
          <p v-else class="px-3 py-2 text-[11px] text-slate-400 dark:text-slate-500">
            {{ language('chat.nav.no_folder_empty') }}
          </p>
        </div>
      </div>

      <!-- Bottom-left Settings Menu -->
      <div class="border-t border-slate-200/80 p-2.5 dark:border-slate-800/80">
        <button
          type="button"
          class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-left text-xs font-semibold transition"
          :class="route.path === '/settings' ? activeNavClass : inactiveNavClass"
          @click="navigateTo('/settings')"
        >
          <Settings class="size-4" />
          <span>{{ language('chat.nav.settings') }}</span>
        </button>
      </div>

      <!-- Sidebar Resize Handle -->
      <div
        v-if="sidebarOpen"
        role="separator"
        aria-orientation="vertical"
        :aria-label="language('workspace.sidebar.resize_hint')"
        :title="language('workspace.sidebar.resize_hint')"
        class="group absolute top-0 -right-1.5 bottom-0 z-40 hidden w-3 cursor-col-resize items-center justify-center transition-colors select-none lg:flex"
        :class="isResizing ? 'bg-[#1d63dc]/15' : 'hover:bg-[#1d63dc]/10'"
        @mousedown="startResize"
        @dblclick="handleResetSidebarWidth"
      >
        <div
          class="h-full w-[2px] transition-colors"
          :class="isResizing ? 'bg-[#1d63dc] dark:bg-sky-400' : 'bg-transparent group-hover:bg-[#1d63dc]/60 dark:group-hover:bg-sky-400/60'"
        />
        <div
          class="absolute top-1/2 flex h-6 w-2.5 -translate-y-1/2 flex-col items-center justify-center gap-0.5 rounded-full border border-slate-300 bg-white opacity-0 shadow-xs transition-opacity group-hover:opacity-100 dark:border-slate-700 dark:bg-slate-800"
          :class="isResizing ? 'border-[#1d63dc] opacity-100 dark:border-sky-400' : ''"
        >
          <span class="h-0.5 w-1 rounded-full bg-slate-400" />
          <span class="h-0.5 w-1 rounded-full bg-slate-400" />
        </div>
      </div>
    </aside>

    <!-- Main Content Area -->
    <div class="flex min-w-0 flex-1 flex-col bg-[#f1f5f9] dark:bg-[#0f172a]">
      <!-- Top Bar with Scrollable Draggable Workspace Tabs (+ on Right) -->
      <header class="flex h-12 shrink-0 items-center justify-between gap-2 border-b border-slate-200/90 bg-[#f8fafc]/80 px-2.5 dark:border-slate-800/80 dark:bg-[#0b1120]/70">
        <div class="flex min-w-0 flex-1 items-center gap-1.5">
          <button
            type="button"
            :title="language('chat.aria.open_menu')"
            :aria-label="language('chat.aria.open_menu')"
            class="flex size-8 shrink-0 items-center justify-center rounded-lg text-slate-600 hover:bg-slate-200/70 lg:hidden dark:text-slate-300 dark:hover:bg-slate-800"
            @click="mobileDrawerOpen = true"
          >
            <Menu class="size-5" />
          </button>

          <button
            v-if="!sidebarOpen"
            type="button"
            :title="language('chat.aria.open_sidebar')"
            :aria-label="language('chat.aria.open_sidebar')"
            class="hidden size-8 shrink-0 items-center justify-center rounded-lg text-slate-600 hover:bg-slate-200/70 lg:flex dark:text-slate-300 dark:hover:bg-slate-800"
            @click="sidebarOpen = true"
          >
            <PanelLeftOpen class="size-4" />
          </button>

          <!-- Workspace Tabs Strip (on / and /project/:id) -->
          <template v-if="showWorkspaceTabs">
            <div v-if="tabsLoading" class="flex min-w-0 flex-1 items-center gap-2 px-1">
              <SkeletonShimmer class-name="h-5 w-24 rounded-lg" />
              <SkeletonShimmer class-name="h-5 w-28 rounded-lg" />
            </div>
            <div v-else class="flex min-w-0 flex-1 items-center gap-0.5 overflow-x-auto">
              <div
                v-for="(tab, idx) in tabs"
                :key="tab.id"
                draggable="true"
                class="group flex h-9 shrink-0 cursor-pointer items-center gap-2 border-t-2 px-3 text-xs transition select-none"
                :class="
                  activeTabId === tab.id
                    ? 'border-[#1d63dc] bg-[#f1f5f9] font-semibold text-slate-900 dark:border-sky-400 dark:bg-[#0f172a] dark:text-slate-100'
                    : 'border-transparent text-slate-500 hover:bg-slate-200/50 hover:text-slate-800 dark:text-slate-400 dark:hover:bg-slate-800/60 dark:hover:text-slate-200'
                "
                @dragstart="onTabDragStart(idx)"
                @dragover.prevent
                @drop="onTabDrop(idx)"
                @click="handleSelectTab(tab)"
                @contextmenu.prevent.stop="openTabContextMenu($event, tab)"
              >
                <MessageSquarePlus
                  v-if="tab.kind === 'chat'"
                  class="size-3.5 shrink-0 text-[#1d63dc] dark:text-sky-400"
                />
                <img
                  v-else
                  :src="getMaterialFileIconUrl(tab.filePath || tab.title)"
                  alt=""
                  class="size-4 shrink-0"
                />
                <SkeletonShimmer
                  v-if="tab.titleGenerating"
                  class-name="h-3 w-20"
                />
                <span v-else class="max-w-[160px] truncate">{{
                  tab.title || language('chat.nav.new_chat')
                }}</span>
                <span
                  v-if="tab.dirty"
                  class="size-1.5 shrink-0 rounded-full bg-amber-500"
                />
                <button
                  type="button"
                  :title="language('common.action.close')"
                  :aria-label="language('common.action.close')"
                  class="rounded p-0.5 text-slate-400 opacity-60 transition hover:bg-slate-300/60 hover:text-slate-800 group-hover:opacity-100 dark:hover:bg-slate-700 dark:hover:text-slate-100"
                  @click.stop="handleCloseTab(tab.id)"
                >
                  <X class="size-3" />
                </button>
              </div>

              <!-- + New Chat Tab Button (Right of Rightmost Tab) -->
              <button
                type="button"
                :title="language('workspace.tabs.new_chat_tab')"
                :aria-label="language('workspace.tabs.new_chat_tab')"
                class="ms-1 flex size-7 shrink-0 items-center justify-center rounded-lg border border-slate-200/80 bg-white text-slate-600 transition hover:border-[#1d63dc]/40 hover:text-[#1d63dc] dark:border-slate-700/80 dark:bg-slate-900 dark:text-slate-300 dark:hover:border-sky-500/40 dark:hover:text-sky-400"
                @click="handleAddChatTab"
              >
                <Plus class="size-3.5" />
              </button>
            </div>
          </template>

          <template v-else>
            <span
              v-if="props.topTitle"
              class="max-w-[320px] truncate px-1 text-sm font-bold text-slate-800 dark:text-slate-200"
            >
              {{ props.topTitle }}
            </span>
          </template>
        </div>

        <div class="flex shrink-0 items-center gap-2">
          <ThemeToggleButton />
          <button
            v-if="hasTargetFolder"
            type="button"
            :aria-label="language('workspace.secondary.toggle')"
            :title="language('workspace.secondary.toggle')"
            class="inline-flex size-8 items-center justify-center rounded-xl border transition"
            :class="
              secondaryOpen
                ? 'border-[#1d63dc]/50 bg-sky-50 text-[#1d63dc] dark:border-sky-500/50 dark:bg-slate-800 dark:text-sky-400'
                : 'border-slate-200 bg-white text-slate-600 hover:border-[#1d63dc]/40 hover:bg-sky-50 hover:text-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300 dark:hover:border-sky-500/40 dark:hover:bg-slate-800 dark:hover:text-sky-400'
            "
            @click="toggleSecondary"
          >
            <PanelRight class="size-4" />
          </button>
        </div>
      </header>

      <!-- Empty Tab State -->
      <div
        v-if="showWorkspaceTabs && !tabsLoading && tabs.length === 0"
        class="flex flex-1 flex-col items-center justify-center gap-4 px-6 text-center"
      >
        <p class="text-sm font-bold text-slate-700 dark:text-slate-200">
          {{ language('workspace.tabs.empty_title') }}
        </p>
        <p class="max-w-sm text-xs text-slate-500 dark:text-slate-400">
          {{ language('workspace.tabs.empty_desc') }}
        </p>
        <div class="flex flex-wrap items-center justify-center gap-2.5">
          <button
            type="button"
            class="inline-flex items-center gap-1.5 rounded-xl bg-[#1d63dc] px-4 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc]"
            @click="handleAddChatTab"
          >
            <Plus class="size-3.5" />
            <span>{{ language('workspace.tabs.new_chat_tab') }}</span>
          </button>
          <button
            type="button"
            class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-bold text-slate-700 transition hover:border-[#1d63dc]/40 hover:text-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:border-sky-500/40 dark:hover:text-sky-400"
            @click="handlePickFolder"
          >
            <Folder class="size-3.5" />
            <span>{{ language('workspace.folder_picker.add_folder_chat') }}</span>
          </button>
        </div>
      </div>

      <!-- Active Non-Chat Workspace Tab Viewer -->
      <template v-else-if="showWorkspaceTabs && !tabsLoading && activeTab && activeTab.kind !== 'chat'">
        <ImageViewerTab
          v-if="activeTab.kind === 'image'"
          :root-path="activeTab.rootPath || chatStore.currentFolder || ''"
          :file-path="activeTab.filePath || ''"
        />
        <MarkdownMermaidTab
          v-else-if="activeTab.kind === 'markdown'"
          :tab-id="activeTab.id"
          :root-path="activeTab.rootPath || chatStore.currentFolder || ''"
          :file-path="activeTab.filePath || ''"
        />
        <CodeEditorTab
          v-else
          :tab-id="activeTab.id"
          :root-path="activeTab.rootPath || chatStore.currentFolder || ''"
          :file-path="activeTab.filePath || ''"
        />
      </template>

      <slot v-else />
    </div>

    <FolderPickerModal
      :open="folderPickerOpen"
      @close="folderPickerOpen = false"
      @select="handleFolderSelected"
    />

    <ConfirmDialog
      :open="Boolean(pendingRemoveProject)"
      :title="language('common.confirm.delete_title')"
      :message="
        language('workspace.projects.confirm_remove', {
          name: pendingRemoveProject?.name || '',
        })
      "
      @confirm="confirmRemoveProject"
      @cancel="pendingRemoveProject = null"
    />

    <ConfirmDialog
      :open="Boolean(pendingDeleteSession)"
      :title="language('common.confirm.delete_title')"
      :message="
        language('common.confirm.delete_message', {
          name: pendingDeleteSession?.title || '',
        })
      "
      @confirm="confirmDeleteSession"
      @cancel="pendingDeleteSession = null"
    />

    <ToastContainer />
  </div>
</template>
