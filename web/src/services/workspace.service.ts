import { z } from 'zod'
import { http, parseResponse } from '@/services/http'

export const treeEntrySchema = z.object({
  name: z.string(),
  path: z.string(),
  dir: z.string(),
  is_dir: z.boolean(),
  size: z.number(),
  ignored: z.boolean(),
})

export const browseDirSchema = z.object({
  success: z.boolean(),
  data: z.object({
    current: z.string(),
    parent: z.string(),
    home: z.string(),
    entries: z.array(treeEntrySchema),
  }),
})

export const treeResponseSchema = z.object({
  success: z.boolean(),
  data: z.object({
    root: z.string(),
    path: z.string(),
    entries: z.array(treeEntrySchema),
  }),
})

export const fileContentSchema = z.object({
  success: z.boolean(),
  data: z.object({
    path: z.string(),
    name: z.string(),
    content: z.string(),
    size: z.number(),
    binary: z.boolean(),
  }),
})

export const gitChangeSchema = z.object({
  path: z.string(),
  name: z.string(),
  dir: z.string(),
  status: z.string(),
  staged: z.boolean(),
  additions: z.number(),
  deletions: z.number(),
})

export const gitStatusSchema = z.object({
  success: z.boolean(),
  data: z.object({
    is_repo: z.boolean(),
    branch: z.string(),
    ahead: z.number(),
    behind: z.number(),
    changes: z
      .array(gitChangeSchema)
      .nullable()
      .optional()
      .transform((v) => v ?? []),
  }),
})

export const gitGraphCommitSchema = z.object({
  hash: z.string(),
  short_hash: z.string(),
  parents: z.array(z.string()).nullable().optional(),
  author: z.string(),
  email: z.string(),
  date: z.string(),
  relative_date: z.string(),
  subject: z.string(),
  refs: z.array(z.string()).nullable().optional(),
  files_changed: z.number(),
  additions: z.number(),
  deletions: z.number(),
})

export const gitGraphSchema = z.object({
  success: z.boolean(),
  data: z.object({
    is_repo: z.boolean(),
    commits: z
      .array(gitGraphCommitSchema)
      .nullable()
      .optional()
      .transform((v) => v ?? []),
  }),
})

export const pickFolderSchema = z.object({
  success: z.boolean(),
  data: z.object({
    path: z.string(),
    cancelled: z.boolean(),
    unsupported: z.boolean(),
  }),
})

export const saveFileSchema = z.object({
  success: z.boolean(),
  data: z.object({
    path: z.string(),
  }),
})

export const codeDiagnosticSchema = z.object({
  line: z.number(),
  column: z.number(),
  end_column: z.number(),
  severity: z.enum(['error', 'warning', 'info', 'hint']).catch('error'),
  message: z.string(),
  source: z.string(),
})

export const codeDiagnosticsResponseSchema = z.object({
  success: z.boolean(),
  data: z
    .array(codeDiagnosticSchema)
    .nullable()
    .optional()
    .transform((v) => v ?? []),
})

export type CodeDiagnosticItem = z.infer<typeof codeDiagnosticSchema>

export const completionItemSchema = z.object({
  label: z.string(),
  kind: z.string(),
  detail: z.string().optional().default(''),
})

export const codeCompletionsResponseSchema = z.object({
  success: z.boolean(),
  data: z
    .array(completionItemSchema)
    .nullable()
    .optional()
    .transform((v) => v ?? []),
})

export type CodeCompletionItem = z.infer<typeof completionItemSchema>

export const hoverInfoSchema = z.object({
  symbol: z.string(),
  signature: z.string(),
  documentation: z.string().optional().default(''),
  kind: z.string().optional().default(''),
  source: z.string().optional().default(''),
})

export const hoverResponseSchema = z.object({
  success: z.boolean(),
  data: hoverInfoSchema,
})

export type CodeHoverInfo = z.infer<typeof hoverInfoSchema>

export const persistedTabSchema = z.object({
  id: z.string(),
  project_id: z.string().nullable().optional().default(null),
  kind: z.enum(['chat', 'code', 'image', 'markdown']),
  title: z.string(),
  file_path: z.string().optional().default(''),
  session_id: z.string().optional().default(''),
  sort_order: z.number(),
  is_active: z.boolean(),
})

export const persistedTabsListSchema = z.object({
  success: z.boolean(),
  data: z.array(persistedTabSchema).nullable().optional().transform((v) => v ?? []),
})

export const generateCommitResponseSchema = z.object({
  success: z.boolean(),
  data: z.object({
    message: z.string(),
  }),
})

export type TreeEntry = z.infer<typeof treeEntrySchema>
export type BrowseDir = z.infer<typeof browseDirSchema>['data']
export type FileContent = z.infer<typeof fileContentSchema>['data']
export type GitChange = z.infer<typeof gitChangeSchema>
export type GitStatus = z.infer<typeof gitStatusSchema>['data']
export type GitGraphCommit = z.infer<typeof gitGraphCommitSchema>
export type GitGraph = z.infer<typeof gitGraphSchema>['data']
export type PickFolderResult = z.infer<typeof pickFolderSchema>['data']
export const projectSchema = z.object({
  id: z.string(),
  path: z.string(),
  name: z.string(),
  created_at: z.string().optional().default(''),
  updated_at: z.string().optional().default(''),
})

export const projectListSchema = z.object({
  success: z.boolean(),
  data: z.array(projectSchema).nullable().optional().transform((v) => v ?? []),
})

export const projectResponseSchema = z.object({
  success: z.boolean(),
  data: projectSchema,
})

export type PersistedTab = z.infer<typeof persistedTabSchema>
export type BackendProject = z.infer<typeof projectSchema>

export const workspaceService = {
  async pickNativeFolder(): Promise<PickFolderResult> {
    const res = await parseResponse(
      http.post('workspace/pick-folder', { timeout: 125000 }).json(),
      pickFolderSchema,
    )
    return res.data
  },

  async browseDirs(path = ''): Promise<BrowseDir> {
    const query = path ? `?path=${encodeURIComponent(path)}` : ''
    const res = await parseResponse(http.get(`workspace/browse${query}`).json(), browseDirSchema)
    return res.data
  },

  async getTree(
    root = '',
    path = '',
  ): Promise<{ root: string; path: string; entries: TreeEntry[] }> {
    const params = new URLSearchParams()
    if (root) params.set('root', root)
    if (path) params.set('path', path)
    const qs = params.toString()
    const res = await parseResponse(
      http.get(`workspace/tree${qs ? `?${qs}` : ''}`).json(),
      treeResponseSchema,
    )
    return res.data
  },

  async readFile(root: string, path: string): Promise<FileContent> {
    const params = new URLSearchParams({ path })
    if (root) params.set('root', root)
    const res = await parseResponse(
      http.get(`workspace/file?${params.toString()}`).json(),
      fileContentSchema,
    )
    return res.data
  },

  getRawFileUrl(root: string, path: string): string {
    const params = new URLSearchParams({ path })
    if (root) params.set('root', root)
    return `/api/v1/workspace/file-raw?${params.toString()}`
  },

  async saveFile(root: string, path: string, content: string): Promise<void> {
    await parseResponse(
      http.put('workspace/file', { json: { root, path, content } }).json(),
      saveFileSchema,
    )
  },

  async createEntry(root: string, path: string, isDir: boolean): Promise<void> {
    await parseResponse(
      http.post('workspace/create', { json: { root, path, is_dir: isDir } }).json(),
      saveFileSchema,
    )
  },

  async renameEntry(root: string, source: string, destination: string): Promise<void> {
    await parseResponse(
      http.post('workspace/rename', { json: { root, source, destination } }).json(),
      saveFileSchema,
    )
  },

  async deleteEntry(root: string, path: string): Promise<void> {
    const params = new URLSearchParams({ path })
    if (root) params.set('root', root)
    await parseResponse(
      http.delete(`workspace/entry?${params.toString()}`).json(),
      saveFileSchema,
    )
  },

  async getGitStatus(root = ''): Promise<GitStatus> {
    const query = root ? `?root=${encodeURIComponent(root)}` : ''
    const res = await parseResponse(http.get(`workspace/git${query}`).json(), gitStatusSchema)
    return res.data
  },

  async getGitGraph(root = ''): Promise<GitGraph> {
    const query = root ? `?root=${encodeURIComponent(root)}` : ''
    const res = await parseResponse(http.get(`workspace/git/graph${query}`).json(), gitGraphSchema)
    return res.data
  },

  async commitChanges(root: string, message: string): Promise<GitStatus> {
    const res = await parseResponse(
      http.post('workspace/git/commit', { json: { root, message } }).json(),
      gitStatusSchema,
    )
    return res.data
  },

  async generateCommitMessage(root = ''): Promise<string> {
    const res = await parseResponse(
      http.post('workspace/git/generate-message', { json: { root }, timeout: 30000 }).json(),
      generateCommitResponseSchema,
    )
    return res.data.message
  },

  async listTabs(projectId: string | null = null): Promise<PersistedTab[]> {
    const qs = projectId ? `?project_id=${encodeURIComponent(projectId)}` : ''
    const res = await parseResponse(http.get(`workspace/tabs${qs}`).json(), persistedTabsListSchema)
    return res.data
  },

  async upsertTab(payload: {
    id: string
    project_id: string | null
    kind: 'chat' | 'code' | 'image' | 'markdown'
    title: string
    file_path?: string
    session_id?: string
    sort_order: number
    is_active: boolean
  }): Promise<void> {
    await http.post('workspace/tabs', { json: payload }).json()
  },

  async reorderTabs(payload: {
    project_id: string | null
    tab_ids: string[]
    active_tab_id: string
    tabs?: Array<{
      id: string
      project_id: string | null
      kind: 'chat' | 'code' | 'image' | 'markdown'
      title: string
      file_path?: string
      session_id?: string
    }>
  }): Promise<void> {
    await http.put('workspace/tabs/reorder', { json: payload }).json()
  },

  async deleteTab(id: string): Promise<void> {
    await http.delete(`workspace/tabs/${encodeURIComponent(id)}`).json()
  },

  async listProjects(): Promise<BackendProject[]> {
    const res = await parseResponse(http.get('workspace/projects').json(), projectListSchema)
    return res.data
  },

  async getProject(id: string): Promise<BackendProject> {
    const res = await parseResponse(
      http.get(`workspace/projects/${encodeURIComponent(id)}`).json(),
      projectResponseSchema,
    )
    return res.data
  },

  async registerProject(path: string, name = ''): Promise<BackendProject> {
    const res = await parseResponse(
      http.post('workspace/projects', { json: { path, name } }).json(),
      projectResponseSchema,
    )
    return res.data
  },

  async deleteProject(id: string): Promise<void> {
    await http.delete(`workspace/projects/${encodeURIComponent(id)}`).json()
  },

  async diagnoseCode(root: string, filePath: string, content: string): Promise<CodeDiagnosticItem[]> {
    const res = await parseResponse(
      http.post('workspace/diagnostics', { json: { root, file_path: filePath, content }, timeout: 5000 }).json(),
      codeDiagnosticsResponseSchema,
    )
    return res.data
  },

  async completeCode(payload: {
    root: string
    file_path: string
    content: string
    line: number
    column: number
  }): Promise<CodeCompletionItem[]> {
    const res = await parseResponse(
      http.post('workspace/completions', { json: payload, timeout: 4000 }).json(),
      codeCompletionsResponseSchema,
    )
    return res.data
  },

  async hoverCode(payload: {
    root: string
    file_path: string
    content: string
    line: number
    column: number
  }): Promise<CodeHoverInfo> {
    const res = await parseResponse(
      http.post('workspace/hover', { json: payload, timeout: 4000 }).json(),
      hoverResponseSchema,
    )
    return res.data
  },
}
