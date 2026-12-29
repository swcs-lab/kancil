import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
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

const SAMPLE_RESULTS: AgentResultItem[] = [
  {
    id: 'res-langchaingo',
    title: 'LangChainGo Agent Executor & Streaming Callbacks',
    category: 'Agent Core',
    summary: 'Orchestrates multi-step tool calls with context cancellation and token streaming.',
    meta: 'server/core/agent · active',
    kind: 'agent',
  },
  {
    id: 'res-sqlite',
    title: 'Pure-Go SQLite WAL Session & Tool Audit Store',
    category: 'Storage',
    summary: 'Zero-CGO persistence in storage/kancil.db with 5000ms busy timeout.',
    meta: 'storage/kancil.db · WAL',
    kind: 'sqlite',
  },
  {
    id: 'res-tools',
    title: 'Sandboxed Tool Registry & Schema Validator',
    category: 'Tooling',
    summary: 'Validates JSON inputs, enforces per-tool timeouts, and logs execution latency.',
    meta: 'server/core/tools · 4 tools',
    kind: 'tool',
  },
  {
    id: 'res-web',
    title: 'Embedded Vue 3 SPA via go:embed Single Binary',
    category: 'Runtime',
    summary: 'Compiled frontend served directly by GoFiber v2 with zero external assets.',
    meta: 'bin/kancil · CGO_ENABLED=0',
    kind: 'web',
  },
]

const INITIAL_SESSIONS: ChatSession[] = []

function findMatchingResults(query: string): AgentResultItem[] {
  const words = query
    .toLowerCase()
    .split(/\s+/)
    .filter((w) => w.length > 2)
  if (!words.length) return SAMPLE_RESULTS

  const scored = SAMPLE_RESULTS.map((item) => {
    const haystack = `${item.title} ${item.category} ${item.summary} ${item.meta}`.toLowerCase()
    const score = words.reduce((acc, w) => (haystack.includes(w) ? acc + 1 : acc), 0)
    return { item, score }
  })
    .filter((entry) => entry.score > 0)
    .sort((a, b) => b.score - a.score)
    .map((entry) => entry.item)

  return (scored.length ? scored : SAMPLE_RESULTS).slice(0, 4)
}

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

  function selectSession(id: string) {
    activeSessionId.value = id
    activeTargetFolder.value =
      sessions.value.find((s) => s.id === id)?.targetFolder ?? null
  }

  function randomStepDelay(): number {
    return 1200 + Math.floor(Math.random() * 1400)
  }

  function waitMs(ms: number): Promise<void> {
    return new Promise((resolve) => setTimeout(resolve, ms))
  }

  async function sendMessage(rawText: string) {
    const text = rawText.trim()
    if (!text) return

    let target = activeSession.value
    if (!target) {
      const newId = `chat-${Date.now()}`
      const shortTitle = text.length > 34 ? `${text.slice(0, 34)}...` : text
      target = {
        id: newId,
        title: shortTitle,
        targetFolder: activeTargetFolder.value ?? undefined,
        messages: [],
      }
      sessions.value.unshift(target)
      activeSessionId.value = newId
    }

    target.messages.push({
      id: `u-${Date.now()}`,
      role: 'user',
      text,
      createdAt: 'Just now',
    })

    const matched = findMatchingResults(text)
    const msgId = `a-${Date.now()}`
    const modeNote = thinkMode.value ? ' (Deep Analysis active)' : ''
    const lower = text.toLowerCase()
    const isListQuery =
      lower.includes('list') ||
      lower.includes('tool') ||
      lower.includes('cari') ||
      lower.includes('inspect')

    if (isListQuery) {
      const trace1Id = `c-tr1-${msgId}`
      const listBlkId = `c-list-${msgId}`
      const trace2Id = `c-tr2-${msgId}`
      const textBlkId = `c-txt-${msgId}`

      target.messages.push({
        id: msgId,
        role: 'assistant',
        text: '',
        blocks: [
          {
            id: trace1Id,
            type: 'trace',
            trace: {
              thinkingStatus: 'thinking',
              activeStatusLabel: 'Connecting to Kancil Agent...',
              reasoningSummary: 'Inspecting tools...',
              reasoningSteps: [],
              toolCalls: [],
              timeline: [],
            },
          },
        ],
        createdAt: 'Just now',
      })

      isResponding.value = true
      const sessionId = target.id
      const startedAt1 = Date.now()
      const getMsg = () =>
        sessions.value.find((s) => s.id === sessionId)?.messages.find((m) => m.id === msgId)
      const getTrace = (blkId: string) => {
        const blk = getMsg()?.blocks?.find((b) => b.id === blkId)
        return blk?.type === 'trace' ? blk.trace : undefined
      }

      async function streamBlockText(setter: (partial: string) => void, fullText: string) {
        const words = fullText.split(' ')
        for (let i = 0; i < words.length; i++) {
          setter(words.slice(0, i + 1).join(' '))
          await waitMs(35)
        }
      }

      await waitMs(800 + Math.floor(Math.random() * 600))
      let tr1 = getTrace(trace1Id)
      if (!tr1) {
        isResponding.value = false
        return
      }
      tr1.timeline = [{ id: `cth1-${msgId}`, type: 'thinking', label: '', active: true }]
      await streamBlockText((p) => {
        const t = getTrace(trace1Id)?.timeline?.[0]
        if (t?.type === 'thinking') t.label = p
      }, `Planning tool lookup for "${text}"...`)

      await waitMs(randomStepDelay())
      tr1 = getTrace(trace1Id)
      if (!tr1) {
        isResponding.value = false
        return
      }
      if (tr1.timeline?.[0]?.type === 'thinking') tr1.timeline[0].active = false
      const toolCall = {
        id: `ctc-ws-${msgId}`,
        name: 'registry_lookup',
        kind: 'tool' as const,
        label: `kancil.tools "${text}"`,
        status: 'running' as const,
        input: JSON.stringify({ query: text, limit: 4 }),
      }
      tr1.timeline = [...(tr1.timeline ?? []), { id: `ctl-ws-${msgId}`, type: 'tool', tool: toolCall }]

      await waitMs(randomStepDelay())
      tr1 = getTrace(trace1Id)
      if (!tr1) {
        isResponding.value = false
        return
      }
      tr1.thinkingStatus = 'completed'
      tr1.reasoningSummary = `Completed in ${((Date.now() - startedAt1) / 1000).toFixed(1)} s`
      tr1.timeline = [
        ...(tr1.timeline ?? []).slice(0, -1),
        {
          id: `ctl-ws-${msgId}`,
          type: 'tool',
          tool: { ...toolCall, status: 'completed', output: `${matched.length} items retrieved` },
        },
      ]

      getMsg()?.blocks?.push({
        id: listBlkId,
        type: 'result_list',
        loading: true,
        items: [],
      })

      await waitMs(randomStepDelay())
      const listBlk = getMsg()?.blocks?.find((b) => b.id === listBlkId)
      if (listBlk?.type === 'result_list') {
        listBlk.items = matched
        listBlk.loading = false
      }

      const startedAt2 = Date.now()
      getMsg()?.blocks?.push({
        id: trace2Id,
        type: 'trace',
        trace: {
          thinkingStatus: 'thinking',
          activeStatusLabel: 'Reasoning...',
          reasoningSummary: 'Synthesizing summary...',
          reasoningSteps: [],
          toolCalls: [],
          timeline: [{ id: `crs2-${msgId}`, type: 'reasoning', bullets: [''], active: true }],
        },
      })
      await streamBlockText((p) => {
        const rs = getTrace(trace2Id)?.timeline?.[0]
        if (rs?.type === 'reasoning') rs.bullets[0] = p
      }, `Summarizing ${matched.length} matching Kancil components for your request.`)

      await waitMs(randomStepDelay())
      const tr2 = getTrace(trace2Id)
      if (tr2) {
        if (tr2.timeline?.[0]?.type === 'reasoning') tr2.timeline[0].active = false
        tr2.thinkingStatus = 'completed'
        tr2.reasoningSummary = `Completed in ${((Date.now() - startedAt2) / 1000).toFixed(1)} s`
      }

      getMsg()?.blocks?.push({ id: textBlkId, type: 'text', text: '' })
      const fullReply = `Found ${matched.length} Kancil runtime components matching "${text}"${modeNote}. Ready to wire into LangChainGo tool orchestration.`
      await streamBlockText((p) => {
        const tb = getMsg()?.blocks?.find((b) => b.id === textBlkId)
        if (tb?.type === 'text') tb.text = p
      }, fullReply)

      isResponding.value = false
      return
    }

    target.messages.push({
      id: msgId,
      role: 'assistant',
      text: '',
      trace: {
        thinkingStatus: 'thinking',
        activeStatusLabel: 'Connecting to Kancil Agent...',
        reasoningSummary: 'Processing request...',
        reasoningSteps: [],
        toolCalls: [],
        timeline: [],
      },
      createdAt: 'Just now',
    })

    isResponding.value = true
    const sessionId = target.id
    const startedAt = Date.now()
    const getMsg = () =>
      sessions.value.find((s) => s.id === sessionId)?.messages.find((m) => m.id === msgId)

    async function streamText(setter: (partial: string) => void, fullText: string) {
      const words = fullText.split(' ')
      for (let i = 0; i < words.length; i++) {
        setter(words.slice(0, i + 1).join(' '))
        await waitMs(35)
      }
    }

    await waitMs(800 + Math.floor(Math.random() * 600))
    let msg = getMsg()
    if (!msg?.trace) {
      isResponding.value = false
      return
    }
    msg.trace.timeline = [
      {
        id: `th-${msgId}`,
        type: 'thinking',
        label: '',
        active: true,
      },
    ]

    await streamText((partial) => {
      const m = getMsg()
      const th = m?.trace?.timeline?.[0]
      if (th?.type === 'thinking') {
        th.label = partial
      }
    }, `Analyzing prompt "${text}" and selecting tools...`)

    await waitMs(randomStepDelay())
    msg = getMsg()
    if (!msg?.trace) {
      isResponding.value = false
      return
    }
    msg.trace.timeline = [
      {
        id: `th-${msgId}`,
        type: 'thinking',
        label: 'Initial analysis complete',
        active: false,
      },
      {
        id: `rs-${msgId}-1`,
        type: 'reasoning',
        title: 'Plan:',
        bullets: ['', ''],
        active: true,
      },
    ]

    await streamText((partial) => {
      const m = getMsg()
      const rs = m?.trace?.timeline?.[1]
      if (rs?.type === 'reasoning') rs.bullets[0] = partial
    }, `Querying workspace context for "${text}".`)
    await streamText((partial) => {
      const m = getMsg()
      const rs = m?.trace?.timeline?.[1]
      if (rs?.type === 'reasoning') rs.bullets[1] = partial
    }, 'Running read/write checks and compiling a concise response.')

    await waitMs(randomStepDelay())
    msg = getMsg()
    if (!msg?.trace) {
      isResponding.value = false
      return
    }
    if (msg.trace.timeline?.[1]?.type === 'reasoning') {
      msg.trace.timeline[1].active = false
    }
    const runningSearch = {
      id: `tc-${msgId}`,
      name: 'web_search',
      kind: 'web_search' as const,
      label: `docs "${text}"`,
      status: 'running' as const,
      input: JSON.stringify({ query: text, deepAnalysis: thinkMode.value, limit: 4 }),
    }
    msg.trace.timeline = [
      ...(msg.trace.timeline ?? []),
      { id: `tl-${msgId}-1`, type: 'tool', tool: runningSearch },
    ]

    await waitMs(randomStepDelay())
    msg = getMsg()
    if (!msg?.trace) {
      isResponding.value = false
      return
    }
    const doneSearch = {
      ...runningSearch,
      status: 'completed' as const,
      output: `${matched.length} items retrieved`,
    }
    const runningRead = {
      id: `tc-rd-${msgId}`,
      name: 'read_context',
      kind: 'read' as const,
      label: 'server/core/agent/runner.go',
      status: 'running' as const,
      input: JSON.stringify({ count: matched.length }),
    }
    msg.trace.timeline = [
      ...(msg.trace.timeline ?? []).slice(0, -1),
      { id: `tl-${msgId}-1`, type: 'tool', tool: doneSearch },
      { id: `tl-${msgId}-2`, type: 'tool', tool: runningRead },
    ]

    await waitMs(randomStepDelay())
    msg = getMsg()
    if (!msg?.trace) {
      isResponding.value = false
      return
    }
    const doneRead = { ...runningRead, status: 'completed' as const, output: '{"status":"loaded"}' }
    msg.trace.timeline = [
      ...(msg.trace.timeline ?? []).slice(0, -1),
      { id: `tl-${msgId}-2`, type: 'tool', tool: doneRead },
      {
        id: `rs-${msgId}-2`,
        type: 'reasoning',
        bullets: [''],
        active: true,
      },
    ]
    await streamText((partial) => {
      const m = getMsg()
      const rs2 = m?.trace?.timeline?.[m.trace.timeline.length - 1]
      if (rs2?.type === 'reasoning') rs2.bullets[0] = partial
    }, `Matched ${matched.length} Kancil modules. Formatting final response.`)

    await waitMs(randomStepDelay())
    msg = getMsg()
    if (!msg?.trace) {
      isResponding.value = false
      return
    }
    const runningWrite = {
      id: `tc-wr-${msgId}`,
      name: 'write_summary',
      kind: 'write' as const,
      label: 'response.md',
      status: 'running' as const,
      input: '{"format":"highlights"}',
    }
    const lastIdx = (msg.trace.timeline ?? []).length - 1
    const lastTimelineItem = lastIdx >= 0 ? msg.trace.timeline?.[lastIdx] : undefined
    if (lastTimelineItem?.type === 'reasoning') {
      lastTimelineItem.active = false
    }
    msg.trace.timeline = [
      ...(msg.trace.timeline ?? []),
      { id: `tl-${msgId}-3`, type: 'tool', tool: runningWrite },
    ]

    await waitMs(randomStepDelay())
    msg = getMsg()
    if (!msg) {
      isResponding.value = false
      return
    }
    const doneWrite = { ...runningWrite, status: 'completed' as const, output: '{"written":true}' }
    if (msg.trace) {
      msg.trace.thinkingStatus = 'completed'
      const elapsedSec = ((Date.now() - startedAt) / 1000).toFixed(1)
      msg.trace.reasoningSummary = `Finished in ${elapsedSec} s`
      msg.trace.reasoningSteps = [
        `Parsed prompt: "${text}".`,
        `Verified ${matched.length} Kancil components and formatted response.`,
      ]
      msg.trace.toolCalls = [doneSearch, doneRead, doneWrite]
      msg.trace.timeline = [
        ...(msg.trace.timeline ?? []).slice(0, -1),
        { id: `tl-${msgId}-3`, type: 'tool', tool: doneWrite },
      ]
    }

    msg.heading = `Kancil Agent Response${modeNote}`
    const fullText = `Here is the structured output for "${text}" using Kancil's Pure-Go + LangChainGo orchestration pipeline:`
    const words = fullText.split(' ')
    for (let i = 0; i < words.length; i++) {
      const current = getMsg()
      if (!current) break
      current.text = words.slice(0, i + 1).join(' ')
      await waitMs(30)
    }
    const finalMsg = getMsg()
    if (finalMsg) {
      finalMsg.highlights = matched.slice(0, 3).map((a) => `${a.category}: ${a.title}`)
      finalMsg.results = matched
    }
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
    startNewChat,
    startFolderChat,
    selectSession,
    sendMessage,
  }
})
