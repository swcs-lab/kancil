import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import {
  chatService,
  parseTraceJSON,
  type ChatTracePayload,
} from '@/services/chat.service'
import { useLanguageStore } from '@/stores/languageStore'
import { useTabStore } from '@/stores/tabStore'
import type { AgentToolCall, AgentTraceData } from '@/components/chat/AgentTraceBlock.vue'
import type { AgentResultItem, AssistantBlock } from '@/components/chat/ChatResultListBlock.vue'

export interface ChatMessage {
  id: string
  role: 'user' | 'assistant'
  text: string
  heading?: string
  highlights?: string[]
  results?: AgentResultItem[]
  trace?: AgentTraceData
  traceMeta?: ChatTracePayload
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

export function formatTraceDuration(ms: number): string {
  if (!Number.isFinite(ms) || ms <= 0) return '0ms'
  if (ms < 1000) return `${Math.round(ms)}ms`
  if (ms < 60000) return `${(ms / 1000).toFixed(1)}s`
  if (ms < 3600000) {
    const m = Math.floor(ms / 60000)
    const s = Math.round((ms % 60000) / 1000)
    return `${m}m ${s}s`
  }
  const h = Math.floor(ms / 3600000)
  const m = Math.floor((ms % 3600000) / 60000)
  return `${h}h ${m}m`
}

export const useChatStore = defineStore('chat', () => {
  const sessions = ref<ChatSession[]>(INITIAL_SESSIONS)
  const projects = ref<ProjectEntry[]>(loadStoredProjects())
  const activeSessionId = ref<string | null>(null)
  const activeTargetFolder = ref<string | null>(null)
  const isResponding = ref(false)

  const activeSession = computed(
    () => sessions.value.find((s) => s.id === activeSessionId.value) ?? null,
  )

  const noProjectSessions = computed(() =>
    sessions.value.filter((s) => !s.targetFolder),
  )

  const sessionMetrics = computed(() => {
    const msgs = activeSession.value?.messages ?? []
    let promptTokens = 0
    let completionTokens = 0
    let thinkingChars = 0
    let reasoningChars = 0
    let toolCallsCount = 0
    let cachedTokens = 0
    const models = new Set<string>()

    for (const m of msgs) {
      if (m.traceMeta) {
        promptTokens += m.traceMeta.prompt_tokens || 0
        completionTokens += m.traceMeta.completion_tokens || 0
        thinkingChars += m.traceMeta.thinking_chars || 0
        reasoningChars += m.traceMeta.reasoning_chars || 0
        toolCallsCount += m.traceMeta.tool_calls_count || 0
        cachedTokens += m.traceMeta.cached_tokens || 0
        if (m.traceMeta.model) {
          models.add(m.traceMeta.model)
        }
      } else {
        promptTokens += Math.ceil((m.text?.length || 0) / 4)
      }
    }

    const totalTokens = promptTokens + completionTokens
    const contextMax = 128000
    const contextPercent = Math.min(100, Math.round((totalTokens / contextMax) * 100))

    return {
      totalTokens,
      contextMax,
      contextPercent,
      thinkingChars,
      reasoningChars,
      toolCallsCount,
      cachedTokens,
      models: Array.from(models),
    }
  })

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
        const { language } = useLanguageStore()
        const msgs = await chatService.listMessages(id)
        found.messages = msgs.map((m) => {
          const parsedMeta = parseTraceJSON(m.trace_json)
          let trace: AgentTraceData | undefined
          if (
            parsedMeta &&
            (parsedMeta.thinking_steps.length > 0 ||
              parsedMeta.tool_calls.length > 0 ||
              parsedMeta.duration_ms > 0)
          ) {
            const mappedTools: AgentToolCall[] = parsedMeta.tool_calls.map((tc) => ({
              id: tc.id,
              name: tc.name,
              status:
                tc.status === 'failed'
                  ? 'failed'
                  : tc.status === 'running'
                    ? 'running'
                    : 'completed',
              input: tc.input,
              output: tc.output,
            }))
            trace = {
              thinkingStatus: 'completed',
              reasoningSummary: language('chat.trace.finished_in', {
                duration: formatTraceDuration(parsedMeta.duration_ms),
              }),
              reasoningSteps: parsedMeta.thinking_steps,
              toolCalls: mappedTools,
            }
          }
          return {
            id: String(m.id),
            role: m.role === 'assistant' ? 'assistant' : 'user',
            text: m.content,
            trace,
            traceMeta: parsedMeta ?? undefined,
            createdAt: m.created_at || '',
          }
        })
      } catch {
        // ignore non-blocking load error
      }
    }
  }

  async function deleteSession(id: string) {
    await chatService.deleteSession(id)
    sessions.value = sessions.value.filter((s) => s.id !== id)
    if (activeSessionId.value === id) {
      activeSessionId.value = null
    }
    const tabStore = useTabStore()
    tabStore.removeSessionTab(id)
  }

  async function sendMessage(rawText: string) {
    const text = rawText.trim()
    if (!text) return

    const tabStore = useTabStore()
    const { language, languageCode } = useLanguageStore()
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
        timeline: [],
      },
      traceMeta: {
        thinking_steps: [],
        reasoning_chars: 0,
        thinking_chars: 0,
        tool_calls_count: 0,
        tool_calls: [],
        prompt_tokens: 0,
        completion_tokens: 0,
        cached_tokens: 0,
        duration_ms: 0,
        provider: '',
        model: '',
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
      .streamMessage(target.id, text, languageCode, {
        onDelta: (ev) => {
          const current = getMsg()
          if (!current) return
          if (ev.item_type === 'reasoning_delta' || ev.item_type === 'thinking_delta') {
            if (!current.trace) {
              current.trace = {
                thinkingStatus: 'thinking',
                reasoningSummary: '',
                reasoningSteps: [],
                toolCalls: [],
                timeline: [],
              }
            }
            const steps = current.trace.reasoningSteps
            if (steps.length === 0) {
              steps.push(ev.content)
            } else {
              steps[steps.length - 1] = `${steps[steps.length - 1]}${ev.content}`
            }
            const existingTimeline = current.trace.timeline ?? []
            const reasonIdx = existingTimeline.findIndex((item) => item.id === `tl-${msgId}-reason`)
            const reasonItem = {
              id: `tl-${msgId}-reason`,
              type: 'reasoning' as const,
              title: ev.title || 'Thinking',
              bullets: [...steps],
            }
            if (reasonIdx >= 0) {
              existingTimeline[reasonIdx] = reasonItem
            } else {
              existingTimeline.unshift(reasonItem)
            }
            current.trace.timeline = [...existingTimeline]
            if (current.traceMeta) {
              if (ev.item_type === 'reasoning_delta') {
                current.traceMeta.reasoning_chars += ev.content.length
              } else {
                current.traceMeta.thinking_chars += ev.content.length
              }
            }
          } else if (ev.item_type === 'text_delta') {
            current.text += ev.content
          }
        },
        onTrace: (ev) => {
          const current = getMsg()
          if (!current) return
          if (!current.trace) {
            current.trace = {
              thinkingStatus: 'thinking',
              reasoningSummary: '',
              reasoningSteps: [],
              toolCalls: [],
              timeline: [],
            }
          }
          if (ev.item_type === 'tool_call') {
            const toolId = ev.tool_id || `tool-${Date.now()}-${current.trace.toolCalls.length}`
            const toolCall: AgentToolCall = {
              id: toolId,
              name: ev.tool_name || ev.title || 'tool',
              status: 'running',
              input: ev.tool_input || ev.content || '',
            }
            current.trace.toolCalls = [...current.trace.toolCalls, toolCall]
            current.trace.timeline = [
              ...(current.trace.timeline ?? []),
              {
                id: `tl-tool-${toolId}`,
                type: 'tool',
                tool: toolCall,
              },
            ]
            if (current.traceMeta) {
              current.traceMeta.tool_calls_count += 1
            }
          } else if (ev.item_type === 'tool_result') {
            const toolId = ev.tool_id
            const nextStatus: AgentToolCall['status'] =
              ev.tool_status === 'failed' ? 'failed' : 'completed'
            const nextOutput = ev.tool_output || ev.content || ''
            const idx = toolId
              ? current.trace.toolCalls.findIndex((tc) => tc.id === toolId)
              : current.trace.toolCalls.length - 1
            if (idx >= 0 && current.trace.toolCalls[idx]) {
              const updated: AgentToolCall = {
                ...current.trace.toolCalls[idx],
                status: nextStatus,
                output: nextOutput,
              }
              const nextCalls = [...current.trace.toolCalls]
              nextCalls[idx] = updated
              current.trace.toolCalls = nextCalls

              const timeline = [...(current.trace.timeline ?? [])]
              const tlIdx = timeline.findIndex(
                (item) => item.type === 'tool' && item.tool.id === updated.id,
              )
              if (tlIdx >= 0) {
                timeline[tlIdx] = {
                  id: `tl-tool-${updated.id}`,
                  type: 'tool',
                  tool: updated,
                }
                current.trace.timeline = timeline
              }
            }
          }
        },
        onDone: (res) => {
          const current = getMsg()
          if (!current) return
          const meta = parseTraceJSON(res.assistant_message.trace_json)
          current.text = res.assistant_message.content
          if (meta) {
            current.traceMeta = meta
            if (
              meta.thinking_steps.length > 0 ||
              meta.tool_calls.length > 0 ||
              meta.duration_ms > 0
            ) {
              const mappedTools: AgentToolCall[] = meta.tool_calls.map((tc) => ({
                id: tc.id,
                name: tc.name,
                status:
                  tc.status === 'failed'
                    ? 'failed'
                    : tc.status === 'running'
                      ? 'running'
                      : 'completed',
                input: tc.input,
                output: tc.output,
              }))
              current.trace = {
                thinkingStatus: 'completed',
                reasoningSummary: language('chat.trace.finished_in', {
                  duration: formatTraceDuration(meta.duration_ms),
                }),
                reasoningSteps: meta.thinking_steps,
                toolCalls: mappedTools,
              }
            } else {
              current.trace = undefined
            }
          } else {
            current.trace = undefined
          }
        },
        onError: (errMsg) => {
          const current = getMsg()
          if (current) {
            current.trace = undefined
            current.text = errMsg
          }
        },
      })
      .catch((err) => {
        const current = getMsg()
        if (current) {
          current.trace = undefined
          current.text = err instanceof Error ? err.message : 'Request failed'
        }
      })

    await Promise.all([titlePromise, replyPromise])
    isResponding.value = false
  }

  return {
    sessions,
    projects,
    noProjectSessions,
    sessionMetrics,
    activeSessionId,
    activeTargetFolder,
    activeSession,
    currentFolder,
    hasActiveMessages,
    isResponding,
    addProject,
    removeProject,
    selectProject,
    loadSessions,
    deleteSession,
    startNewChat,
    startFolderChat,
    selectSession,
    sendMessage,
  }
})
