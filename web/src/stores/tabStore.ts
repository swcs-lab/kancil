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
  titleGenerating?: boolean
}

export const NO_PROJECT_SCOPE = '__no_project__'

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

function scopeKeyFor(projectPath?: string | null): string {
  const clean = (projectPath || '').trim()
  return clean || NO_PROJECT_SCOPE
}

export const useTabStore = defineStore('workspaceTabs', () => {
  const activeScope = ref<string>(NO_PROJECT_SCOPE)
  const tabsByScope = ref<Record<string, WorkspaceTab[]>>({
    [NO_PROJECT_SCOPE]: [
      {
        id: 'chat-default',
        kind: 'chat',
        title: '',
      },
    ],
  })
  const activeTabIdByScope = ref<Record<string, string>>({
    [NO_PROJECT_SCOPE]: 'chat-default',
  })

  const tabs = computed(() => tabsByScope.value[activeScope.value] ?? [])
  const activeTabId = computed(() => activeTabIdByScope.value[activeScope.value] ?? '')
  const activeTab = computed(
    () => tabs.value.find((t) => t.id === activeTabId.value) ?? tabs.value[0] ?? null,
  )

  function ensureScope(key: string): WorkspaceTab[] {
    if (!tabsByScope.value[key]) {
      const initialId = `chat-${Date.now()}-${Math.random().toString(36).slice(2, 5)}`
      tabsByScope.value[key] = [
        {
          id: initialId,
          kind: 'chat',
          title: '',
        },
      ]
      activeTabIdByScope.value[key] = initialId
    }
    return tabsByScope.value[key]
  }

  function switchScope(projectPath?: string | null) {
    const key = scopeKeyFor(projectPath)
    ensureScope(key)
    activeScope.value = key
  }

  function syncRegisteredChatTabs(
    projectPath: string | null | undefined,
    sessions: Array<{ id: string; title: string }>,
  ) {
    const key = scopeKeyFor(projectPath)
    const list = ensureScope(key)

    // Remove untouched placeholder tab when registered sessions exist on refresh
    if (sessions.length > 0) {
      const hasOnlyPlaceholder =
        list.length === 1 && list[0]?.kind === 'chat' && !list[0].sessionId && !list[0].title
      if (hasOnlyPlaceholder) {
        list.splice(0, list.length)
      }
    }

    for (const s of sessions) {
      const existing = list.find((t) => t.kind === 'chat' && t.sessionId === s.id)
      if (existing) {
        if (!existing.titleGenerating && s.title) {
          existing.title = s.title
        }
      } else {
        list.push({
          id: `chat-reg-${s.id}`,
          kind: 'chat',
          title: s.title,
          sessionId: s.id,
        })
      }
    }

    if (list.length > 0 && !list.some((t) => t.id === activeTabIdByScope.value[key])) {
      activeTabIdByScope.value[key] = list[0]?.id ?? ''
    }
  }

  function setActiveTab(id: string) {
    const list = ensureScope(activeScope.value)
    if (list.some((t) => t.id === id)) {
      activeTabIdByScope.value[activeScope.value] = id
    }
  }

  function addChatTab(title = '', sessionId?: string): WorkspaceTab {
    const list = ensureScope(activeScope.value)
    const id = `chat-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`
    const tab: WorkspaceTab = {
      id,
      kind: 'chat',
      title,
      sessionId,
    }
    list.push(tab)
    activeTabIdByScope.value[activeScope.value] = id
    return tab
  }

  function ensureChatTabActive(title = '', sessionId?: string) {
    const current = activeTab.value
    if (current && current.kind === 'chat') {
      if (title) current.title = title
      if (sessionId !== undefined) current.sessionId = sessionId
      return
    }
    const list = ensureScope(activeScope.value)
    const existingChat = list.find((t) => t.kind === 'chat')
    if (existingChat) {
      if (title) existingChat.title = title
      if (sessionId !== undefined) existingChat.sessionId = sessionId
      activeTabIdByScope.value[activeScope.value] = existingChat.id
      return
    }
    addChatTab(title, sessionId)
  }

  function setTabSessionAndTitle(
    tabId: string,
    sessionId: string,
    title?: string,
    titleGenerating?: boolean,
  ) {
    for (const list of Object.values(tabsByScope.value)) {
      const tab = list.find((t) => t.id === tabId)
      if (tab) {
        tab.sessionId = sessionId
        if (title !== undefined) tab.title = title
        if (titleGenerating !== undefined) tab.titleGenerating = titleGenerating
        return
      }
    }
  }

  function setTabTitleGenerating(tabId: string, generating: boolean, title?: string) {
    for (const list of Object.values(tabsByScope.value)) {
      const tab = list.find((t) => t.id === tabId)
      if (tab) {
        tab.titleGenerating = generating
        if (title !== undefined) tab.title = title
        return
      }
    }
  }

  function openOrFocusChatSessionTab(sessionId: string, title: string) {
    switchScope(null)
    const list = ensureScope(NO_PROJECT_SCOPE)
    const existing = list.find((t) => t.kind === 'chat' && t.sessionId === sessionId)
    if (existing) {
      activeTabIdByScope.value[NO_PROJECT_SCOPE] = existing.id
      return
    }
    const id = `chat-reg-${sessionId}`
    list.push({
      id,
      kind: 'chat',
      title,
      sessionId,
    })
    activeTabIdByScope.value[NO_PROJECT_SCOPE] = id
  }

  function removeSessionTab(sessionId: string) {
    for (const [scope, list] of Object.entries(tabsByScope.value)) {
      const idx = list.findIndex((t) => t.kind === 'chat' && t.sessionId === sessionId)
      if (idx !== -1) {
        list.splice(idx, 1)
        if (activeTabIdByScope.value[scope] === `chat-reg-${sessionId}`) {
          activeTabIdByScope.value[scope] = list[0]?.id ?? ''
        }
      }
    }
  }

  function openFileTab(rootPath: string, filePath: string, fileName?: string): WorkspaceTab {
    const key = scopeKeyFor(rootPath)
    switchScope(rootPath)
    const list = ensureScope(key)
    const existing = list.find(
      (t) => t.kind !== 'chat' && t.filePath === filePath && (t.rootPath || '') === (rootPath || ''),
    )
    if (existing) {
      activeTabIdByScope.value[key] = existing.id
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
    list.push(tab)
    activeTabIdByScope.value[key] = id
    return tab
  }

  function setTabDirty(id: string, dirty: boolean) {
    const tab = tabs.value.find((t) => t.id === id)
    if (tab) {
      tab.dirty = dirty
    }
  }

  function reorderTabs(fromIndex: number, toIndex: number) {
    const list = ensureScope(activeScope.value)
    if (
      fromIndex === toIndex ||
      fromIndex < 0 ||
      toIndex < 0 ||
      fromIndex >= list.length ||
      toIndex >= list.length
    ) {
      return
    }
    const [moved] = list.splice(fromIndex, 1)
    if (!moved) return
    list.splice(toIndex, 0, moved)
  }

  function closeTab(id: string) {
    const list = ensureScope(activeScope.value)
    const idx = list.findIndex((t) => t.id === id)
    if (idx === -1) return
    list.splice(idx, 1)
    if (!list.length) {
      activeTabIdByScope.value[activeScope.value] = ''
      return
    }
    if (activeTabIdByScope.value[activeScope.value] === id) {
      const next = list[Math.max(0, idx - 1)] ?? list[0]
      if (next) activeTabIdByScope.value[activeScope.value] = next.id
    }
  }

  return {
    activeScope,
    tabs,
    activeTabId,
    activeTab,
    switchScope,
    syncRegisteredChatTabs,
    setActiveTab,
    addChatTab,
    ensureChatTabActive,
    setTabSessionAndTitle,
    setTabTitleGenerating,
    openOrFocusChatSessionTab,
    removeSessionTab,
    openFileTab,
    setTabDirty,
    reorderTabs,
    closeTab,
  }
})
