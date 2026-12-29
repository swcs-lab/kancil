<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  HiOutlineCheck as Check,
  HiOutlineCircleStack as Database,
  HiOutlineCommandLine as Terminal,
  HiOutlineDocumentDuplicate as Copy,
  HiOutlineGlobeAlt as Globe,
  HiOutlinePlay as Play,
  HiOutlinePlus as Plus,
  HiOutlineSparkles as Sparkles,
  HiOutlineXMark as X,
} from 'vue-icons-plus/hi2'
import { RiRobot2Line as Bot } from 'vue-icons-plus/ri'
import AgentTraceBlock from '@/components/chat/AgentTraceBlock.vue'
import BrainstormCard, { type BrainstormPayload } from '@/components/chat/BrainstormCard.vue'
import ChatMarkdownRenderer from '@/components/chat/ChatMarkdownRenderer.vue'
import ChatResultListBlock from '@/components/chat/ChatResultListBlock.vue'
import ComposerControls from '@/components/chat/ComposerControls.vue'
import SkeletonShimmer from '@/components/common/SkeletonShimmer.vue'
import WorkspaceLayout from '@/components/layout/WorkspaceLayout.vue'
import { formatTraceDuration, useChatStore } from '@/stores/chatStore'
import { useLanguageStore } from '@/stores/languageStore'
import { useSetupStore } from '@/stores/setupStore'
import { getMaterialFileIconUrl } from '@/utils/materialIcons'

const chatStore = useChatStore()
const setupStore = useSetupStore()
const { language } = useLanguageStore()

const SLASH_COMMANDS = [
  { id: 'plan', label: '/plan', descKey: 'chat.commands.plan_desc' },
  { id: 'review', label: '/review', descKey: 'chat.commands.review_desc' },
  { id: 'brainstorm', label: '/brainstorm', descKey: 'chat.commands.brainstorm_desc' },
]

const promptInput = ref('')
const composerRef = ref<HTMLTextAreaElement | null>(null)
const chatScrollRef = ref<HTMLDivElement | null>(null)
const isAutoScrollEnabled = ref(true)
const copiedMessageId = ref<string | null>(null)
const activeCommandChip = ref<'plan' | 'review' | 'brainstorm' | null>(null)
const attachedSkillChips = ref<Array<{ slug: string; name: string }>>([])

const slashMatches = computed(() => {
  const val = promptInput.value.trimStart()
  if (!val.startsWith('/') || val.includes(' ')) return []
  const q = val.slice(1).toLowerCase()
  return SLASH_COMMANDS.filter((c) => c.id.includes(q))
})

const skillTokenMatch = computed(() => {
  const match = promptInput.value.match(/(?:^|\s):([a-zA-Z0-9._/-]*)$/)
  return match ? match[1] ?? '' : null
})

const skillMatches = computed(() => {
  if (skillTokenMatch.value === null) return []
  const raw = skillTokenMatch.value.toLowerCase()
  const q = 'skill/'.startsWith(raw) ? '' : raw.replace(/^skill\//i, '')
  const items =
    setupStore.installedSkills.length > 0
      ? setupStore.installedSkills
      : (setupStore.status?.imported_items ?? [])
  return items
    .filter((i) => i.kind === 'skill' && i.enabled !== false && Boolean(i.slug || i.name))
    .filter(
      (i) =>
        !q ||
        (i.slug ?? '').toLowerCase().includes(q) ||
        i.name.toLowerCase().includes(q),
    )
})

function applySlashCommand(cmdId: 'plan' | 'review' | 'brainstorm') {
  activeCommandChip.value = cmdId
  promptInput.value = ''
  void nextTick(() => {
    resizeComposer()
    composerRef.value?.focus()
  })
}

function applySkillMention(slug: string, name: string) {
  if (!attachedSkillChips.value.some((s) => s.slug === slug)) {
    attachedSkillChips.value.push({ slug, name })
  }
  promptInput.value = promptInput.value.replace(/(?:^|\s):([a-zA-Z0-9._/-]*)$/, '').trimEnd()
  if (promptInput.value && !promptInput.value.endsWith(' ')) {
    promptInput.value += ' '
  }
  void nextTick(() => {
    resizeComposer()
    composerRef.value?.focus()
  })
}

function extractBrainstorm(text: string): {
  cleanText: string
  brainstorm: BrainstormPayload | null
} {
  const match = text.match(/```kancil-brainstorm\s*([\s\S]*?)```/)
  if (!match) {
    return { cleanText: text, brainstorm: null }
  }
  const cleanText = text.replace(match[0], '').trim()
  try {
    const parsed = JSON.parse(match[1] ?? '{}') as BrainstormPayload
    if (Array.isArray(parsed.questions) && parsed.questions.length > 0) {
      return { cleanText, brainstorm: parsed }
    }
  } catch {
    // ignore incomplete JSON while streaming
  }
  return { cleanText: text, brainstorm: null }
}

function focusRevisePrompt() {
  promptInput.value = '/plan Revise the plan above: '
  void nextTick(() => composerRef.value?.focus())
}

let isProgrammaticScroll = false
let scrollResizeObserver: ResizeObserver | null = null
let scrollObserveTimer: ReturnType<typeof setTimeout> | null = null

function stopScrollObserver() {
  if (scrollResizeObserver) {
    scrollResizeObserver.disconnect()
    scrollResizeObserver = null
  }
  if (scrollObserveTimer) {
    clearTimeout(scrollObserveTimer)
    scrollObserveTimer = null
  }
}

async function scrollToBottom(force = false) {
  if (force) {
    isAutoScrollEnabled.value = true
  }
  await nextTick()
  const applyScroll = () => {
    const el = chatScrollRef.value
    if (!el || (!force && !isAutoScrollEnabled.value)) return
    isProgrammaticScroll = true
    el.scrollTop = el.scrollHeight
    requestAnimationFrame(() => {
      isProgrammaticScroll = false
    })
  }
  applyScroll()
  requestAnimationFrame(() => {
    applyScroll()
    setTimeout(applyScroll, 60)
  })
  if (force) {
    stopScrollObserver()
    const el = chatScrollRef.value
    const contentEl = el?.firstElementChild
    if (el && contentEl && typeof ResizeObserver !== 'undefined') {
      scrollResizeObserver = new ResizeObserver(() => {
        if (isAutoScrollEnabled.value) {
          applyScroll()
        }
      })
      scrollResizeObserver.observe(contentEl)
      scrollObserveTimer = setTimeout(stopScrollObserver, 450)
    }
  }
}

async function handleChatScroll() {
  if (isProgrammaticScroll) return
  stopScrollObserver()
  const el = chatScrollRef.value
  if (!el) return
  isAutoScrollEnabled.value = el.scrollHeight - el.scrollTop - el.clientHeight <= 24
  if (
    el.scrollTop <= 60 &&
    chatStore.activeSessionId &&
    chatStore.activeSession?.hasMore &&
    !chatStore.activeSession?.loadingMore
  ) {
    const prevHeight = el.scrollHeight
    const loaded = await chatStore.loadOlderMessages(chatStore.activeSessionId)
    if (loaded) {
      await nextTick()
      isProgrammaticScroll = true
      el.scrollTop = el.scrollHeight - prevHeight + el.scrollTop
      requestAnimationFrame(() => {
        isProgrammaticScroll = false
      })
    }
  }
}

watch(
  () => chatStore.activeSessionId,
  () => {
    void scrollToBottom(true)
  },
  { immediate: true },
)

watch(
  () => chatStore.isLoadingHistory,
  (loading) => {
    if (!loading && chatStore.hasActiveMessages) {
      void scrollToBottom(true)
    }
  },
)

watch(
  () => chatStore.hasActiveMessages,
  (has) => {
    if (has && !chatStore.isLoadingHistory) {
      void scrollToBottom(true)
    }
  },
  { immediate: true },
)

onMounted(() => {
  if (setupStore.installedSkills.length === 0) {
    void setupStore.loadInstalledSkills()
  }
  if (chatStore.hasActiveMessages && !chatStore.isLoadingHistory) {
    void scrollToBottom(true)
  }
})

onBeforeUnmount(() => {
  stopScrollObserver()
})

watch(
  () => chatStore.activeSession?.messages,
  () => {
    if (!isAutoScrollEnabled.value) return
    void scrollToBottom()
  },
  { deep: true },
)

watch(
  () => chatStore.pendingApproval,
  async (val) => {
    if (!val) return
    await nextTick()
    if (chatScrollRef.value) {
      chatScrollRef.value.scrollTop = chatScrollRef.value.scrollHeight
    }
  },
)

function resizeComposer() {
  const el = composerRef.value
  if (!el) return
  el.style.height = 'auto'
  el.style.height = `${Math.min(el.scrollHeight, 160)}px`
}

function handleComposerKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    submitPrompt()
  }
}

function appendTranscript(text: string) {
  promptInput.value = promptInput.value ? `${promptInput.value.trimEnd()} ${text}` : text
  nextTick(resizeComposer)
}

function formatTokPerSec(tokens: number, durationMs: number): string {
  if (!durationMs || durationMs <= 0 || !tokens || tokens <= 0) return '0.0'
  return (tokens / (durationMs / 1000)).toFixed(1)
}

function submitPrompt(customPrompt?: string) {
  let text = (customPrompt ?? promptInput.value).trim()
  if (!customPrompt) {
    const skillPrefix = attachedSkillChips.value.map((s) => `:skill/${s.slug}`).join(' ')
    const cmdPrefix = activeCommandChip.value ? `/${activeCommandChip.value}` : ''
    const parts = [cmdPrefix, skillPrefix, text].filter(Boolean)
    text = parts.join(' ').trim()
  }
  if (!text && chatStore.attachedSnippets.length === 0) return
  promptInput.value = ''
  if (!customPrompt) {
    activeCommandChip.value = null
    attachedSkillChips.value = []
  }
  nextTick(resizeComposer)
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
  <WorkspaceLayout>
    <!-- STATE 0: 1s Chat History Skeleton -->
    <div v-if="chatStore.isLoadingHistory" class="flex-1 overflow-y-auto px-4 py-6">
      <div class="mx-auto max-w-3xl space-y-6">
        <div class="flex justify-end">
          <SkeletonShimmer class-name="h-10 w-44 rounded-2xl" />
        </div>
        <div class="space-y-2.5">
          <SkeletonShimmer class-name="h-4 w-3/4 rounded-lg" />
          <SkeletonShimmer class-name="h-4 w-2/3 rounded-lg" />
          <SkeletonShimmer class-name="h-24 w-full rounded-xl" />
        </div>
        <div class="flex justify-end">
          <SkeletonShimmer class-name="h-10 w-56 rounded-2xl" />
        </div>
        <div class="space-y-2.5">
          <SkeletonShimmer class-name="h-4 w-5/6 rounded-lg" />
          <SkeletonShimmer class-name="h-4 w-1/2 rounded-lg" />
        </div>
      </div>
    </div>

    <!-- STATE 1: Clean Initial Empty Screen -->
    <main
      v-else-if="!chatStore.hasActiveMessages"
      class="flex flex-1 flex-col items-center justify-center px-4 py-8"
    >
      <div class="relative w-full max-w-2xl">
        <div class="mb-6 text-center">
          <h1 class="text-2xl font-extrabold tracking-tight text-slate-800 sm:text-3xl dark:text-slate-100">
            {{ language('chat.welcome.title') }}
          </h1>
        </div>

        <!-- Slash & :skill/ Autocomplete Popover -->
        <div
          v-if="slashMatches.length || skillMatches.length"
          class="mb-2 max-h-64 overflow-y-auto rounded-2xl border border-slate-200 bg-white p-1.5 shadow-lg dark:border-slate-700 dark:bg-slate-900"
        >
          <button
            v-for="cmd in slashMatches"
            :key="cmd.id"
            type="button"
            class="flex w-full items-center justify-between gap-3 rounded-xl px-3 py-2 text-start text-xs transition hover:bg-slate-100 dark:hover:bg-slate-800"
            @click="applySlashCommand(cmd.id as 'plan' | 'review' | 'brainstorm')"
          >
            <span class="font-mono font-bold text-[#1d63dc] dark:text-sky-400">{{ cmd.label }}</span>
            <span class="truncate text-slate-500 dark:text-slate-400">{{ language(cmd.descKey) }}</span>
          </button>
          <button
            v-for="sk in skillMatches"
            :key="sk.slug"
            type="button"
            class="flex w-full items-center justify-between gap-3 rounded-xl px-3 py-2 text-start text-xs transition hover:bg-slate-100 dark:hover:bg-slate-800"
            @click="applySkillMention(sk.slug ?? '', sk.name)"
          >
            <span class="font-mono font-bold text-[#1d63dc] dark:text-sky-400">:skill/{{ sk.slug }}</span>
            <span class="truncate text-slate-500 dark:text-slate-400">{{ sk.name }}</span>
          </button>
        </div>

        <form
          class="flex flex-col gap-1.5 rounded-[26px] border border-slate-300/80 bg-[#f8fafc] p-2 shadow-sm transition focus-within:border-[#1d63dc] focus-within:bg-white focus-within:ring-2 focus-within:ring-[#1d63dc]/15 dark:border-slate-700/80 dark:bg-slate-800/90 dark:focus-within:border-sky-500/70 dark:focus-within:bg-slate-800 dark:focus-within:ring-sky-500/20"
          @submit.prevent="submitPrompt()"
        >
          <div
            v-if="activeCommandChip || attachedSkillChips.length || chatStore.attachedSnippets.length"
            class="flex flex-wrap gap-1.5 px-2 pt-1"
          >
            <span
              v-if="activeCommandChip"
              class="inline-flex items-center gap-1.5 rounded-full border border-slate-200 bg-white px-2.5 py-1 font-mono text-[11px] font-bold text-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-sky-400"
            >
              <span>/{{ activeCommandChip }}</span>
              <button
                type="button"
                :title="language('common.action.close')"
                :aria-label="language('common.action.close')"
                class="text-slate-400 hover:text-slate-700 dark:hover:text-white"
                @click="activeCommandChip = null"
              >
                <X class="size-3" />
              </button>
            </span>
            <span
              v-for="sk in attachedSkillChips"
              :key="sk.slug"
              class="inline-flex items-center gap-1.5 rounded-full border border-slate-200 bg-white px-2.5 py-1 font-mono text-[11px] font-semibold text-emerald-700 dark:border-slate-700 dark:bg-slate-900 dark:text-emerald-400"
            >
              <span>:skill/{{ sk.slug }}</span>
              <button
                type="button"
                :title="language('common.action.close')"
                :aria-label="language('common.action.close')"
                class="text-slate-400 hover:text-slate-700 dark:hover:text-white"
                @click="attachedSkillChips = attachedSkillChips.filter((c) => c.slug !== sk.slug)"
              >
                <X class="size-3" />
              </button>
            </span>
            <span
              v-for="snip in chatStore.attachedSnippets"
              :key="snip.id"
              class="inline-flex items-center gap-1.5 rounded-full border border-slate-200 bg-white px-2.5 py-1 text-[11px] font-medium text-slate-700 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200"
            >
              <img :src="getMaterialFileIconUrl(snip.filePath)" alt="" class="size-3.5" />
              <span class="font-mono">{{ snip.fileName }} #L{{ snip.startLine }}-{{ snip.endLine }}</span>
              <button
                type="button"
                :title="language('common.action.close')"
                :aria-label="language('common.action.close')"
                class="text-slate-400 hover:text-slate-700 dark:hover:text-white"
                @click="chatStore.removeAttachedSnippet(snip.id)"
              >
                <X class="size-3" />
              </button>
            </span>
          </div>

          <div class="flex items-end gap-2">
          <button
            type="button"
            :title="language('chat.aria.add_attachment')"
            :aria-label="language('chat.aria.add_attachment')"
            class="flex size-9 shrink-0 items-center justify-center rounded-full text-slate-500 transition hover:bg-slate-200/70 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-700/70 dark:hover:text-slate-100"
          >
            <Plus class="size-4" />
          </button>

          <textarea
            ref="composerRef"
            v-model="promptInput"
            rows="1"
            :placeholder="language('chat.composer.placeholder')"
            class="max-h-40 min-h-[36px] min-w-0 flex-1 resize-none overflow-y-auto bg-transparent py-2 text-sm leading-5 text-slate-800 outline-none placeholder:text-slate-400 dark:text-slate-100 dark:placeholder:text-slate-400"
            @input="resizeComposer"
            @keydown="handleComposerKeydown"
          />

          <ComposerControls
            :can-send="Boolean(promptInput.trim() || chatStore.attachedSnippets.length)"
            @transcript="appendTranscript"
          />
          </div>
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
              class="flex max-w-[85%] flex-col items-end gap-1 sm:max-w-[75%]"
            >
              <div
                class="rounded-2xl bg-[#1d63dc] px-4 py-3 text-sm leading-relaxed text-white shadow-xs"
              >
                {{ msg.text }}
              </div>
              <button
                type="button"
                :title="copiedMessageId === msg.id ? language('common.status.copied') : language('common.action.copy')"
                :aria-label="language('common.action.copy')"
                class="inline-flex size-7 items-center justify-center rounded-lg text-slate-400 transition hover:bg-slate-200/60 hover:text-slate-800 dark:text-slate-500 dark:hover:bg-slate-800 dark:hover:text-slate-200"
                @click="copyText(msg.id, msg.text)"
              >
                <Check v-if="copiedMessageId === msg.id" class="size-3.5 text-emerald-500" />
                <Copy v-else class="size-3.5" />
              </button>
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
                    <ChatMarkdownRenderer v-if="blk.text" :content="blk.text" />
                  </div>
                </template>
              </template>
              <template v-else>
                <AgentTraceBlock v-if="msg.trace" :trace="msg.trace" />

                <h2 v-if="msg.heading" class="text-lg font-extrabold text-slate-800 dark:text-slate-100">
                  {{ msg.heading }}
                </h2>
                <ChatMarkdownRenderer
                  v-if="extractBrainstorm(msg.text).cleanText"
                  :content="extractBrainstorm(msg.text).cleanText"
                />
                <BrainstormCard
                  v-if="extractBrainstorm(msg.text).brainstorm"
                  :payload="extractBrainstorm(msg.text).brainstorm!"
                  @submit="(txt) => chatStore.sendMessage(txt)"
                />
                <div
                  v-if="msg.artifactKind === 'plan'"
                  class="mt-2 flex flex-wrap items-center gap-2"
                >
                  <button
                    type="button"
                    class="rounded-xl border border-slate-300 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 transition hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
                    @click="focusRevisePrompt"
                  >
                    {{ language('chat.plan.revise') }}
                  </button>
                  <button
                    type="button"
                    class="inline-flex items-center gap-1.5 rounded-xl bg-[#1d63dc] px-3.5 py-1.5 text-xs font-bold text-white transition hover:bg-[#1552bc]"
                    @click="chatStore.proceedPlan(msg.artifactId)"
                  >
                    <Play class="size-3.5" />
                    <span>{{ language('chat.plan.proceed') }}</span>
                  </button>
                </div>
                <div
                  v-else-if="msg.artifactKind === 'review'"
                  class="mt-2 flex flex-wrap items-center gap-2"
                >
                  <button
                    type="button"
                    class="inline-flex items-center gap-1.5 rounded-xl bg-[#1d63dc] px-3.5 py-1.5 text-xs font-bold text-white transition hover:bg-[#1552bc]"
                    @click="chatStore.sendMessage('/plan Create an implementation plan to address the findings from the review above.')"
                  >
                    <Sparkles class="size-3.5" />
                    <span>{{ language('chat.review.create_plan') }}</span>
                  </button>
                </div>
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

              <div class="flex flex-wrap items-center gap-2 pt-1">
                <button
                  type="button"
                  :title="copiedMessageId === msg.id ? language('common.status.copied') : language('common.action.copy')"
                  :aria-label="language('common.action.copy')"
                  class="inline-flex size-7 items-center justify-center rounded-lg text-slate-400 transition hover:bg-slate-200/60 hover:text-slate-800 dark:text-slate-500 dark:hover:bg-slate-800 dark:hover:text-slate-200"
                  @click="copyText(msg.id, `${msg.heading ? `${msg.heading}\n` : ''}${msg.text}`)"
                >
                  <Check v-if="copiedMessageId === msg.id" class="size-3.5 text-emerald-500" />
                  <Copy v-else class="size-3.5" />
                </button>
                <span
                  v-if="msg.traceMeta && msg.traceMeta.duration_ms > 0"
                  class="font-mono text-[11px] text-slate-400 dark:text-slate-500"
                >
                  {{
                    language('chat.response.stats', {
                      tps: formatTokPerSec(msg.traceMeta.completion_tokens, msg.traceMeta.duration_ms),
                      duration: formatTraceDuration(msg.traceMeta.duration_ms),
                    })
                  }}
                </span>
              </div>
            </div>
          </div>

          <div v-if="chatStore.isResponding" class="text-xs font-semibold text-slate-500 dark:text-slate-400">
            {{ language('chat.status.responding') }}
          </div>

          <!-- Inline Tool Approval Card (Review / Auto Destructive Guard) -->
          <div
            v-if="chatStore.pendingApproval"
            class="rounded-2xl border border-s-4 border-slate-300 border-s-[#1d63dc] bg-white px-5 py-4 text-xs shadow-xs dark:border-slate-700 dark:border-s-sky-400 dark:bg-slate-900"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="min-w-0 flex-1">
                <p class="font-bold text-slate-800 dark:text-slate-100">
                  {{ language('chat.approval.title', { tool: chatStore.pendingApproval.toolName }) }}
                </p>
                <p class="mt-0.5 text-[11px] text-slate-500 dark:text-slate-400">
                  {{ chatStore.pendingApproval.reason }}
                </p>
              </div>
              <div class="flex items-center gap-2">
                <button
                  type="button"
                  :disabled="chatStore.pendingApproval.resolving"
                  class="rounded-xl border border-slate-300 bg-white px-3 py-1.5 text-[11px] font-bold text-slate-700 transition hover:bg-slate-100 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
                  @click="chatStore.resolvePendingApproval(false)"
                >
                  {{ language('chat.approval.deny') }}
                </button>
                <button
                  type="button"
                  :disabled="chatStore.pendingApproval.resolving"
                  class="rounded-xl bg-[#1d63dc] px-3 py-1.5 text-[11px] font-bold text-white transition hover:bg-[#1552bc] disabled:opacity-50"
                  @click="chatStore.resolvePendingApproval(true)"
                >
                  {{ language('chat.approval.approve') }}
                </button>
              </div>
            </div>
            <pre
              v-if="chatStore.pendingApproval.toolInput"
              class="mt-2 max-h-28 overflow-auto rounded-lg bg-slate-900 p-2 font-mono text-[11px] text-slate-200"
            >{{ chatStore.pendingApproval.toolInput }}</pre>
          </div>
        </div>
      </div>

      <!-- Bottom Sticky Composer -->
      <div class="shrink-0 border-t border-slate-200/90 bg-[#f1f5f9] px-4 pt-3 pb-4 dark:border-slate-800/80 dark:bg-[#0f172a]">
        <div
          v-if="slashMatches.length || skillMatches.length"
          class="mx-auto mb-2 max-h-64 max-w-3xl overflow-y-auto rounded-2xl border border-slate-200 bg-white p-1.5 shadow-lg dark:border-slate-700 dark:bg-slate-900"
        >
          <button
            v-for="cmd in slashMatches"
            :key="cmd.id"
            type="button"
            class="flex w-full items-center justify-between gap-3 rounded-xl px-3 py-2 text-start text-xs transition hover:bg-slate-100 dark:hover:bg-slate-800"
            @click="applySlashCommand(cmd.id as 'plan' | 'review' | 'brainstorm')"
          >
            <span class="font-mono font-bold text-[#1d63dc] dark:text-sky-400">{{ cmd.label }}</span>
            <span class="truncate text-slate-500 dark:text-slate-400">{{ language(cmd.descKey) }}</span>
          </button>
          <button
            v-for="sk in skillMatches"
            :key="sk.slug"
            type="button"
            class="flex w-full items-center justify-between gap-3 rounded-xl px-3 py-2 text-start text-xs transition hover:bg-slate-100 dark:hover:bg-slate-800"
            @click="applySkillMention(sk.slug ?? '', sk.name)"
          >
            <span class="font-mono font-bold text-[#1d63dc] dark:text-sky-400">:skill/{{ sk.slug }}</span>
            <span class="truncate text-slate-500 dark:text-slate-400">{{ sk.name }}</span>
          </button>
        </div>

        <form
          class="mx-auto flex max-w-3xl flex-col gap-1.5 rounded-[26px] border border-slate-300/80 bg-[#f8fafc] p-2 shadow-xs focus-within:border-[#1d63dc] focus-within:bg-white focus-within:ring-2 focus-within:ring-[#1d63dc]/15 dark:border-slate-700/80 dark:bg-slate-800/90 dark:focus-within:border-sky-500/70 dark:focus-within:bg-slate-800 dark:focus-within:ring-sky-500/20"
          @submit.prevent="submitPrompt()"
        >
          <div
            v-if="activeCommandChip || attachedSkillChips.length || chatStore.attachedSnippets.length"
            class="flex flex-wrap gap-1.5 px-2 pt-1"
          >
            <span
              v-if="activeCommandChip"
              class="inline-flex items-center gap-1.5 rounded-full border border-slate-200 bg-white px-2.5 py-1 font-mono text-[11px] font-bold text-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-sky-400"
            >
              <span>/{{ activeCommandChip }}</span>
              <button
                type="button"
                :title="language('common.action.close')"
                :aria-label="language('common.action.close')"
                class="text-slate-400 hover:text-slate-700 dark:hover:text-white"
                @click="activeCommandChip = null"
              >
                <X class="size-3" />
              </button>
            </span>
            <span
              v-for="sk in attachedSkillChips"
              :key="sk.slug"
              class="inline-flex items-center gap-1.5 rounded-full border border-slate-200 bg-white px-2.5 py-1 font-mono text-[11px] font-semibold text-emerald-700 dark:border-slate-700 dark:bg-slate-900 dark:text-emerald-400"
            >
              <span>:skill/{{ sk.slug }}</span>
              <button
                type="button"
                :title="language('common.action.close')"
                :aria-label="language('common.action.close')"
                class="text-slate-400 hover:text-slate-700 dark:hover:text-white"
                @click="attachedSkillChips = attachedSkillChips.filter((c) => c.slug !== sk.slug)"
              >
                <X class="size-3" />
              </button>
            </span>
            <span
              v-for="snip in chatStore.attachedSnippets"
              :key="snip.id"
              class="inline-flex items-center gap-1.5 rounded-full border border-slate-200 bg-white px-2.5 py-1 text-[11px] font-medium text-slate-700 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200"
            >
              <img :src="getMaterialFileIconUrl(snip.filePath)" alt="" class="size-3.5" />
              <span class="font-mono">{{ snip.fileName }} #L{{ snip.startLine }}-{{ snip.endLine }}</span>
              <button
                type="button"
                :title="language('common.action.close')"
                :aria-label="language('common.action.close')"
                class="text-slate-400 hover:text-slate-700 dark:hover:text-white"
                @click="chatStore.removeAttachedSnippet(snip.id)"
              >
                <X class="size-3" />
              </button>
            </span>
          </div>

          <div class="flex items-end gap-2">
          <button
            type="button"
            :title="language('chat.aria.add_attachment')"
            :aria-label="language('chat.aria.add_attachment')"
            class="flex size-9 shrink-0 items-center justify-center rounded-full text-slate-500 transition hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-700/70 dark:hover:text-slate-100"
          >
            <Plus class="size-4" />
          </button>

          <textarea
            ref="composerRef"
            v-model="promptInput"
            rows="1"
            :placeholder="language('chat.composer.followup_placeholder')"
            class="max-h-40 min-h-[36px] min-w-0 flex-1 resize-none overflow-y-auto bg-transparent py-2 text-sm leading-5 text-slate-800 outline-none placeholder:text-slate-400 dark:text-slate-100 dark:placeholder:text-slate-400"
            @input="resizeComposer"
            @keydown="handleComposerKeydown"
          />

          <ComposerControls
            :can-send="Boolean(promptInput.trim() || chatStore.attachedSnippets.length)"
            @transcript="appendTranscript"
          />
          </div>
        </form>
        <p class="mt-2 text-center text-[11px] text-slate-400 dark:text-slate-500">
          {{ language('chat.composer.disclaimer') }}
        </p>
      </div>
    </template>
  </WorkspaceLayout>
</template>
