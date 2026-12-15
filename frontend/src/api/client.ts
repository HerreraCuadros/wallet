const API_PREFIX = '/api'

export class ApiError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

// request calls the API and returns the parsed JSON body. Any failure is
// reported as an ApiError carrying the message sent by the server.
export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Response
  try {
    response = await fetch(API_PREFIX + path, init)
  } catch {
    throw new ApiError(0, 'No se pudo conectar con el servidor')
  }

  const body: unknown = await response.json().catch(() => null)
  if (!response.ok) {
    throw new ApiError(response.status, errorMessage(body, response.status))
  }
  return body as T
}

function errorMessage(body: unknown, status: number): string {
  if (typeof body === 'object' && body !== null && 'error' in body) {
    const { error } = body
    if (typeof error === 'string') return error
  }
  return `La solicitud falló (HTTP ${status})`
}
