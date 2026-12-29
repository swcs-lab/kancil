<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { basicSetup, EditorView } from 'codemirror'
import { acceptCompletion, autocompletion } from '@codemirror/autocomplete'
import { indentLess, indentMore, selectAll } from '@codemirror/commands'
import { Compartment, countColumn, EditorState, Prec } from '@codemirror/state'
import { keymap } from '@codemirror/view'
import {
  HighlightStyle,
  indentUnit,
  LanguageDescription,
  syntaxHighlighting,
} from '@codemirror/language'
import { languages } from '@codemirror/language-data'
import { lintGutter, linter } from '@codemirror/lint'
import { oneDark } from '@codemirror/theme-one-dark'
import { tags } from '@lezer/highlight'
import {
  HiOutlineArrowPath as Loader2,
  HiOutlineChatBubbleLeftRight as ChatIcon,
  HiOutlineCheck as Check,
  HiOutlineExclamationCircle as AlertCircle,
} from 'vue-icons-plus/hi2'
import DynamicForm from '@/components/pkg/DynamicForm.vue'
import type { DynamicFormField } from '@/components/pkg/dynamic/types'
import { workspaceService } from '@/services/workspace.service'
import { useChatStore } from '@/stores/chatStore'
import { useContextMenuStore } from '@/stores/contextMenuStore'
import { useLanguageStore } from '@/stores/languageStore'
import { useTabStore } from '@/stores/tabStore'
import { useThemeStore } from '@/stores/themeStore'
import { useToastStore } from '@/stores/toastStore'
import { createMultiLanguageCompletionSource } from '@/utils/editorCompletions'
import { createEditorHoverExtension } from '@/utils/editorHover'
import { runEditorDiagnostics } from '@/utils/editorDiagnostics'
import { getMaterialFileIconUrl } from '@/utils/materialIcons'

const props = defineProps<{
  tabId: string
  rootPath: string
  filePath: string
}>()

const { language } = useLanguageStore()
const { showMenu } = useContextMenuStore()
const chatStore = useChatStore()
const tabStore = useTabStore()
const { setTabDirty, ensureChatTabActive } = tabStore

interface SessionTargetCandidate {
  key: string
  label: string
  sessionId?: string
  tabId?: string
}

interface PendingSnippetPayload {
  filePath: string
  fileName: string
  startLine: number
  endLine: number
  code: string
}

const editorContainerRef = ref<HTMLElement | null>(null)
const floatingChatBtn = ref<{
  top: number
  left: number
  startLine: number
  endLine: number
  code: string
} | null>(null)

const sessionPickerOpen = ref(false)
const sessionPickerCandidates = ref<SessionTargetCandidate[]>([])
const pendingSnippet = ref<PendingSnippetPayload | null>(null)
const sessionPickerForm = reactive<{ targetKey: string }>({
  targetKey: '',
})

const sessionPickerFields = computed<DynamicFormField[]>(() => [
  {
    key: 'targetKey',
    label: language('workspace.editor.select_session_label'),
    type: 'select',
    required: true,
    selectOptions: sessionPickerCandidates.value.map((c) => ({
      label: c.label,
      value: c.key,
    })),
    col: 12,
  },
])

function updateSessionPickerField(key: string, val: unknown) {
  ;(sessionPickerForm as Record<string, unknown>)[key] = val
}

function collectSessionCandidates(): SessionTargetCandidate[] {
  const candidates: SessionTargetCandidate[] = []
  const seenSessions = new Set<string>()

  if (chatStore.activeProjectId) {
    for (const s of chatStore.sessionsForProject(chatStore.activeProjectId)) {
      if (seenSessions.has(s.id)) continue
      seenSessions.add(s.id)
      candidates.push({
        key: `sess-${s.id}`,
        label: s.title,
        sessionId: s.id,
      })
    }
  }

  for (const t of tabStore.tabs) {
    if (t.kind !== 'chat') continue
    if (t.sessionId) {
      if (seenSessions.has(t.sessionId)) continue
      seenSessions.add(t.sessionId)
      candidates.push({
        key: `sess-${t.sessionId}`,
        label: t.title || t.sessionId,
        sessionId: t.sessionId,
        tabId: t.id,
      })
    } else {
      candidates.push({
        key: `tab-${t.id}`,
        label: t.title || language('chat.nav.new_chat'),
        tabId: t.id,
      })
    }
  }

  return candidates
}

async function transferSnippetToTarget(
  snippet: PendingSnippetPayload,
  target: SessionTargetCandidate | null,
) {
  chatStore.attachCodeSnippet(snippet)
  if (!target) {
    ensureChatTabActive('')
    return
  }
  if (target.sessionId) {
    tabStore.openOrFocusChatSessionTab(
      target.sessionId,
      target.label,
      chatStore.activeProjectId ?? null,
    )
    await chatStore.selectSession(target.sessionId)
    return
  }
  if (target.tabId) {
    tabStore.setActiveTab(target.tabId)
    chatStore.startNewChat()
    return
  }
  ensureChatTabActive('')
}

function sendSelectionToChat() {
  const btn = floatingChatBtn.value
  if (!btn) return
  const fileName = props.filePath.split('/').pop() || props.filePath
  const snippet: PendingSnippetPayload = {
    filePath: props.filePath,
    fileName,
    startLine: btn.startLine,
    endLine: btn.endLine,
    code: btn.code,
  }
  floatingChatBtn.value = null

  const candidates = collectSessionCandidates()
  if (candidates.length <= 1) {
    void transferSnippetToTarget(snippet, candidates[0] ?? null)
    return
  }

  pendingSnippet.value = snippet
  sessionPickerCandidates.value = candidates
  const activeMatch = candidates.find((c) => c.sessionId === chatStore.activeSessionId)
  sessionPickerForm.targetKey = activeMatch?.key ?? candidates[0]?.key ?? ''
  sessionPickerOpen.value = true
}

function confirmSessionPicker() {
  if (!pendingSnippet.value) {
    sessionPickerOpen.value = false
    return
  }
  const target =
    sessionPickerCandidates.value.find((c) => c.key === sessionPickerForm.targetKey) ??
    sessionPickerCandidates.value[0] ??
    null
  const payload = pendingSnippet.value
  pendingSnippet.value = null
  sessionPickerOpen.value = false
  void transferSnippetToTarget(payload, target)
}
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

function openEditorContextMenu(e: MouseEvent) {
  if (!view || isBinary.value || loading.value) return
  const activeView = view
  const selRange = activeView.state.selection.main
  const hasSelection = !selRange.empty
  const selectedText = hasSelection ? activeView.state.sliceDoc(selRange.from, selRange.to) : ''

  showMenu(e, [
    {
      id: 'cut',
      label: language('workspace.context_menu.cut'),
      shortcut: '⌘X',
      disabled: !hasSelection,
      action: () => {
        if (!hasSelection) return
        void navigator.clipboard.writeText(selectedText)
        activeView.dispatch({
          changes: { from: selRange.from, to: selRange.to, insert: '' },
        })
        activeView.focus()
      },
    },
    {
      id: 'copy',
      label: language('workspace.context_menu.copy'),
      shortcut: '⌘C',
      disabled: !hasSelection,
      action: () => {
        if (!hasSelection) return
        void navigator.clipboard.writeText(selectedText)
        activeView.focus()
      },
    },
    {
      id: 'paste',
      label: language('workspace.context_menu.paste'),
      shortcut: '⌘V',
      action: () => {
        void navigator.clipboard
          .readText()
          .then((clip) => {
            if (!clip) return
            const cur = activeView.state.selection.main
            activeView.dispatch({
              changes: { from: cur.from, to: cur.to, insert: clip },
            })
            activeView.focus()
          })
          .catch(() => {})
      },
    },
    { id: 'div-1', label: '', divider: true },
    {
      id: 'select-all',
      label: language('workspace.context_menu.select_all'),
      shortcut: '⌘A',
      action: () => {
        selectAll(activeView)
        activeView.focus()
      },
    },
    {
      id: 'save',
      label: language('common.action.save'),
      shortcut: '⌘S',
      disabled: saving.value || currentDoc.value === originalDoc.value,
      action: () => {
        void saveFile()
      },
    },
  ])
}

const TAB_SIZE_STORAGE_KEY = 'kancil.editor.tabSize'

function readStoredTabSize(): number {
  if (typeof window === 'undefined') return 4
  const parsed = Number(window.localStorage.getItem(TAB_SIZE_STORAGE_KEY) || '4')
  return parsed >= 1 && parsed <= 8 ? parsed : 4
}

const editorHost = ref<HTMLElement | null>(null)
const loading = ref(true)
const saving = ref(false)
const savedFlash = ref(false)
const error = ref('')
const isBinary = ref(false)
const detectedLang = ref('Plain Text')
const currentDoc = ref('')
const originalDoc = ref('')
const diagnosticCount = ref(0)
const tabSize = ref<number>(readStoredTabSize())
const cursorLine = ref(1)
const cursorCol = ref(1)
const tabSizeModalOpen = ref(false)
const tabSizeForm = reactive<{ tabSize: number }>({
  tabSize: tabSize.value,
})

const tabSizeFields = computed<DynamicFormField[]>(() => [
  {
    key: 'tabSize',
    label: language('workspace.editor.tab_size_title'),
    type: 'select',
    required: true,
    selectOptions: [2, 4, 6, 8].map((n) => ({
      label: language('workspace.editor.tab_size_spaces', { count: n }),
      value: n,
    })),
    col: 12,
  },
])

function updateTabSizeField(key: string, val: unknown) {
  ;(tabSizeForm as Record<string, unknown>)[key] = Number(val) || 4
}

function openTabSizeModal() {
  tabSizeForm.tabSize = tabSize.value
  tabSizeModalOpen.value = true
}

function saveTabSizeConfig() {
  const nextSize = Math.max(1, Math.min(8, Number(tabSizeForm.tabSize) || 4))
  tabSize.value = nextSize
  if (typeof window !== 'undefined') {
    window.localStorage.setItem(TAB_SIZE_STORAGE_KEY, String(nextSize))
  }
  tabSizeModalOpen.value = false
  if (view) {
    view.dispatch({
      effects: indentCompartment.reconfigure([
        EditorState.tabSize.of(nextSize),
        indentUnit.of(' '.repeat(nextSize)),
      ]),
    })
    updateCursorPosition(view.state)
    view.focus()
  }
}

function updateCursorPosition(state: EditorState) {
  const head = state.selection.main.head
  const line = state.doc.lineAt(head)
  cursorLine.value = line.number
  cursorCol.value = countColumn(line.text, state.tabSize, head - line.from) + 1
}

let view: EditorView | null = null
const languageCompartment = new Compartment()
const themeCompartment = new Compartment()
const indentCompartment = new Compartment()

const oneLightHighlightStyle = HighlightStyle.define([
  { tag: tags.keyword, color: '#a626a4' },
  {
    tag: [tags.name, tags.deleted, tags.character, tags.propertyName, tags.macroName],
    color: '#e45649',
  },
  { tag: [tags.function(tags.variableName), tags.labelName], color: '#4078f2' },
  {
    tag: [tags.color, tags.constant(tags.name), tags.standard(tags.name)],
    color: '#986801',
  },
  { tag: [tags.definition(tags.name), tags.separator], color: '#383a42' },
  {
    tag: [
      tags.typeName,
      tags.className,
      tags.number,
      tags.changed,
      tags.annotation,
      tags.modifier,
      tags.self,
      tags.namespace,
    ],
    color: '#c18401',
  },
  {
    tag: [
      tags.operator,
      tags.operatorKeyword,
      tags.url,
      tags.escape,
      tags.regexp,
      tags.link,
      tags.special(tags.string),
    ],
    color: '#0184bb',
  },
  { tag: [tags.meta, tags.comment], color: '#686b77', fontStyle: 'italic' },
  { tag: tags.strong, fontWeight: 'bold' },
  { tag: tags.emphasis, fontStyle: 'italic' },
  { tag: tags.strikethrough, textDecoration: 'line-through' },
  { tag: tags.link, color: '#686b77', textDecoration: 'underline' },
  { tag: tags.heading, fontWeight: 'bold', color: '#e45649' },
  {
    tag: [tags.atom, tags.bool, tags.special(tags.variableName)],
    color: '#986801',
  },
  { tag: [tags.processingInstruction, tags.string, tags.inserted], color: '#50a14f' },
  { tag: tags.invalid, color: '#dc2626', textDecoration: 'underline wavy' },
])

const darkInvalidHighlightStyle = HighlightStyle.define([
  { tag: tags.invalid, color: '#f87171', textDecoration: 'underline wavy' },
])

const lightThemeExtension = [
  syntaxHighlighting(oneLightHighlightStyle),
  EditorView.theme(
    {
      '&': {
        backgroundColor: '#f8fafc',
        color: '#383a42',
        height: '100%',
        fontSize: '13px',
      },
      '.cm-content': {
        caretColor: '#1d63dc',
      },
      '.cm-cursor, .cm-dropCursor': {
        borderLeftColor: '#1d63dc',
      },
      '&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground, .cm-content ::selection':
        {
          backgroundColor: '#dbeafe',
        },
      '&.cm-focused .cm-matchingBracket, &.cm-focused .cm-nonmatchingBracket': {
        backgroundColor: '#bfdbfe',
      },
      '.cm-gutters': {
        backgroundColor: '#f1f5f9',
        color: '#64748b',
        borderRight: '1px solid #e2e8f0',
      },
      '.cm-activeLine': {
        backgroundColor: '#e2e8f044',
      },
      '.cm-activeLineGutter': {
        backgroundColor: '#e2e8f088',
      },
    },
    { dark: false },
  ),
]

const darkThemeExtension = [
  oneDark,
  syntaxHighlighting(darkInvalidHighlightStyle),
  EditorView.theme(
    {
      '&': {
        backgroundColor: '#0b1120',
        height: '100%',
        fontSize: '13px',
      },
      '.cm-gutters': {
        backgroundColor: '#0f172a',
        borderRight: '1px solid #1e293b',
      },
    },
    { dark: true },
  ),
]

async function saveFile() {
  if (saving.value || isBinary.value) return
  saving.value = true
  error.value = ''
  try {
    await workspaceService.saveFile(props.rootPath, props.filePath, currentDoc.value)
    originalDoc.value = currentDoc.value
    setTabDirty(props.tabId, false)
    savedFlash.value = true
    setTimeout(() => {
      savedFlash.value = false
    }, 1500)
  } catch (err) {
    error.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    saving.value = false
  }
}

async function resolveLanguageExtension(filePath: string) {
  const desc = LanguageDescription.matchFilename(languages, filePath)
  if (!desc) {
    detectedLang.value = 'Plain Text'
    return []
  }
  detectedLang.value = desc.name
  try {
    return await desc.load()
  } catch {
    return []
  }
}

async function mountEditor() {
  loading.value = true
  error.value = ''
  diagnosticCount.value = 0
  isBinary.value = false
  if (view) {
    view.destroy()
    view = null
  }
  try {
    const file = await workspaceService.readFile(props.rootPath, props.filePath)
    if (file.binary) {
      isBinary.value = true
      loading.value = false
      return
    }
    originalDoc.value = file.content
    currentDoc.value = file.content
    setTabDirty(props.tabId, false)

    const langExt = await resolveLanguageExtension(props.filePath)
    loading.value = false

    if (!editorHost.value) return
    const completionSource = createMultiLanguageCompletionSource(() => ({
      rootPath: props.rootPath,
      filePath: props.filePath,
    }))
    const state = EditorState.create({
      doc: file.content,
      extensions: [
        basicSetup,
        indentCompartment.of([
          EditorState.tabSize.of(tabSize.value),
          indentUnit.of(' '.repeat(tabSize.value)),
        ]),
        EditorState.languageData.of(() => [{ autocomplete: completionSource }]),
        autocompletion({ activateOnTyping: true }),
        createEditorHoverExtension(() => ({
          rootPath: props.rootPath,
          filePath: props.filePath,
        })),
        lintGutter(),
        linter(
          (editorView) =>
            runEditorDiagnostics(editorView.state, props.rootPath, props.filePath, (count) => {
              diagnosticCount.value = count
            }),
          { delay: 250 },
        ),
        languageCompartment.of(langExt),
        themeCompartment.of(themeStore.isDark ? darkThemeExtension : lightThemeExtension),
        Prec.highest(
          keymap.of([
            {
              key: 'Tab',
              run: (targetView) => {
                if (acceptCompletion(targetView)) return true
                if (targetView.state.readOnly) return false
                if (targetView.state.selection.ranges.some((r) => !r.empty)) {
                  return indentMore(targetView)
                }
                targetView.dispatch(
                  targetView.state.update(
                    targetView.state.replaceSelection(targetView.state.facet(indentUnit)),
                    { scrollIntoView: true, userEvent: 'input' },
                  ),
                )
                return true
              },
              shift: indentLess,
            },
            {
              key: 'Mod-s',
              run: () => {
                void saveFile()
                return true
              },
            },
          ]),
        ),
        EditorView.updateListener.of((update) => {
          if (update.docChanged) {
            currentDoc.value = update.state.doc.toString()
            setTabDirty(props.tabId, currentDoc.value !== originalDoc.value)
          }
          if (update.selectionSet || update.docChanged) {
            updateCursorPosition(update.state)
            const sel = update.state.selection.main
            if (!sel.empty && editorContainerRef.value) {
              const startLine = update.state.doc.lineAt(sel.from).number
              const endLine = update.state.doc.lineAt(sel.to).number
              const code = update.state.sliceDoc(sel.from, sel.to)
              const coords = update.view.coordsAtPos(sel.to)
              const box = editorContainerRef.value.getBoundingClientRect()
              if (coords && code.trim()) {
                floatingChatBtn.value = {
                  top: Math.max(8, coords.bottom - box.top + 6),
                  left: Math.max(12, Math.min(box.width - 110, coords.left - box.left)),
                  startLine,
                  endLine,
                  code,
                }
              } else {
                floatingChatBtn.value = null
              }
            } else {
              floatingChatBtn.value = null
            }
          }
        }),
      ],
    })
    view = new EditorView({
      state,
      parent: editorHost.value,
    })
    updateCursorPosition(view.state)
  } catch (err) {
    error.value = err instanceof Error ? err.message : language('common.status.error')
    loading.value = false
  }
}

watch(
  () => themeStore.isDark,
  (isDark) => {
    if (!view) return
    view.dispatch({
      effects: themeCompartment.reconfigure(isDark ? darkThemeExtension : lightThemeExtension),
    })
  },
)

watch(
  () => [props.rootPath, props.filePath],
  () => {
    void mountEditor()
  },
)

onMounted(() => {
  void mountEditor()
})

onBeforeUnmount(() => {
  if (view) {
    view.destroy()
    view = null
  }
})
</script>

<template>
  <div class="flex flex-1 flex-col overflow-hidden bg-[#f8fafc] dark:bg-[#0b1120]">
    <div
      class="flex h-9 shrink-0 items-center justify-between border-b border-slate-200/80 px-4 text-xs dark:border-slate-800/80"
    >
      <div class="flex min-w-0 items-center gap-2">
        <img
          :src="getMaterialFileIconUrl(props.filePath)"
          alt=""
          class="size-4 shrink-0"
        />
        <button
          type="button"
          :title="language('common.action.copy_path')"
          class="truncate text-left font-mono text-[11px] text-slate-600 transition hover:text-[#1d63dc] dark:text-slate-300 dark:hover:text-sky-400"
          @click="copyFullPath"
        >
          {{ fullPath }}
        </button>
        <span
          class="shrink-0 rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 text-[10px] font-medium text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
        >
          {{ detectedLang }}
        </span>
      </div>

      <div class="flex items-center gap-2">
        <span
          v-if="diagnosticCount > 0"
          class="inline-flex items-center gap-1 rounded-md border border-red-200 bg-red-50 px-2 py-0.5 text-[11px] font-semibold text-red-600 dark:border-red-900/60 dark:bg-red-950/50 dark:text-red-400"
        >
          <AlertCircle class="size-3.5" />
          <span>{{ language('workspace.editor.syntax_errors_count', { count: diagnosticCount }) }}</span>
        </span>
        <span v-if="error" class="text-[11px] text-red-600 dark:text-red-400">{{ error }}</span>
        <button
          v-if="!isBinary && !loading"
          type="button"
          :disabled="saving || currentDoc === originalDoc"
          class="inline-flex items-center gap-1 rounded-lg bg-[#1d63dc] px-2.5 py-1 text-[11px] font-semibold text-white transition hover:bg-[#1552bc] disabled:opacity-40"
          @click="saveFile"
        >
          <Loader2 v-if="saving" class="size-3 animate-spin" />
          <Check v-else-if="savedFlash" class="size-3" />
          <span>{{
            savedFlash
              ? language('common.status.success')
              : saving
                ? language('common.action.saving')
                : language('common.action.save')
          }}</span>
        </button>
      </div>
    </div>

    <div v-if="loading" class="flex flex-1 items-center justify-center text-xs text-slate-500">
      <Loader2 class="mr-2 size-4 animate-spin" />
      <span>{{ language('common.status.loading') }}</span>
    </div>

    <div
      v-else-if="isBinary"
      class="flex flex-1 items-center justify-center px-6 text-center text-xs text-slate-500 dark:text-slate-400"
    >
      {{ language('workspace.secondary.binary_notice') }}
    </div>

    <div
      ref="editorContainerRef"
      class="relative min-h-0 flex-1 overflow-hidden"
    >
      <div
        ref="editorHost"
        class="h-full w-full overflow-auto"
        @contextmenu.prevent.stop="openEditorContextMenu"
      />
      <button
        v-if="floatingChatBtn"
        type="button"
        :style="{ top: `${floatingChatBtn.top}px`, left: `${floatingChatBtn.left}px` }"
        class="absolute z-30 inline-flex items-center gap-1.5 rounded-lg border border-slate-700 bg-slate-900 px-2.5 py-1 text-xs font-semibold text-white shadow-lg transition hover:bg-slate-800"
        @mousedown.prevent
        @click="sendSelectionToChat"
      >
        <ChatIcon class="size-3.5 text-sky-400" />
        <span>{{ language('workspace.editor.chat_selection') }}</span>
      </button>
    </div>

    <!-- VS Code Style Status Bar Footer -->
    <footer
      v-if="!loading && !isBinary"
      class="flex h-7 shrink-0 items-center justify-end gap-4 border-t border-slate-200/80 bg-[#f1f5f9] px-4 text-[11px] font-medium text-slate-600 tabular-nums select-none dark:border-slate-800/80 dark:bg-[#0b1120] dark:text-slate-400"
    >
      <span>{{ language('workspace.editor.ln_col', { line: cursorLine, col: cursorCol }) }}</span>
      <button
        type="button"
        :title="language('workspace.editor.change_tab_size')"
        class="rounded px-1.5 py-0.5 transition hover:bg-slate-200/70 hover:text-slate-900 dark:hover:bg-slate-800 dark:hover:text-slate-100"
        @click="openTabSizeModal"
      >
        {{ language('workspace.editor.tab_size_label', { size: tabSize }) }}
      </button>
    </footer>

    <!-- Tab Size Modal (DynamicForm) -->
    <Teleport to="body">
      <div
        v-if="tabSizeModalOpen"
        class="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 p-4"
      >
        <form
          class="w-full max-w-sm space-y-4 rounded-2xl border border-slate-200 bg-[#f8fafc] p-5 shadow-xl dark:border-slate-800 dark:bg-[#0b1120]"
          @submit.prevent="saveTabSizeConfig"
        >
          <h3 class="text-sm font-extrabold text-slate-800 dark:text-slate-100">
            {{ language('workspace.editor.tab_size_title') }}
          </h3>
          <DynamicForm
            :fields="tabSizeFields"
            :form-data="tabSizeForm"
            :on-change="updateTabSizeField"
          />
          <div class="flex justify-end gap-2 pt-2">
            <button
              type="button"
              class="rounded-xl border border-slate-300 px-3 py-1.5 text-xs font-semibold text-slate-600 dark:border-slate-700 dark:text-slate-300"
              @click="tabSizeModalOpen = false"
            >
              {{ language('common.action.cancel') }}
            </button>
            <button
              type="submit"
              class="rounded-xl bg-[#1d63dc] px-4 py-1.5 text-xs font-bold text-white transition hover:bg-[#1552bc]"
            >
              {{ language('common.action.save') }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <!-- Choose Target Chat Session Modal (>1 session in scope) -->
    <Teleport to="body">
      <div
        v-if="sessionPickerOpen"
        class="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 p-4"
      >
        <form
          class="w-full max-w-md space-y-4 rounded-2xl border border-slate-200 bg-[#f8fafc] p-5 shadow-xl dark:border-slate-800 dark:bg-[#0b1120]"
          @submit.prevent="confirmSessionPicker"
        >
          <h3 class="text-sm font-extrabold text-slate-800 dark:text-slate-100">
            {{ language('workspace.editor.select_session_title') }}
          </h3>
          <DynamicForm
            :fields="sessionPickerFields"
            :form-data="sessionPickerForm"
            :on-change="updateSessionPickerField"
          />
          <div class="flex justify-end gap-2 pt-2">
            <button
              type="button"
              class="rounded-xl border border-slate-300 px-3 py-1.5 text-xs font-semibold text-slate-600 dark:border-slate-700 dark:text-slate-300"
              @click="sessionPickerOpen = false; pendingSnippet = null"
            >
              {{ language('common.action.cancel') }}
            </button>
            <button
              type="submit"
              class="rounded-xl bg-[#1d63dc] px-4 py-1.5 text-xs font-bold text-white transition hover:bg-[#1552bc]"
            >
              {{ language('workspace.editor.attach_to_session') }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>
  </div>
</template>
