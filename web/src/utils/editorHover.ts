import DOMPurify from 'dompurify'
import { hoverTooltip, type EditorView, type Tooltip } from '@codemirror/view'
import { workspaceService, type CodeHoverInfo } from '@/services/workspace.service'
import { highlightCodeHtml } from '@/utils/highlightCode'

const WORD_CHAR_RE = /[A-Za-z0-9_]/

function extractWordRangeAt(view: EditorView, pos: number): { from: number; to: number; word: string } | null {
  const doc = view.state.doc
  const docLen = doc.length
  if (pos < 0 || pos > docLen) return null
  const line = doc.lineAt(pos)
  const rel = pos - line.from
  const text = line.text

  let anchor = rel
  if (anchor >= text.length || !WORD_CHAR_RE.test(text[anchor] ?? '')) {
    if (anchor > 0 && WORD_CHAR_RE.test(text[anchor - 1] ?? '')) {
      anchor -= 1
    } else {
      return null
    }
  }

  let start = anchor
  while (start > 0 && WORD_CHAR_RE.test(text[start - 1] ?? '')) {
    start -= 1
  }
  let end = anchor + 1
  while (end < text.length && WORD_CHAR_RE.test(text[end] ?? '')) {
    end += 1
  }
  const word = text.slice(start, end)
  if (!word || /^\d+$/.test(word)) return null
  return {
    from: line.from + start,
    to: line.from + end,
    word,
  }
}

function buildHoverDom(info: CodeHoverInfo, filePath: string): HTMLElement {
  const root = document.createElement('div')
  root.className = 'cm-kancil-hover-card'

  const header = document.createElement('div')
  header.className = 'cm-kancil-hover-sig'

  const codeEl = document.createElement('code')
  codeEl.className = 'hljs cm-kancil-hover-code'
  codeEl.innerHTML = DOMPurify.sanitize(highlightCodeHtml(info.signature, filePath))
  header.appendChild(codeEl)

  if (info.kind || info.source) {
    const meta = document.createElement('div')
    meta.className = 'cm-kancil-hover-meta'
    meta.textContent = [info.kind, info.source].filter(Boolean).join(' · ')
    header.appendChild(meta)
  }

  root.appendChild(header)

  if (info.documentation && info.documentation.trim()) {
    const docEl = document.createElement('div')
    docEl.className = 'cm-kancil-hover-doc'
    docEl.textContent = info.documentation.trim()
    root.appendChild(docEl)
  }

  return root
}

/**
 * Enables IDE hover tooltips displaying signatures and documentation across CodeMirror languages.
 */
export function createEditorHoverExtension(
  getContextInfo: () => { rootPath: string; filePath: string },
) {
  const cache = new Map<string, CodeHoverInfo | null>()

  return hoverTooltip(
    async (view: EditorView, pos: number): Promise<Tooltip | null> => {
      const target = extractWordRangeAt(view, pos)
      if (!target) return null

      const { rootPath, filePath } = getContextInfo()
      const lineObj = view.state.doc.lineAt(target.from)
      const line = lineObj.number
      const column = target.from - lineObj.from + 1
      const content = view.state.doc.toString()

      const linePrefix = lineObj.text.slice(0, Math.max(0, target.from - lineObj.from))
      const qualMatch = linePrefix.match(/([A-Za-z_][A-Za-z0-9_]*)(?:\.|::)$/)
      const qualifier = qualMatch?.[1] ?? ''
      const cacheKey = `${filePath}:${line}:${column}:${qualifier}.${target.word}:${content.length}`

      let info: CodeHoverInfo | null | undefined = cache.get(cacheKey)
      if (info === undefined) {
        try {
          const fetched = await workspaceService.hoverCode({
            root: rootPath,
            file_path: filePath,
            content,
            line,
            column,
          })
          info = fetched.signature ? fetched : null
          if (cache.size > 80) cache.clear()
          cache.set(cacheKey, info)
        } catch {
          return null
        }
      }

      if (!info || !info.signature) return null

      const resolvedInfo = info
      return {
        pos: target.from,
        end: target.to,
        above: true,
        create() {
          return {
            dom: buildHoverDom(resolvedInfo, filePath),
          }
        },
      }
    },
    { hoverTime: 350, hideOnChange: true },
  )
}
