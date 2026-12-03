import type { Role } from './roles'

export type { Role }

const TOKEN_KEY = 'study-companion.token'

export type User = {
  id: number
  name: string
  email: string
  role: Role
  created_at: string
}

export type Class = {
  id: number
  name: string
  teacher_id: number
  join_code: string
  created_at: string
}

export type ClassMember = {
  user_id: number
  name: string
  email: string
  joined_at: string
}

export type ClassDetail = {
  class: Class
  members?: ClassMember[]
}

export type SessionStatus = 'scheduled' | 'live' | 'ended'

export type Session = {
  id: number
  class_id: number
  status: SessionStatus
  created_at: string
  started_at: string | null
  ended_at: string | null
}

export type Note = {
  id: number
  session_id: number
  teacher_id: number
  body: string
  created_at: string
}

export function token(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function sessionSocketUrl(sessionID: number): string | null {
  const current = token()
  if (!current) return null
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  return `${protocol}//${window.location.host}/api/sessions/${sessionID}/ws?token=${encodeURIComponent(current)}`
}

export function storeToken(value: string) {
  localStorage.setItem(TOKEN_KEY, value)
}

export function clearToken() {
  localStorage.removeItem(TOKEN_KEY)
}

export async function apiRequest<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const headers = new Headers(options.headers)
  headers.set('Accept', 'application/json')
  if (options.body !== undefined) {
    headers.set('Content-Type', 'application/json')
  }

  const current = token()
  if (current) {
    headers.set('Authorization', `Bearer ${current}`)
  }

  const response = await fetch(path, { ...options, headers })
  const payload: unknown = await response.json().catch(() => null)

  if (!response.ok) {
    const message =
      payload !== null &&
      typeof payload === 'object' &&
      'error' in payload
        ? String(payload.error)
        : `Request failed (${response.status})`
    throw Object.assign(new Error(message), { status: response.status })
  }

  return payload as T
}
