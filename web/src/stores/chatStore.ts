import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import {
  chatService,
  parseTraceJSON,
  type BackendChatMessage,
  type ChatArtifact,
  type ChatTracePayload,
} from '@/services/chat.service'
import { workspaceService } from '@/services/workspace.service'
import { useLanguageStore } from '@/stores/languageStore'
import { useTabStore } from '@/stores/tabStore'
import type {
  AgentTimelineItem,
  AgentToolCall,
  AgentTraceData,
} from '@/components/chat/AgentTraceBlock.vue'
import type { AgentResultItem, AssistantBlock } from '@/components/chat/ChatResultListBlock.vue'
import { PROVIDERS } from '@/utils/providersCatalog'

export interface CodeSnippetRef {
  id: string
  filePath: string
  fileName: string
  startLine: number
  endLine: number
  code: string
}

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
  artifactId?: string
  artifactKind?: 'plan' | 'review'
  createdAt: string
}

export interface ChatSession {
  id: string
  title: string
  projectId: string | null
  messages: ChatMessage[]
  hasMore?: boolean
  loadingMore?: boolean
}

const INITIAL_SESSIONS: ChatSession[] = []

export interface ProjectEntry {
  id: string
  path: string
  name: string
}

export type ExecutionMode = 'review' | 'auto' | 'turbo'

export interface PendingToolApproval {
  sessionId: string
  approvalId: string
  toolName: string
  toolInput: string
  reason: string
  resolving?: boolean
}

const PROJECTS_STORAGE_KEY = 'kancil-projects'
const EXECUTION_MODE_KEY = 'kancil-execution-mode'

function loadLegacyStoredProjects(): Array<{ path: string; name: string }> {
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

function loadExecutionMode(): ExecutionMode {
  if (typeof localStorage === 'undefined') return 'auto'
  const val = localStorage.getItem(EXECUTION_MODE_KEY)
  if (val === 'review' || val === 'auto' || val === 'turbo') return val
  return 'auto'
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
  const projects = ref<ProjectEntry[]>([])
  const activeSessionId = ref<string | null>(null)
  const activeProjectId = ref<string | null>(null)
  const isResponding = ref(false)
  const isLoadingHistory = ref(false)
  const executionMode = ref<ExecutionMode>(loadExecutionMode())
  const pendingApproval = ref<PendingToolApproval | null>(null)
  const attachedSnippets = ref<CodeSnippetRef[]>([])
  const artifacts = ref<ChatArtifact[]>([])

  function attachCodeSnippet(snippet: Omit<CodeSnippetRef, 'id'>) {
    const id = `snip-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`
    attachedSnippets.value.push({ id, ...snippet })
  }

  function removeAttachedSnippet(id: string) {
    attachedSnippets.value = attachedSnippets.value.filter((s) => s.id !== id)
  }

  function clearAttachedSnippets() {
    attachedSnippets.value = []
  }

  async function loadArtifacts(projectId: string | null = null) {
    try {
      artifacts.value = await chatService.listArtifacts(projectId)
    } catch {
      // ignore non-blocking error
    }
  }

  async function proceedPlan(artifactId?: string, planTitle?: string) {
    if (artifactId) {
      try {
        const updated = await chatService.proceedArtifact(artifactId)
        const idx = artifacts.value.findIndex((a) => a.id === updated.id)
        if (idx >= 0) artifacts.value[idx] = updated
      } catch {
        // continue sending execution prompt
      }
    }
    const label = planTitle ? ` "${planTitle}"` : ''
    await sendMessage(`Proceed with executing the approved plan${label}.`)
  }

  function setExecutionMode(mode: ExecutionMode) {
    executionMode.value = mode
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem(EXECUTION_MODE_KEY, mode)
    }
  }

  async function resolvePendingApproval(approved: boolean) {
    const current = pendingApproval.value
    if (!current || current.resolving) return
    current.resolving = true
    try {
      await chatService.submitToolApproval(current.sessionId, current.approvalId, approved)
    } finally {
      pendingApproval.value = null
    }
  }

  const activeSession = computed(
    () => sessions.value.find((s) => s.id === activeSessionId.value) ?? null,
  )

  const noProjectSessions = computed(() =>
    sessions.value.filter((s) => !s.projectId),
  )

  function sessionsForProject(projectId: string): ChatSession[] {
    return sessions.value.filter((s) => s.projectId === projectId)
  }

  const sessionMetrics = computed(() => {
    const msgs = activeSession.value?.messages ?? []
    let promptTokens = 0
    let completionTokens = 0
    let thinkingChars = 0
    let reasoningChars = 0
    let toolCallsCount = 0
    let cachedTokens = 0
    const usageMap = new Map<
      string,
      { key: string; provider: string; providerLabel: string; model: string; calls: number }
    >()

    const addUsage = (provider: string, model: string, calls: number) => {
      const m = model.trim()
      if (!m) return
      const p = provider.trim()
      const key = `${p.toLowerCase()}::${m.toLowerCase()}`
      const provLabel = PROVIDERS.find((item) => item.id === p)?.label || p || '-'
      const existing = usageMap.get(key)
      if (existing) {
        existing.calls += calls
      } else {
        usageMap.set(key, {
          key,
          provider: p,
          providerLabel: provLabel,
          model: m,
          calls,
        })
      }
    }

    for (const m of msgs) {
      if (m.traceMeta) {
        promptTokens += m.traceMeta.prompt_tokens || 0
        completionTokens += m.traceMeta.completion_tokens || 0
        thinkingChars += m.traceMeta.thinking_chars || 0
        reasoningChars += m.traceMeta.reasoning_chars || 0
        toolCallsCount += m.traceMeta.tool_calls_count || 0
        cachedTokens += m.traceMeta.cached_tokens || 0
        if (m.traceMeta.model_usages && m.traceMeta.model_usages.length > 0) {
          for (const u of m.traceMeta.model_usages) {
            addUsage(u.provider || '', u.model, u.calls || 1)
          }
        } else if (m.traceMeta.model) {
          addUsage(m.traceMeta.provider || '', m.traceMeta.model, 1)
        }
      } else {
        promptTokens += Math.ceil((m.text?.length || 0) / 4)
      }
    }

    const modelUsages = Array.from(usageMap.values())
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
      modelUsages,
      models: modelUsages.map((u) => u.model),
    }
  })

  const currentFolder = computed(() => {
    const pid = activeSession.value?.projectId ?? activeProjectId.value
    return pid ? (getProjectById(pid)?.path ?? null) : null
  })

  const hasActiveMessages = computed(() => (activeSession.value?.messages.length ?? 0) > 0)

  function startNewChat() {
    activeSessionId.value = null
    activeProjectId.value = null
  }

  async function loadProjects() {
    try {
      const list = await workspaceService.listProjects()
      const legacy = loadLegacyStoredProjects()
      if (legacy.length > 0) {
        const existingPaths = new Set(list.map((p) => p.path))
        for (const item of legacy) {
          if (!existingPaths.has(item.path)) {
            try {
              const created = await workspaceService.registerProject(item.path, item.name)
              list.push(created)
            } catch {
              // ignore invalid legacy path
            }
          }
        }
        if (typeof localStorage !== 'undefined') {
          localStorage.removeItem(PROJECTS_STORAGE_KEY)
        }
      }
      projects.value = list.map((p) => ({ id: p.id, path: p.path, name: p.name }))
    } catch {
      // ignore non-blocking load error
    }
  }

  async function addProject(folderPath: string): Promise<ProjectEntry | null> {
    const clean = folderPath.trim()
    if (!clean) return null
    const existing = projects.value.find((p) => p.path === clean)
    if (existing) return existing
    try {
      const created = await workspaceService.registerProject(clean)
      const entry: ProjectEntry = { id: created.id, path: created.path, name: created.name }
      if (!projects.value.some((p) => p.id === entry.id)) {
        projects.value.push(entry)
      }
      return entry
    } catch {
      return null
    }
  }

  async function removeProject(folderPath: string) {
    const target = projects.value.find((p) => p.path === folderPath)
    projects.value = projects.value.filter((p) => p.path !== folderPath)
    if (target?.id && activeProjectId.value === target.id) {
      activeProjectId.value = null
    }
    if (target?.id) {
      try {
        await workspaceService.deleteProject(target.id)
      } catch {
        // ignore non-blocking error
      }
    }
  }

  function getProjectById(id: string): ProjectEntry | undefined {
    return projects.value.find((p) => p.id === id)
  }

  async function selectProject(folderPath: string): Promise<ProjectEntry | null> {
    const clean = folderPath.trim()
    if (!clean) return null
    const entry = await addProject(clean)
    activeSessionId.value = null
    activeProjectId.value = entry?.id ?? null
    return entry
  }

  async function startFolderChat(folderPath: string): Promise<ProjectEntry | null> {
    const clean = folderPath.trim()
    activeSessionId.value = null
    if (clean) {
      const entry = await addProject(clean)
      activeProjectId.value = entry?.id ?? null
      return entry
    }
    activeProjectId.value = null
    return null
  }

  async function loadSessions(projectId: string | null = null, autoSelectFirst = true) {
    const cleanId = projectId ? projectId.trim() || null : null
    try {
      const list = await chatService.listSessions(cleanId)
      const tabStore = useTabStore()
      for (const s of list) {
        const existing = sessions.value.find((item) => item.id === s.id)
        if (existing) {
          existing.title = s.title
          existing.projectId = s.project_id ?? null
        } else {
          sessions.value.push({
            id: s.id,
            title: s.title,
            projectId: s.project_id ?? null,
            messages: [],
          })
        }
      }
      tabStore.syncRegisteredChatTabs(cleanId, list)
      if (autoSelectFirst && !activeSessionId.value && list[0]) {
        await selectSession(list[0].id)
      }
    } catch {
      // ignore non-blocking load error
    }
  }

  function buildCompletedTrace(meta: ChatTracePayload, finishedLabel: string): AgentTraceData | undefined {
    if (
      meta.thinking_steps.length === 0 &&
      meta.reasoning_items.length === 0 &&
      meta.tool_calls.length === 0 &&
      meta.duration_ms <= 0
    ) {
      return undefined
    }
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
      routerName: tc.router_name || meta.router_name || '',
      provider: tc.provider || meta.provider || '',
      model: tc.model || meta.model || '',
    }))
    const timeline: AgentTimelineItem[] = []
    if (meta.reasoning_items.length > 0) {
      meta.reasoning_items.forEach((ri, idx) => {
        timeline.push({
          id: `reason-${idx}`,
          type: 'reasoning',
          title: idx === 0 ? 'Plan:' : undefined,
          bullets: [ri.content],
          routerName: ri.router_name || meta.router_name || '',
          provider: ri.provider || meta.provider || '',
          model: ri.model || meta.model || '',
        })
      })
    } else if (meta.thinking_steps.length > 0) {
      timeline.push({
        id: 'reason-0',
        type: 'reasoning',
        title: 'Plan:',
        bullets: meta.thinking_steps,
        routerName: meta.router_name || '',
        provider: meta.provider || '',
        model: meta.model || '',
      })
    }
    for (const tc of mappedTools) {
      timeline.push({
        id: `tool-${tc.id}`,
        type: 'tool',
        tool: tc,
      })
    }
    return {
      thinkingStatus: 'completed',
      reasoningSummary: finishedLabel,
      reasoningSteps: meta.thinking_steps,
      toolCalls: mappedTools,
      timeline,
      routerName: meta.router_name || '',
      provider: meta.provider || '',
      model: meta.model || '',
    }
  }

  function mapBackendMessages(msgs: BackendChatMessage[]): ChatMessage[] {
    const { language } = useLanguageStore()
    return msgs.map((m) => {
      const parsedMeta = parseTraceJSON(m.trace_json)
      const trace = parsedMeta
        ? buildCompletedTrace(
            parsedMeta,
            language('chat.trace.finished_in', {
              duration: formatTraceDuration(parsedMeta.duration_ms),
            }),
          )
        : undefined
      return {
        id: String(m.id),
        role: m.role === 'assistant' ? 'assistant' : 'user',
        text: m.content,
        trace,
        traceMeta: parsedMeta ?? undefined,
        createdAt: m.created_at || '',
      }
    })
  }

  async function selectSession(id: string) {
    activeSessionId.value = id
    const found = sessions.value.find((s) => s.id === id)
    activeProjectId.value = found?.projectId ?? null
    if (found && found.messages.length === 0) {
      isLoadingHistory.value = true
      try {
        const [page] = await Promise.all([
          chatService.listMessagesPage(id, { limit: 30 }),
          new Promise<void>((resolve) => setTimeout(resolve, 1000)),
        ])
        found.messages = mapBackendMessages(page.items)
        found.hasMore = page.hasMore
      } catch {
        // ignore non-blocking load error
      } finally {
        isLoadingHistory.value = false
      }
    }
  }

  async function loadOlderMessages(id: string): Promise<boolean> {
    const found = sessions.value.find((s) => s.id === id)
    if (!found || !found.hasMore || found.loadingMore) return false
    const firstMsg = found.messages[0]
    const beforeId = firstMsg ? Number(firstMsg.id) : 0
    if (!Number.isFinite(beforeId) || beforeId <= 0) {
      found.hasMore = false
      return false
    }
    found.loadingMore = true
    try {
      const page = await chatService.listMessagesPage(id, { limit: 30, beforeId })
      if (page.items.length > 0) {
        const mapped = mapBackendMessages(page.items)
        found.messages = [...mapped, ...found.messages]
      }
      found.hasMore = page.hasMore
      return page.items.length > 0
    } catch {
      return false
    } finally {
      found.loadingMore = false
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
    let text = rawText.trim()
    if (!text && attachedSnippets.value.length === 0) return

    if (attachedSnippets.value.length > 0) {
      const refs = attachedSnippets.value
        .map(
          (s) =>
            `[${s.filePath} #L${s.startLine}-${s.endLine}]\n\`\`\`\n${s.code}\n\`\`\``,
        )
        .join('\n\n')
      text = text ? `${refs}\n\n${text}` : refs
      clearAttachedSnippets()
    }

    const tabStore = useTabStore()
    const { language, languageCode } = useLanguageStore()
    const currentTabId = tabStore.activeTabId
    const projectId = activeProjectId.value

    let target = activeSession.value
    let isFirstPrompt = false

    if (!target) {
      isFirstPrompt = true
      const created = await chatService.createSession({
        project_id: projectId,
        title: 'New Chat',
      })
      target = {
        id: created.id,
        title: created.title,
        projectId: created.project_id ?? null,
        messages: [],
      }
      sessions.value.unshift(target)
      activeSessionId.value = created.id
      if (currentTabId) {
        tabStore.setTabSessionAndTitle(currentTabId, created.id, '', true)
      }
    }

    const sid = target.id
    const getReactiveSession = () => sessions.value.find((s) => s.id === sid)
    const reactiveSession = getReactiveSession()

    reactiveSession?.messages.push({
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
        reasoning_items: [],
        reasoning_chars: 0,
        thinking_chars: 0,
        tool_calls_count: 0,
        tool_calls: [],
        model_usages: [],
        prompt_tokens: 0,
        completion_tokens: 0,
        cached_tokens: 0,
        duration_ms: 0,
        router_name: '',
        provider: '',
        model: '',
      },
      createdAt: 'Just now',
    }
    getReactiveSession()?.messages.push(assistantMsg)
    isResponding.value = true

    const activeRoute = { routerName: '', provider: '', model: '' }
    const getMsg = () => getReactiveSession()?.messages.find((m) => m.id === msgId)

    const titlePromise =
      isFirstPrompt && currentTabId
        ? chatService
            .generateTitle(sid, text, languageCode)
            .then((newTitle) => {
              const s = getReactiveSession()
              if (s) s.title = newTitle
              tabStore.setTabTitleGenerating(currentTabId, false, newTitle)
            })
            .catch(() => {
              const fallback = text.length > 32 ? `${text.slice(0, 32)}...` : text
              const s = getReactiveSession()
              if (s) s.title = fallback
              tabStore.setTabTitleGenerating(currentTabId, false, fallback)
            })
        : Promise.resolve()

    const replyPromise = chatService
      .streamMessage(sid, text, languageCode, {
        executionMode: executionMode.value,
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
            const reasonKey = `${activeRoute.routerName}:${activeRoute.provider}:${activeRoute.model}`
            const reasonId = `tl-${msgId}-reason-${reasonKey}`
            const reasonIdx = existingTimeline.findIndex((item) => item.id === reasonId)
            const reasonItem: AgentTimelineItem = {
              id: reasonId,
              type: 'reasoning',
              title: ev.title || 'Thinking',
              bullets: [...steps],
              routerName: activeRoute.routerName,
              provider: activeRoute.provider,
              model: activeRoute.model,
            }
            if (reasonIdx >= 0) {
              existingTimeline[reasonIdx] = reasonItem
            } else {
              existingTimeline.push(reasonItem)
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
          if (ev.item_type === 'routing') {
            try {
              const info = JSON.parse(ev.content || '{}') as {
                router_name?: string
                provider?: string
                model?: string
              }
              activeRoute.routerName = info.router_name || ev.title || ''
              activeRoute.provider = info.provider || ''
              activeRoute.model = info.model || ''
              if (current.trace) {
                current.trace.routerName = activeRoute.routerName
                current.trace.provider = activeRoute.provider
                current.trace.model = activeRoute.model
              }
              if (current.traceMeta) {
                current.traceMeta.router_name = activeRoute.routerName
                current.traceMeta.provider = activeRoute.provider
                current.traceMeta.model = activeRoute.model
              }
            } catch {
              // ignore malformed routing payload
            }
            return
          }
          if (ev.item_type === 'model_usage') {
            try {
              const usages = JSON.parse(ev.content || '[]') as ChatTracePayload['model_usages']
              if (current.traceMeta && Array.isArray(usages)) {
                current.traceMeta.model_usages = usages
              }
            } catch {
              // ignore malformed model_usage payload
            }
            return
          }
          if (ev.item_type === 'artifact_created') {
            try {
              const art = JSON.parse(ev.content || '{}') as ChatArtifact
              if (art && art.id) {
                artifacts.value = [art, ...artifacts.value.filter((a) => a.id !== art.id)]
                current.artifactId = art.id
                current.artifactKind = art.kind
              }
            } catch {
              // ignore malformed artifact payload
            }
            return
          }
          if (ev.item_type === 'approval_required') {
            try {
              const info = JSON.parse(ev.content || '{}') as {
                approval_id?: string
                tool_name?: string
                tool_input?: string
                reason?: string
              }
              pendingApproval.value = {
                sessionId: target.id,
                approvalId: info.approval_id || ev.title || '',
                toolName: info.tool_name || '',
                toolInput: info.tool_input || '',
                reason: info.reason || '',
              }
            } catch {
              // ignore malformed approval payload
            }
            return
          }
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
              routerName: activeRoute.routerName,
              provider: activeRoute.provider,
              model: activeRoute.model,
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
            current.trace = buildCompletedTrace(
              meta,
              language('chat.trace.finished_in', {
                duration: formatTraceDuration(meta.duration_ms),
              }),
            )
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
    sessionsForProject,
    sessionMetrics,
    activeSessionId,
    activeProjectId,
    activeSession,
    currentFolder,
    hasActiveMessages,
    isResponding,
    isLoadingHistory,
    executionMode,
    pendingApproval,
    attachedSnippets,
    artifacts,
    attachCodeSnippet,
    removeAttachedSnippet,
    clearAttachedSnippets,
    loadArtifacts,
    proceedPlan,
    setExecutionMode,
    resolvePendingApproval,
    loadProjects,
    getProjectById,
    addProject,
    removeProject,
    selectProject,
    loadSessions,
    loadOlderMessages,
    deleteSession,
    startNewChat,
    startFolderChat,
    selectSession,
    sendMessage,
  }
})
