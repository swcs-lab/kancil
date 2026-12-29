import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { workspaceService } from '@/services/workspace.service'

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

function scopeKeyFor(projectId?: string | null): string {
  const clean = (projectId || '').trim()
  return clean || NO_PROJECT_SCOPE
}

function projectIdFromScope(key: string): string | null {
  return key === NO_PROJECT_SCOPE ? null : key
}

export const useTabStore = defineStore('workspaceTabs', () => {
  const activeScope = ref<string>(NO_PROJECT_SCOPE)
  const pendingNewChatDraft = ref(false)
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

  function persistReorder(scopeKey: string) {
    const list = tabsByScope.value[scopeKey] ?? []
    const projId = projectIdFromScope(scopeKey)
    const persistable = list.filter((t) => t.kind !== 'chat' || Boolean(t.sessionId))
    if (!persistable.length) return
    void workspaceService
      .reorderTabs({
        project_id: projId,
        tab_ids: persistable.map((t) => t.id),
        active_tab_id: activeTabIdByScope.value[scopeKey] ?? '',
        tabs: persistable.map((t) => ({
          id: t.id,
          project_id: projId,
          kind: t.kind,
          title: t.title || 'New Chat',
          file_path: t.filePath || '',
          session_id: t.sessionId || '',
        })),
      })
      .catch(() => {})
  }

  function persistSingleTab(scopeKey: string, tab: WorkspaceTab, index: number, isActive: boolean) {
    if (tab.kind === 'chat' && !tab.sessionId) return
    void workspaceService
      .upsertTab({
        id: tab.id,
        project_id: projectIdFromScope(scopeKey),
        kind: tab.kind,
        title: tab.title || 'New Chat',
        file_path: tab.filePath || '',
        session_id: tab.sessionId || '',
        sort_order: index,
        is_active: isActive,
      })
      .catch(() => {})
  }

  async function loadTabsForScope(projectId?: string | null, rootPath?: string) {
    const key = scopeKeyFor(projectId)
    const projId = projectIdFromScope(key)
    try {
      const saved = await workspaceService.listTabs(projId)
      if (!saved.length) return

      const list = ensureScope(key)
      const hasOnlyPlaceholder =
        list.length === 1 && list[0]?.kind === 'chat' && !list[0].sessionId && !list[0].title
      if (hasOnlyPlaceholder) {
        list.splice(0, list.length)
      }

      for (const s of saved) {
        const idx = list.findIndex((t) => t.id === s.id)
        const mapped: WorkspaceTab = {
          id: s.id,
          kind: s.kind,
          title: s.title,
          filePath: s.file_path || undefined,
          rootPath: rootPath || undefined,
          sessionId: s.session_id || undefined,
          dirty: false,
        }
        if (idx === -1) {
          list.push(mapped)
        } else {
          list[idx] = { ...list[idx], ...mapped }
        }
        if (s.is_active) {
          activeTabIdByScope.value[key] = s.id
        }
      }

      // Enforce persisted sort_order
      const orderMap = new Map(saved.map((s, i) => [s.id, i]))
      list.sort((a, b) => (orderMap.get(a.id) ?? 9999) - (orderMap.get(b.id) ?? 9999))

      if (list.length > 0 && !list.some((t) => t.id === activeTabIdByScope.value[key])) {
        activeTabIdByScope.value[key] = list[0]?.id ?? ''
      }
    } catch {
      // ignore non-blocking load error
    }
  }

  function switchScope(projectId?: string | null) {
    const key = scopeKeyFor(projectId)
    ensureScope(key)
    activeScope.value = key
  }

  function syncRegisteredChatTabs(
    projectId: string | null | undefined,
    sessions: Array<{ id: string; title: string }>,
  ) {
    const key = scopeKeyFor(projectId)
    const list = ensureScope(key)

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
        const newTab: WorkspaceTab = {
          id: `chat-reg-${s.id}`,
          kind: 'chat',
          title: s.title,
          sessionId: s.id,
        }
        list.push(newTab)
        const idx = list.length - 1
        const isAct =
          !activeTabIdByScope.value[key] || activeTabIdByScope.value[key] === newTab.id
        if (isAct) {
          activeTabIdByScope.value[key] = newTab.id
        }
        persistSingleTab(key, newTab, idx, isAct)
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
      persistReorder(activeScope.value)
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
    for (const [scopeKey, list] of Object.entries(tabsByScope.value)) {
      const idx = list.findIndex((t) => t.id === tabId)
      if (idx !== -1) {
        const tab = list[idx]
        if (!tab) return
        tab.sessionId = sessionId
        if (title !== undefined) tab.title = title
        if (titleGenerating !== undefined) tab.titleGenerating = titleGenerating
        persistSingleTab(scopeKey, tab, idx, activeTabIdByScope.value[scopeKey] === tab.id)
        return
      }
    }
  }

  function setTabTitleGenerating(tabId: string, generating: boolean, title?: string) {
    for (const [scopeKey, list] of Object.entries(tabsByScope.value)) {
      const idx = list.findIndex((t) => t.id === tabId)
      if (idx !== -1) {
        const tab = list[idx]
        if (!tab) return
        tab.titleGenerating = generating
        if (title !== undefined) tab.title = title
        if (!generating && tab.sessionId) {
          persistSingleTab(scopeKey, tab, idx, activeTabIdByScope.value[scopeKey] === tab.id)
        }
        return
      }
    }
  }

  function openOrReuseNewChatTab(): WorkspaceTab {
    switchScope(null)
    const list = ensureScope(NO_PROJECT_SCOPE)
    const existingEmpty = list.find((t) => t.kind === 'chat' && !t.sessionId)
    if (existingEmpty) {
      activeTabIdByScope.value[NO_PROJECT_SCOPE] = existingEmpty.id
      return existingEmpty
    }
    return addChatTab('')
  }

  function openOrFocusChatSessionTab(
    sessionId: string,
    title: string,
    projectId: string | null = null,
  ) {
    const key = scopeKeyFor(projectId)
    switchScope(projectId)
    const list = ensureScope(key)
    const existing = list.find((t) => t.kind === 'chat' && t.sessionId === sessionId)
    if (existing) {
      activeTabIdByScope.value[key] = existing.id
      persistReorder(key)
      return
    }
    const id = `chat-reg-${sessionId}`
    const tab: WorkspaceTab = {
      id,
      kind: 'chat',
      title,
      sessionId,
    }
    list.push(tab)
    activeTabIdByScope.value[key] = id
    persistSingleTab(key, tab, list.length - 1, true)
  }

  function removeSessionTab(sessionId: string) {
    for (const [scope, list] of Object.entries(tabsByScope.value)) {
      const idx = list.findIndex((t) => t.kind === 'chat' && t.sessionId === sessionId)
      if (idx !== -1) {
        const removed = list[idx]
        list.splice(idx, 1)
        if (removed) {
          void workspaceService.deleteTab(removed.id).catch(() => {})
        }
        if (activeTabIdByScope.value[scope] === removed?.id) {
          activeTabIdByScope.value[scope] = list[0]?.id ?? ''
          persistReorder(scope)
        }
      }
    }
  }

  function openFileTab(
    projectId: string | null,
    rootPath: string,
    filePath: string,
    fileName?: string,
  ): WorkspaceTab {
    const key = scopeKeyFor(projectId)
    switchScope(projectId)
    const list = ensureScope(key)
    const existing = list.find(
      (t) => t.kind !== 'chat' && t.filePath === filePath && (t.rootPath || '') === (rootPath || ''),
    )
    if (existing) {
      activeTabIdByScope.value[key] = existing.id
      persistReorder(key)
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
    persistSingleTab(key, tab, list.length - 1, true)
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
    persistReorder(activeScope.value)
  }

  function closeTab(id: string) {
    const list = ensureScope(activeScope.value)
    const idx = list.findIndex((t) => t.id === id)
    if (idx === -1) return
    list.splice(idx, 1)
    void workspaceService.deleteTab(id).catch(() => {})
    if (!list.length) {
      activeTabIdByScope.value[activeScope.value] = ''
      return
    }
    if (activeTabIdByScope.value[activeScope.value] === id) {
      const next = list[Math.max(0, idx - 1)] ?? list[0]
      if (next) activeTabIdByScope.value[activeScope.value] = next.id
    }
    persistReorder(activeScope.value)
  }

  function closeOtherTabs(keepId: string) {
    const list = ensureScope(activeScope.value)
    const toRemove = list.filter((t) => t.id !== keepId)
    for (const t of toRemove) {
      void workspaceService.deleteTab(t.id).catch(() => {})
    }
    tabsByScope.value[activeScope.value] = list.filter((t) => t.id === keepId)
    if (tabsByScope.value[activeScope.value]?.length) {
      activeTabIdByScope.value[activeScope.value] = keepId
      persistReorder(activeScope.value)
    } else {
      activeTabIdByScope.value[activeScope.value] = ''
    }
  }

  function closeAllTabs() {
    const list = ensureScope(activeScope.value)
    for (const t of list) {
      void workspaceService.deleteTab(t.id).catch(() => {})
    }
    tabsByScope.value[activeScope.value] = []
    activeTabIdByScope.value[activeScope.value] = ''
  }

  function setPendingNewChatDraft(value: boolean) {
    pendingNewChatDraft.value = value
  }

  return {
    activeScope,
    pendingNewChatDraft,
    setPendingNewChatDraft,
    tabs,
    activeTabId,
    activeTab,
    loadTabsForScope,
    switchScope,
    syncRegisteredChatTabs,
    setActiveTab,
    addChatTab,
    ensureChatTabActive,
    openOrReuseNewChatTab,
    setTabSessionAndTitle,
    setTabTitleGenerating,
    openOrFocusChatSessionTab,
    removeSessionTab,
    openFileTab,
    setTabDirty,
    reorderTabs,
    closeTab,
    closeOtherTabs,
    closeAllTabs,
  }
})
