import { z } from 'zod'
import { http, parseResponse } from '@/services/http'

export const backendSessionSchema = z.object({
  id: z.string(),
  title: z.string(),
  project_id: z.string().nullable().optional().default(null),
  created_at: z.string().optional().default(''),
  updated_at: z.string().optional().default(''),
})

export const backendMessageSchema = z.object({
  id: z.number(),
  session_id: z.string(),
  role: z.string(),
  content: z.string(),
  trace_json: z.string().optional().default(''),
  created_at: z.string().optional().default(''),
})

export const chatToolRecordSchema = z.object({
  id: z.string(),
  name: z.string(),
  input: z.string().optional().default(''),
  output: z.string().optional().default(''),
  status: z.string().optional().default('completed'),
  router_name: z.string().optional().default(''),
  provider: z.string().optional().default(''),
  model: z.string().optional().default(''),
})

export const chatReasoningItemSchema = z.object({
  content: z.string(),
  router_name: z.string().optional().default(''),
  provider: z.string().optional().default(''),
  model: z.string().optional().default(''),
})

export const chatModelUsageSchema = z.object({
  router_name: z.string().optional().default(''),
  provider: z.string().optional().default(''),
  model: z.string(),
  calls: z.number().optional().default(1),
})

export const chatTracePayloadSchema = z.object({
  thinking_steps: z.array(z.string()).nullable().optional().transform((v) => v ?? []),
  reasoning_items: z.array(chatReasoningItemSchema).nullable().optional().transform((v) => v ?? []),
  reasoning_chars: z.number().optional().default(0),
  thinking_chars: z.number().optional().default(0),
  tool_calls_count: z.number().optional().default(0),
  tool_calls: z.array(chatToolRecordSchema).nullable().optional().transform((v) => v ?? []),
  model_usages: z.array(chatModelUsageSchema).nullable().optional().transform((v) => v ?? []),
  prompt_tokens: z.number().optional().default(0),
  completion_tokens: z.number().optional().default(0),
  cached_tokens: z.number().optional().default(0),
  duration_ms: z.number().optional().default(0),
  router_name: z.string().optional().default(''),
  provider: z.string().optional().default(''),
  model: z.string().optional().default(''),
})

const sessionsListSchema = z.object({
  success: z.boolean(),
  data: z.array(backendSessionSchema).nullable().optional().transform((v) => v ?? []),
})

const sessionResponseSchema = z.object({
  success: z.boolean(),
  data: backendSessionSchema,
})

const messagesListSchema = z.object({
  success: z.boolean(),
  data: z.array(backendMessageSchema).nullable().optional().transform((v) => v ?? []),
})

const paginatedMessagesSchema = z.object({
  success: z.boolean(),
  data: z.object({
    items: z.array(backendMessageSchema).nullable().optional().transform((v) => v ?? []),
    has_more: z.boolean().optional().default(false),
  }),
})

const sendMessageResponseSchema = z.object({
  success: z.boolean(),
  data: z.object({
    user_message: backendMessageSchema,
    assistant_message: backendMessageSchema,
  }),
})

const generateTitleResponseSchema = z.object({
  success: z.boolean(),
  data: z.object({
    title: z.string(),
  }),
})

export const chatArtifactSchema = z.object({
  id: z.string(),
  session_id: z.string(),
  project_id: z.string().nullable().optional().default(null),
  kind: z.enum(['plan', 'review']),
  title: z.string(),
  content: z.string(),
  status: z.string().optional().default('pending'),
  created_at: z.string().optional().default(''),
})

const artifactsListSchema = z.object({
  success: z.boolean(),
  data: z.array(chatArtifactSchema).nullable().optional().transform((v) => v ?? []),
})

const artifactResponseSchema = z.object({
  success: z.boolean(),
  data: chatArtifactSchema,
})

export type BackendChatSession = z.infer<typeof backendSessionSchema>
export type BackendChatMessage = z.infer<typeof backendMessageSchema>
export type ChatTracePayload = z.infer<typeof chatTracePayloadSchema>
export type ChatArtifact = z.infer<typeof chatArtifactSchema>

export interface StreamDeltaEvent {
  item_type: 'thinking_delta' | 'reasoning_delta' | 'text_delta' | 'tool_call' | 'tool_result' | string
  title: string
  content: string
  tool_id?: string
  tool_name?: string
  tool_input?: string
  tool_output?: string
  tool_status?: string
}

export function parseTraceJSON(raw?: string): ChatTracePayload | null {
  if (!raw || !raw.trim()) return null
  try {
    const parsed = chatTracePayloadSchema.safeParse(JSON.parse(raw))
    return parsed.success ? parsed.data : null
  } catch {
    return null
  }
}

export const chatService = {
  async listSessions(projectId: string | null = null): Promise<BackendChatSession[]> {
    const qs = projectId ? `?project_id=${encodeURIComponent(projectId)}` : ''
    const res = await parseResponse(http.get(`chats${qs}`).json(), sessionsListSchema)
    return res.data
  },

  async createSession(payload: {
    id?: string
    title?: string
    project_id?: string | null
  }): Promise<BackendChatSession> {
    const res = await parseResponse(
      http.post('chats', { json: payload }).json(),
      sessionResponseSchema,
    )
    return res.data
  },

  async listMessages(sessionId: string): Promise<BackendChatMessage[]> {
    const res = await parseResponse(
      http.get(`chats/${encodeURIComponent(sessionId)}/messages`).json(),
      messagesListSchema,
    )
    return res.data
  },

  async listMessagesPage(
    sessionId: string,
    opts: { limit?: number; beforeId?: number } = {},
  ): Promise<{ items: BackendChatMessage[]; hasMore: boolean }> {
    const params = new URLSearchParams()
    params.set('limit', String(opts.limit ?? 30))
    if (opts.beforeId && opts.beforeId > 0) {
      params.set('before_id', String(opts.beforeId))
    }
    const res = await parseResponse(
      http.get(`chats/${encodeURIComponent(sessionId)}/messages?${params.toString()}`).json(),
      paginatedMessagesSchema,
    )
    return {
      items: res.data.items,
      hasMore: res.data.has_more,
    }
  },

  async sendMessage(
    sessionId: string,
    content: string,
    language?: string,
    executionMode: 'review' | 'auto' | 'turbo' = 'auto',
  ) {
    const res = await parseResponse(
      http
        .post(`chats/${encodeURIComponent(sessionId)}/messages`, {
          json: { content, language, execution_mode: executionMode },
          timeout: 65000,
        })
        .json(),
      sendMessageResponseSchema,
    )
    return res.data
  },

  async streamMessage(
    sessionId: string,
    content: string,
    language: string | undefined,
    callbacks: {
      executionMode?: 'review' | 'auto' | 'turbo'
      command?: string
      onDelta?: (ev: StreamDeltaEvent) => void
      onTrace?: (ev: StreamDeltaEvent) => void
      onDone?: (res: { user_message: BackendChatMessage; assistant_message: BackendChatMessage }) => void
      onError?: (err: string) => void
    },
  ): Promise<void> {
    const resp = await fetch(`/api/v1/chats/${encodeURIComponent(sessionId)}/messages/stream`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        content,
        language,
        execution_mode: callbacks.executionMode ?? 'auto',
        command: callbacks.command ?? '',
      }),
    })
    if (!resp.ok || !resp.body) {
      throw new Error(`Stream request failed (${resp.status})`)
    }

    const reader = resp.body.getReader()
    const decoder = new TextDecoder()
    let buffer = ''
    let currentEvent = 'message'

    while (true) {
      const { value, done } = await reader.read()
      if (done) break
      buffer += decoder.decode(value, { stream: true })

      const lines = buffer.split('\n')
      buffer = lines.pop() ?? ''

      for (const rawLine of lines) {
        const line = rawLine.replace(/\r$/, '')
        if (!line) {
          currentEvent = 'message'
          continue
        }
        if (line.startsWith('event:')) {
          currentEvent = line.slice(6).trim()
          continue
        }
        if (line.startsWith('data:')) {
          const payloadStr = line.slice(5).trim()
          if (!payloadStr) continue
          try {
            const parsed: unknown = JSON.parse(payloadStr)
            if (currentEvent === 'delta') {
              callbacks.onDelta?.(parsed as StreamDeltaEvent)
            } else if (currentEvent === 'trace') {
              callbacks.onTrace?.(parsed as StreamDeltaEvent)
            } else if (currentEvent === 'done') {
              callbacks.onDone?.(
                parsed as { user_message: BackendChatMessage; assistant_message: BackendChatMessage },
              )
            } else if (currentEvent === 'error') {
              const errObj = parsed as { error?: string }
              callbacks.onError?.(errObj.error || 'Stream error')
            }
          } catch {
            // ignore malformed SSE chunk
          }
        }
      }
    }
  },

  async generateTitle(sessionId: string, prompt: string, language?: string): Promise<string> {
    const res = await parseResponse(
      http
        .post(`chats/${encodeURIComponent(sessionId)}/generate-title`, {
          json: { prompt, language },
          timeout: 15000,
        })
        .json(),
      generateTitleResponseSchema,
    )
    return res.data.title
  },

  async deleteSession(sessionId: string): Promise<void> {
    await http.delete(`chats/${encodeURIComponent(sessionId)}`).json()
  },

  async submitToolApproval(
    sessionId: string,
    approvalId: string,
    approved: boolean,
  ): Promise<void> {
    await http
      .post(`chats/${encodeURIComponent(sessionId)}/tool-approval`, {
        json: { approval_id: approvalId, approved },
      })
      .json()
  },

  async listArtifacts(projectId: string | null = null, kind = ''): Promise<ChatArtifact[]> {
    const params = new URLSearchParams()
    if (projectId) params.set('project_id', projectId)
    if (kind) params.set('kind', kind)
    const qs = params.toString()
    const res = await parseResponse(
      http.get(`chats/artifacts${qs ? `?${qs}` : ''}`).json(),
      artifactsListSchema,
    )
    return res.data
  },

  async proceedArtifact(artifactId: string): Promise<ChatArtifact> {
    const res = await parseResponse(
      http.post(`chats/artifacts/${encodeURIComponent(artifactId)}/proceed`).json(),
      artifactResponseSchema,
    )
    return res.data
  },

  async deleteArtifact(artifactId: string): Promise<void> {
    await http.delete(`chats/artifacts/${encodeURIComponent(artifactId)}`).json()
  },
}
