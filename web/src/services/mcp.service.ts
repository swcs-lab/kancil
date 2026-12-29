import { z } from 'zod'
import { http, parseResponse } from '@/services/http'

export const mcpToolSchema = z.object({
  name: z.string(),
  description: z.string().optional().default(''),
})

export const mcpServerSchema = z.object({
  id: z.number(),
  name: z.string(),
  transport: z.string(),
  command: z.string().optional().default(''),
  args: z.array(z.string()).nullable().optional().transform((v) => v ?? []),
  env: z.record(z.string(), z.string()).nullable().optional().transform((v) => v ?? {}),
  url: z.string().optional().default(''),
  headers: z.record(z.string(), z.string()).nullable().optional().transform((v) => v ?? {}),
  enabled: z.boolean(),
  tools_count: z.number(),
  tools: z.array(mcpToolSchema).nullable().optional().transform((v) => v ?? []),
  last_status: z.string().optional().default('untested'),
  last_error: z.string().optional().default(''),
})

export const mcpListResponseSchema = z.object({
  success: z.boolean(),
  data: z.array(mcpServerSchema).nullable().optional().transform((v) => v ?? []),
})

export const mcpSingleResponseSchema = z.object({
  success: z.boolean(),
  data: mcpServerSchema,
})

export const mcpTestResultSchema = z.object({
  success: z.boolean(),
  data: z.object({
    connected: z.boolean(),
    tools_count: z.number(),
    tools: z.array(mcpToolSchema).nullable().optional().transform((v) => v ?? []),
    latency_ms: z.number(),
    error: z.string().optional().default(''),
  }),
})

export type MCPToolInfo = z.infer<typeof mcpToolSchema>
export type MCPServer = z.infer<typeof mcpServerSchema>
export type MCPTestResult = z.infer<typeof mcpTestResultSchema>['data']

export interface SaveMCPServerInput {
  name: string
  transport: 'stdio' | 'http'
  command?: string
  args?: string[]
  env?: Record<string, string>
  url?: string
  headers?: Record<string, string>
  enabled?: boolean
  tools?: MCPToolInfo[]
  last_status?: string
  last_error?: string
}

export interface TestMCPInput {
  id?: number
  transport: 'stdio' | 'http'
  command?: string
  args?: string[]
  env?: Record<string, string>
  url?: string
  headers?: Record<string, string>
}

export const mcpService = {
  async list(): Promise<MCPServer[]> {
    const res = await parseResponse(http.get('mcp').json(), mcpListResponseSchema)
    return res.data
  },

  async create(payload: SaveMCPServerInput): Promise<MCPServer> {
    const res = await parseResponse(
      http.post('mcp', { json: payload }).json(),
      mcpSingleResponseSchema,
    )
    return res.data
  },

  async update(id: number, payload: SaveMCPServerInput): Promise<MCPServer> {
    const res = await parseResponse(
      http.put(`mcp/${id}`, { json: payload }).json(),
      mcpSingleResponseSchema,
    )
    return res.data
  },

  async remove(id: number): Promise<void> {
    await http.delete(`mcp/${id}`).json()
  },

  async test(payload: TestMCPInput): Promise<MCPTestResult> {
    const res = await parseResponse(
      http.post('mcp/test', { json: payload, timeout: 20000 }).json(),
      mcpTestResultSchema,
    )
    return res.data
  },
}
