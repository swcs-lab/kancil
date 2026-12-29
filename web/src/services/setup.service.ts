import { z } from 'zod'
import { http, parseResponse } from '@/services/http'

export const providerSummarySchema = z.object({
  provider_type: z.string(),
  label: z.string(),
  model_name: z.string(),
  base_url: z.string().optional(),
  has_api_key: z.boolean(),
})

export const importedItemSchema = z.object({
  kind: z.enum(['skill', 'workflow', 'rule']),
  slug: z.string().optional(),
  name: z.string(),
  description: z.string().optional(),
  category: z.string().optional(),
  tags: z.array(z.string()).optional(),
  filename: z.string(),
  storage_path: z.string().optional(),
  file_count: z.number().optional(),
  vector_synced: z.boolean().optional(),
  enabled: z.boolean().optional(),
  content: z.string(),
})

export const exploreSkillSchema = z.object({
  id: z.string(),
  source: z.string(),
  skill_id: z.string(),
  name: z.string(),
  installs: z.number(),
  slug: z.string(),
  installed: z.boolean(),
})

export const exploreSkillsResponseSchema = z.object({
  success: z.boolean(),
  data: z.array(exploreSkillSchema).nullable().optional().transform((v) => v ?? []),
})

export const installedSkillsResponseSchema = z.object({
  success: z.boolean(),
  data: z.array(importedItemSchema).nullable().optional().transform((v) => v ?? []),
})

export const setupStatusSchema = z.object({
  success: z.boolean(),
  data: z.object({
    initialized: z.boolean(),
    onboarding_step: z.number().optional(),
    password_required: z.boolean(),
    active_provider: providerSummarySchema.optional(),
    persona_name: z.string().optional(),
    persona_prompt: z.string().optional(),
    default_language: z.string().optional(),
    embedding_model_id: z.string().optional(),
    embedding_vector_dim: z.number().optional(),
    imported_count: z.number(),
    imported_items: z.array(importedItemSchema).optional(),
    embedding_ready: z.boolean().optional(),
    summary: z.string().optional(),
  }),
})

export const embeddingStatusSchema = z.object({
  success: z.boolean(),
  data: z.object({
    ready: z.boolean(),
    model_id: z.string(),
    model_path: z.string(),
    dimensions: z.number(),
  }),
})

export const embedResponseSchema = z.object({
  success: z.boolean(),
  data: z.object({
    embeddings: z.array(z.array(z.number())),
    dimensions: z.number(),
  }),
})

export const importResponseSchema = z.object({
  success: z.boolean(),
  data: z.object({
    items: z.array(importedItemSchema).nullable().transform((v) => v ?? []),
  }),
})

export const generateSummaryResponseSchema = z.object({
  success: z.boolean(),
  data: z.object({
    summary: z.string(),
    generated_by: z.enum(['ai', 'fallback']),
    warning: z.string().optional(),
  }),
})

export const unlockResponseSchema = z.object({
  success: z.boolean(),
  data: z.object({
    unlocked: z.boolean(),
  }),
})

export const testConnectionResponseSchema = z.object({
  success: z.boolean(),
  data: z.object({
    connected: z.boolean(),
    latency_ms: z.number().optional(),
    reply: z.string().optional(),
    error: z.string().optional(),
  }),
})

export const modelsResponseSchema = z.object({
  success: z.boolean(),
  data: z.object({
    models: z.array(z.string()).nullable().transform((v) => v ?? []),
    error: z.string().optional(),
  }),
})

export const deviceSpecsSchema = z.object({
  cpu_cores: z.number(),
  total_ram_mb: z.number(),
  available_ram_mb: z.number(),
  available_disk_mb: z.number(),
  os: z.string(),
  arch: z.string(),
})

export const aiRecommendationSchema = z.object({
  recommended_model_id: z.string(),
  alternative_model_id: z.string(),
  reason: z.string(),
  generated_by: z.string(),
})

export const catalogModelMetadataSchema = z.object({
  id: z.string(),
  name: z.string(),
  params: z.string(),
  size: z.string(),
  min_spec: z.string(),
  rec_spec: z.string(),
  vector_dim: z.number(),
  is_multivector: z.boolean(),
  languages: z.array(z.string()),
  notes_key: z.string(),
})

export const enrichedEmbeddingModelSchema = z.object({
  id: z.string(),
  label: z.string(),
  notes_key: z.string(),
  status: z.enum(['recommended', 'compatible', 'tight', 'insufficient']),
  is_recommended: z.boolean(),
  is_downloaded: z.boolean(),
  metadata: catalogModelMetadataSchema,
})

export const personaAIResponseSchema = z.object({
  success: z.boolean(),
  data: z.object({
    name: z.string().optional(),
    prompt: z.string().optional(),
  }),
})

export const embeddingCatalogResponseSchema = z.object({
  success: z.boolean(),
  data: z.object({
    device_specs: deviceSpecsSchema,
    ai_recommendation: aiRecommendationSchema,
    models: z.array(enrichedEmbeddingModelSchema),
  }),
})

export type ProviderSummary = z.infer<typeof providerSummarySchema>
export type ImportedItem = z.infer<typeof importedItemSchema>
export type ExploreSkill = z.infer<typeof exploreSkillSchema>
export type SetupStatus = z.infer<typeof setupStatusSchema>['data']
export type GenerateSummaryResult = z.infer<typeof generateSummaryResponseSchema>['data']
export type TestConnectionResult = z.infer<typeof testConnectionResponseSchema>['data']
export type EmbeddingStatus = z.infer<typeof embeddingStatusSchema>['data']
export type ListModelsResult = z.infer<typeof modelsResponseSchema>['data']
export type EmbeddingCatalogResult = z.infer<typeof embeddingCatalogResponseSchema>['data']
export type EnrichedEmbeddingModel = z.infer<typeof enrichedEmbeddingModelSchema>

export interface GenerateSummaryPayload {
  provider_type: string
  provider_label: string
  api_key: string
  base_url: string
  model_name: string
  persona_name: string
  persona_prompt: string
  language: string
  embedding_model_id?: string
  embedding_vector_dim?: number
  imported_items: ImportedItem[]
  password_enabled: boolean
}

export interface CompleteSetupPayload extends GenerateSummaryPayload {
  new_password: string
  confirm_password: string
  summary: string
}

export interface SaveProgressPayload {
  step: number
  language?: string
  provider_type?: string
  provider_label?: string
  api_key?: string
  base_url?: string
  model_name?: string
  embedding_model_id?: string
  embedding_vector_dim?: number
  persona_name?: string
  persona_prompt?: string
  imported_items?: ImportedItem[]
  sync_imports?: boolean
  password_enabled?: boolean
  new_password?: string
  confirm_password?: string
}

export const setupService = {
  async getStatus(): Promise<SetupStatus> {
    const res = await parseResponse(http.get('setup/status').json(), setupStatusSchema)
    return res.data
  },

  async testConnection(payload: {
    provider_type: string
    api_key: string
    base_url: string
    model_name: string
  }): Promise<TestConnectionResult> {
    const res = await parseResponse(
      http.post('setup/test-connection', { json: payload }).json(),
      testConnectionResponseSchema,
    )
    return res.data
  },

  async listModels(payload: {
    provider_type: string
    api_key: string
    base_url: string
  }): Promise<ListModelsResult> {
    const res = await parseResponse(
      http.post('setup/models', { json: payload }).json(),
      modelsResponseSchema,
    )
    return res.data
  },

  async getEmbeddingStatus(): Promise<EmbeddingStatus> {
    const res = await parseResponse(http.get('setup/embedding/status').json(), embeddingStatusSchema)
    return res.data
  },

  async getEmbeddingCatalog(params?: {
    use_case?: string
    language?: string
  }): Promise<EmbeddingCatalogResult> {
    const searchParams: Record<string, string> = {}
    if (params?.use_case) searchParams.use_case = params.use_case
    if (params?.language) searchParams.language = params.language
    const res = await parseResponse(
      http.get('embedding-models', { searchParams }).json(),
      embeddingCatalogResponseSchema,
    )
    return res.data
  },

  async recommendEmbeddingModels(payload: {
    provider_type?: string
    api_key?: string
    base_url?: string
    model_name?: string
    use_case?: string
    language?: string
  }): Promise<EmbeddingCatalogResult> {
    const res = await parseResponse(
      http.post('embedding-models/recommend', { json: payload }).json(),
      embeddingCatalogResponseSchema,
    )
    return res.data
  },

  async downloadSelectedEmbeddingModel(modelId: string): Promise<void> {
    const resp = await fetch('/api/v1/embedding-models/download', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ model_id: modelId }),
    })
    const json: unknown = await resp.json()
    if (!resp.ok) {
      const errMsg =
        typeof json === 'object' && json !== null && 'message' in json
          ? String((json as { message: unknown }).message)
          : 'Failed to download embedding model'
      throw new Error(errMsg)
    }
  },

  async downloadEmbeddingModel(): Promise<EmbeddingStatus> {
    const resp = await fetch('/api/v1/setup/embedding/download', {
      method: 'POST',
    })
    const json: unknown = await resp.json()
    if (!resp.ok) {
      const errMsg =
        typeof json === 'object' && json !== null && 'message' in json
          ? String((json as { message: unknown }).message)
          : 'Failed to download embedding model'
      throw new Error(errMsg)
    }
    const parsed = embeddingStatusSchema.parse(json)
    return parsed.data
  },

  async testEmbedding(text: string): Promise<{ dimensions: number; sample: number[] }> {
    const res = await parseResponse(
      http.post('embed', { json: { texts: [text] } }).json(),
      embedResponseSchema,
    )
    const first = res.data.embeddings[0] ?? []
    return {
      dimensions: first.length || res.data.dimensions,
      sample: first.slice(0, 4),
    }
  },

  async importFiles(files: File[]): Promise<ImportedItem[]> {
    const formData = new FormData()
    for (const f of files) {
      formData.append('files', f)
    }
    const resp = await fetch('/api/v1/setup/import', {
      method: 'POST',
      body: formData,
      signal: AbortSignal.timeout(90000),
    })
    const json: unknown = await resp.json()
    if (!resp.ok) {
      const errMsg =
        typeof json === 'object' && json !== null && 'message' in json
          ? String((json as { message: unknown }).message)
          : 'Failed to import files'
      throw new Error(errMsg)
    }
    const parsed = importResponseSchema.parse(json)
    return parsed.data.items
  },

  async deleteImport(slug: string): Promise<void> {
    await http.delete(`setup/import/${encodeURIComponent(slug)}`).json()
  },

  async exploreSkills(query = ''): Promise<ExploreSkill[]> {
    const qs = query.trim() ? `?q=${encodeURIComponent(query.trim())}` : ''
    const res = await parseResponse(
      http.get(`setup/skills/explore${qs}`, { timeout: 15000 }).json(),
      exploreSkillsResponseSchema,
    )
    return res.data
  },

  async listInstalledSkills(): Promise<ImportedItem[]> {
    const res = await parseResponse(
      http.get('setup/skills/installed').json(),
      installedSkillsResponseSchema,
    )
    return res.data
  },

  async installRemoteSkill(payload: {
    source: string
    skill_id: string
    name: string
  }): Promise<void> {
    const resp = await fetch('/api/v1/setup/skills/install', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
      signal: AbortSignal.timeout(30000),
    })
    if (!resp.ok) {
      let errMsg = `Failed to install skill (${resp.status})`
      try {
        const json: unknown = await resp.json()
        if (typeof json === 'object' && json !== null && 'message' in json) {
          errMsg = String((json as { message: unknown }).message)
        }
      } catch {
        // fallback to status error
      }
      throw new Error(errMsg)
    }
  },

  async toggleSkill(slug: string, enabled: boolean): Promise<void> {
    await http
      .patch(`setup/skills/${encodeURIComponent(slug)}/toggle`, { json: { enabled } })
      .json()
  },

  async generateSummary(payload: GenerateSummaryPayload): Promise<GenerateSummaryResult> {
    const res = await parseResponse(
      http.post('setup/generate-summary', { json: payload, timeout: 95000 }).json(),
      generateSummaryResponseSchema,
    )
    return res.data
  },

  async completeSetup(payload: CompleteSetupPayload): Promise<SetupStatus> {
    const res = await parseResponse(
      http.post('setup/complete', { json: payload }).json(),
      setupStatusSchema,
    )
    return res.data
  },

  async saveProgress(payload: SaveProgressPayload): Promise<SetupStatus> {
    const res = await parseResponse(
      http.post('setup/progress', { json: payload }).json(),
      setupStatusSchema,
    )
    return res.data
  },

  async generatePersonaName(payload: {
    provider_type: string
    api_key: string
    base_url: string
    model_name: string
    language: string
    persona_name: string
    persona_prompt: string
  }): Promise<string> {
    const res = await parseResponse(
      http.post('setup/persona/generate-name', { json: payload, timeout: 65000 }).json(),
      personaAIResponseSchema,
    )
    return res.data.name ?? ''
  },

  async improvePersonaPrompt(payload: {
    provider_type: string
    api_key: string
    base_url: string
    model_name: string
    language: string
    persona_name: string
    persona_prompt: string
  }): Promise<string> {
    const res = await parseResponse(
      http.post('setup/persona/improve-prompt', { json: payload, timeout: 95000 }).json(),
      personaAIResponseSchema,
    )
    return res.data.prompt ?? ''
  },

  async unlock(password: string): Promise<boolean> {
    const res = await parseResponse(
      http.post('setup/unlock', { json: { password } }).json(),
      unlockResponseSchema,
    )
    return res.data.unlocked
  },

  async updateLanguage(language: string): Promise<void> {
    await http.post('setup/language', { json: { language } }).json()
  },
}
