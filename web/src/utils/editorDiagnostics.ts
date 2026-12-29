import { syntaxTree } from '@codemirror/language'
import type { Diagnostic } from '@codemirror/lint'
import type { EditorState } from '@codemirror/state'
import { workspaceService } from '@/services/workspace.service'

function expandRange(state: EditorState, from: number, to: number): { from: number; to: number } {
  const docLen = state.doc.length
  if (docLen === 0) return { from: 0, to: 0 }
  const safeFrom = Math.max(0, Math.min(from, docLen))
  let safeTo = Math.max(safeFrom, Math.min(to, docLen))
  if (safeFrom === safeTo) {
    if (safeTo < docLen) {
      safeTo = safeFrom + 1
    } else if (safeFrom > 0) {
      return { from: safeFrom - 1, to: safeFrom }
    }
  }
  return { from: safeFrom, to: safeTo }
}

function collectSyntaxTreeDiagnostics(state: EditorState): Diagnostic[] {
  const results: Diagnostic[] = []
  const seenLines = new Set<number>()
  const tree = syntaxTree(state)
  tree.iterate({
    enter(node) {
      if (!node.type.isError) return false
      const lineNo = state.doc.lineAt(Math.min(node.from, state.doc.length)).number
      if (seenLines.has(lineNo) || results.length >= 25) return false
      seenLines.add(lineNo)
      const range = expandRange(state, node.from, node.to)
      results.push({
        from: range.from,
        to: range.to,
        severity: 'error',
        source: 'syntax',
        message: 'Syntax error',
      })
      return false
    },
  })
  return results
}

function collectJSONDiagnostics(state: EditorState, filePath: string): Diagnostic[] {
  if (!filePath.toLowerCase().endsWith('.json')) return []
  const raw = state.doc.toString()
  if (!raw.trim()) return []
  try {
    JSON.parse(raw)
    return []
  } catch (err) {
    const msg = err instanceof Error ? err.message : 'Invalid JSON syntax'
    let pos = 0
    const posMatch = msg.match(/position\s+(\d+)/i)
    if (posMatch?.[1]) {
      pos = Number(posMatch[1]) || 0
    } else {
      const lineColMatch = msg.match(/line\s+(\d+)\s+column\s+(\d+)/i)
      if (lineColMatch?.[1] && lineColMatch?.[2]) {
        const lineNum = Math.max(1, Math.min(Number(lineColMatch[1]), state.doc.lines))
        const lineObj = state.doc.line(lineNum)
        pos = Math.min(lineObj.from + Math.max(0, Number(lineColMatch[2]) - 1), lineObj.to)
      }
    }
    const range = expandRange(state, pos, pos + 1)
    return [
      {
        from: range.from,
        to: range.to,
        severity: 'error',
        source: 'json',
        message: msg,
      },
    ]
  }
}

function collectXMLDiagnostics(state: EditorState, filePath: string): Diagnostic[] {
  const lower = filePath.toLowerCase()
  if (!lower.endsWith('.xml') && !lower.endsWith('.svg')) return []
  if (typeof DOMParser === 'undefined') return []
  const raw = state.doc.toString()
  if (!raw.trim()) return []
  try {
    const doc = new DOMParser().parseFromString(raw, 'application/xml')
    const parserErr = doc.querySelector('parsererror')
    if (!parserErr) return []
    const text = parserErr.textContent?.trim() || 'Invalid XML markup'
    let line = 1
    let col = 1
    const m = text.match(/line\s+(\d+)\s+at\s+column\s+(\d+)/i)
    if (m?.[1] && m?.[2]) {
      line = Math.max(1, Math.min(Number(m[1]), state.doc.lines))
      col = Math.max(1, Number(m[2]))
    }
    const lineObj = state.doc.line(line)
    const offset = Math.min(lineObj.from + col - 1, lineObj.to)
    const range = expandRange(state, offset, offset + 1)
    return [
      {
        from: range.from,
        to: range.to,
        severity: 'error',
        source: 'xml',
        message: text.split('\n')[0] || text,
      },
    ]
  } catch {
    return []
  }
}

function lineColToOffset(state: EditorState, lineNum: number, colNum: number): number {
  const safeLine = Math.max(1, Math.min(lineNum, state.doc.lines))
  const line = state.doc.line(safeLine)
  return Math.max(line.from, Math.min(line.from + Math.max(0, colNum - 1), line.to))
}

/**
 * Combines instant Lezer syntax tree error detection with JSON/XML validation
 * and backend compiler/parser diagnostics for real-time red error highlighting.
 */
export async function runEditorDiagnostics(
  state: EditorState,
  filePath: string,
  onCountChange?: (count: number) => void,
): Promise<Diagnostic[]> {
  const content = state.doc.toString()
  const jsonDiags = collectJSONDiagnostics(state, filePath)
  const xmlDiags = collectXMLDiagnostics(state, filePath)
  const treeDiags = collectSyntaxTreeDiagnostics(state)

  let merged: Diagnostic[] = []
  if (jsonDiags.length > 0) {
    merged = jsonDiags
  } else if (xmlDiags.length > 0) {
    merged = xmlDiags
  } else {
    merged = [...treeDiags]
  }

  // Query backend diagnostics for languages with deeper parser/compiler support (.go, .py, .sh, .php)
  const lower = filePath.toLowerCase()
  const supportsBackendCheck =
    lower.endsWith('.go') ||
    lower.endsWith('.py') ||
    lower.endsWith('.sh') ||
    lower.endsWith('.bash') ||
    lower.endsWith('.php')

  if (supportsBackendCheck && content.trim()) {
    try {
      const backendItems = await workspaceService.diagnoseCode(filePath, content)
      if (backendItems.length > 0) {
        const backendDiags: Diagnostic[] = backendItems.map((item) => {
          const fromOffset = lineColToOffset(state, item.line, item.column)
          const rawToOffset = lineColToOffset(state, item.line, Math.max(item.end_column, item.column + 1))
          const range = expandRange(state, fromOffset, rawToOffset)
          return {
            from: range.from,
            to: range.to,
            severity: item.severity,
            source: item.source,
            message: item.message,
          }
        })
        // Prefer exact compiler error messages over generic Lezer "Syntax error" on the same line
        const coveredLines = new Set(backendItems.map((b) => b.line))
        const nonOverlappingTree = merged.filter((d) => {
          const ln = state.doc.lineAt(Math.min(d.from, state.doc.length)).number
          return !coveredLines.has(ln)
        })
        merged = [...backendDiags, ...nonOverlappingTree]
      }
    } catch {
      // keep instant client-side Lezer syntax diagnostics if backend call fails
    }
  }

  onCountChange?.(merged.length)
  return merged
}
