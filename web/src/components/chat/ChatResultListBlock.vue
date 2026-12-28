<script setup lang="ts">
import {
  HiOutlineCircleStack as Database,
  HiOutlineCommandLine as Terminal,
  HiOutlineCpuChip as Cpu,
  HiOutlineGlobeAlt as Globe,
} from 'vue-icons-plus/hi2'
import { RiRobot2Line as Bot } from 'vue-icons-plus/ri'
import type { AgentTraceData } from '@/components/chat/AgentTraceBlock.vue'
import { useLanguageStore } from '@/stores/languageStore'

const { language } = useLanguageStore()

export interface AgentResultItem {
  id: string
  title: string
  category: string
  summary: string
  meta: string
  kind: 'tool' | 'sqlite' | 'web' | 'agent'
}

export type AssistantBlock =
  | {
      id: string
      type: 'trace'
      trace: AgentTraceData
    }
  | {
      id: string
      type: 'result_list'
      loading: boolean
      items: AgentResultItem[]
    }
  | {
      id: string
      type: 'text'
      heading?: string
      text: string
    }

const props = defineProps<{
  loading: boolean
  items: AgentResultItem[]
}>()

function getItemIcon(kind: AgentResultItem['kind']) {
  switch (kind) {
    case 'sqlite':
      return Database
    case 'web':
      return Globe
    case 'agent':
      return Bot
    case 'tool':
      return Terminal
    default:
      return Cpu
  }
}
</script>

<template>
  <div class="w-full">
    <!-- Skeleton State while loading tool/agent results -->
    <div
      v-if="props.loading"
      :aria-label="language('chat.results.loading')"
      class="grid grid-cols-1 gap-3 sm:grid-cols-2"
    >
      <div
        v-for="idx in 4"
        :key="idx"
        class="flex gap-3 rounded-2xl border border-slate-200 bg-[#f8fafc] p-2.5 dark:border-slate-800 dark:bg-slate-900"
      >
        <div class="h-16 w-22 shrink-0 animate-pulse rounded-xl bg-slate-200 dark:bg-slate-800" />
        <div class="min-w-0 flex-1 space-y-2 py-0.5">
          <div class="h-2.5 w-16 animate-pulse rounded bg-slate-200 dark:bg-slate-800" />
          <div class="h-3 w-full animate-pulse rounded bg-slate-200 dark:bg-slate-800" />
          <div class="h-3 w-3/4 animate-pulse rounded bg-slate-200 dark:bg-slate-800" />
          <div class="h-2 w-20 animate-pulse rounded bg-slate-200/70 dark:bg-slate-800/70" />
        </div>
      </div>
    </div>

    <!-- Loaded Result Cards -->
    <div v-else class="grid grid-cols-1 gap-3 sm:grid-cols-2">
      <div
        v-for="item in props.items"
        :key="item.id"
        class="group flex gap-3 rounded-2xl border border-slate-200 bg-[#f8fafc] p-2.5 transition hover:border-[#1d63dc]/40 dark:border-slate-800 dark:bg-slate-900 dark:hover:border-sky-500/40"
      >
        <div
          class="flex h-16 w-22 shrink-0 items-center justify-center rounded-xl bg-slate-200/70 text-[#1d63dc] transition group-hover:bg-sky-50 dark:bg-slate-800 dark:text-sky-400 dark:group-hover:bg-sky-950/60"
        >
          <component :is="getItemIcon(item.kind)" class="size-6" />
        </div>
        <div class="min-w-0 flex-1">
          <span class="text-[10px] font-bold tracking-wider text-[#1d63dc] uppercase dark:text-sky-400">
            {{ item.category }}
          </span>
          <h3
            class="mt-0.5 line-clamp-2 text-xs leading-snug font-bold text-slate-900 group-hover:text-[#1d63dc] dark:text-slate-100 dark:group-hover:text-sky-400"
          >
            {{ item.title }}
          </h3>
          <p class="mt-1 text-[10px] text-slate-400">{{ item.meta }}</p>
        </div>
      </div>
    </div>
  </div>
</template>
