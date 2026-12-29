import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

export type WorkspaceTabKind = 'chat' | 'code' | 'image' | 'markdown'

export interface WorkspaceTab {
  id: string
  kind: WorkspaceTabKind
  title: string
  filePath?: string
  rootPath?: string
  sessionId?: string
  dirty?: boolean
}

const IMAGE_EXTENSIONS = new Set([
  'png',
  'jpg',
  'jpeg',
  'gif',
  'webp',
  'svg',
  'ico',
  'bmp',
  'avif',
])

const MARKDOWN_EXTENSIONS = new Set(['md', 'markdown', 'mdx'])

export function getFileExtension(filePath: string): string {
  const base = filePath.split('/').pop() ?? filePath
  const dot = base.lastIndexOf('.')
  if (dot <= 0 || dot === base.length - 1) return ''
  return base.slice(dot + 1).toLowerCase()
}

export function detectTabKind(filePath: string): WorkspaceTabKind {
  const ext = getFileExtension(filePath)
  if (IMAGE_EXTENSIONS.has(ext)) return 'image'
  if (MARKDOWN_EXTENSIONS.has(ext)) return 'markdown'
  return 'code'
}

export const useTabStore = defineStore('workspaceTabs', () => {
  const tabs = ref<WorkspaceTab[]>([
    {
      id: 'chat-default',
      kind: 'chat',
      title: 'Chat AI',
    },
  ])
  const activeTabId = ref<string>('chat-default')

  const activeTab = computed(
    () => tabs.value.find((t) => t.id === activeTabId.value) ?? tabs.value[0] ?? null,
  )

  function setActiveTab(id: string) {
    if (tabs.value.some((t) => t.id === id)) {
      activeTabId.value = id
    }
  }

  function addChatTab(title = 'Chat AI', sessionId?: string): WorkspaceTab {
    const id = `chat-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`
    const tab: WorkspaceTab = {
      id,
      kind: 'chat',
      title,
      sessionId,
    }
    tabs.value.push(tab)
    activeTabId.value = id
    return tab
  }

  function ensureChatTabActive(title?: string, sessionId?: string) {
    const current = activeTab.value
    if (current && current.kind === 'chat') {
      if (title) current.title = title
      if (sessionId !== undefined) current.sessionId = sessionId
      return
    }
    const existingChat = tabs.value.find((t) => t.kind === 'chat')
    if (existingChat) {
      if (title) existingChat.title = title
      if (sessionId !== undefined) existingChat.sessionId = sessionId
      activeTabId.value = existingChat.id
      return
    }
    addChatTab(title || 'Chat AI', sessionId)
  }

  function openFileTab(rootPath: string, filePath: string, fileName?: string): WorkspaceTab {
    const existing = tabs.value.find(
      (t) => t.kind !== 'chat' && t.filePath === filePath && (t.rootPath || '') === (rootPath || ''),
    )
    if (existing) {
      activeTabId.value = existing.id
      return existing
    }
    const kind = detectTabKind(filePath)
    const title = fileName || filePath.split('/').pop() || filePath
    const id = `file-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`
    const tab: WorkspaceTab = {
      id,
      kind,
      title,
      filePath,
      rootPath,
      dirty: false,
    }
    tabs.value.push(tab)
    activeTabId.value = id
    return tab
  }

  function setTabDirty(id: string, dirty: boolean) {
    const tab = tabs.value.find((t) => t.id === id)
    if (tab) {
      tab.dirty = dirty
    }
  }

  function reorderTabs(fromIndex: number, toIndex: number) {
    if (
      fromIndex === toIndex ||
      fromIndex < 0 ||
      toIndex < 0 ||
      fromIndex >= tabs.value.length ||
      toIndex >= tabs.value.length
    ) {
      return
    }
    const [moved] = tabs.value.splice(fromIndex, 1)
    if (!moved) return
    tabs.value.splice(toIndex, 0, moved)
  }

  function closeTab(id: string) {
    const idx = tabs.value.findIndex((t) => t.id === id)
    if (idx === -1) return
    tabs.value.splice(idx, 1)
    if (!tabs.value.length) {
      activeTabId.value = ''
      return
    }
    if (activeTabId.value === id) {
      const next = tabs.value[Math.max(0, idx - 1)] ?? tabs.value[0]
      if (next) activeTabId.value = next.id
    }
  }

  return {
    tabs,
    activeTabId,
    activeTab,
    setActiveTab,
    addChatTab,
    ensureChatTabActive,
    openFileTab,
    setTabDirty,
    reorderTabs,
    closeTab,
  }
})
