import { z } from 'zod'
import { http, parseResponse } from '@/services/http'

export const providerConfigSchema = z.object({
  id: z.number(),
  provider_type: z.string(),
  label: z.string(),
  base_url: z.string().optional().default(''),
  model_name: z.string().optional().default(''),
  is_active: z.boolean(),
  has_api_key: z.boolean(),
})

export const routerEntrySchema = z.object({
  id: z.string(),
  router_id: z.string(),
  provider_id: z.number().optional().default(0),
  provider_type: z.string(),
  model_name: z.string(),
  effort_level: z.string(),
  sort_order: z.number(),
})

export const modelRouterSchema = z.object({
  id: z.string(),
  name: z.string(),
  system_prompt: z.string().optional().default(''),
  sort_order: z.number(),
  entries: z
    .array(routerEntrySchema)
    .nullable()
    .optional()
    .transform((v) => v ?? []),
})

export const orchestratorSettingSchema = z.object({
  provider_id: z.number().optional().default(0),
  provider_type: z.string().optional().default(''),
  model_name: z.string().optional().default(''),
  effort_level: z.string().optional().default('low'),
})

const providersListResponseSchema = z.object({
  success: z.boolean(),
  data: z.array(providerConfigSchema).nullable().optional().transform((v) => v ?? []),
})

const providerResponseSchema = z.object({
  success: z.boolean(),
  data: providerConfigSchema,
})

const routersListResponseSchema = z.object({
  success: z.boolean(),
  data: z.array(modelRouterSchema).nullable().optional().transform((v) => v ?? []),
})

const routerResponseSchema = z.object({
  success: z.boolean(),
  data: modelRouterSchema,
})

const routerEntryResponseSchema = z.object({
  success: z.boolean(),
  data: routerEntrySchema,
})

const orchestratorResponseSchema = z.object({
  success: z.boolean(),
  data: orchestratorSettingSchema,
})

export type ProviderConfig = z.infer<typeof providerConfigSchema>
export type ModelRouterEntry = z.infer<typeof routerEntrySchema>
export type ModelRouter = z.infer<typeof modelRouterSchema>
export type OrchestratorSetting = z.infer<typeof orchestratorSettingSchema>

export const modelsService = {
  async listProviders(providerType?: string): Promise<ProviderConfig[]> {
    const qs = providerType ? `?provider_type=${encodeURIComponent(providerType)}` : ''
    const res = await parseResponse(http.get(`models/providers${qs}`).json(), providersListResponseSchema)
    return res.data
  },

  async saveProvider(payload: {
    id?: number
    provider_type: string
    label?: string
    api_key?: string
    base_url?: string
    model_name?: string
    is_active: boolean
  }): Promise<ProviderConfig> {
    const res = await parseResponse(
      http.put('models/providers', { json: payload }).json(),
      providerResponseSchema,
    )
    return res.data
  },

  async deleteProvider(id: number): Promise<void> {
    await http.delete(`models/providers/${id}`).json()
  },

  async listRouters(): Promise<ModelRouter[]> {
    const res = await parseResponse(http.get('models/routers').json(), routersListResponseSchema)
    return res.data
  },

  async createRouter(payload: { name: string; system_prompt: string }): Promise<ModelRouter> {
    const res = await parseResponse(
      http.post('models/routers', { json: payload }).json(),
      routerResponseSchema,
    )
    return res.data
  },

  async updateRouter(
    id: string,
    payload: { name: string; system_prompt: string },
  ): Promise<ModelRouter> {
    const res = await parseResponse(
      http.put(`models/routers/${encodeURIComponent(id)}`, { json: payload }).json(),
      routerResponseSchema,
    )
    return res.data
  },

  async deleteRouter(id: string): Promise<void> {
    await http.delete(`models/routers/${encodeURIComponent(id)}`).json()
  },

  async addRouterEntry(
    routerId: string,
    payload: { provider_id?: number; provider_type: string; model_name: string; effort_level: string },
  ): Promise<ModelRouterEntry> {
    const res = await parseResponse(
      http.post(`models/routers/${encodeURIComponent(routerId)}/entries`, { json: payload }).json(),
      routerEntryResponseSchema,
    )
    return res.data
  },

  async deleteRouterEntry(routerId: string, entryId: string): Promise<void> {
    await http
      .delete(
        `models/routers/${encodeURIComponent(routerId)}/entries/${encodeURIComponent(entryId)}`,
      )
      .json()
  },

  async reorderRouterEntries(routerId: string, entryIds: string[]): Promise<void> {
    await http
      .put(`models/routers/${encodeURIComponent(routerId)}/entries/reorder`, {
        json: { entry_ids: entryIds },
      })
      .json()
  },

  async getOrchestrator(): Promise<OrchestratorSetting> {
    const res = await parseResponse(http.get('models/orchestrator').json(), orchestratorResponseSchema)
    return res.data
  },

  async saveOrchestrator(payload: OrchestratorSetting): Promise<OrchestratorSetting> {
    const res = await parseResponse(
      http.put('models/orchestrator', { json: payload }).json(),
      orchestratorResponseSchema,
    )
    return res.data
  },
}
