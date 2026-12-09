import { getCSRF, setCSRF, setUsername } from './store.js'

export async function api(path, options = {}) {
  const headers = { ...(options.headers || {}) }
  const method = options.method || 'GET'
  if (method !== 'GET' && getCSRF()) {
    headers['X-CSRF-Token'] = getCSRF()
  }
  if (options.body != null) {
    headers['Content-Type'] = 'application/json'
  }
  const res = await fetch(path, { ...options, method, headers, credentials: 'same-origin' })
  if (res.status === 401) {
    setUsername('')
    setCSRF('')
    if (!location.hash.includes('/login')) {
      location.hash = '#/login'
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
    setCSRF(me.csrf_token)
    setUsername(me.username)
    return true
  } catch {
    return false
  }
}

export async function login(usernameInput, password) {
  const data = await api('/api/login', {
    method: 'POST',
    body: JSON.stringify({ username: usernameInput, password }),
  })
  setCSRF(data.csrf_token)
  setUsername(data.username)
}

export async function logout() {
  try {
    await api('/api/logout', { method: 'POST' })
  } catch {
    /* ignore */
  }
  setUsername('')
  setCSRF('')
  location.hash = '#/login'
}
