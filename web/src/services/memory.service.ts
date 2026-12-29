import { z } from 'zod'
import { http, parseResponse } from '@/services/http'

export const memoryBankSchema = z.object({
  id: z.number(),
  name: z.string(),
  description: z.string().optional().default(''),
  mission: z.string().optional().default(''),
  created_at: z.string().optional().default(''),
})

export const memoryItemSchema = z.object({
  id: z.number(),
  bank_id: z.number(),
  content: z.string(),
  kind: z.string(),
  tags: z.string().optional().default(''),
  context: z.string().optional().default(''),
  vector_synced: z.boolean().optional().default(false),
  created_at: z.string().optional().default(''),
})

export const mentalModelSchema = z.object({
  id: z.number(),
  bank_id: z.number(),
  name: z.string(),
  source_query: z.string().optional().default(''),
  content: z.string().optional().default(''),
  last_refreshed_at: z.string().nullable().optional(),
})

export const directiveSchema = z.object({
  id: z.number(),
  bank_id: z.number(),
  name: z.string(),
  content: z.string(),
  priority: z.number(),
})

const banksListSchema = z.object({
  success: z.boolean(),
  data: z.array(memoryBankSchema).nullable().optional().transform((v) => v ?? []),
})

const memoriesListSchema = z.object({
  success: z.boolean(),
  data: z.array(memoryItemSchema).nullable().optional().transform((v) => v ?? []),
})

const mentalModelsListSchema = z.object({
  success: z.boolean(),
  data: z.array(mentalModelSchema).nullable().optional().transform((v) => v ?? []),
})

const directivesListSchema = z.object({
  success: z.boolean(),
  data: z.array(directiveSchema).nullable().optional().transform((v) => v ?? []),
})

export type MemoryBank = z.infer<typeof memoryBankSchema>
export type MemoryItem = z.infer<typeof memoryItemSchema>
export type MemoryMentalModel = z.infer<typeof mentalModelSchema>
export type MemoryDirective = z.infer<typeof directiveSchema>

export const memoryService = {
  async listBanks(): Promise<MemoryBank[]> {
    const res = await parseResponse(http.get('memories/banks').json(), banksListSchema)
    return res.data
  },

  async createBank(payload: { name: string; description?: string; mission?: string }) {
    await http.post('memories/banks', { json: payload }).json()
  },

  async deleteBank(id: number) {
    await http.delete(`memories/banks/${id}`).json()
  },

  async listMemories(bankId: number): Promise<MemoryItem[]> {
    const res = await parseResponse(
      http.get(`memories?bank_id=${bankId}`).json(),
      memoriesListSchema,
    )
    return res.data
  },

  async retain(payload: {
    bank_id: number
    content: string
    kind: string
    tags?: string
    context?: string
  }) {
    await http.post('memories/retain', { json: payload }).json()
  },

  async recall(payload: { bank_id: number; query: string }): Promise<MemoryItem[]> {
    const res = await parseResponse(
      http.post('memories/recall', { json: payload }).json(),
      memoriesListSchema,
    )
    return res.data
  },

  async deleteMemory(id: number) {
    await http.delete(`memories/${id}`).json()
  },

  async listMentalModels(bankId: number): Promise<MemoryMentalModel[]> {
    const res = await parseResponse(
      http.get(`memories/mental-models?bank_id=${bankId}`).json(),
      mentalModelsListSchema,
    )
    return res.data
  },

  async createMentalModel(payload: {
    bank_id: number
    name: string
    source_query?: string
    content?: string
  }) {
    await http.post('memories/mental-models', { json: payload }).json()
  },

  async refreshMentalModel(id: number) {
    await http.post(`memories/mental-models/${id}/refresh`).json()
  },

  async deleteMentalModel(id: number) {
    await http.delete(`memories/mental-models/${id}`).json()
  },

  async listDirectives(bankId: number): Promise<MemoryDirective[]> {
    const res = await parseResponse(
      http.get(`memories/directives?bank_id=${bankId}`).json(),
      directivesListSchema,
    )
    return res.data
  },

  async createDirective(payload: {
    bank_id: number
    name: string
    content: string
    priority?: number
  }) {
    await http.post('memories/directives', { json: payload }).json()
  },

  async deleteDirective(id: number) {
    await http.delete(`memories/directives/${id}`).json()
  },
}
