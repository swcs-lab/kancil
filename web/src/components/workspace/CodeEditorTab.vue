<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { basicSetup, EditorView } from 'codemirror'
import { selectAll } from '@codemirror/commands'
import { Compartment, EditorState } from '@codemirror/state'
import { keymap } from '@codemirror/view'
import { LanguageDescription } from '@codemirror/language'
import { languages } from '@codemirror/language-data'
import { oneDark } from '@codemirror/theme-one-dark'
import {
  HiOutlineArrowPath as Loader2,
  HiOutlineChatBubbleLeftRight as ChatIcon,
  HiOutlineCheck as Check,
} from 'vue-icons-plus/hi2'
import { workspaceService } from '@/services/workspace.service'
import { useChatStore } from '@/stores/chatStore'
import { useContextMenuStore } from '@/stores/contextMenuStore'
import { useLanguageStore } from '@/stores/languageStore'
import { useTabStore } from '@/stores/tabStore'
import { useThemeStore } from '@/stores/themeStore'
import { useToastStore } from '@/stores/toastStore'
import { getMaterialFileIconUrl } from '@/utils/materialIcons'

const props = defineProps<{
  tabId: string
  rootPath: string
  filePath: string
}>()

const { language } = useLanguageStore()
const { showMenu } = useContextMenuStore()
const chatStore = useChatStore()
const { setTabDirty, ensureChatTabActive } = useTabStore()

const editorContainerRef = ref<HTMLElement | null>(null)
const floatingChatBtn = ref<{
  top: number
  left: number
  startLine: number
  endLine: number
  code: string
} | null>(null)

function sendSelectionToChat() {
  const btn = floatingChatBtn.value
  if (!btn) return
  const fileName = props.filePath.split('/').pop() || props.filePath
  chatStore.attachCodeSnippet({
    filePath: props.filePath,
    fileName,
    startLine: btn.startLine,
    endLine: btn.endLine,
    code: btn.code,
  })
  floatingChatBtn.value = null
  ensureChatTabActive('')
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

const editorHost = ref<HTMLElement | null>(null)
const loading = ref(true)
const saving = ref(false)
const savedFlash = ref(false)
const error = ref('')
const isBinary = ref(false)
const detectedLang = ref('Plain Text')
const currentDoc = ref('')
const originalDoc = ref('')

let view: EditorView | null = null
const languageCompartment = new Compartment()
const themeCompartment = new Compartment()

const lightTheme = EditorView.theme(
  {
    '&': {
      backgroundColor: '#f8fafc',
      color: '#0f172a',
      height: '100%',
      fontSize: '13px',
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
)

const darkThemeExtension = [
  oneDark,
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
    const state = EditorState.create({
      doc: file.content,
      extensions: [
        basicSetup,
        languageCompartment.of(langExt),
        themeCompartment.of(themeStore.isDark ? darkThemeExtension : lightTheme),
        keymap.of([
          {
            key: 'Mod-s',
            run: () => {
              void saveFile()
              return true
            },
          },
        ]),
        EditorView.updateListener.of((update) => {
          if (update.docChanged) {
            currentDoc.value = update.state.doc.toString()
            setTabDirty(props.tabId, currentDoc.value !== originalDoc.value)
          }
          if (update.selectionSet || update.docChanged) {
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
      effects: themeCompartment.reconfigure(isDark ? darkThemeExtension : lightTheme),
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
  </div>
</template>
