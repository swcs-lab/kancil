<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  HiOutlineArrowUp as ArrowUp,
  HiOutlineCheck as Check,
  HiOutlineChevronDown as ChevronDown,
  HiOutlineLockClosed as Lock,
  HiOutlineMicrophone as Mic,
  HiOutlineShieldCheck as Shield,
  HiOutlineShieldExclamation as ShieldAlert,
} from 'vue-icons-plus/hi2'
import { useChatStore, type ExecutionMode } from '@/stores/chatStore'
import { useLanguageStore } from '@/stores/languageStore'

defineProps<{
  canSend: boolean
}>()

const emit = defineEmits<{
  (e: 'transcript', text: string): void
}>()

const chatStore = useChatStore()
const { language, languageCode } = useLanguageStore()

const showMeterPopover = ref(false)
const showModeMenu = ref(false)
const modeMenuRef = ref<HTMLElement | null>(null)
const isListening = ref(false)

const executionModes: Array<{
  id: ExecutionMode
  titleKey: string
  descKey: string
}> = [
  {
    id: 'review',
    titleKey: 'chat.execution_mode.review_title',
    descKey: 'chat.execution_mode.review_desc',
  },
  {
    id: 'auto',
    titleKey: 'chat.execution_mode.auto_title',
    descKey: 'chat.execution_mode.auto_desc',
  },
  {
    id: 'turbo',
    titleKey: 'chat.execution_mode.turbo_title',
    descKey: 'chat.execution_mode.turbo_desc',
  },
]

function selectMode(mode: ExecutionMode) {
  chatStore.setExecutionMode(mode)
  showModeMenu.value = false
}

function handleDocumentClick(e: MouseEvent) {
  if (showModeMenu.value && modeMenuRef.value && !modeMenuRef.value.contains(e.target as Node)) {
    showModeMenu.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleDocumentClick)
})

interface SpeechRecognitionLike {
  lang: string
  interimResults: boolean
  continuous: boolean
  onresult: ((ev: { results: ArrayLike<ArrayLike<{ transcript: string }>> }) => void) | null
  onerror: (() => void) | null
  onend: (() => void) | null
  start: () => void
  stop: () => void
}

let recognition: SpeechRecognitionLike | null = null

const RADIUS = 9
const CIRCUMFERENCE = 2 * Math.PI * RADIUS

const dashOffset = computed(() => {
  const pct = Math.min(100, Math.max(0, chatStore.sessionMetrics.contextPercent))
  return CIRCUMFERENCE * (1 - pct / 100)
})

function toggleMic() {
  if (isListening.value && recognition) {
    recognition.stop()
    isListening.value = false
    return
  }

  const win = window as unknown as {
    SpeechRecognition?: new () => SpeechRecognitionLike
    webkitSpeechRecognition?: new () => SpeechRecognitionLike
  }
  const Ctor = win.SpeechRecognition || win.webkitSpeechRecognition
  if (!Ctor) return

  recognition = new Ctor()
  recognition.lang = languageCode || 'en-US'
  recognition.interimResults = false
  recognition.continuous = false
  recognition.onresult = (ev) => {
    const first = ev.results?.[0]?.[0]?.transcript
    if (first) {
      emit('transcript', first)
    }
  }
  recognition.onerror = () => {
    isListening.value = false
  }
  recognition.onend = () => {
    isListening.value = false
  }
  isListening.value = true
  recognition.start()
}

onBeforeUnmount(() => {
  document.removeEventListener('click', handleDocumentClick)
  if (recognition) {
    try {
      recognition.stop()
    } catch {
      // ignore stop error
    }
    recognition = null
  }
})
</script>

<template>
  <div class="relative flex shrink-0 items-center gap-1">
    <!-- 0. Execution Security Mode Selector -->
    <div ref="modeMenuRef" class="relative">
      <button
        type="button"
        :title="language('chat.execution_mode.label')"
        :aria-label="language('chat.execution_mode.label')"
        class="flex h-8 items-center gap-1 rounded-full border border-slate-200/80 bg-white/80 px-2.5 text-[11px] font-semibold text-slate-600 transition hover:border-slate-300 hover:text-slate-900 dark:border-slate-700/80 dark:bg-slate-800/80 dark:text-slate-300 dark:hover:border-slate-600 dark:hover:text-white"
        @click.stop="showModeMenu = !showModeMenu"
      >
        <Lock v-if="chatStore.executionMode === 'review'" class="size-3.5 text-amber-500" />
        <ShieldAlert
          v-else-if="chatStore.executionMode === 'turbo'"
          class="size-3.5 text-rose-500"
        />
        <Shield v-else class="size-3.5 text-[#1d63dc] dark:text-sky-400" />
        <span class="hidden sm:inline">
          {{
            chatStore.executionMode === 'review'
              ? language('chat.execution_mode.review_title')
              : chatStore.executionMode === 'turbo'
                ? language('chat.execution_mode.turbo_title')
                : language('chat.execution_mode.auto_title')
          }}
        </span>
        <ChevronDown class="size-3 opacity-60" />
      </button>

      <div
        v-if="showModeMenu"
        class="absolute end-0 bottom-full z-50 mb-2 w-72 rounded-2xl border border-slate-200 bg-white p-1.5 text-xs shadow-xl dark:border-slate-700 dark:bg-slate-900"
      >
        <button
          v-for="item in executionModes"
          :key="item.id"
          type="button"
          class="flex w-full items-start gap-2.5 rounded-xl px-2.5 py-2 text-start transition hover:bg-slate-100 dark:hover:bg-slate-800"
          @click="selectMode(item.id)"
        >
          <Lock v-if="item.id === 'review'" class="mt-0.5 size-4 shrink-0 text-amber-500" />
          <ShieldAlert
            v-else-if="item.id === 'turbo'"
            class="mt-0.5 size-4 shrink-0 text-rose-500"
          />
          <Shield v-else class="mt-0.5 size-4 shrink-0 text-[#1d63dc] dark:text-sky-400" />
          <div class="min-w-0 flex-1">
            <div class="font-bold text-slate-800 dark:text-slate-100">
              {{ language(item.titleKey) }}
            </div>
            <div class="mt-0.5 text-[11px] leading-snug text-slate-500 dark:text-slate-400">
              {{ language(item.descKey) }}
            </div>
          </div>
          <Check
            v-if="chatStore.executionMode === item.id"
            class="mt-0.5 size-4 shrink-0 text-[#1d63dc] dark:text-sky-400"
          />
        </button>
      </div>
    </div>

    <!-- 1. Circular Session Telemetry Meter (hidden until session has messages) -->
    <div
      v-if="chatStore.hasActiveMessages"
      class="relative"
      @mouseenter="showMeterPopover = true"
      @mouseleave="showMeterPopover = false"
    >
      <button
        type="button"
        :aria-label="language('chat.meter.title')"
        :title="language('chat.meter.title')"
        class="flex size-8 items-center justify-center rounded-full text-slate-500 transition hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-700/70"
        @click="showMeterPopover = !showMeterPopover"
      >
        <svg class="size-5 -rotate-90" viewBox="0 0 24 24" fill="none">
          <circle
            cx="12"
            cy="12"
            :r="RADIUS"
            stroke="currentColor"
            stroke-width="2.2"
            class="opacity-25"
          />
          <circle
            cx="12"
            cy="12"
            :r="RADIUS"
            stroke="currentColor"
            stroke-width="2.2"
            stroke-linecap="round"
            :stroke-dasharray="CIRCUMFERENCE"
            :stroke-dashoffset="dashOffset"
            class="text-[#1d63dc] transition-all duration-300 dark:text-sky-400"
          />
        </svg>
      </button>

      <!-- Telemetry Popover -->
      <div
        v-if="showMeterPopover"
        class="absolute end-0 bottom-full z-50 mb-2 w-72 rounded-2xl border border-slate-200 bg-white p-4 text-xs shadow-xl dark:border-slate-700 dark:bg-slate-900"
      >
        <p class="mb-2 text-[11px] font-bold tracking-wide text-slate-500 uppercase dark:text-slate-400">
          {{ language('chat.meter.title') }}
        </p>
        <div class="space-y-1.5 text-[11px]">
          <div class="flex items-center justify-between gap-2">
            <span class="text-slate-500 dark:text-slate-400">{{ language('chat.meter.context_window') }}</span>
            <span class="font-mono font-semibold text-slate-800 dark:text-slate-100">
              {{ chatStore.sessionMetrics.totalTokens.toLocaleString() }} ({{ chatStore.sessionMetrics.contextPercent }}%)
            </span>
          </div>
          <div class="flex items-center justify-between gap-2">
            <span class="text-slate-500 dark:text-slate-400">{{ language('chat.meter.thinking_size') }}</span>
            <span class="font-mono font-semibold text-slate-800 dark:text-slate-100">
              {{ chatStore.sessionMetrics.thinkingChars.toLocaleString() }} ch
            </span>
          </div>
          <div class="flex items-center justify-between gap-2">
            <span class="text-slate-500 dark:text-slate-400">{{ language('chat.meter.reasoning_size') }}</span>
            <span class="font-mono font-semibold text-slate-800 dark:text-slate-100">
              {{ chatStore.sessionMetrics.reasoningChars.toLocaleString() }} ch
            </span>
          </div>
          <div class="flex items-center justify-between gap-2">
            <span class="text-slate-500 dark:text-slate-400">{{ language('chat.meter.tool_calls') }}</span>
            <span class="font-mono font-semibold text-slate-800 dark:text-slate-100">
              {{ chatStore.sessionMetrics.toolCallsCount }}
            </span>
          </div>
          <div class="flex items-center justify-between gap-2">
            <span class="text-slate-500 dark:text-slate-400">{{ language('chat.meter.cache_hit') }}</span>
            <span class="font-mono font-semibold text-slate-800 dark:text-slate-100">
              {{ chatStore.sessionMetrics.cachedTokens.toLocaleString() }}
            </span>
          </div>
          <div class="border-t border-slate-100 pt-2 dark:border-slate-800">
            <p class="mb-1 text-[10px] font-bold tracking-wide text-slate-500 uppercase dark:text-slate-400">
              {{ language('chat.meter.models') }}
            </p>
            <div v-if="chatStore.sessionMetrics.modelUsages.length" class="space-y-1">
              <div
                v-for="u in chatStore.sessionMetrics.modelUsages"
                :key="u.key"
                class="flex items-center justify-between gap-2"
              >
                <span
                  :title="`${u.providerLabel} · ${u.model}`"
                  class="min-w-0 truncate font-mono text-[11px] font-semibold text-slate-800 dark:text-slate-100"
                >
                  {{ u.providerLabel }} · {{ u.model }}
                </span>
                <span class="shrink-0 rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] font-bold text-slate-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200">
                  {{ u.calls }}×
                </span>
              </div>
            </div>
            <p v-else class="font-mono text-[11px] text-slate-400">-</p>
          </div>
        </div>
      </div>
    </div>

    <!-- 2. Mic Dictation Button -->
    <button
      type="button"
      :aria-label="language('chat.mic.label')"
      :title="language('chat.mic.label')"
      class="flex size-8 items-center justify-center rounded-full transition"
      :class="
        isListening
          ? 'bg-red-100 text-red-600 dark:bg-red-950/50 dark:text-red-400'
          : 'text-slate-500 hover:bg-slate-200/70 hover:text-slate-800 dark:text-slate-400 dark:hover:bg-slate-700/70 dark:hover:text-slate-100'
      "
      @click="toggleMic"
    >
      <Mic class="size-4" />
    </button>

    <!-- 3. Submit Button -->
    <button
      type="submit"
      :title="language('chat.aria.send')"
      :aria-label="language('chat.aria.send')"
      :disabled="!canSend"
      class="flex size-9 shrink-0 items-center justify-center rounded-full bg-[#1d63dc] text-white transition hover:bg-[#1552bc] disabled:opacity-45"
    >
      <ArrowUp class="size-4" />
    </button>
  </div>
</template>
