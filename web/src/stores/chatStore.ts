import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { chatService } from '@/services/chat.service'
import { useLanguageStore } from '@/stores/languageStore'
import { useTabStore } from '@/stores/tabStore'
import type { AgentTraceData } from '@/components/chat/AgentTraceBlock.vue'
import type { AgentResultItem, AssistantBlock } from '@/components/chat/ChatResultListBlock.vue'

export interface ChatMessage {
  id: string
  role: 'user' | 'assistant'
  text: string
  heading?: string
  highlights?: string[]
  results?: AgentResultItem[]
  trace?: AgentTraceData
  blocks?: AssistantBlock[]
  createdAt: string
}

export interface ChatSession {
  id: string
  title: string
  targetFolder?: string
  messages: ChatMessage[]
}

const INITIAL_SESSIONS: ChatSession[] = []

export interface ProjectEntry {
  path: string
  name: string
}

const PROJECTS_STORAGE_KEY = 'kancil-projects'

function loadStoredProjects(): ProjectEntry[] {
  if (typeof localStorage === 'undefined') return []
  try {
    const raw = localStorage.getItem(PROJECTS_STORAGE_KEY)
    if (!raw) return []
    const parsed = JSON.parse(raw)
    if (!Array.isArray(parsed)) return []
    return parsed.filter((p) => p && typeof p.path === 'string' && p.path.trim())
  } catch {
    return []
  }
}

function saveStoredProjects(items: ProjectEntry[]) {
  if (typeof localStorage === 'undefined') return
  localStorage.setItem(PROJECTS_STORAGE_KEY, JSON.stringify(items))
}

function extractFolderName(folderPath: string): string {
  const parts = folderPath.replace(/\\/g, '/').split('/').filter(Boolean)
  return parts[parts.length - 1] || folderPath
}

export const useChatStore = defineStore('chat', () => {
  const sessions = ref<ChatSession[]>(INITIAL_SESSIONS)
  const projects = ref<ProjectEntry[]>(loadStoredProjects())
  const activeSessionId = ref<string | null>(null)
  const activeTargetFolder = ref<string | null>(null)
  const thinkMode = ref(false)
  const isResponding = ref(false)

  const activeSession = computed(
    () => sessions.value.find((s) => s.id === activeSessionId.value) ?? null,
  )

  const currentFolder = computed(
    () => activeSession.value?.targetFolder ?? activeTargetFolder.value ?? null,
  )

  const hasActiveMessages = computed(() => (activeSession.value?.messages.length ?? 0) > 0)

  function startNewChat() {
    activeSessionId.value = null
    activeTargetFolder.value = null
  }

  function addProject(folderPath: string) {
    const clean = folderPath.trim()
    if (!clean) return
    const existing = projects.value.find((p) => p.path === clean)
    if (!existing) {
      projects.value.unshift({
        path: clean,
        name: extractFolderName(clean),
      })
      saveStoredProjects(projects.value)
    }
  }

  function removeProject(folderPath: string) {
    projects.value = projects.value.filter((p) => p.path !== folderPath)
    saveStoredProjects(projects.value)
    if (activeTargetFolder.value === folderPath) {
      activeTargetFolder.value = null
    }
  }

  function selectProject(folderPath: string) {
    const clean = folderPath.trim()
    if (!clean) return
    addProject(clean)
    activeSessionId.value = null
    activeTargetFolder.value = clean
  }

  function startFolderChat(folderPath: string) {
    const clean = folderPath.trim()
    activeSessionId.value = null
    activeTargetFolder.value = clean || null
    if (clean) {
      addProject(clean)
    }
  }

  async function loadSessions(projectPath = '') {
    const clean = projectPath.trim()
    try {
      const list = await chatService.listSessions(clean)
      const tabStore = useTabStore()
      for (const s of list) {
        const existing = sessions.value.find((item) => item.id === s.id)
        if (existing) {
          existing.title = s.title
          existing.targetFolder = s.project_path || undefined
        } else {
          sessions.value.push({
            id: s.id,
            title: s.title,
            targetFolder: s.project_path || undefined,
            messages: [],
          })
        }
      }
      tabStore.syncRegisteredChatTabs(clean || null, list)
      if (!activeSessionId.value && list[0]) {
        await selectSession(list[0].id)
      }
    } catch {
      // ignore non-blocking load error
    }
  }

  async function selectSession(id: string) {
    activeSessionId.value = id
    const found = sessions.value.find((s) => s.id === id)
    activeTargetFolder.value = found?.targetFolder ?? null
    if (found && found.messages.length === 0) {
      try {
        const msgs = await chatService.listMessages(id)
        found.messages = msgs.map((m) => ({
          id: String(m.id),
          role: m.role === 'assistant' ? 'assistant' : 'user',
          text: m.content,
          createdAt: m.created_at || '',
        }))
      } catch {
        // ignore non-blocking load error
      }
    }
  }

  async function sendMessage(rawText: string) {
    const text = rawText.trim()
    if (!text) return

    const tabStore = useTabStore()
    const { languageCode } = useLanguageStore()
    const currentTabId = tabStore.activeTabId
    const projectPath = activeTargetFolder.value || ''

    let target = activeSession.value
    let isFirstPrompt = false

    if (!target) {
      isFirstPrompt = true
      const created = await chatService.createSession({
        project_path: projectPath,
        title: 'New Chat',
      })
      target = {
        id: created.id,
        title: created.title,
        targetFolder: created.project_path || undefined,
        messages: [],
      }
      sessions.value.unshift(target)
      activeSessionId.value = created.id
      if (currentTabId) {
        tabStore.setTabSessionAndTitle(currentTabId, created.id, '', true)
      }
    }

    target.messages.push({
      id: `u-${Date.now()}`,
      role: 'user',
      text,
      createdAt: 'Just now',
    })

    const msgId = `a-${Date.now()}`
    const assistantMsg: ChatMessage = {
      id: msgId,
      role: 'assistant',
      text: '',
      trace: {
        thinkingStatus: 'thinking',
        reasoningSummary: '',
        reasoningSteps: [],
        toolCalls: [],
      },
      createdAt: 'Just now',
    }
    target.messages.push(assistantMsg)
    isResponding.value = true

    const getMsg = () => target.messages.find((m) => m.id === msgId)

    const titlePromise =
      isFirstPrompt && currentTabId
        ? chatService
            .generateTitle(target.id, text, languageCode)
            .then((newTitle) => {
              target.title = newTitle
              tabStore.setTabTitleGenerating(currentTabId, false, newTitle)
            })
            .catch(() => {
              const fallback = text.length > 32 ? `${text.slice(0, 32)}...` : text
              target.title = fallback
              tabStore.setTabTitleGenerating(currentTabId, false, fallback)
            })
        : Promise.resolve()

    const replyPromise = chatService
      .sendMessage(target.id, text)
      .then((res) => {
        const current = getMsg()
        if (current) {
          current.trace = {
            thinkingStatus: 'completed',
            reasoningSummary: '',
            reasoningSteps: [],
            toolCalls: [],
          }
          current.heading = target.title || 'Kancil AI'
          current.text = res.assistant_message.content
        }
      })
      .catch((err) => {
        const current = getMsg()
        if (current) {
          current.trace = {
            thinkingStatus: 'completed',
            reasoningSummary: '',
            reasoningSteps: [],
            toolCalls: [],
          }
          current.text = err instanceof Error ? err.message : 'Request failed'
        }
      })

    await Promise.all([titlePromise, replyPromise])
    isResponding.value = false
  }

  return {
    sessions,
    projects,
    activeSessionId,
    activeTargetFolder,
    activeSession,
    currentFolder,
    hasActiveMessages,
    thinkMode,
    isResponding,
    addProject,
    removeProject,
    selectProject,
    loadSessions,
    startNewChat,
    startFolderChat,
    selectSession,
    sendMessage,
  }
})
