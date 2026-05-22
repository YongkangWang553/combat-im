let authToken = ''

export function setAuthToken(token: string) {
  authToken = token
}

export function clearAuthToken() {
  authToken = ''
}

export async function api(path: string, options: RequestInit = {}): Promise<Response> {
  const headers = new Headers(options.headers ?? {})
  if (authToken) {
    headers.set('Authorization', `Bearer ${authToken}`)
  }
  return fetch(path, { ...options, headers })
}
