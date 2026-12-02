// Wraps pages that need login (order history now, checkout later).
// Not logged in -> go to /login?redirect=<this page>, and login brings you back.
import type { ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router'
import { useAuth } from '../auth/AuthContext.tsx'
import { loginUrl } from '../utils/redirect.ts'

export default function RequireAuth({ children }: { children: ReactNode }) {
  const { user } = useAuth()
  const location = useLocation()

  if (!user) {
    // replace: the protected URL isn't kept in history, so "Back" doesn't loop here.
    return <Navigate to={loginUrl(location.pathname + location.search)} replace />
  }
  return children
}
