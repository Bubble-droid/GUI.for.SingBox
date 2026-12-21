export type HttpHeaders = Record<string, string | string[]>

const MaxErrorDetailLength = 500

export const isHttpSuccess = (status: number) => status >= 200 && status < 300

const trimErrorDetail = (detail: string) => {
  const text = detail.trim()
  return text.length > MaxErrorDetailLength ? `${text.slice(0, MaxErrorDetailLength)}...` : text
}

const extractErrorDetail = (body: unknown) => {
  if (body && typeof body === 'object' && 'message' in body) {
    const message = (body as { message?: unknown }).message
    if (typeof message === 'string' && message.trim()) {
      return trimErrorDetail(message)
    }
  }

  if (typeof body === 'string') {
    return trimErrorDetail(body)
  }

  if (body !== undefined && body !== null) {
    try {
      return trimErrorDetail(JSON.stringify(body))
    } catch {
      return trimErrorDetail(String(body))
    }
  }

  return ''
}

export class HttpError extends Error {
  public status: number
  public statusText: string
  public headers: HttpHeaders
  public body: unknown

  constructor(status: number, body: unknown, headers: HttpHeaders = {}, statusText = '') {
    const detail = extractErrorDetail(body)
    const statusLine = `HTTP ${status}${statusText ? ` ${statusText}` : ''}`
    super(detail ? `${statusLine}: ${detail}` : statusLine)
    this.name = 'HttpError'
    this.status = status
    this.statusText = statusText
    this.headers = headers
    this.body = body
  }
}
