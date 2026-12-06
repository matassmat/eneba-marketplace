// /login and /register: one form component, two modes.
// After success the user goes to ?redirect=... (checked by safeRedirect) or home.
import { useState, type FormEvent } from 'react'
import { Link, Navigate, useSearchParams } from 'react-router'
import { useAuth } from '../../auth/AuthContext.tsx'
import { safeRedirect } from '../../utils/redirect.ts'
import { usePageTitle } from '../../utils/usePageTitle.ts'
import styles from './AuthPage.module.css'

export default function AuthPage({ mode }: { mode: 'login' | 'register' }) {
  const { user, login, register } = useAuth()
  const [searchParams] = useSearchParams()
  const redirectParam = searchParams.get('redirect')
  const redirectTo = safeRedirect(redirectParam)

  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  usePageTitle(mode === 'login' ? 'Log in' : 'Create account')

  // Logged in (already, or right after a successful submit): leave this page.
  if (user) return <Navigate to={redirectTo} replace />

  const isLogin = mode === 'login'

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      if (isLogin) await login(email, password)
      else await register(email, password)
      // Success: the token is saved, `user` becomes set and the <Navigate> above runs.
    } catch (err) {
      // The backend's message, e.g. "Invalid email or password" or "Email is already registered".
      setError(err instanceof Error ? err.message : 'Something went wrong')
    } finally {
      setSubmitting(false)
    }
  }

  // Keep the redirect when switching between login and register.
  const otherPage = `${isLogin ? '/register' : '/login'}${redirectParam ? `?redirect=${encodeURIComponent(redirectParam)}` : ''}`

  return (
    <div className={`container ${styles.page}`}>
      <form className={styles.panel} onSubmit={handleSubmit}>
        <h1>{isLogin ? 'Log in' : 'Create account'}</h1>
        <p className={styles.lead}>
          {isLogin ? 'Welcome back! Log in to see your orders and wishlist.' : 'Register to save a wishlist and check out.'}
        </p>

        <label className={styles.field}>
          <span>Email</span>
          <input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            autoComplete="email"
            required
          />
        </label>

        <label className={styles.field}>
          <span>Password</span>
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            autoComplete={isLogin ? 'current-password' : 'new-password'}
            minLength={isLogin ? undefined : 8}
            maxLength={72}
            required
          />
          {!isLogin && <small>At least 8 characters.</small>}
        </label>

        {error && (
          <p className={styles.error} role="alert">
            {error}
          </p>
        )}

        <button type="submit" className={`btn-primary ${styles.submit}`} disabled={submitting}>
          {submitting ? 'Please wait…' : isLogin ? 'Log in' : 'Register'}
        </button>

        <p className={styles.switch}>
          {isLogin ? "Don't have an account? " : 'Already have an account? '}
          <Link to={otherPage}>{isLogin ? 'Register' : 'Log in'}</Link>
        </p>
      </form>
    </div>
  )
}
