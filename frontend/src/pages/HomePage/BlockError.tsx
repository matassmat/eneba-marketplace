// Error box for one homepage block, with a "Try again" button.
import styles from './BlockError.module.css'

export default function BlockError({ what, message, onRetry }: { what: string; message: string; onRetry: () => void }) {
  return (
    <div className={styles.error} role="alert">
      <span>
        Couldn't load {what}. <span className={styles.detail}>({message})</span>
      </span>
      <button className="btn-secondary" onClick={onRetry}>
        Try again
      </button>
    </div>
  )
}
