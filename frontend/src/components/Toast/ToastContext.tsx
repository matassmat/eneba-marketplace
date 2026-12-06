// Small pop-up messages ("toasts") at the bottom right, e.g. "Added to cart".
// One at a time; a new one replaces the old one; each disappears after 4 s.
// Usage: const { showToast } = useToast(); showToast('Added', { label: 'View cart', to: '/cart' })
import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { Link } from 'react-router'
import styles from './Toast.module.css'

interface ToastAction {
  label: string
  to: string // a page in the app
}

interface Toast {
  id: number // a new id restarts the 4-second timer
  message: string
  action?: ToastAction
}

interface ToastContextValue {
  showToast: (message: string, action?: ToastAction) => void
}

const ToastContext = createContext<ToastContextValue | null>(null)
const VISIBLE_MS = 4000

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toast, setToast] = useState<Toast | null>(null)

  const showToast = useCallback((message: string, action?: ToastAction) => {
    setToast({ id: Date.now(), message, action })
  }, [])

  // Hide the toast after a few seconds (timer restarts for every new toast).
  useEffect(() => {
    if (!toast) return
    const timer = setTimeout(() => setToast(null), VISIBLE_MS)
    return () => clearTimeout(timer)
  }, [toast])

  const value = useMemo(() => ({ showToast }), [showToast])

  return (
    <ToastContext.Provider value={value}>
      {children}
      {/* aria-live: screen readers read the message out when it appears. */}
      <div className={styles.region} aria-live="polite">
        {toast && (
          <div key={toast.id} className={styles.toast} role="status">
            <span className={styles.check} aria-hidden="true">
              ✔
            </span>
            <span className={styles.message}>{toast.message}</span>
            {toast.action && (
              <Link to={toast.action.to} className={styles.action} onClick={() => setToast(null)}>
                {toast.action.label}
              </Link>
            )}
            <button className={styles.close} onClick={() => setToast(null)} aria-label="Close">
              ×
            </button>
          </div>
        )}
      </div>
    </ToastContext.Provider>
  )
}

// eslint-disable-next-line react/only-export-components
export function useToast(): ToastContextValue {
  const ctx = useContext(ToastContext)
  if (!ctx) throw new Error('useToast must be used inside <ToastProvider>')
  return ctx
}
