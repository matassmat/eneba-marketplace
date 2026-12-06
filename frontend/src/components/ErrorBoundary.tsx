// Safety net for unexpected crashes in the page. Without it, one error while
// rendering makes React remove EVERYTHING: the user sees a blank page.
// With it, they see a message and a way out.
//
// It must be a class component: React only offers "catch render errors"
// (getDerivedStateFromError / componentDidCatch) for classes.
import { Component, type ErrorInfo, type ReactNode } from 'react'

interface Props {
  children: ReactNode
}

interface State {
  failed: boolean
}

export default class ErrorBoundary extends Component<Props, State> {
  state: State = { failed: false }

  static getDerivedStateFromError(): State {
    return { failed: true } // next render shows the fallback below
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('Page crashed:', error, info.componentStack)
  }

  // Last resort: the saved cart / checkout note could be what makes the page
  // crash, so offer to clear them (the login stays).
  private resetAndReload = () => {
    try {
      localStorage.removeItem('eneba-cart')
      localStorage.removeItem('eneba-pending-checkout')
    } catch {
      // ignore
    }
    window.location.assign('/')
  }

  render() {
    if (!this.state.failed) return this.props.children
    return (
      <div className="container" style={{ padding: '48px 20px', textAlign: 'center' }}>
        <h1>Something went wrong</h1>
        <p style={{ color: 'var(--color-text-secondary)', margin: '16px 0 24px' }}>
          Sorry, this page crashed. Reloading usually helps.
        </p>
        <div style={{ display: 'flex', gap: 12, justifyContent: 'center', flexWrap: 'wrap' }}>
          <button className="btn-primary" onClick={() => window.location.reload()}>
            Reload page
          </button>
          <button className="btn-secondary" onClick={this.resetAndReload}>
            Clear cart and go home
          </button>
        </div>
      </div>
    )
  }
}
