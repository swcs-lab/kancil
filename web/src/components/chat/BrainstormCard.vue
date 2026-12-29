<script setup lang="ts">
import { reactive, ref } from 'vue'
import { HiOutlineCheckCircle as CheckCircle, HiOutlineSparkles as Sparkles } from 'vue-icons-plus/hi2'
import { useLanguageStore } from '@/stores/languageStore'

export interface BrainstormOption {
  label: string
  recommended?: boolean
  pros?: string
  cons?: string
}

export interface BrainstormQuestion {
  id: string
  question: string
  options: BrainstormOption[]
}

export interface BrainstormPayload {
  summary?: string
  questions: BrainstormQuestion[]
}

const props = defineProps<{
  payload: BrainstormPayload
}>()

const emit = defineEmits<{
  (e: 'submit', answersText: string, asPlan: boolean): void
}>()

const { language } = useLanguageStore()

const selectedOptions = reactive<Record<string, string>>({})
const customInputs = reactive<Record<string, string>>({})
const submitted = ref(false)

function selectOption(qId: string, label: string) {
  selectedOptions[qId] = label
  customInputs[qId] = ''
}

function handleCustomInput(qId: string) {
  if (customInputs[qId]?.trim()) {
    selectedOptions[qId] = '__custom__'
  }
}

function submitAnswers(asPlan: boolean) {
  const lines: string[] = []
  for (const q of props.payload.questions) {
    const custom = customInputs[q.id]?.trim()
    const chosen = selectedOptions[q.id] === '__custom__' ? custom : selectedOptions[q.id] || custom
    if (chosen) {
      lines.push(`- **${q.question}**: ${chosen}`)
    }
  }
  if (!lines.length) return
  submitted.value = true
  const prefix = asPlan
    ? `/plan\n${language('chat.brainstorm.plan_from_answers')}\n`
    : `${language('chat.brainstorm.answers_header')}\n`
  emit('submit', `${prefix}${lines.join('\n')}`, asPlan)
}
</script>

<template>
  <div class="mt-2 space-y-4 rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-4 dark:border-slate-800 dark:bg-slate-900/75">
    <p v-if="payload.summary" class="text-xs leading-relaxed text-slate-600 dark:text-slate-300">
      {{ payload.summary }}
    </p>

    <div
      v-for="(q, qIdx) in payload.questions"
      :key="q.id || qIdx"
      class="space-y-2 rounded-xl border border-slate-200/80 bg-white p-3.5 dark:border-slate-800 dark:bg-slate-950"
    >
      <p class="text-xs font-bold text-slate-800 dark:text-slate-100">
        {{ qIdx + 1 }}. {{ q.question }}
      </p>

      <div class="space-y-1.5">
        <button
          v-for="(opt, oIdx) in q.options.slice(0, 5)"
          :key="oIdx"
          type="button"
          :disabled="submitted"
          class="flex w-full flex-col gap-1 rounded-xl border px-3 py-2 text-start text-xs transition"
          :class="
            selectedOptions[q.id] === opt.label
              ? 'border-[#1d63dc] bg-sky-50/70 dark:border-sky-400 dark:bg-slate-800/90'
              : 'border-slate-200 hover:border-slate-300 dark:border-slate-800 dark:hover:border-slate-700'
          "
          @click="selectOption(q.id, opt.label)"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="font-semibold text-slate-800 dark:text-slate-100">
              {{ opt.label }}
            </span>
            <span
              v-if="opt.recommended"
              class="inline-flex items-center gap-1 rounded-full border border-slate-200 bg-slate-100 px-2 py-0.5 text-[10px] font-bold text-slate-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
            >
              <CheckCircle class="size-3 text-[#1d63dc] dark:text-sky-400" />
              <span>{{ language('chat.brainstorm.recommended') }}</span>
            </span>
          </div>
          <div class="grid grid-cols-1 gap-1 text-[11px] sm:grid-cols-2">
            <p v-if="opt.pros" class="text-emerald-700 dark:text-emerald-400">
              <span class="font-bold">+</span> {{ opt.pros }}
            </p>
            <p v-if="opt.cons" class="text-rose-700 dark:text-rose-400">
              <span class="font-bold">-</span> {{ opt.cons }}
            </p>
          </div>
        </button>
      </div>

      <div class="pt-1">
        <input
          v-model="customInputs[q.id]"
          type="text"
          :disabled="submitted"
          :placeholder="language('chat.brainstorm.custom_placeholder')"
          class="w-full rounded-xl border border-slate-200 bg-[#f8fafc] px-3 py-2 text-xs text-slate-800 outline-none focus:border-[#1d63dc] dark:border-slate-800 dark:bg-slate-900 dark:text-slate-100"
          @input="handleCustomInput(q.id)"
        />
      </div>
    </div>

    <div v-if="!submitted" class="flex flex-wrap items-center justify-end gap-2">
      <button
        type="button"
        class="rounded-xl border border-slate-300 bg-white px-3.5 py-1.5 text-xs font-semibold text-slate-700 transition hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
        @click="submitAnswers(false)"
      >
        {{ language('chat.brainstorm.send_answers') }}
      </button>
      <button
        type="button"
        class="inline-flex items-center gap-1.5 rounded-xl bg-[#1d63dc] px-3.5 py-1.5 text-xs font-bold text-white transition hover:bg-[#1552bc]"
        @click="submitAnswers(true)"
      >
        <Sparkles class="size-3.5" />
        <span>{{ language('chat.brainstorm.turn_into_plan') }}</span>
      </button>
    </div>
  </div>
</template>
