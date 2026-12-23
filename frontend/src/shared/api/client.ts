export class ApiError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

async function request(path: string, mediaType: string, options?: RequestInit) {
  const headers = new Headers(options?.headers)
  headers.set('Accept', mediaType)
  const response = await fetch(path, { ...options, headers })
  const contentType = response.headers.get('Content-Type')?.split(';')[0].trim()

  if (!response.ok) {
    let message = `HTTP ${response.status}`
    if (contentType === 'application/json') {
      try {
        const body = await response.json()
        if (typeof body?.error === 'string') message = body.error
      } catch (error) {
        if (!(error instanceof SyntaxError)) throw error
      }
    }
    throw new ApiError(response.status, message)
  }

  if (contentType !== mediaType) {
    throw new ApiError(response.status, `Expected ${mediaType}, received ${contentType ?? 'no Content-Type'}`)
  }
  return response
}

export async function requestJson<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await request(path, 'application/json', options)
  return response.json()
}

export async function requestPdf(path: string, signal?: AbortSignal): Promise<Blob> {
  const response = await request(path, 'application/pdf', { signal })
  return response.blob()
}
