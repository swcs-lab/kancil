import ky, { isHTTPError } from 'ky'
import type { z } from 'zod'

export const http = ky.create({
  prefix: '/api/v1',
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json',
  },
  hooks: {
    beforeRequest: [
      ({ request }) => {
        if (typeof localStorage !== 'undefined' && !request.headers.has('Authorization')) {
          const token = localStorage.getItem('kancil_token')
          if (token) {
            request.headers.set('Authorization', `Bearer ${token}`)
          }
        }
      },
    ],
    beforeError: [
      async ({ error }) => {
        if (isHTTPError(error)) {
          try {
            const data = (await error.response.clone().json()) as {
              message?: string
              error?: string
            }
            const msg = data?.message?.trim() || data?.error?.trim()
            if (msg) {
              error.message = msg
            }
          } catch {
            // keep default HTTPError message if response body is not JSON
          }
        }
        return error
      },
    ],
  },
})

export async function parseResponse<T extends z.ZodTypeAny>(
  promise: Promise<unknown>,
  schema: T,
): Promise<z.infer<T>> {
  const data = await promise
  return schema.parse(data)
}
