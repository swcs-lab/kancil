import { z } from 'zod'
import { http, parseResponse } from '@/services/http'

export const backendSessionSchema = z.object({
  id: z.string(),
  title: z.string(),
  project_path: z.string().optional().default(''),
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

export const chatTracePayloadSchema = z.object({
  thinking_steps: z.array(z.string()).nullable().optional().transform((v) => v ?? []),
  reasoning_chars: z.number().optional().default(0),
  thinking_chars: z.number().optional().default(0),
  tool_calls_count: z.number().optional().default(0),
  prompt_tokens: z.number().optional().default(0),
  completion_tokens: z.number().optional().default(0),
  cached_tokens: z.number().optional().default(0),
  duration_ms: z.number().optional().default(0),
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

export type BackendChatSession = z.infer<typeof backendSessionSchema>
export type BackendChatMessage = z.infer<typeof backendMessageSchema>
export type ChatTracePayload = z.infer<typeof chatTracePayloadSchema>

export interface StreamDeltaEvent {
  item_type: 'thinking_delta' | 'reasoning_delta' | 'text_delta' | string
  title: string
  content: string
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
  async listSessions(projectPath = ''): Promise<BackendChatSession[]> {
    const qs = projectPath ? `?project_path=${encodeURIComponent(projectPath)}` : ''
    const res = await parseResponse(http.get(`chats${qs}`).json(), sessionsListSchema)
    return res.data
  },

  async createSession(payload: {
    id?: string
    title?: string
    project_path?: string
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

  async sendMessage(sessionId: string, content: string) {
    const res = await parseResponse(
      http
        .post(`chats/${encodeURIComponent(sessionId)}/messages`, {
          json: { content },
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
    callbacks: {
      onDelta?: (ev: StreamDeltaEvent) => void
      onDone?: (res: { user_message: BackendChatMessage; assistant_message: BackendChatMessage }) => void
      onError?: (err: string) => void
    },
  ): Promise<void> {
    const resp = await fetch(`/api/v1/chats/${encodeURIComponent(sessionId)}/messages/stream`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ content }),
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
}
