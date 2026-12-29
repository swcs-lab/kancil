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
  created_at: z.string().optional().default(''),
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
