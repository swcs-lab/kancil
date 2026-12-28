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
    changes: z.array(gitChangeSchema).default([]),
  }),
})

export const generateCommitResponseSchema = z.object({
  success: z.boolean(),
  data: z.object({
    message: z.string(),
  }),
})

export type TreeEntry = z.infer<typeof treeEntrySchema>
export type FileContent = z.infer<typeof fileContentSchema>['data']
export type GitChange = z.infer<typeof gitChangeSchema>
export type GitStatus = z.infer<typeof gitStatusSchema>['data']

export const workspaceService = {
  async getTree(path = ''): Promise<{ root: string; path: string; entries: TreeEntry[] }> {
    const query = path ? `?path=${encodeURIComponent(path)}` : ''
    const res = await parseResponse(http.get(`workspace/tree${query}`).json(), treeResponseSchema)
    return res.data
  },

  async readFile(path: string): Promise<FileContent> {
    const res = await parseResponse(
      http.get(`workspace/file?path=${encodeURIComponent(path)}`).json(),
      fileContentSchema,
    )
    return res.data
  },

  async getGitStatus(): Promise<GitStatus> {
    const res = await parseResponse(http.get('workspace/git').json(), gitStatusSchema)
    return res.data
  },

  async commitChanges(message: string): Promise<GitStatus> {
    const res = await parseResponse(
      http.post('workspace/git/commit', { json: { message } }).json(),
      gitStatusSchema,
    )
    return res.data
  },

  async generateCommitMessage(): Promise<string> {
    const res = await parseResponse(
      http.post('workspace/git/generate-message', { timeout: 30000 }).json(),
      generateCommitResponseSchema,
    )
    return res.data.message
  },
}
