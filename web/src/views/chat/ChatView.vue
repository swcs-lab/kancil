<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import {
  HiOutlineArrowUp as ArrowUp,
  HiOutlineCircleStack as Database,
  HiOutlineCommandLine as Terminal,
  HiOutlineDocumentDuplicate as Copy,
  HiOutlineGlobeAlt as Globe,
  HiOutlinePlus as Plus,
} from 'vue-icons-plus/hi2'
import { RiBrainLine as Brain, RiRobot2Line as Bot } from 'vue-icons-plus/ri'
import AgentTraceBlock from '@/components/chat/AgentTraceBlock.vue'
import ChatResultListBlock from '@/components/chat/ChatResultListBlock.vue'
import WorkspaceLayout from '@/components/layout/WorkspaceLayout.vue'
import { useChatStore } from '@/stores/chatStore'
import { useLanguageStore } from '@/stores/languageStore'

const chatStore = useChatStore()
const { language } = useLanguageStore()

const promptInput = ref('')
const chatScrollRef = ref<HTMLDivElement | null>(null)
const isAutoScrollEnabled = ref(true)
const copiedMessageId = ref<string | null>(null)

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

async function copyText(id: string, text: string) {
  try {
    await navigator.clipboard.writeText(text)
    copiedMessageId.value = id
    setTimeout(() => {
      copiedMessageId.value = null
    }, 1800)
  } catch {
    // ignore clipboard errors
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
  <WorkspaceLayout :top-title="chatStore.activeSession?.title">
    <!-- STATE 1: Clean Initial Empty Screen -->
    <main
      v-if="!chatStore.hasActiveMessages"
      class="flex flex-1 flex-col items-center justify-center px-4 py-8"
    >
      <div class="w-full max-w-2xl">
        <div class="mb-6 text-center">
          <h1 class="text-2xl font-extrabold tracking-tight text-slate-800 sm:text-3xl dark:text-slate-100">
            {{ language('chat.welcome.title') }}
          </h1>
        </div>

        <form
          class="flex items-center gap-2 rounded-full border border-slate-300/80 bg-[#f8fafc] p-2 shadow-sm transition focus-within:border-[#1d63dc] focus-within:bg-white focus-within:ring-2 focus-within:ring-[#1d63dc]/15 dark:border-slate-700/80 dark:bg-slate-800/90 dark:focus-within:border-sky-500/70 dark:focus-within:bg-slate-800 dark:focus-within:ring-sky-500/20"
          @submit.prevent="submitPrompt()"
        >
          <button
            type="button"
            :aria-label="language('chat.aria.add_attachment')"
            class="flex size-9 shrink-0 items-center justify-center rounded-full text-slate-500 transition hover:bg-slate-200/70 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-700/70 dark:hover:text-slate-100"
          >
            <Plus class="size-4" />
          </button>

          <input
            v-model="promptInput"
            type="text"
            :placeholder="language('chat.composer.placeholder')"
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
            <span>{{ language('chat.composer.deep_think') }}</span>
          </button>

          <button
            type="submit"
            :aria-label="language('chat.aria.send')"
            :disabled="!promptInput.trim()"
            class="flex size-9 shrink-0 items-center justify-center rounded-full bg-[#1d63dc] text-white transition hover:bg-[#1552bc] disabled:opacity-45"
          >
            <ArrowUp class="size-4" />
          </button>
        </form>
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
            <div
              v-if="msg.role === 'user'"
              class="max-w-[85%] rounded-2xl bg-[#1d63dc] px-4 py-3 text-sm leading-relaxed text-white shadow-xs sm:max-w-[75%]"
            >
              {{ msg.text }}
            </div>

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
                  <span>
                    {{ copiedMessageId === msg.id ? language('common.status.copied') : language('common.action.copy') }}
                  </span>
                </button>
              </div>
            </div>
          </div>

          <div v-if="chatStore.isResponding" class="text-xs font-semibold text-slate-500 dark:text-slate-400">
            {{ language('chat.status.responding') }}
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
            :aria-label="language('chat.aria.add_attachment')"
            class="flex size-9 shrink-0 items-center justify-center rounded-full text-slate-500 transition hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-700/70 dark:hover:text-slate-100"
          >
            <Plus class="size-4" />
          </button>

          <input
            v-model="promptInput"
            type="text"
            :placeholder="language('chat.composer.followup_placeholder')"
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
            <span>{{ language('chat.composer.deep_think') }}</span>
          </button>

          <button
            type="submit"
            :aria-label="language('chat.aria.send')"
            :disabled="!promptInput.trim()"
            class="flex size-9 shrink-0 items-center justify-center rounded-full bg-[#1d63dc] text-white transition hover:bg-[#1552bc] disabled:opacity-45"
          >
            <ArrowUp class="size-4" />
          </button>
        </form>
        <p class="mt-2 text-center text-[11px] text-slate-400 dark:text-slate-500">
          {{ language('chat.composer.disclaimer') }}
        </p>
      </div>
    </template>
  </WorkspaceLayout>
</template>
