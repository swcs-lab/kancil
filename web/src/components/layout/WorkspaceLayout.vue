<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { storeToRefs } from 'pinia'
import { useRoute, useRouter } from 'vue-router'
import {
  HiOutlineBars3 as Menu,
  HiOutlineChatBubbleLeftRight as MessageSquarePlus,
  HiOutlineCodeBracket as CodeBracket,
  HiOutlineCog6Tooth as Settings,
  HiOutlineCpuChip as Cpu,
  HiOutlineDocumentText as DocumentText,
  HiOutlineFolder as Folder,
  HiOutlineLockClosed as Lock,
  HiOutlinePhoto as Photo,
  HiOutlinePlus as Plus,
  HiOutlineSparkles as Sparkles,
  HiOutlineWrenchScrewdriver as Wrench,
  HiOutlineXMark as X,
} from 'vue-icons-plus/hi2'
import {
  RiLayoutRightLine as PanelRight,
  RiSidebarFoldLine as PanelLeftClose,
  RiSidebarUnfoldLine as PanelLeftOpen,
} from 'vue-icons-plus/ri'
import ThemeToggleButton from '@/components/common/ThemeToggleButton.vue'
import FolderPickerModal from '@/components/layout/FolderPickerModal.vue'
import SecondarySidebar, { type SecondaryTab } from '@/components/layout/SecondarySidebar.vue'
import OnboardingStepper from '@/components/onboarding/OnboardingStepper.vue'
import SplashScreen from '@/components/onboarding/SplashScreen.vue'
import DynamicForm from '@/components/pkg/DynamicForm.vue'
import type { DynamicFormField } from '@/components/pkg/dynamic/types'
import CodeEditorTab from '@/components/workspace/CodeEditorTab.vue'
import ImageViewerTab from '@/components/workspace/ImageViewerTab.vue'
import MarkdownMermaidTab from '@/components/workspace/MarkdownMermaidTab.vue'
import { workspaceService } from '@/services/workspace.service'
import { useChatStore } from '@/stores/chatStore'
import { useLanguageStore } from '@/stores/languageStore'
import { useSetupStore } from '@/stores/setupStore'
import {
  MIN_SIDEBAR_WIDTH,
  SIDEBAR_COLLAPSE_THRESHOLD,
  useSidebarStore,
} from '@/stores/sidebarStore'
import { useTabStore, type WorkspaceTab } from '@/stores/tabStore'
import kancilLogoUrl from '@/assets/kancil-logo.svg'

const props = defineProps<{
  topTitle?: string
}>()

const route = useRoute()
const router = useRouter()
const chatStore = useChatStore()
const setupStore = useSetupStore()
const sidebarStore = useSidebarStore()
const { sidebarWidth } = storeToRefs(sidebarStore)
const { setSidebarWidth, resetSidebarWidth } = sidebarStore
const tabStore = useTabStore()
const { tabs, activeTabId, activeTab } = storeToRefs(tabStore)
const { setActiveTab, addChatTab, ensureChatTabActive, openFileTab, closeTab } = tabStore
const { language } = useLanguageStore()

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
const mobileDrawerOpen = ref(false)
const folderPickerOpen = ref(false)
const pickingFolder = ref(false)
const isResizing = ref(false)

const hasTargetFolder = computed(() => Boolean(chatStore.currentFolder))
const showWorkspaceTabs = computed(() => route.path === '/' && !props.topTitle)

const secondaryOpen = ref(
  typeof localStorage !== 'undefined' && localStorage.getItem('kancil-secondary-open') === '1',
)
const secondaryTab = ref<SecondaryTab>(
  typeof localStorage !== 'undefined' &&
    localStorage.getItem('kancil-secondary-tab') === 'source-control'
    ? 'source-control'
    : 'explorer',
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
  secondaryOpen.value = !secondaryOpen.value
  if (typeof localStorage !== 'undefined') {
    localStorage.setItem('kancil-secondary-open', secondaryOpen.value ? '1' : '0')
  }
}

function setSecondaryTab(tab: SecondaryTab) {
  secondaryTab.value = tab
  if (typeof localStorage !== 'undefined') {
    localStorage.setItem('kancil-secondary-tab', tab)
  }
}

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
  chatStore.startNewChat()
  ensureChatTabActive(language('chat.nav.new_chat'))
  mobileDrawerOpen.value = false
  if (route.path !== '/') {
    await router.push('/')
  }
}

async function handleAddChatTab() {
  chatStore.startNewChat()
  addChatTab(language('chat.nav.new_chat'))
  if (route.path !== '/') {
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
  chatStore.startFolderChat(folderPath)
  ensureChatTabActive(folderBasename(folderPath))
  secondaryOpen.value = true
  if (typeof localStorage !== 'undefined') {
    localStorage.setItem('kancil-secondary-open', '1')
  }
  if (route.path !== '/') {
    await router.push('/')
  }
}

async function handleSelectSession(id: string) {
  chatStore.selectSession(id)
  const session = chatStore.sessions.find((s) => s.id === id)
  ensureChatTabActive(session?.title || language('chat.nav.new_chat'), id)
  mobileDrawerOpen.value = false
  if (route.path !== '/') {
    await router.push('/')
  }
}

function handleSelectTab(tab: WorkspaceTab) {
  setActiveTab(tab.id)
  if (tab.kind === 'chat' && tab.sessionId) {
    chatStore.selectSession(tab.sessionId)
  }
}

async function handleOpenFile(payload: { path: string; name: string }) {
  openFileTab(chatStore.currentFolder || '', payload.path, payload.name)
  if (route.path !== '/') {
    await router.push('/')
  }
}

async function navigateTo(path: string) {
  mobileDrawerOpen.value = false
  if (route.path !== path) {
    await router.push(path)
  }
}

function folderBasename(p?: string): string {
  if (!p) return ''
  const parts = p.replace(/\\/g, '/').split('/').filter(Boolean)
  return parts[parts.length - 1] || p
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
    class="flex h-screen overflow-hidden bg-[#f1f5f9] text-slate-800 dark:bg-[#0f172a] dark:text-slate-100"
  >
    <!-- Mobile Drawer Overlay -->
    <div
      v-if="mobileDrawerOpen"
      class="fixed inset-0 z-40 bg-slate-900/50 lg:hidden"
      @click="mobileDrawerOpen = false"
    />

    <!-- Left Sidebar (Resizable) -->
    <aside
      class="fixed inset-y-0 left-0 z-50 flex shrink-0 flex-col border-r border-slate-200/90 bg-[#f8fafc] transition-transform duration-200 lg:static lg:translate-x-0 dark:border-slate-800/80 dark:bg-[#0b1120]"
      :class="[
        mobileDrawerOpen ? 'w-68 translate-x-0' : '-translate-x-full',
        sidebarOpen ? '' : 'lg:hidden',
      ]"
      :style="sidebarOpen ? { width: `${sidebarWidth}px` } : undefined"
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
            :aria-label="language('chat.aria.close_sidebar')"
            class="hidden size-8 items-center justify-center rounded-lg text-slate-500 transition hover:bg-slate-200/70 hover:text-slate-900 lg:flex dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
            @click="sidebarOpen = false"
          >
            <PanelLeftClose class="size-4" />
          </button>
          <button
            type="button"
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
            :class="route.path === '/' && !chatStore.activeSessionId ? activeNavClass : inactiveNavClass"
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
            :class="route.path === '/providers' ? activeNavClass : inactiveNavClass"
            @click="navigateTo('/providers')"
          >
            <Cpu class="size-4" />
            <span>{{ language('chat.nav.providers') }}</span>
          </button>
        </div>

        <div class="mt-6">
          <div class="flex items-center justify-between px-3 pb-2">
            <p class="text-[11px] font-bold tracking-wider text-slate-400 uppercase dark:text-slate-500">
              {{ language('chat.nav.recent_chats') }}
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
          <div v-if="chatStore.sessions.length" class="space-y-0.5">
            <button
              v-for="session in chatStore.sessions"
              :key="session.id"
              type="button"
              class="flex w-full items-center justify-between gap-2 rounded-xl px-3 py-2 text-left text-xs transition"
              :class="
                route.path === '/' && chatStore.activeSessionId === session.id
                  ? activeNavClass
                  : inactiveNavClass
              "
              @click="handleSelectSession(session.id)"
            >
              <span class="truncate">{{ session.title }}</span>
              <span
                v-if="session.targetFolder"
                class="inline-flex shrink-0 items-center gap-1 rounded bg-slate-200/70 px-1.5 py-0.5 font-mono text-[10px] text-slate-600 dark:bg-slate-800 dark:text-slate-400"
              >
                <Folder class="size-2.5" />
                {{ folderBasename(session.targetFolder) }}
              </span>
            </button>
          </div>
          <p v-else class="px-3 py-2 text-[11px] text-slate-400 dark:text-slate-500">
            {{ language('chat.nav.no_conversations') }}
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
          class="absolute top-16 flex h-6 w-2.5 -translate-y-1/2 flex-col items-center justify-center gap-0.5 rounded-full border border-slate-300 bg-white opacity-0 shadow-xs transition-opacity group-hover:opacity-100 dark:border-slate-700 dark:bg-slate-800"
          :class="isResizing ? 'border-[#1d63dc] opacity-100 dark:border-sky-400' : ''"
        >
          <span class="h-0.5 w-1 rounded-full bg-slate-400" />
          <span class="h-0.5 w-1 rounded-full bg-slate-400" />
        </div>
      </div>
    </aside>

    <!-- Main Content Area -->
    <div class="flex min-w-0 flex-1 flex-col bg-[#f1f5f9] dark:bg-[#0f172a]">
      <!-- Top Bar with Scrollable Workspace Tabs -->
      <header class="flex h-12 shrink-0 items-center justify-between gap-2 border-b border-slate-200/90 bg-[#f8fafc]/80 px-2.5 dark:border-slate-800/80 dark:bg-[#0b1120]/70">
        <div class="flex min-w-0 flex-1 items-center gap-1.5">
          <button
            type="button"
            :aria-label="language('chat.aria.open_menu')"
            class="flex size-8 shrink-0 items-center justify-center rounded-lg text-slate-600 hover:bg-slate-200/70 lg:hidden dark:text-slate-300 dark:hover:bg-slate-800"
            @click="mobileDrawerOpen = true"
          >
            <Menu class="size-5" />
          </button>

          <button
            v-if="!sidebarOpen"
            type="button"
            :aria-label="language('chat.aria.open_sidebar')"
            class="hidden size-8 shrink-0 items-center justify-center rounded-lg text-slate-600 hover:bg-slate-200/70 lg:flex dark:text-slate-300 dark:hover:bg-slate-800"
            @click="sidebarOpen = true"
          >
            <PanelLeftOpen class="size-4" />
          </button>

          <!-- Workspace Tabs Strip (on /) -->
          <template v-if="showWorkspaceTabs">
            <button
              type="button"
              :title="language('workspace.tabs.new_chat_tab')"
              :aria-label="language('workspace.tabs.new_chat_tab')"
              class="flex size-7 shrink-0 items-center justify-center rounded-lg border border-slate-200/80 bg-white text-slate-600 transition hover:border-[#1d63dc]/40 hover:text-[#1d63dc] dark:border-slate-700/80 dark:bg-slate-900 dark:text-slate-300 dark:hover:border-sky-500/40 dark:hover:text-sky-400"
              @click="handleAddChatTab"
            >
              <Plus class="size-3.5" />
            </button>

            <div class="flex min-w-0 flex-1 items-center gap-0.5 overflow-x-auto">
              <div
                v-for="tab in tabs"
                :key="tab.id"
                class="group flex h-9 shrink-0 cursor-pointer items-center gap-2 border-t-2 px-3 text-xs transition select-none"
                :class="
                  activeTabId === tab.id
                    ? 'border-[#1d63dc] bg-[#f1f5f9] font-semibold text-slate-900 dark:border-sky-400 dark:bg-[#0f172a] dark:text-slate-100'
                    : 'border-transparent text-slate-500 hover:bg-slate-200/50 hover:text-slate-800 dark:text-slate-400 dark:hover:bg-slate-800/60 dark:hover:text-slate-200'
                "
                @click="handleSelectTab(tab)"
              >
                <MessageSquarePlus
                  v-if="tab.kind === 'chat'"
                  class="size-3.5 shrink-0 text-[#1d63dc] dark:text-sky-400"
                />
                <Photo
                  v-else-if="tab.kind === 'image'"
                  class="size-3.5 shrink-0 text-emerald-500"
                />
                <DocumentText
                  v-else-if="tab.kind === 'markdown'"
                  class="size-3.5 shrink-0 text-sky-500"
                />
                <CodeBracket
                  v-else
                  class="size-3.5 shrink-0 text-amber-500"
                />
                <span class="max-w-[160px] truncate">{{ tab.title }}</span>
                <span
                  v-if="tab.dirty"
                  class="size-1.5 shrink-0 rounded-full bg-amber-500"
                />
                <button
                  type="button"
                  :aria-label="language('common.action.close')"
                  class="rounded p-0.5 text-slate-400 opacity-60 transition hover:bg-slate-300/60 hover:text-slate-800 group-hover:opacity-100 dark:hover:bg-slate-700 dark:hover:text-slate-100"
                  @click.stop="closeTab(tab.id)"
                >
                  <X class="size-3" />
                </button>
              </div>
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

          <span
            v-if="chatStore.currentFolder"
            class="hidden shrink-0 items-center gap-1 rounded-lg border border-slate-200 bg-white px-2 py-0.5 font-mono text-[11px] text-slate-600 sm:inline-flex dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300"
          >
            <Folder class="size-3 text-[#1d63dc] dark:text-sky-400" />
            {{ folderBasename(chatStore.currentFolder) }}
          </span>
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

      <!-- Active Non-Chat Workspace Tab Viewer -->
      <template v-if="showWorkspaceTabs && activeTab && activeTab.kind !== 'chat'">
        <ImageViewerTab
          v-if="activeTab.kind === 'image'"
          :root-path="activeTab.rootPath || ''"
          :file-path="activeTab.filePath || ''"
        />
        <MarkdownMermaidTab
          v-else-if="activeTab.kind === 'markdown'"
          :tab-id="activeTab.id"
          :root-path="activeTab.rootPath || ''"
          :file-path="activeTab.filePath || ''"
        />
        <CodeEditorTab
          v-else
          :tab-id="activeTab.id"
          :root-path="activeTab.rootPath || ''"
          :file-path="activeTab.filePath || ''"
        />
      </template>

      <slot v-else />
    </div>

    <SecondarySidebar
      :open="hasTargetFolder && secondaryOpen"
      :active-tab="secondaryTab"
      :root-path="chatStore.currentFolder || ''"
      @update:active-tab="setSecondaryTab"
      @close="toggleSecondary"
      @open-file="handleOpenFile"
    />

    <FolderPickerModal
      :open="folderPickerOpen"
      @close="folderPickerOpen = false"
      @select="handleFolderSelected"
    />
  </div>
</template>
