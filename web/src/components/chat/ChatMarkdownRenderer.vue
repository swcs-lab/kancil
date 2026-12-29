<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from 'vue'
import DOMPurify from 'dompurify'
import { marked } from 'marked'
import mermaid from 'mermaid'
import { useLanguageStore } from '@/stores/languageStore'
import { useThemeStore } from '@/stores/themeStore'
import { enhanceMarkdownPreBlocks } from '@/utils/highlightCode'

const props = defineProps<{
  content: string
}>()

const { language } = useLanguageStore()
const themeStore = useThemeStore()
const containerRef = ref<HTMLElement | null>(null)
const renderedHtml = ref('')

async function renderContent() {
  const raw = props.content || ''
  if (!raw.trim()) {
    renderedHtml.value = ''
    return
  }
  const html = await marked.parse(raw, {
    gfm: true,
    breaks: true,
  })
  renderedHtml.value = DOMPurify.sanitize(html)
  await nextTick()
  await renderMermaidDiagrams()
  enhanceMarkdownPreBlocks(containerRef.value, language('common.action.copy'))
}

async function renderMermaidDiagrams() {
  if (!containerRef.value) return
  const blocks = containerRef.value.querySelectorAll('pre > code.language-mermaid')
  if (!blocks.length) return

  mermaid.initialize({
    startOnLoad: false,
    theme: themeStore.isDark ? 'dark' : 'default',
    securityLevel: 'strict',
  })

  let idx = 0
  for (const codeEl of blocks) {
    const preEl = codeEl.parentElement
    if (!preEl) continue
    const graphDef = codeEl.textContent?.trim() || ''
    if (!graphDef) continue
    idx += 1
    try {
      const { svg } = await mermaid.render(`kancil-chat-mermaid-${Date.now()}-${idx}`, graphDef)
      const wrapper = document.createElement('div')
      wrapper.className =
        'my-3 flex justify-center overflow-x-auto rounded-xl border border-slate-200 bg-white p-3.5 dark:border-slate-800 dark:bg-slate-900'
      wrapper.innerHTML = svg
      preEl.replaceWith(wrapper)
    } catch {
      // keep code block while streaming incomplete mermaid syntax
    }
  }
}

watch(
  () => [props.content, themeStore.isDark],
  () => {
    void renderContent()
  },
)

onMounted(() => {
  void renderContent()
})
</script>

<template>
  <div
    ref="containerRef"
    class="chat-markdown text-sm leading-relaxed text-slate-700 dark:text-slate-200 [&_a]:text-[#1d63dc] [&_a]:underline dark:[&_a]:text-sky-400 [&_blockquote]:my-2.5 [&_blockquote]:border-s-2 [&_blockquote]:border-slate-300 [&_blockquote]:ps-3 [&_blockquote]:text-slate-500 dark:[&_blockquote]:border-slate-700 dark:[&_blockquote]:text-slate-400 [&_code]:rounded [&_code]:bg-slate-200/75 [&_code]:px-1.5 [&_code]:py-0.5 [&_code]:font-mono [&_code]:text-[12px] dark:[&_code]:bg-slate-800 [&_h1]:mt-3 [&_h1]:mb-2 [&_h1]:text-lg [&_h1]:font-extrabold [&_h2]:mt-3 [&_h2]:mb-1.5 [&_h2]:text-base [&_h2]:font-bold [&_h3]:mt-2.5 [&_h3]:mb-1 [&_h3]:text-sm [&_h3]:font-bold [&_li]:my-1 [&_ol]:my-2 [&_ol]:list-decimal [&_ol]:ps-5 [&_p]:my-2 [&_p:first-child]:mt-0 [&_p:last-child]:mb-0 [&_pre]:my-2.5 [&_pre]:overflow-x-auto [&_pre]:rounded-xl [&_pre]:border [&_pre]:border-slate-200 [&_pre]:bg-slate-100 [&_pre]:p-3.5 [&_pre]:text-slate-800 dark:[&_pre]:border-slate-800 dark:[&_pre]:bg-slate-900 dark:[&_pre]:text-slate-100 [&_pre_code]:bg-transparent [&_pre_code]:p-0 [&_pre_code]:text-[12px] [&_table]:my-2.5 [&_table]:w-full [&_table]:border-collapse [&_td]:border [&_td]:border-slate-200 [&_td]:px-2.5 [&_td]:py-1.5 [&_td]:text-xs dark:[&_td]:border-slate-700 [&_th]:border [&_th]:border-slate-200 [&_th]:bg-slate-100 [&_th]:px-2.5 [&_th]:py-1.5 [&_th]:text-left [&_th]:text-xs [&_th]:font-bold dark:[&_th]:border-slate-700 dark:[&_th]:bg-slate-800 [&_ul]:my-2 [&_ul]:list-disc [&_ul]:ps-5"
    v-html="renderedHtml"
  />
</template>
