<script setup lang="ts">
import { nextTick, onMounted, reactive, ref, watch } from 'vue'
import { z } from 'zod'
import {
  HiOutlineArrowUp as ArrowUp,
  HiOutlineBars3 as Menu,
  HiOutlineChatBubbleLeftRight as MessageSquarePlus,
  HiOutlineCircleStack as Database,
  HiOutlineCog6Tooth as Settings,
  HiOutlineCommandLine as Terminal,
  HiOutlineCpuChip as Cpu,
  HiOutlineDocumentDuplicate as Copy,
  HiOutlineGlobeAlt as Globe,
  HiOutlineLockClosed as Lock,
  HiOutlineMagnifyingGlass as Search,
  HiOutlinePencil as PenLine,
  HiOutlinePlus as Plus,
  HiOutlineSparkles as Sparkles,
  HiOutlineWrenchScrewdriver as Wrench,
  HiOutlineXMark as X,
} from 'vue-icons-plus/hi2'
import {
  RiBrainLine as Brain,
  RiEqualizerLine as AudioLines,
  RiMicLine as Mic,
  RiRobot2Line as Bot,
  RiSidebarFoldLine as PanelLeftClose,
  RiSidebarUnfoldLine as PanelLeftOpen,
} from 'vue-icons-plus/ri'
import AgentTraceBlock from '@/components/chat/AgentTraceBlock.vue'
import ChatResultListBlock from '@/components/chat/ChatResultListBlock.vue'
import ThemeToggleButton from '@/components/common/ThemeToggleButton.vue'
import OnboardingStepper from '@/components/onboarding/OnboardingStepper.vue'
import SplashScreen from '@/components/onboarding/SplashScreen.vue'
import DynamicForm from '@/components/pkg/DynamicForm.vue'
import type { DynamicFormField } from '@/components/pkg/dynamic/types'
import { http, parseResponse } from '@/services/http'
import { useChatStore } from '@/stores/chatStore'
import { useSetupStore } from '@/stores/setupStore'
import kancilLogoUrl from '@/assets/kancil-logo.svg'

const healthSchema = z.object({
  success: z.boolean(),
  data: z.object({
    status: z.string(),
    version: z.string(),
    database: z.boolean(),
  }),
})

const chatStore = useChatStore()
const setupStore = useSetupStore()
const promptInput = ref('')
const unlockFormData = reactive<Record<string, unknown>>({ password: '' })
const unlockFields: DynamicFormField[] = [
  {
    key: 'password',
    label: 'Password',
    type: 'password',
    col: 12,
    placeholder: 'Enter workspace password...',
  },
]
const unlocking = ref(false)
const sidebarOpen = ref(true)
const mobileDrawerOpen = ref(false)
const chatScrollRef = ref<HTMLDivElement | null>(null)
const isAutoScrollEnabled = ref(true)
const copiedMessageId = ref<string | null>(null)

const backendStatus = ref<'checking' | 'ok' | 'error'>('checking')
const backendVersion = ref('v0')
const dbReady = ref(false)

const suggestions = [
  {
    icon: Sparkles,
    label: 'Inspect Kancil runtime & LangChainGo tool orchestration',
    prompt: 'Inspect Kancil runtime & LangChainGo tool orchestration',
  },
  {
    icon: PenLine,
    label: 'Verify Pure-Go SQLite WAL configuration & shutdown checkpoint',
    prompt: 'Verify Pure-Go SQLite WAL configuration and shutdown checkpoint',
  },
  {
    icon: Globe,
    label: 'List available agent tools and provider capabilities',
    prompt: 'List available agent tools and provider capabilities',
  },
]

onMounted(async () => {
  void setupStore.initBoot()
  try {
    const res = await parseResponse(http.get('health').json(), healthSchema)
    backendStatus.value = res.data.status === 'ok' ? 'ok' : 'error'
    backendVersion.value = res.data.version
    dbReady.value = res.data.database
  } catch {
    backendStatus.value = 'error'
  }
})

async function handleUnlock() {
  const pwd = String(unlockFormData.password || '')
  if (!pwd) return
  unlocking.value = true
  await setupStore.submitUnlock(pwd)
  unlocking.value = false
}

function handleChatScroll() {
  const el = chatScrollRef.value
  if (!el) return
  isAutoScrollEnabled.value = el.scrollHeight - el.scrollTop - el.clientHeight <= 24
}

watch(
  () => chatStore.activeSession?.messages,
  async () => {
    if (!isAutoScrollEnabled.value) return
    await nextTick()
    if (chatScrollRef.value && isAutoScrollEnabled.value) {
      chatScrollRef.value.scrollTop = chatScrollRef.value.scrollHeight
    }
  },
  { deep: true },
)

function submitPrompt(customPrompt?: string) {
  const text = (customPrompt ?? promptInput.value).trim()
  if (!text) return
  promptInput.value = ''
  isAutoScrollEnabled.value = true
  chatStore.sendMessage(text)
}

function handleNewChat() {
  chatStore.startNewChat()
  mobileDrawerOpen.value = false
}

function handleSelectSession(id: string) {
  chatStore.selectSession(id)
  mobileDrawerOpen.value = false
}

function triggerWorkspacePrompt(prompt: string) {
  mobileDrawerOpen.value = false
  submitPrompt(prompt)
}

async function copyText(id: string, text: string) {
  try {
    await navigator.clipboard.writeText(text)
    copiedMessageId.value = id
    setTimeout(() => {
      copiedMessageId.value = null
    }, 1800)
  } catch {
    copiedMessageId.value = null
  }
}

function getCardIcon(kind: 'tool' | 'sqlite' | 'web' | 'agent') {
  switch (kind) {
    case 'sqlite':
      return Database
    case 'web':
      return Globe
    case 'agent':
      return Bot
    default:
      return Terminal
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
    class="relative flex min-h-screen items-center justify-center bg-[#f4f7fb] px-4 text-slate-900 dark:bg-[#0b0f17] dark:text-slate-100"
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
          class="flex size-10 items-center justify-center rounded-xl bg-sky-50 text-[#1d63dc] dark:bg-sky-950/60 dark:text-sky-400"
        >
          <Lock class="size-5" />
        </div>
        <div>
          <h2 class="text-base font-extrabold text-slate-900 dark:text-white">Kancil is Locked</h2>
          <p class="text-xs text-slate-500 dark:text-slate-400">
            Enter your workspace password to continue.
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
        {{ unlocking ? 'Unlocking...' : 'Unlock Kancil' }}
      </button>
    </form>
  </div>

  <!-- 4. Main Chat Workspace -->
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

    <!-- Left Sidebar -->
    <aside
      class="fixed inset-y-0 left-0 z-50 flex w-68 flex-col border-r border-slate-200/90 bg-[#f8fafc] transition-transform duration-200 lg:static lg:translate-x-0 dark:border-slate-800/80 dark:bg-[#0b1120]"
      :class="[
        mobileDrawerOpen ? 'translate-x-0' : '-translate-x-full',
        sidebarOpen ? 'lg:w-68' : 'lg:hidden',
      ]"
    >
      <div class="flex h-14 items-center justify-between border-b border-slate-200/80 px-3.5 dark:border-slate-800/80">
        <button
          type="button"
          class="flex items-center gap-2 text-left"
          @click="handleNewChat"
        >
          <img :src="kancilLogoUrl" alt="Kancil Agent AI" class="size-7" />
          <span class="text-base font-black tracking-tight text-slate-800 dark:text-slate-100">
            Kancil <span class="text-[#1d63dc] dark:text-sky-400">AI</span>
          </span>
        </button>

        <div class="flex items-center gap-1">
          <button
            type="button"
            aria-label="Inspect Tools"
            class="flex size-8 items-center justify-center rounded-lg text-slate-500 transition hover:bg-slate-200/70 hover:text-[#1d63dc] dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-sky-400"
            @click="triggerWorkspacePrompt('List available agent tools and provider capabilities')"
          >
            <Search class="size-4" />
          </button>
          <button
            type="button"
            aria-label="Close Sidebar"
            class="hidden size-8 items-center justify-center rounded-lg text-slate-500 transition hover:bg-slate-200/70 hover:text-slate-900 lg:flex dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
            @click="sidebarOpen = false"
          >
            <PanelLeftClose class="size-4" />
          </button>
          <button
            type="button"
            aria-label="Close Menu"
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
            :class="
              !chatStore.activeSessionId
                ? 'bg-sky-100/70 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
                : 'text-slate-700 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70 dark:hover:text-slate-100'
            "
            @click="handleNewChat"
          >
            <MessageSquarePlus class="size-4" />
            <span>New Chat</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-left text-xs font-semibold text-slate-600 transition hover:bg-slate-200/60 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800/70 dark:hover:text-slate-100"
            @click="triggerWorkspacePrompt('Inspect Kancil runtime & LangChainGo tool orchestration')"
          >
            <Bot class="size-4" />
            <span>Agents</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-left text-xs font-semibold text-slate-600 transition hover:bg-slate-200/60 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800/70 dark:hover:text-slate-100"
            @click="triggerWorkspacePrompt('List available agent tools and provider capabilities')"
          >
            <Wrench class="size-4" />
            <span>Tools Registry</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-left text-xs font-semibold text-slate-600 transition hover:bg-slate-200/60 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800/70 dark:hover:text-slate-100"
            @click="triggerWorkspacePrompt('Configure OpenAI and Anthropic LLM providers')"
          >
            <Cpu class="size-4" />
            <span>LLM Providers</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-left text-xs font-semibold text-slate-600 transition hover:bg-slate-200/60 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800/70 dark:hover:text-slate-100"
            @click="triggerWorkspacePrompt('Verify Pure-Go SQLite WAL configuration and shutdown checkpoint')"
          >
            <Settings class="size-4" />
            <span>Runtime & Storage</span>
          </button>
        </div>

        <div class="mt-6">
          <p class="px-3 pb-2 text-[11px] font-bold tracking-wider text-slate-400 uppercase dark:text-slate-500">
            Recent Chats
          </p>
          <div v-if="chatStore.sessions.length" class="space-y-0.5">
            <button
              v-for="session in chatStore.sessions"
              :key="session.id"
              type="button"
              class="flex w-full items-center truncate rounded-xl px-3 py-2 text-left text-xs transition"
              :class="
                chatStore.activeSessionId === session.id
                  ? 'bg-sky-100/70 font-bold text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
                  : 'font-medium text-slate-600 hover:bg-slate-200/60 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800/70 dark:hover:text-slate-100'
              "
              @click="handleSelectSession(session.id)"
            >
              <span class="truncate">{{ session.title }}</span>
            </button>
          </div>
          <p v-else class="px-3 py-2 text-[11px] text-slate-400 dark:text-slate-500">
            No conversations yet
          </p>
        </div>
      </div>

      <div class="border-t border-slate-200/80 p-3 dark:border-slate-800/80">
        <div class="flex items-center gap-2.5 rounded-xl px-2 py-1.5">
          <div
            class="flex size-8 shrink-0 items-center justify-center rounded-full bg-[#1d63dc] text-xs font-bold text-white"
          >
            KN
          </div>
          <div class="min-w-0 flex-1">
            <p class="truncate text-xs font-bold text-slate-800 dark:text-slate-100">
              {{ setupStore.status?.persona_name || 'SWCS Foundation' }}
            </p>
            <p class="truncate text-[11px] text-slate-500 dark:text-slate-400">
              {{
                setupStore.status?.active_provider
                  ? `${setupStore.status.active_provider.label} · ${setupStore.status.active_provider.model_name}`
                  : 'Pure-Go + LangChainGo'
              }}
            </p>
          </div>
        </div>
        <div
          class="mt-2 flex w-full items-center justify-center gap-2 rounded-xl border border-slate-200 bg-[#f1f5f9] py-2 text-xs font-bold text-slate-700 dark:border-slate-700/80 dark:bg-slate-900 dark:text-slate-200"
        >
          <span
            class="size-2 rounded-full"
            :class="
              backendStatus === 'ok'
                ? 'bg-emerald-500'
                : backendStatus === 'error'
                  ? 'bg-red-500'
                  : 'animate-pulse bg-amber-400'
            "
          />
          <span>
            {{ backendStatus === 'ok' ? `SQLite ${dbReady ? 'WAL' : 'Ready'}` : `API: ${backendStatus}` }}
          </span>
        </div>
      </div>
    </aside>

    <!-- Main Chat Area -->
    <div class="flex min-w-0 flex-1 flex-col bg-[#f1f5f9] dark:bg-[#0f172a]">
      <!-- Top Bar -->
      <header class="flex h-14 shrink-0 items-center justify-between border-b border-slate-200/90 bg-[#f8fafc]/80 px-4 dark:border-slate-800/80 dark:bg-[#0b1120]/70">
        <div class="flex items-center gap-2">
          <button
            type="button"
            aria-label="Open Menu"
            class="flex size-9 items-center justify-center rounded-lg text-slate-600 hover:bg-slate-200/70 lg:hidden dark:text-slate-300 dark:hover:bg-slate-800"
            @click="mobileDrawerOpen = true"
          >
            <Menu class="size-5" />
          </button>

          <button
            v-if="!sidebarOpen"
            type="button"
            aria-label="Open Sidebar"
            class="hidden size-9 items-center justify-center rounded-lg text-slate-600 hover:bg-slate-200/70 lg:flex dark:text-slate-300 dark:hover:bg-slate-800"
            @click="sidebarOpen = true"
          >
            <PanelLeftOpen class="size-4" />
          </button>

          <div class="flex items-center gap-2">
            <span
              class="rounded-full bg-sky-100/80 px-2.5 py-1 text-[11px] font-extrabold tracking-wide text-[#1d63dc] uppercase dark:bg-slate-800 dark:text-sky-300"
            >
              KANCIL AI
            </span>
            <span
              v-if="chatStore.activeSession"
              class="hidden max-w-[280px] truncate text-sm font-bold text-slate-800 sm:inline dark:text-slate-200"
            >
              {{ chatStore.activeSession.title }}
            </span>
          </div>
        </div>

        <div class="flex items-center gap-2">
          <button
            type="button"
            class="rounded-full border border-slate-200 bg-slate-50 px-3.5 py-1.5 text-xs font-bold text-slate-700 transition hover:border-[#1d63dc]/40 hover:bg-sky-50 hover:text-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300 dark:hover:border-sky-500/40 dark:hover:text-sky-400"
            @click="handleNewChat"
          >
            {{ backendVersion }} · New Chat
          </button>
          <ThemeToggleButton />
        </div>
      </header>

      <!-- STATE 1: Welcome Screen (Before Chat) -->
      <main
        v-if="!chatStore.hasActiveMessages"
        class="flex flex-1 flex-col items-center justify-center px-4 py-8"
      >
        <div class="w-full max-w-2xl">
          <div class="mb-6 text-center">
            <h1 class="text-2xl font-extrabold tracking-tight text-slate-800 sm:text-3xl dark:text-slate-100">
              What would you like Kancil to do?
            </h1>
            <p class="mt-1.5 text-xs text-slate-500 dark:text-slate-400">
              A straightforward AI Agent pairing a pure Go + LangChainGo backend with effortless tool orchestration
            </p>
          </div>

          <!-- Pill Composer -->
          <form
            class="flex items-center gap-2 rounded-full border border-slate-300/80 bg-[#f8fafc] p-2 shadow-sm transition focus-within:border-[#1d63dc] focus-within:bg-white focus-within:ring-2 focus-within:ring-[#1d63dc]/15 dark:border-slate-700/80 dark:bg-slate-800/90 dark:focus-within:border-sky-500/70 dark:focus-within:bg-slate-800 dark:focus-within:ring-sky-500/20"
            @submit.prevent="submitPrompt()"
          >
            <button
              type="button"
              aria-label="Add Attachment"
              class="flex size-9 shrink-0 items-center justify-center rounded-full text-slate-500 transition hover:bg-slate-200/70 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-700/70 dark:hover:text-slate-100"
            >
              <Plus class="size-4" />
            </button>

            <input
              v-model="promptInput"
              type="text"
              placeholder="Ask Kancil AI..."
              class="h-9 min-w-0 flex-1 bg-transparent text-sm text-slate-800 outline-none placeholder:text-slate-400 dark:text-slate-100 dark:placeholder:text-slate-400"
            />

            <button
              type="button"
              class="hidden items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-bold transition sm:inline-flex"
              :class="
                chatStore.thinkMode
                  ? 'bg-sky-100 text-[#1d63dc] dark:bg-sky-500/20 dark:text-sky-300'
                  : 'text-slate-500 hover:bg-slate-200/60 hover:text-slate-800 dark:text-slate-300 dark:hover:bg-slate-700/70 dark:hover:text-slate-100'
              "
              @click="chatStore.thinkMode = !chatStore.thinkMode"
            >
              <Brain class="size-3.5" />
              <span>Deep Think</span>
            </button>

            <button
              type="button"
              aria-label="Voice Input"
              class="flex size-9 shrink-0 items-center justify-center rounded-full text-slate-500 transition hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-700/70 dark:hover:text-slate-100"
            >
              <Mic class="size-4" />
            </button>

            <button
              type="submit"
              aria-label="Send Message"
              class="flex size-9 shrink-0 items-center justify-center rounded-full bg-[#1d63dc] text-white transition hover:bg-[#1552bc]"
            >
              <ArrowUp v-if="promptInput.trim()" class="size-4" />
              <AudioLines v-else class="size-4" />
            </button>
          </form>

          <!-- Prompt Suggestions -->
          <div class="mt-5 space-y-1.5 pl-2">
            <button
              v-for="item in suggestions"
              :key="item.label"
              type="button"
              class="flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-left text-xs font-semibold text-slate-600 transition hover:bg-slate-200/60 hover:text-[#1d63dc] dark:text-slate-300 dark:hover:bg-slate-800/70 dark:hover:text-sky-300"
              @click="submitPrompt(item.prompt)"
            >
              <component :is="item.icon" class="size-4 shrink-0 text-slate-400 dark:text-slate-500" />
              <span>{{ item.label }}</span>
            </button>
          </div>
        </div>
      </main>

      <!-- STATE 2: Conversation View -->
      <template v-else>
        <div ref="chatScrollRef" class="flex-1 overflow-y-auto px-4 py-6" @scroll="handleChatScroll">
          <div class="mx-auto max-w-3xl space-y-6">
            <div
              v-for="msg in chatStore.activeSession?.messages"
              :key="msg.id"
              class="flex flex-col"
              :class="msg.role === 'user' ? 'items-end' : 'items-start'"
            >
              <!-- User Bubble -->
              <div
                v-if="msg.role === 'user'"
                class="max-w-[85%] rounded-2xl bg-[#1d63dc] px-4 py-3 text-sm leading-relaxed text-white shadow-xs sm:max-w-[75%]"
              >
                {{ msg.text }}
              </div>

              <!-- Assistant Response -->
              <div v-else class="w-full space-y-4">
                <template v-if="msg.blocks?.length">
                  <template v-for="blk in msg.blocks" :key="blk.id">
                    <AgentTraceBlock v-if="blk.type === 'trace'" :trace="blk.trace" />
                    <ChatResultListBlock
                      v-else-if="blk.type === 'result_list'"
                      :loading="blk.loading"
                      :items="blk.items"
                    />
                    <div v-else-if="blk.type === 'text'" class="space-y-1.5">
                      <h2 v-if="blk.heading" class="text-lg font-extrabold text-slate-800 dark:text-slate-100">
                        {{ blk.heading }}
                      </h2>
                      <p v-if="blk.text" class="text-sm leading-relaxed text-slate-700 dark:text-slate-300">
                        {{ blk.text }}
                      </p>
                    </div>
                  </template>
                </template>
                <template v-else>
                  <AgentTraceBlock v-if="msg.trace" :trace="msg.trace" />

                  <h2 v-if="msg.heading" class="text-lg font-extrabold text-slate-800 dark:text-slate-100">
                    {{ msg.heading }}
                  </h2>
                  <p v-if="msg.text" class="text-sm leading-relaxed text-slate-700 dark:text-slate-300">
                    {{ msg.text }}
                  </p>
                </template>

                <ul
                  v-if="msg.highlights?.length"
                  class="space-y-1.5 rounded-2xl border border-slate-200/80 bg-[#f8fafc] p-4 text-xs leading-relaxed text-slate-700 dark:border-slate-800 dark:bg-slate-900/75 dark:text-slate-300"
                >
                  <li v-for="(point, idx) in msg.highlights" :key="idx" class="flex gap-2">
                    <span class="font-bold text-[#1d63dc] dark:text-sky-400">•</span>
                    <span>{{ point }}</span>
                  </li>
                </ul>

                <!-- 2x2 Visual Card Grid -->
                <div v-if="msg.results?.length" class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                  <div
                    v-for="res in msg.results"
                    :key="res.id"
                    class="group relative overflow-hidden rounded-2xl border border-slate-800 bg-slate-900 p-4 text-white transition hover:border-[#1d63dc]/60 dark:border-slate-700/80 dark:bg-slate-900/90"
                  >
                    <div class="mb-3 flex items-center justify-between">
                      <span
                        class="inline-block rounded bg-[#1d63dc] px-2 py-0.5 text-[10px] font-bold uppercase"
                      >
                        {{ res.category }}
                      </span>
                      <component
                        :is="getCardIcon(res.kind)"
                        class="size-4 text-sky-300 transition duration-300 group-hover:scale-110"
                      />
                    </div>
                    <h3 class="line-clamp-2 text-xs leading-snug font-bold">
                      {{ res.title }}
                    </h3>
                    <p class="mt-1.5 line-clamp-2 text-[11px] leading-relaxed text-slate-300">
                      {{ res.summary }}
                    </p>
                    <p class="mt-2 font-mono text-[10px] text-sky-300/90">
                      {{ res.meta }}
                    </p>
                  </div>
                </div>

                <div class="flex items-center gap-2 pt-1">
                  <button
                    type="button"
                    class="inline-flex items-center gap-1 rounded-lg px-2 py-1 text-[11px] font-semibold text-slate-500 transition hover:bg-slate-200/60 hover:text-slate-800 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-200"
                    @click="copyText(msg.id, `${msg.heading ?? ''}\n${msg.text}`)"
                  >
                    <Copy class="size-3.5" />
                    <span>{{ copiedMessageId === msg.id ? 'Copied' : 'Copy' }}</span>
                  </button>
                </div>
              </div>
            </div>

            <div v-if="chatStore.isResponding" class="text-xs font-semibold text-slate-500 dark:text-slate-400">
              Kancil AI is orchestrating response...
            </div>
          </div>
        </div>

        <!-- Bottom Sticky Composer -->
        <div class="shrink-0 border-t border-slate-200/90 bg-[#f1f5f9] px-4 pt-3 pb-4 dark:border-slate-800/80 dark:bg-[#0f172a]">
          <form
            class="mx-auto flex max-w-3xl items-center gap-2 rounded-full border border-slate-300/80 bg-[#f8fafc] p-2 shadow-xs focus-within:border-[#1d63dc] focus-within:bg-white focus-within:ring-2 focus-within:ring-[#1d63dc]/15 dark:border-slate-700/80 dark:bg-slate-800/90 dark:focus-within:border-sky-500/70 dark:focus-within:bg-slate-800 dark:focus-within:ring-sky-500/20"
            @submit.prevent="submitPrompt()"
          >
            <button
              type="button"
              aria-label="Add Attachment"
              class="flex size-9 shrink-0 items-center justify-center rounded-full text-slate-500 transition hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-700/70 dark:hover:text-slate-100"
            >
              <Plus class="size-4" />
            </button>

            <input
              v-model="promptInput"
              type="text"
              placeholder="Ask a follow-up..."
              class="h-9 min-w-0 flex-1 bg-transparent text-sm text-slate-800 outline-none placeholder:text-slate-400 dark:text-slate-100 dark:placeholder:text-slate-400"
            />

            <button
              type="button"
              class="hidden items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-bold transition sm:inline-flex"
              :class="
                chatStore.thinkMode
                  ? 'bg-sky-100 text-[#1d63dc] dark:bg-sky-500/20 dark:text-sky-300'
                  : 'text-slate-500 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-700/70 dark:hover:text-slate-100'
              "
              @click="chatStore.thinkMode = !chatStore.thinkMode"
            >
              <Brain class="size-3.5" />
              <span>Deep Think</span>
            </button>

            <button
              type="button"
              aria-label="Voice Input"
              class="flex size-9 shrink-0 items-center justify-center rounded-full text-slate-500 transition hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-700/70 dark:hover:text-slate-100"
            >
              <Mic class="size-4" />
            </button>

            <button
              type="submit"
              aria-label="Send Message"
              class="flex size-9 shrink-0 items-center justify-center rounded-full bg-[#1d63dc] text-white transition hover:bg-[#1552bc]"
            >
              <ArrowUp class="size-4" />
            </button>
          </form>
          <p class="mt-2 text-center text-[11px] text-slate-400 dark:text-slate-500">
            Kancil AI · Pure-Go + LangChainGo Agent. Verify critical tool outputs before execution.
          </p>
        </div>
      </template>
    </div>
  </div>
</template>
