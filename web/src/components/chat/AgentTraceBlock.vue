<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import {
  HiOutlineArrowPath as Loader2,
  HiOutlineChevronDown as ChevronDown,
  HiOutlineChevronRight as ChevronRight,
  HiOutlineCommandLine as Terminal,
  HiOutlineEye as Eye,
  HiOutlineGlobeAlt as Globe,
  HiOutlinePencilSquare as FilePenLine,
  HiOutlineSparkles as Sparkles,
} from 'vue-icons-plus/hi2'
import { RiBrainLine as Brain } from 'vue-icons-plus/ri'
import { useLanguageStore } from '@/stores/languageStore'
import { PROVIDERS } from '@/utils/providersCatalog'

const { language } = useLanguageStore()

export type AgentToolKind = 'web_search' | 'read' | 'write' | 'tool' | 'command'

export interface AgentToolCall {
  id: string
  name: string
  kind?: AgentToolKind
  label?: string
  status: 'running' | 'completed' | 'failed'
  input: string
  output?: string
  routerName?: string
  provider?: string
  model?: string
}

export type AgentTimelineItem =
  | {
      id: string
      type: 'thinking'
      label: string
      active?: boolean
      routerName?: string
      provider?: string
      model?: string
    }
  | {
      id: string
      type: 'reasoning'
      title?: string
      bullets: string[]
      active?: boolean
      routerName?: string
      provider?: string
      model?: string
    }
  | {
      id: string
      type: 'tool'
      tool: AgentToolCall
    }

export interface AgentTraceData {
  thinkingStatus: 'thinking' | 'completed'
  activeStatusLabel?: string
  reasoningSummary: string
  reasoningSteps: string[]
  toolCalls: AgentToolCall[]
  timeline?: AgentTimelineItem[]
  routerName?: string
  provider?: string
  model?: string
}

const props = defineProps<{
  trace: AgentTraceData
}>()

// Expanded while thinking so user can watch each step, then auto-collapse on completion
const expanded = ref(props.trace.thinkingStatus === 'thinking')
const openItemIds = ref<Record<string, boolean>>({})

watch(
  () => props.trace.thinkingStatus,
  (status) => {
    if (status === 'completed') {
      expanded.value = false
    } else if (status === 'thinking') {
      expanded.value = true
    }
  },
)

const timelineItems = computed<AgentTimelineItem[]>(() => {
  if (props.trace.timeline !== undefined) {
    return props.trace.timeline
  }
  const items: AgentTimelineItem[] = []
  if (props.trace.thinkingStatus === 'thinking') {
    items.push({
      id: 'fallback-thinking',
      type: 'thinking',
      label: 'Thinking...',
      active: true,
    })
  }
  if (props.trace.reasoningSteps.length) {
    items.push({
      id: 'fallback-reasoning-0',
      type: 'reasoning',
      title: 'Plan:',
      bullets: props.trace.reasoningSteps,
    })
  }
  for (const tool of props.trace.toolCalls) {
    items.push({
      id: `fallback-tool-${tool.id}`,
      type: 'tool',
      tool,
    })
  }
  return items
})

function toggleItem(id: string) {
  openItemIds.value[id] = !openItemIds.value[id]
}

function isReasoningActive(
  item: Extract<AgentTimelineItem, { type: 'reasoning' }>,
  idx: number,
): boolean {
  if (item.active !== undefined) return item.active
  return props.trace.thinkingStatus === 'thinking' && idx === timelineItems.value.length - 1
}

const dynamicStatusLabel = computed(() => {
  if (props.trace.thinkingStatus === 'completed') {
    return props.trace.reasoningSummary
  }
  for (let i = timelineItems.value.length - 1; i >= 0; i--) {
    const item = timelineItems.value[i]
    if (!item) continue
    if (item.type === 'tool' && item.tool.status === 'running') {
      switch (item.tool.kind) {
        case 'web_search':
          return 'Searching the web...'
        case 'read':
          return 'Reading context...'
        case 'write':
          return 'Writing output...'
        case 'command':
          return 'Running command...'
        default:
          return 'Executing tool...'
      }
    }
    if (item.type === 'reasoning' && isReasoningActive(item, i)) {
      return `${language('chat.trace.reasoning')}...`
    }
    if (item.type === 'thinking' && item.active) {
      return `${language('chat.trace.thinking')}...`
    }
  }
  if (timelineItems.value.length === 0) {
    return props.trace.activeStatusLabel || language('chat.status.responding')
  }
  return language('common.status.loading')
})

function getToolIcon(kind?: AgentToolKind) {
  switch (kind) {
    case 'web_search':
      return Globe
    case 'read':
      return Eye
    case 'write':
      return FilePenLine
    default:
      return Terminal
  }
}

function formatRouteAttribution(meta: {
  routerName?: string
  provider?: string
  model?: string
}): string {
  const router = (meta.routerName || props.trace.routerName || '').trim()
  const rawProv = (meta.provider || props.trace.provider || '').trim()
  const provLabel =
    PROVIDERS.find((p) => p.id === rawProv)?.label || rawProv
  const model = (meta.model || props.trace.model || '').trim()
  return [router, provLabel, model].filter(Boolean).join(' · ')
}

function getToolPrefix(kind?: AgentToolKind) {
  switch (kind) {
    case 'web_search':
      return language('chat.trace.prefix.web_search')
    case 'read':
      return language('chat.trace.prefix.read')
    case 'write':
      return language('chat.trace.prefix.write')
    case 'command':
      return language('chat.trace.prefix.run')
    default:
      return language('chat.trace.prefix.tool')
  }
}
</script>

<template>
  <div class="w-full text-xs">
    <!-- Top Collapsible Summary Header (expanded while thinking, auto-collapsed when done) -->
    <button
      type="button"
      :aria-expanded="expanded"
      class="inline-flex items-center gap-1.5 rounded-lg py-1 text-left font-semibold text-slate-500 transition hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100"
      @click="expanded = !expanded"
    >
      <Sparkles
        v-if="props.trace.thinkingStatus === 'thinking'"
        class="size-3.5 animate-pulse text-[#1d63dc]"
      />
      <span :class="props.trace.thinkingStatus === 'thinking' ? 'ai-text-shimmer' : ''">
        {{ dynamicStatusLabel }}
      </span>
      <ChevronDown v-if="expanded" class="size-3.5 text-slate-400" />
      <ChevronRight v-else class="size-3.5 text-slate-400" />
    </button>

    <!-- Chronological Timeline (all items default collapsed inside) -->
    <div
      v-if="expanded && timelineItems.length"
      class="mt-1.5 space-y-1.5 border-l border-slate-200/90 pl-3.5 dark:border-slate-800"
    >
      <template v-for="(item, idx) in timelineItems" :key="item.id">
        <!-- 1. Thinking Item -->
        <div v-if="item.type === 'thinking'" class="py-0.5">
          <button
            type="button"
            :aria-expanded="Boolean(openItemIds[item.id])"
            class="flex w-full items-center justify-between gap-2 rounded-lg px-1.5 py-1 text-left text-slate-600 transition hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70"
            @click="toggleItem(item.id)"
          >
            <span class="flex min-w-0 items-center gap-2 text-[11px] font-semibold">
              <Sparkles
                class="size-3.5 shrink-0"
                :class="item.active ? 'text-[#1d63dc]' : 'text-slate-400'"
              />
              <span :class="item.active ? 'ai-text-shimmer' : ''">{{ language('chat.trace.thinking') }}</span>
            </span>
            <span class="flex shrink-0 items-center gap-1.5">
              <span
                v-if="formatRouteAttribution(item)"
                :title="formatRouteAttribution(item)"
                class="max-w-[230px] truncate rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] font-normal text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
              >
                {{ formatRouteAttribution(item) }}
              </span>
              <ChevronDown
                v-if="openItemIds[item.id]"
                class="size-3.5 shrink-0 text-slate-400"
              />
              <ChevronRight v-else class="size-3.5 shrink-0 text-slate-400" />
            </span>
          </button>

          <div
            v-if="openItemIds[item.id]"
            class="mt-1 ml-5 rounded-lg border border-slate-200 bg-[#f8fafc] px-2.5 py-2 text-[11px] text-slate-600 dark:border-slate-800 dark:bg-slate-900/80 dark:text-slate-300"
          >
            {{ item.label }}
          </div>
        </div>

        <!-- 2. Reasoning Item -->
        <div v-else-if="item.type === 'reasoning'" class="py-0.5">
          <button
            type="button"
            :aria-expanded="Boolean(openItemIds[item.id])"
            class="flex w-full items-center justify-between gap-2 rounded-lg px-1.5 py-1 text-left text-slate-600 transition hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70"
            @click="toggleItem(item.id)"
          >
            <span class="flex min-w-0 items-center gap-2 text-[11px] font-semibold">
              <Brain
                class="size-3.5 shrink-0"
                :class="
                  isReasoningActive(item, idx) ? 'animate-pulse text-[#1d63dc]' : 'text-slate-400'
                "
              />
              <span :class="isReasoningActive(item, idx) ? 'ai-text-shimmer' : ''">{{ language('chat.trace.reasoning') }}</span>
            </span>
            <span class="flex shrink-0 items-center gap-1.5">
              <span
                v-if="formatRouteAttribution(item)"
                :title="formatRouteAttribution(item)"
                class="max-w-[230px] truncate rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] font-normal text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
              >
                {{ formatRouteAttribution(item) }}
              </span>
              <ChevronDown
                v-if="openItemIds[item.id]"
                class="size-3.5 shrink-0 text-slate-400"
              />
              <ChevronRight v-else class="size-3.5 shrink-0 text-slate-400" />
            </span>
          </button>

          <div
            v-if="openItemIds[item.id]"
            class="mt-1 ml-5 space-y-1 rounded-lg border border-slate-200 bg-[#f8fafc] px-3 py-2 text-[12px] leading-relaxed text-slate-700 dark:border-slate-800 dark:bg-slate-900/80 dark:text-slate-300"
          >
            <p v-if="item.title" class="font-bold text-slate-800 dark:text-slate-100">{{ item.title }}</p>
            <ul class="list-disc space-y-0.5 pl-4 text-slate-600 dark:text-slate-300">
              <li v-for="(bullet, bIdx) in item.bullets" :key="bIdx">{{ bullet }}</li>
            </ul>
          </div>
        </div>

        <!-- 3. Tool / Read / Write / Web Search Item -->
        <div v-else class="py-0.5">
          <button
            type="button"
            :aria-expanded="Boolean(openItemIds[item.id])"
            class="group flex w-full items-center justify-between gap-2 rounded-lg px-1.5 py-1 text-left transition hover:bg-slate-200/60 dark:hover:bg-slate-800/70"
            @click="toggleItem(item.id)"
          >
            <div class="flex min-w-0 items-center gap-2">
              <Loader2
                v-if="item.tool.status === 'running'"
                class="size-3.5 shrink-0 animate-spin text-[#1d63dc]"
              />
              <component
                :is="getToolIcon(item.tool.kind)"
                v-else
                class="size-3.5 shrink-0"
                :class="item.tool.status === 'failed' ? 'text-red-500' : 'text-slate-400 dark:text-slate-500'"
              />
              <span
                class="truncate text-[11px]"
                :class="
                  item.tool.status === 'running'
                    ? 'font-semibold'
                    : item.tool.status === 'failed'
                      ? 'text-red-600 dark:text-red-400'
                      : 'text-slate-600 dark:text-slate-300'
                "
              >
                <span
                  class="font-semibold"
                  :class="item.tool.status === 'running' ? 'ai-text-shimmer' : 'text-slate-500 dark:text-slate-400'"
                >
                  {{ getToolPrefix(item.tool.kind) }}
                </span>
                <span
                  class="ml-1.5 font-mono"
                  :class="item.tool.status === 'running' ? 'ai-text-shimmer' : ''"
                >
                  {{ item.tool.label || `${item.tool.name}(${item.tool.input})` }}
                </span>
              </span>
            </div>

            <span class="flex shrink-0 items-center gap-1.5">
              <span
                v-if="formatRouteAttribution(item.tool)"
                :title="formatRouteAttribution(item.tool)"
                class="max-w-[230px] truncate rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] font-normal text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
              >
                {{ formatRouteAttribution(item.tool) }}
              </span>
              <ChevronDown
                v-if="openItemIds[item.id]"
                class="size-3.5 shrink-0 text-slate-400"
              />
              <ChevronRight
                v-else
                class="size-3.5 shrink-0 text-slate-400 opacity-70 group-hover:opacity-100"
              />
            </span>
          </button>

          <div
            v-if="openItemIds[item.id]"
            class="mt-1 ml-5 rounded-lg border border-slate-200 bg-[#f8fafc] p-2 font-mono text-[11px] text-slate-600 dark:border-slate-800 dark:bg-slate-900/80 dark:text-slate-300"
          >
            <p class="break-all">
              <span class="font-bold text-slate-500 dark:text-slate-400">{{ language('chat.trace.input') }}</span> {{ item.tool.input }}
            </p>
            <p v-if="item.tool.output" class="mt-1 break-all text-emerald-700 dark:text-emerald-400">
              <span class="font-bold text-slate-500 dark:text-slate-400">{{ language('chat.trace.output') }}</span> {{ item.tool.output }}
            </p>
          </div>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.ai-text-shimmer {
  background: linear-gradient(
    90deg,
    #1d63dc 0%,
    #1d63dc 35%,
    #93c5fd 50%,
    #1d63dc 65%,
    #1d63dc 100%
  );
  background-size: 200% 100%;
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
  animation: ai-shimmer-sweep 1.3s linear infinite;
}

@keyframes ai-shimmer-sweep {
  0% {
    background-position: 200% 0;
  }
  100% {
    background-position: -200% 0;
  }
}
</style>
