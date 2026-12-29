<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from 'vue'
import DOMPurify from 'dompurify'
import hljs from 'highlight.js'
import 'highlight.js/styles/github-dark.css'
import { marked } from 'marked'
import mermaid from 'mermaid'
import { useThemeStore } from '@/stores/themeStore'

const props = defineProps<{
  content: string
}>()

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
  enhanceCodeBlocks()
}

const COPY_ICON_SVG =
  '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor" class="size-3.5"><path stroke-linecap="round" stroke-linejoin="round" d="M15.75 17.25v3.375c0 .621-.504 1.125-1.125 1.125h-9.75a1.125 1.125 0 0 1-1.125-1.125V7.875c0-.621.504-1.125 1.125-1.125H6.75a9.06 9.06 0 0 1 1.5.124m7.5 10.376h3.375c.621 0 1.125-.504 1.125-1.125V11.25c0-4.46-3.243-8.161-7.5-8.876a9.06 9.06 0 0 0-1.5-.124H9.375c-.621 0-1.125.504-1.125 1.125v3.5m7.5 10.375H9.375a1.125 1.125 0 0 1-1.125-1.125v-9.25m12 6.625v-1.875a3.375 3.375 0 0 0-3.375-3.375h-1.5a1.125 1.125 0 0 1-1.125-1.125v-1.5a3.375 3.375 0 0 0-3.375-3.375H9.75" /></svg>'

const CHECK_ICON_SVG =
  '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" class="size-3.5 text-emerald-400"><path stroke-linecap="round" stroke-linejoin="round" d="m4.5 12.75 6 6 9-13.5" /></svg>'

function enhanceCodeBlocks() {
  if (!containerRef.value) return
  const preBlocks = containerRef.value.querySelectorAll('pre')
  for (const preEl of preBlocks) {
    const codeEl = preEl.querySelector('code')
    const rawCode = codeEl?.textContent ?? preEl.textContent ?? ''

    if (codeEl && rawCode.trim()) {
      const langClass = Array.from(codeEl.classList).find((c) => c.startsWith('language-'))
      const lang = langClass ? langClass.slice('language-'.length).toLowerCase() : ''
      try {
        if (lang && hljs.getLanguage(lang)) {
          codeEl.innerHTML = hljs.highlight(rawCode, { language: lang }).value
          codeEl.classList.add('hljs')
        } else if (lang) {
          codeEl.innerHTML = hljs.highlightAuto(rawCode).value
          codeEl.classList.add('hljs')
        }
      } catch {
        // fallback to plain code text
      }
    }

    if (preEl.querySelector('.kancil-code-copy-btn')) continue
    preEl.classList.add('relative', 'group', 'pe-11')

    const btn = document.createElement('button')
    btn.type = 'button'
    btn.className =
      'kancil-code-copy-btn absolute top-2.5 end-2.5 flex size-7 items-center justify-center rounded-lg border border-slate-700/80 bg-slate-800/90 text-slate-300 opacity-75 transition hover:border-slate-500 hover:bg-slate-700 hover:text-white group-hover:opacity-100'
    btn.setAttribute('aria-label', 'Copy')
    btn.innerHTML = COPY_ICON_SVG
    btn.addEventListener('click', () => {
      void navigator.clipboard.writeText(rawCode)
      btn.innerHTML = CHECK_ICON_SVG
      window.setTimeout(() => {
        btn.innerHTML = COPY_ICON_SVG
      }, 1800)
    })
    preEl.appendChild(btn)
  }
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
    class="chat-markdown text-sm leading-relaxed text-slate-700 dark:text-slate-200 [&_a]:text-[#1d63dc] [&_a]:underline dark:[&_a]:text-sky-400 [&_blockquote]:my-2.5 [&_blockquote]:border-s-2 [&_blockquote]:border-slate-300 [&_blockquote]:ps-3 [&_blockquote]:text-slate-500 dark:[&_blockquote]:border-slate-700 dark:[&_blockquote]:text-slate-400 [&_code]:rounded [&_code]:bg-slate-200/75 [&_code]:px-1.5 [&_code]:py-0.5 [&_code]:font-mono [&_code]:text-[12px] dark:[&_code]:bg-slate-800 [&_h1]:mt-3 [&_h1]:mb-2 [&_h1]:text-lg [&_h1]:font-extrabold [&_h2]:mt-3 [&_h2]:mb-1.5 [&_h2]:text-base [&_h2]:font-bold [&_h3]:mt-2.5 [&_h3]:mb-1 [&_h3]:text-sm [&_h3]:font-bold [&_li]:my-1 [&_ol]:my-2 [&_ol]:list-decimal [&_ol]:ps-5 [&_p]:my-2 [&_p:first-child]:mt-0 [&_p:last-child]:mb-0 [&_pre]:my-2.5 [&_pre]:overflow-x-auto [&_pre]:rounded-xl [&_pre]:border [&_pre]:border-slate-200 [&_pre]:bg-slate-900 [&_pre]:p-3.5 [&_pre]:text-slate-100 dark:[&_pre]:border-slate-800 [&_pre_code]:bg-transparent [&_pre_code]:p-0 [&_pre_code]:text-[12px] [&_table]:my-2.5 [&_table]:w-full [&_table]:border-collapse [&_td]:border [&_td]:border-slate-200 [&_td]:px-2.5 [&_td]:py-1.5 [&_td]:text-xs dark:[&_td]:border-slate-700 [&_th]:border [&_th]:border-slate-200 [&_th]:bg-slate-100 [&_th]:px-2.5 [&_th]:py-1.5 [&_th]:text-left [&_th]:text-xs [&_th]:font-bold dark:[&_th]:border-slate-700 dark:[&_th]:bg-slate-800 [&_ul]:my-2 [&_ul]:list-disc [&_ul]:ps-5"
    v-html="renderedHtml"
  />
</template>
