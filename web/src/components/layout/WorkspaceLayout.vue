<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  HiOutlineBars3 as Menu,
  HiOutlineChatBubbleLeftRight as MessageSquarePlus,
  HiOutlineCog6Tooth as Settings,
  HiOutlineCpuChip as Cpu,
  HiOutlineLockClosed as Lock,
  HiOutlineWrenchScrewdriver as Wrench,
  HiOutlineXMark as X,
} from 'vue-icons-plus/hi2'
import {
  RiLayoutRightLine as PanelRight,
  RiRobot2Line as Bot,
  RiSidebarFoldLine as PanelLeftClose,
  RiSidebarUnfoldLine as PanelLeftOpen,
} from 'vue-icons-plus/ri'
import ThemeToggleButton from '@/components/common/ThemeToggleButton.vue'
import SecondarySidebar, { type SecondaryTab } from '@/components/layout/SecondarySidebar.vue'
import OnboardingStepper from '@/components/onboarding/OnboardingStepper.vue'
import SplashScreen from '@/components/onboarding/SplashScreen.vue'
import DynamicForm from '@/components/pkg/DynamicForm.vue'
import type { DynamicFormField } from '@/components/pkg/dynamic/types'
import { useChatStore } from '@/stores/chatStore'
import { useLanguageStore } from '@/stores/languageStore'
import { useSetupStore } from '@/stores/setupStore'
import kancilLogoUrl from '@/assets/kancil-logo.svg'

const props = defineProps<{
  topTitle?: string
}>()

const route = useRoute()
const router = useRouter()
const chatStore = useChatStore()
const setupStore = useSetupStore()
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
const secondaryOpen = ref(
  typeof localStorage !== 'undefined' && localStorage.getItem('kancil-secondary-open') === '1',
)
const secondaryTab = ref<SecondaryTab>(
  typeof localStorage !== 'undefined' &&
    localStorage.getItem('kancil-secondary-tab') === 'source-control'
    ? 'source-control'
    : 'explorer',
)

function toggleSecondary() {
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

async function handleUnlock() {
  const pwd = String(unlockFormData.password || '')
  if (!pwd) return
  unlocking.value = true
  await setupStore.submitUnlock(pwd)
  unlocking.value = false
}

async function handleNewChat() {
  chatStore.startNewChat()
  mobileDrawerOpen.value = false
  if (route.path !== '/') {
    await router.push('/')
  }
}

async function handleSelectSession(id: string) {
  chatStore.selectSession(id)
  mobileDrawerOpen.value = false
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
            :class="
              route.path === '/' && !chatStore.activeSessionId
                ? 'bg-sky-100/70 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
                : 'text-slate-700 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70 dark:hover:text-slate-100'
            "
            @click="handleNewChat"
          >
            <MessageSquarePlus class="size-4" />
            <span>{{ language('chat.nav.new_chat') }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-left text-xs font-semibold transition"
            :class="
              route.path === '/agents'
                ? 'bg-sky-100/70 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
                : 'text-slate-600 hover:bg-slate-200/60 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800/70 dark:hover:text-slate-100'
            "
            @click="navigateTo('/agents')"
          >
            <Bot class="size-4" />
            <span>{{ language('chat.nav.agents') }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-left text-xs font-semibold transition"
            :class="
              route.path === '/tools-skills'
                ? 'bg-sky-100/70 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
                : 'text-slate-600 hover:bg-slate-200/60 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800/70 dark:hover:text-slate-100'
            "
            @click="navigateTo('/tools-skills')"
          >
            <Wrench class="size-4" />
            <span>{{ language('chat.nav.tools_skills') }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-left text-xs font-semibold transition"
            :class="
              route.path === '/providers'
                ? 'bg-sky-100/70 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
                : 'text-slate-600 hover:bg-slate-200/60 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800/70 dark:hover:text-slate-100'
            "
            @click="navigateTo('/providers')"
          >
            <Cpu class="size-4" />
            <span>{{ language('chat.nav.providers') }}</span>
          </button>
        </div>

        <div class="mt-6">
          <p class="px-3 pb-2 text-[11px] font-bold tracking-wider text-slate-400 uppercase dark:text-slate-500">
            {{ language('chat.nav.recent_chats') }}
          </p>
          <div v-if="chatStore.sessions.length" class="space-y-0.5">
            <button
              v-for="session in chatStore.sessions"
              :key="session.id"
              type="button"
              class="flex w-full items-center truncate rounded-xl px-3 py-2 text-left text-xs transition"
              :class="
                route.path === '/' && chatStore.activeSessionId === session.id
                  ? 'bg-sky-100/70 font-bold text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
                  : 'font-medium text-slate-600 hover:bg-slate-200/60 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800/70 dark:hover:text-slate-100'
              "
              @click="handleSelectSession(session.id)"
            >
              <span class="truncate">{{ session.title }}</span>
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
          :class="
            route.path === '/settings'
              ? 'bg-sky-100/70 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
              : 'text-slate-600 hover:bg-slate-200/60 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800/70 dark:hover:text-slate-100'
          "
          @click="navigateTo('/settings')"
        >
          <Settings class="size-4" />
          <span>{{ language('chat.nav.settings') }}</span>
        </button>
      </div>
    </aside>

    <!-- Main Content Area -->
    <div class="flex min-w-0 flex-1 flex-col bg-[#f1f5f9] dark:bg-[#0f172a]">
      <!-- Top Bar -->
      <header class="flex h-14 shrink-0 items-center justify-between border-b border-slate-200/90 bg-[#f8fafc]/80 px-4 dark:border-slate-800/80 dark:bg-[#0b1120]/70">
        <div class="flex items-center gap-2">
          <button
            type="button"
            :aria-label="language('chat.aria.open_menu')"
            class="flex size-9 items-center justify-center rounded-lg text-slate-600 hover:bg-slate-200/70 lg:hidden dark:text-slate-300 dark:hover:bg-slate-800"
            @click="mobileDrawerOpen = true"
          >
            <Menu class="size-5" />
          </button>

          <button
            v-if="!sidebarOpen"
            type="button"
            :aria-label="language('chat.aria.open_sidebar')"
            class="hidden size-9 items-center justify-center rounded-lg text-slate-600 hover:bg-slate-200/70 lg:flex dark:text-slate-300 dark:hover:bg-slate-800"
            @click="sidebarOpen = true"
          >
            <PanelLeftOpen class="size-4" />
          </button>

          <span
            v-if="props.topTitle"
            class="max-w-[320px] truncate text-sm font-bold text-slate-800 dark:text-slate-200"
          >
            {{ props.topTitle }}
          </span>
        </div>

        <div class="flex items-center gap-2">
          <ThemeToggleButton />
          <button
            type="button"
            :aria-label="language('workspace.secondary.toggle')"
            :title="language('workspace.secondary.toggle')"
            class="inline-flex size-9 items-center justify-center rounded-xl border transition"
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

      <slot />
    </div>

    <SecondarySidebar
      :open="secondaryOpen"
      :active-tab="secondaryTab"
      @update:active-tab="setSecondaryTab"
      @close="toggleSecondary"
    />
  </div>
</template>
