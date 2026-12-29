<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { HiOutlineArrowUp as ArrowUp, HiOutlineMicrophone as Mic } from 'vue-icons-plus/hi2'
import { useChatStore } from '@/stores/chatStore'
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
const isListening = ref(false)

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
  const pct = Math.max(8, chatStore.sessionMetrics.contextPercent)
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
    <!-- 1. Circular Session Telemetry Meter -->
    <div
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
        class="absolute end-0 bottom-full z-50 mb-2 w-64 rounded-2xl border border-slate-200 bg-white p-3.5 text-xs shadow-xl dark:border-slate-700 dark:bg-slate-900"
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
          <div class="flex items-start justify-between gap-2 border-t border-slate-100 pt-1.5 dark:border-slate-800">
            <span class="shrink-0 text-slate-500 dark:text-slate-400">{{ language('chat.meter.models') }}</span>
            <span class="truncate text-end font-mono font-semibold text-slate-800 dark:text-slate-100">
              {{ chatStore.sessionMetrics.models.join(', ') || '-' }}
            </span>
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
      :aria-label="language('chat.aria.send')"
      :disabled="!canSend"
      class="flex size-9 shrink-0 items-center justify-center rounded-full bg-[#1d63dc] text-white transition hover:bg-[#1552bc] disabled:opacity-45"
    >
      <ArrowUp class="size-4" />
    </button>
  </div>
</template>
