import type { Completion, CompletionContext, CompletionResult } from '@codemirror/autocomplete'
import { workspaceService } from '@/services/workspace.service'

const JS_TS_EXTS = new Set(['.js', '.jsx', '.mjs', '.cjs', '.ts', '.tsx', '.vue'])

const JS_MEMBERS: Record<string, Completion[]> = {
  console: [
    { label: 'log', type: 'function', detail: '(...data: any[]) => void' },
    { label: 'error', type: 'function', detail: '(...data: any[]) => void' },
    { label: 'warn', type: 'function', detail: '(...data: any[]) => void' },
    { label: 'info', type: 'function', detail: '(...data: any[]) => void' },
    { label: 'debug', type: 'function', detail: '(...data: any[]) => void' },
    { label: 'table', type: 'function', detail: '(tabularData: any) => void' },
    { label: 'time', type: 'function', detail: '(label?: string) => void' },
    { label: 'timeEnd', type: 'function', detail: '(label?: string) => void' },
  ],
  Math: [
    { label: 'abs', type: 'function', detail: '(x: number) => number' },
    { label: 'ceil', type: 'function', detail: '(x: number) => number' },
    { label: 'floor', type: 'function', detail: '(x: number) => number' },
    { label: 'round', type: 'function', detail: '(x: number) => number' },
    { label: 'max', type: 'function', detail: '(...values: number[]) => number' },
    { label: 'min', type: 'function', detail: '(...values: number[]) => number' },
    { label: 'pow', type: 'function', detail: '(x: number, y: number) => number' },
    { label: 'sqrt', type: 'function', detail: '(x: number) => number' },
    { label: 'random', type: 'function', detail: '() => number' },
    { label: 'PI', type: 'constant', detail: 'number' },
  ],
  JSON: [
    { label: 'parse', type: 'function', detail: '(text: string) => any' },
    { label: 'stringify', type: 'function', detail: '(value: any, replacer?, space?) => string' },
  ],
  Object: [
    { label: 'keys', type: 'function', detail: '(o: object) => string[]' },
    { label: 'values', type: 'function', detail: '(o: object) => any[]' },
    { label: 'entries', type: 'function', detail: '(o: object) => [string, any][]' },
    { label: 'assign', type: 'function', detail: '(target: object, ...sources: any[]) => any' },
    { label: 'fromEntries', type: 'function', detail: '(entries: Iterable) => any' },
  ],
  Array: [
    { label: 'isArray', type: 'function', detail: '(arg: any) => boolean' },
    { label: 'from', type: 'function', detail: '(iterable: any) => any[]' },
  ],
  Promise: [
    { label: 'all', type: 'function', detail: '(values: Iterable) => Promise<any[]>' },
    { label: 'allSettled', type: 'function', detail: '(values: Iterable) => Promise<any[]>' },
    { label: 'race', type: 'function', detail: '(values: Iterable) => Promise<any>' },
    { label: 'resolve', type: 'function', detail: '(value?: any) => Promise<any>' },
    { label: 'reject', type: 'function', detail: '(reason?: any) => Promise<never>' },
  ],
  document: [
    { label: 'querySelector', type: 'method', detail: '(selectors: string) => Element | null' },
    { label: 'querySelectorAll', type: 'method', detail: '(selectors: string) => NodeList' },
    { label: 'getElementById', type: 'method', detail: '(elementId: string) => HTMLElement | null' },
    { label: 'createElement', type: 'method', detail: '(tagName: string) => HTMLElement' },
    { label: 'addEventListener', type: 'method', detail: '(type, listener) => void' },
  ],
  window: [
    { label: 'fetch', type: 'function', detail: '(input, init?) => Promise<Response>' },
    { label: 'setTimeout', type: 'function', detail: '(handler, timeout?) => number' },
    { label: 'setInterval', type: 'function', detail: '(handler, timeout?) => number' },
    { label: 'addEventListener', type: 'method', detail: '(type, listener) => void' },
    { label: 'localStorage', type: 'property', detail: 'Storage' },
    { label: 'location', type: 'property', detail: 'Location' },
  ],
}

const JS_COMMON_METHODS: Completion[] = [
  { label: 'map', type: 'method', detail: 'Array' },
  { label: 'filter', type: 'method', detail: 'Array' },
  { label: 'reduce', type: 'method', detail: 'Array' },
  { label: 'find', type: 'method', detail: 'Array' },
  { label: 'some', type: 'method', detail: 'Array' },
  { label: 'every', type: 'method', detail: 'Array' },
  { label: 'forEach', type: 'method', detail: 'Array' },
  { label: 'includes', type: 'method', detail: 'Array / String' },
  { label: 'push', type: 'method', detail: 'Array' },
  { label: 'join', type: 'method', detail: 'Array' },
  { label: 'slice', type: 'method', detail: 'Array / String' },
  { label: 'split', type: 'method', detail: 'String' },
  { label: 'trim', type: 'method', detail: 'String' },
  { label: 'replace', type: 'method', detail: 'String' },
  { label: 'toLowerCase', type: 'method', detail: 'String' },
  { label: 'toUpperCase', type: 'method', detail: 'String' },
  { label: 'length', type: 'property', detail: 'number' },
]

const RUST_MEMBERS: Record<string, Completion[]> = {
  Vec: [
    { label: 'new', type: 'function', detail: 'fn() -> Vec<T>' },
    { label: 'with_capacity', type: 'function', detail: 'fn(capacity: usize) -> Vec<T>' },
    { label: 'push', type: 'method', detail: 'fn(&mut self, value: T)' },
    { label: 'pop', type: 'method', detail: 'fn(&mut self) -> Option<T>' },
    { label: 'len', type: 'method', detail: 'fn(&self) -> usize' },
    { label: 'iter', type: 'method', detail: 'fn(&self) -> Iter<T>' },
  ],
  Option: [
    { label: 'Some', type: 'constant', detail: 'Option<T>' },
    { label: 'None', type: 'constant', detail: 'Option<T>' },
    { label: 'unwrap', type: 'method', detail: 'fn(self) -> T' },
    { label: 'unwrap_or', type: 'method', detail: 'fn(self, default: T) -> T' },
    { label: 'is_some', type: 'method', detail: 'fn(&self) -> bool' },
    { label: 'is_none', type: 'method', detail: 'fn(&self) -> bool' },
    { label: 'map', type: 'method', detail: 'fn(self, f) -> Option<U>' },
  ],
  Result: [
    { label: 'Ok', type: 'constant', detail: 'Result<T, E>' },
    { label: 'Err', type: 'constant', detail: 'Result<T, E>' },
    { label: 'unwrap', type: 'method', detail: 'fn(self) -> T' },
    { label: 'expect', type: 'method', detail: 'fn(self, msg: &str) -> T' },
    { label: 'is_ok', type: 'method', detail: 'fn(&self) -> bool' },
    { label: 'is_err', type: 'method', detail: 'fn(&self) -> bool' },
  ],
}

const LANGUAGE_KEYWORDS: Record<string, Completion[]> = {
  '.go': [
    'func', 'package', 'import', 'var', 'const', 'type', 'struct', 'interface',
    'return', 'if', 'else', 'for', 'range', 'switch', 'case', 'default', 'select',
    'go', 'defer', 'chan', 'map', 'make', 'new', 'len', 'cap', 'append', 'copy',
    'close', 'delete', 'error', 'nil', 'true', 'false', 'any', 'string', 'int', 'bool',
  ].map((label) => ({ label, type: 'keyword' })),
  '.rs': [
    'fn', 'let', 'mut', 'const', 'struct', 'enum', 'impl', 'trait', 'pub', 'use',
    'mod', 'match', 'if', 'else', 'for', 'in', 'while', 'loop', 'return', 'async',
    'await', 'println!', 'vec!', 'String', 'Option', 'Result', 'Vec', 'Some', 'None',
  ].map((label) => ({ label, type: 'keyword' })),
  '.py': [
    'def', 'class', 'import', 'from', 'as', 'return', 'if', 'elif', 'else', 'for',
    'while', 'in', 'try', 'except', 'finally', 'with', 'async', 'await', 'yield',
    'lambda', 'print', 'len', 'range', 'enumerate', 'zip', 'isinstance', 'True', 'False', 'None',
  ].map((label) => ({ label, type: 'keyword' })),
  '.sh': [
    'echo', 'export', 'local', 'if', 'then', 'elif', 'else', 'fi', 'for', 'do', 'done',
    'while', 'case', 'esac', 'function', 'return', 'exit', 'set', 'grep', 'sed', 'awk', 'curl',
  ].map((label) => ({ label, type: 'keyword' })),
  '.bash': [
    'echo', 'export', 'local', 'if', 'then', 'elif', 'else', 'fi', 'for', 'do', 'done',
    'while', 'case', 'esac', 'function', 'return', 'exit', 'set', 'grep', 'sed', 'awk', 'curl',
  ].map((label) => ({ label, type: 'keyword' })),
  '.php': [
    'function', 'class', 'public', 'private', 'protected', 'static', 'return', 'echo',
    'foreach', 'array_map', 'array_filter', 'json_encode', 'json_decode', 'strlen', 'explode',
  ].map((label) => ({ label, type: 'keyword' })),
  '.java': [
    'public', 'private', 'protected', 'class', 'interface', 'static', 'final', 'void',
    'return', 'if', 'else', 'for', 'while', 'switch', 'try', 'catch', 'System.out.println', 'String',
  ].map((label) => ({ label, type: 'keyword' })),
}

function getFileExt(filePath: string): string {
  const base = filePath.split('/').pop() ?? filePath
  const dot = base.lastIndexOf('.')
  if (dot <= 0) return ''
  return base.slice(dot).toLowerCase()
}

function extractBufferIdentifiers(content: string, prefix: string): Completion[] {
  const lower = prefix.toLowerCase()
  const seen = new Set<string>()
  const out: Completion[] = []
  const matches = content.match(/[A-Za-z_][A-Za-z0-9_]{2,}/g) ?? []
  for (const w of matches) {
    if (seen.has(w)) continue
    if (lower && !w.toLowerCase().startsWith(lower)) continue
    seen.add(w)
    out.push({ label: w, type: 'text' })
    if (out.length >= 30) break
  }
  return out
}

/**
 * Multi-language CodeMirror CompletionSource combining live backend symbol resolution
 * (Go stdlib/types/methods, Python modules, sibling workspace declarations) with
 * client-side standard library members, keywords, and buffer identifiers.
 */
export function createMultiLanguageCompletionSource(
  getContextInfo: () => { rootPath: string; filePath: string },
) {
  return async (context: CompletionContext): Promise<CompletionResult | null> => {
    const lineObj = context.state.doc.lineAt(context.pos)
    const beforeCursor = lineObj.text.slice(0, context.pos - lineObj.from)

    const dotMatch = beforeCursor.match(/([A-Za-z_][A-Za-z0-9_]*)(?:\.|::)([A-Za-z0-9_]*)$/)
    const wordMatch = context.matchBefore(/[A-Za-z_][A-Za-z0-9_]*/)

    if (!dotMatch && !wordMatch && !context.explicit) {
      return null
    }

    const from = dotMatch
      ? context.pos - (dotMatch[2]?.length ?? 0)
      : (wordMatch?.from ?? context.pos)
    const prefix = dotMatch ? (dotMatch[2] ?? '') : (wordMatch?.text ?? '')
    const qualifier = dotMatch?.[1] ?? ''

    const { rootPath, filePath } = getContextInfo()
    const ext = getFileExt(filePath)
    const docText = context.state.doc.toString()

    const options: Completion[] = []
    const seenLabels = new Set<string>()
    const addOption = (item: Completion) => {
      if (seenLabels.has(item.label)) return
      seenLabels.add(item.label)
      options.push(item)
    }

    // 1. Live backend completion for Go, Python, and sibling workspace declarations
    const shouldQueryBackend =
      ext === '.go' ||
      (ext === '.py' && Boolean(qualifier)) ||
      (!qualifier && (prefix.length >= 2 || context.explicit))

    if (shouldQueryBackend) {
      try {
        const line = lineObj.number
        const column = context.pos - lineObj.from + 1
        const remoteItems = await workspaceService.completeCode({
          root: rootPath,
          file_path: filePath,
          content: docText,
          line,
          column,
        })
        for (const r of remoteItems) {
          addOption({
            label: r.label,
            type: r.kind || 'function',
            detail: r.detail || undefined,
            boost: 20,
          })
        }
      } catch {
        // gracefully fall back to client completions
      }
    }

    // 2. Client-side member & language stdlib completions across JS/TS/Rust/Python/etc.
    if (qualifier) {
      if (JS_TS_EXTS.has(ext)) {
        const exactMembers = JS_MEMBERS[qualifier] ?? []
        for (const m of exactMembers) addOption({ ...m, boost: 15 })
        if (exactMembers.length === 0) {
          for (const m of JS_COMMON_METHODS) addOption({ ...m, boost: 5 })
        }
      } else if (ext === '.rs') {
        for (const m of RUST_MEMBERS[qualifier] ?? []) addOption({ ...m, boost: 15 })
      }
    } else {
      for (const kw of LANGUAGE_KEYWORDS[ext] ?? []) {
        if (!prefix || kw.label.toLowerCase().startsWith(prefix.toLowerCase())) {
          addOption(kw)
        }
      }
      if (JS_TS_EXTS.has(ext)) {
        for (const globalObj of Object.keys(JS_MEMBERS)) {
          if (!prefix || globalObj.toLowerCase().startsWith(prefix.toLowerCase())) {
            addOption({ label: globalObj, type: 'namespace', boost: 10 })
          }
        }
      }
    }

    // 3. Buffer identifier suggestions (when not strictly dot-accessing a known package)
    if (!qualifier) {
      for (const idItem of extractBufferIdentifiers(docText, prefix)) {
        addOption(idItem)
      }
    }

    if (options.length === 0) return null

    return {
      from,
      options,
      validFor: /^[A-Za-z0-9_]*$/,
    }
  }
}
