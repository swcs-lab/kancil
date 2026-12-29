<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import DOMPurify from 'dompurify'
import { marked } from 'marked'
import mermaid from 'mermaid'
import {
  HiOutlineArrowPath as Loader2,
  HiOutlineCodeBracket as Code2,
  HiOutlineEye as Eye,
} from 'vue-icons-plus/hi2'
import CodeEditorTab from '@/components/workspace/CodeEditorTab.vue'
import { workspaceService } from '@/services/workspace.service'
import { useLanguageStore } from '@/stores/languageStore'
import { useThemeStore } from '@/stores/themeStore'
import { useToastStore } from '@/stores/toastStore'
import { enhanceMarkdownPreBlocks } from '@/utils/highlightCode'

const props = defineProps<{
  tabId: string
  rootPath: string
  filePath: string
}>()

const { language } = useLanguageStore()
const { showToast } = useToastStore()
const themeStore = useThemeStore()

const fullPath = computed(() => {
  const r = props.rootPath.replace(/\/+$/, '')
  const f = props.filePath.replace(/^\/+/, '')
  return r ? `${r}/${f}` : props.filePath
})

async function copyFullPath() {
  try {
    await navigator.clipboard.writeText(fullPath.value)
    showToast(language('common.status.copied_path'), fullPath.value)
  } catch {
    // ignore clipboard error
  }
}

const mode = ref<'preview' | 'source'>('preview')
const loading = ref(true)
const error = ref('')
const renderedHtml = ref('')
const previewRef = ref<HTMLElement | null>(null)

async function renderMarkdownAndMermaid() {
  loading.value = true
  error.value = ''
  try {
    const file = await workspaceService.readFile(props.rootPath, props.filePath)
    const rawHtml = await marked.parse(file.content || '', {
      gfm: true,
      breaks: true,
    })
    renderedHtml.value = DOMPurify.sanitize(rawHtml)
    loading.value = false
    await nextTick()
    await renderMermaidBlocks()
    enhanceMarkdownPreBlocks(previewRef.value, language('common.action.copy'))
  } catch (err) {
    error.value = err instanceof Error ? err.message : language('common.status.error')
    loading.value = false
  }
}

async function renderMermaidBlocks() {
  if (!previewRef.value || mode.value !== 'preview') return
  mermaid.initialize({
    startOnLoad: false,
    theme: themeStore.isDark ? 'dark' : 'default',
    securityLevel: 'strict',
  })

  const blocks = previewRef.value.querySelectorAll('pre > code.language-mermaid')
  let idx = 0
  for (const codeEl of blocks) {
    const preEl = codeEl.parentElement
    if (!preEl) continue
    const graphDef = codeEl.textContent?.trim() || ''
    if (!graphDef) continue
    idx += 1
    try {
      const { svg } = await mermaid.render(`kancil-mermaid-${Date.now()}-${idx}`, graphDef)
      const wrapper = document.createElement('div')
      wrapper.className =
        'my-4 flex justify-center overflow-x-auto rounded-xl border border-slate-200 bg-white p-4 dark:border-slate-800 dark:bg-slate-900'
      wrapper.innerHTML = svg
      preEl.replaceWith(wrapper)
    } catch {
      // keep raw code block if mermaid syntax fails
    }
  }
}

watch(
  () => [props.rootPath, props.filePath, mode.value, themeStore.isDark],
  () => {
    if (mode.value === 'preview') {
      void renderMarkdownAndMermaid()
    }
  },
)

onMounted(() => {
  void renderMarkdownAndMermaid()
})
</script>

<template>
  <div class="flex flex-1 flex-col overflow-hidden bg-[#f8fafc] dark:bg-[#0b1120]">
    <div
      class="flex h-9 shrink-0 items-center justify-between border-b border-slate-200/80 px-4 text-xs dark:border-slate-800/80"
    >
      <button
        type="button"
        :title="language('common.action.copy_path')"
        class="truncate text-left font-mono text-[11px] text-slate-600 transition hover:text-[#1d63dc] dark:text-slate-300 dark:hover:text-sky-400"
        @click="copyFullPath"
      >
        {{ fullPath }}
      </button>
      <div class="flex items-center gap-1 rounded-lg border border-slate-200 p-0.5 dark:border-slate-700">
        <button
          type="button"
          class="inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-[11px] font-medium transition"
          :class="
            mode === 'preview'
              ? 'bg-[#1d63dc] text-white'
              : 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100'
          "
          @click="mode = 'preview'"
        >
          <Eye class="size-3" />
          <span>{{ language('workspace.tabs.preview') }}</span>
        </button>
        <button
          type="button"
          class="inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-[11px] font-medium transition"
          :class="
            mode === 'source'
              ? 'bg-[#1d63dc] text-white'
              : 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-100'
          "
          @click="mode = 'source'"
        >
          <Code2 class="size-3" />
          <span>{{ language('workspace.tabs.source') }}</span>
        </button>
      </div>
    </div>

    <CodeEditorTab
      v-if="mode === 'source'"
      :tab-id="tabId"
      :root-path="rootPath"
      :file-path="filePath"
    />

    <div
      v-else-if="loading"
      class="flex flex-1 items-center justify-center text-xs text-slate-500"
    >
      <Loader2 class="mr-2 size-4 animate-spin" />
      <span>{{ language('common.status.loading') }}</span>
    </div>

    <div v-else-if="error" class="p-6 text-xs text-red-600 dark:text-red-400">
      {{ error }}
    </div>

    <div v-else class="flex-1 overflow-y-auto px-8 py-6">
      <article
        ref="previewRef"
        class="prose prose-sm dark:prose-invert mx-auto max-w-3xl text-slate-800 dark:text-slate-200 [&_code]:rounded [&_code]:bg-slate-200/70 [&_code]:px-1.5 [&_code]:py-0.5 [&_code]:font-mono [&_code]:text-[12px] dark:[&_code]:bg-slate-800 [&_h1]:mt-4 [&_h1]:mb-3 [&_h1]:text-2xl [&_h1]:font-extrabold [&_h2]:mt-5 [&_h2]:mb-2 [&_h2]:border-b [&_h2]:border-slate-200 [&_h2]:pb-1 [&_h2]:text-lg [&_h2]:font-bold dark:[&_h2]:border-slate-800 [&_h3]:mt-4 [&_h3]:mb-1.5 [&_h3]:text-base [&_h3]:font-bold [&_li]:my-1 [&_p]:my-2.5 [&_p]:leading-relaxed [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:rounded-xl [&_pre]:border [&_pre]:border-slate-200 [&_pre]:bg-slate-100 [&_pre]:p-3.5 [&_pre]:text-slate-800 dark:[&_pre]:border-slate-800 dark:[&_pre]:bg-slate-900 dark:[&_pre]:text-slate-100 [&_pre_code]:bg-transparent [&_pre_code]:p-0 [&_pre_code]:text-[12px] [&_table]:my-3 [&_table]:w-full [&_table]:border-collapse [&_td]:border [&_td]:border-slate-200 [&_td]:px-3 [&_td]:py-1.5 dark:[&_td]:border-slate-800 [&_th]:border [&_th]:border-slate-200 [&_th]:bg-slate-100 [&_th]:px-3 [&_th]:py-1.5 [&_th]:text-left dark:[&_th]:border-slate-800 dark:[&_th]:bg-slate-800/70 [&_ul]:my-2 [&_ul]:list-disc [&_ul]:pl-5"
        v-html="renderedHtml"
      />
    </div>
  </div>
</template>
