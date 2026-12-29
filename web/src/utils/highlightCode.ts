import hljs from 'highlight.js'

const COPY_ICON_SVG =
  '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor" class="size-3.5"><path stroke-linecap="round" stroke-linejoin="round" d="M15.75 17.25v3.375c0 .621-.504 1.125-1.125 1.125h-9.75a1.125 1.125 0 0 1-1.125-1.125V7.875c0-.621.504-1.125 1.125-1.125H6.75a9.06 9.06 0 0 1 1.5.124m7.5 10.376h3.375c.621 0 1.125-.504 1.125-1.125V11.25c0-4.46-3.243-8.161-7.5-8.876a9.06 9.06 0 0 0-1.5-.124H9.375c-.621 0-1.125.504-1.125 1.125v3.5m7.5 10.375H9.375a1.125 1.125 0 0 1-1.125-1.125v-9.25m12 6.625v-1.875a3.375 3.375 0 0 0-3.375-3.375h-1.5a1.125 1.125 0 0 1-1.125-1.125v-1.5a3.375 3.375 0 0 0-3.375-3.375H9.75" /></svg>'

const CHECK_ICON_SVG =
  '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" class="size-3.5 text-emerald-500 dark:text-emerald-400"><path stroke-linecap="round" stroke-linejoin="round" d="m4.5 12.75 6 6 9-13.5" /></svg>'

const EXT_TO_LANG: Record<string, string> = {
  go: 'go',
  ts: 'typescript',
  tsx: 'typescript',
  js: 'javascript',
  jsx: 'javascript',
  mjs: 'javascript',
  cjs: 'javascript',
  vue: 'xml',
  html: 'xml',
  htm: 'xml',
  xml: 'xml',
  svg: 'xml',
  css: 'css',
  scss: 'scss',
  less: 'less',
  json: 'json',
  yaml: 'yaml',
  yml: 'yaml',
  md: 'markdown',
  py: 'python',
  rs: 'rust',
  java: 'java',
  kt: 'kotlin',
  rb: 'ruby',
  php: 'php',
  c: 'c',
  h: 'c',
  cpp: 'cpp',
  cc: 'cpp',
  hpp: 'cpp',
  cs: 'csharp',
  sh: 'bash',
  bash: 'bash',
  zsh: 'bash',
  sql: 'sql',
  toml: 'ini',
  ini: 'ini',
  dockerfile: 'dockerfile',
  makefile: 'makefile',
}

function escapeHtml(raw: string): string {
  return raw
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;')
}

/**
 * Highlights a raw code snippet using highlight.js with language or filename inference.
 */
export function highlightCodeHtml(code: string, langOrPath?: string): string {
  if (!code) return ''
  let lang = (langOrPath || '').trim().toLowerCase()
  if (lang.includes('.') || lang.includes('/')) {
    const base = lang.split('/').pop() ?? lang
    const ext = base.includes('.') ? base.split('.').pop() ?? '' : base
    lang = EXT_TO_LANG[ext] ?? EXT_TO_LANG[base] ?? ''
  } else if (EXT_TO_LANG[lang]) {
    lang = EXT_TO_LANG[lang] ?? lang
  }

  try {
    if (lang && hljs.getLanguage(lang)) {
      return hljs.highlight(code, { language: lang }).value
    }
    return hljs.highlightAuto(code).value
  } catch {
    return escapeHtml(code)
  }
}

/**
 * Applies adaptive highlight.js token markup and a localized copy button to all <pre> code blocks.
 */
export function enhanceMarkdownPreBlocks(container: HTMLElement | null, copyTitle = 'Copy'): void {
  if (!container) return
  const preBlocks = container.querySelectorAll('pre')
  for (const preEl of preBlocks) {
    const codeEl = preEl.querySelector('code')
    const rawCode = codeEl?.textContent ?? preEl.textContent ?? ''

    if (codeEl && rawCode.trim()) {
      const langClass = Array.from(codeEl.classList).find((c) => c.startsWith('language-'))
      const lang = langClass ? langClass.slice('language-'.length).toLowerCase() : ''
      if (lang === 'mermaid') continue
      try {
        if (lang && hljs.getLanguage(lang)) {
          codeEl.innerHTML = hljs.highlight(rawCode, { language: lang }).value
          codeEl.classList.add('hljs')
        } else {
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
      'kancil-code-copy-btn absolute top-2.5 end-2.5 flex size-7 items-center justify-center rounded-lg border border-slate-300/90 bg-white/90 text-slate-500 opacity-80 transition hover:border-slate-400 hover:bg-white hover:text-slate-900 group-hover:opacity-100 dark:border-slate-700/80 dark:bg-slate-800/90 dark:text-slate-300 dark:hover:border-slate-500 dark:hover:bg-slate-700 dark:hover:text-white'
    btn.setAttribute('aria-label', copyTitle)
    btn.setAttribute('title', copyTitle)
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
