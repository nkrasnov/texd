import { csrf, username } from './store'

export async function api(path: string, options: RequestInit = {}): Promise<any> {
  const headers: Record<string, string> = { ...(options.headers as Record<string, string> | undefined) }
  const method = options.method || 'GET'
  if (method !== 'GET' && csrf.value) {
    headers['X-CSRF-Token'] = csrf.value
  }
  if (options.body != null) {
    headers['Content-Type'] = 'application/json'
  }
  const res = await fetch(path, { ...options, method, headers, credentials: 'same-origin' })
  if (res.status === 401) {
    username.value = ''
    csrf.value = ''
    if (!window.location.hash.includes('/login')) {
      window.location.hash = '#/login'
    }
    throw new Error('unauthorized')
  }
  if (res.status === 204) return null
  const data = await res.json().catch(() => null)
  if (!res.ok) {
    throw new Error((data && data.error) || `HTTP ${res.status}`)
  }
  return data
}

export async function bootstrap() {
  try {
    const me = await api('/api/me')
    csrf.value = me.csrf_token
    username.value = me.username
  } catch {
    /* not authenticated */
  }
}

export async function login(usernameInput: string, password: string) {
  const data = await api('/api/login', {
    method: 'POST',
    body: JSON.stringify({ username: usernameInput, password }),
  })
  csrf.value = data.csrf_token
  username.value = data.username
}

export async function logout() {
  try {
    await api('/api/logout', { method: 'POST' })
  } catch {
    /* ignore */
  }
  username.value = ''
  csrf.value = ''
  window.location.hash = '#/login'
}
