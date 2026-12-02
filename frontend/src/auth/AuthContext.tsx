// Login state for the whole app, shared through React Context (like the cart).
//
// The token is kept in localStorage and sent as "Authorization: Bearer <token>".
// Why not a cookie: the frontend (vercel.app) and the API (onrender.com) are
// different sites, so an API cookie would be a third-party cookie, which many
// browsers block. A header works on any domain and can't be abused by CSRF
// (browsers never add it to requests by themselves). See README for the trade-off.
import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { fetchMe, loginRequest, registerRequest, setUnauthorizedHandler } from '../api/client.ts'
import type { User } from '../api/types.ts'

const TOKEN_KEY = 'eneba-token'

interface AuthContextValue {
  user: User | null // null = logged out
  token: string | null
  login: (email: string, password: string) => Promise<void>
  register: (email: string, password: string) => Promise<void>
  logout: () => void
}

const AuthContext = createContext<AuthContextValue | null>(null)

// Read the user from the token itself. A JWT's middle part is just base64 JSON,
// so the browser can READ it (email, id, expiry) without a request. This is not
// a security check (the server verifies the signature on every request); it only
// lets the header show the email instantly and drop expired tokens.
function userFromToken(token: string): User | null {
  try {
    const base64 = token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')
    const json = new TextDecoder().decode(Uint8Array.from(atob(base64), (c) => c.charCodeAt(0)))
    const payload = JSON.parse(json)
    if (typeof payload.exp !== 'number' || payload.exp * 1000 < Date.now()) return null // expired
    return { id: Number(payload.sub), email: payload.email }
  } catch {
    return null // not a readable token
  }
}

function loadToken(): string | null {
  try {
    const token = localStorage.getItem(TOKEN_KEY)
    return token && userFromToken(token) ? token : null
  } catch {
    return null // storage blocked: start logged out
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [token, setToken] = useState<string | null>(loadToken)
  const user = useMemo(() => (token ? userFromToken(token) : null), [token])

  // Keep localStorage in sync with the token.
  useEffect(() => {
    try {
      if (token) localStorage.setItem(TOKEN_KEY, token)
      else localStorage.removeItem(TOKEN_KEY)
    } catch {
      // storage blocked: login still works until the page reloads
    }
  }, [token])

  const logout = useCallback(() => setToken(null), [])

  // Any API call that sent our token and got 401 logs us out (see client.ts).
  useEffect(() => {
    setUnauthorizedHandler(logout)
    return () => setUnauthorizedHandler(null)
  }, [logout])

  // Ask the server once per token whether it is still valid (e.g. the user was
  // deleted). A 401 triggers logout through the handler above; network errors
  // are ignored so a sleeping server doesn't log anyone out.
  useEffect(() => {
    if (!token) return
    const controller = new AbortController()
    fetchMe(token, controller.signal).catch(() => {})
    return () => controller.abort()
  }, [token])

  const login = useCallback(async (email: string, password: string) => {
    const res = await loginRequest(email, password)
    setToken(res.token)
  }, [])

  const register = useCallback(async (email: string, password: string) => {
    const res = await registerRequest(email, password)
    setToken(res.token)
  }, [])

  const value = useMemo(
    () => ({ user, token: user ? token : null, login, register, logout }),
    [user, token, login, register, logout],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

// Hook used by components: const { user, logout } = useAuth()
// eslint-disable-next-line react/only-export-components
export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used inside <AuthProvider>')
  return ctx
}
