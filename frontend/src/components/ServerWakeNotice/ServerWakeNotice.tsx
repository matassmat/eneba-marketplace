// A small bar at the bottom of the screen while API requests are unusually
// slow, which on the free hosting plan means the server is waking up from
// sleep (up to a minute). Without it, a sleeping server looks like a broken site.
import { useEffect, useState } from 'react'
import { onServerSlowChange } from '../../api/client.ts'
import styles from './ServerWakeNotice.module.css'

export default function ServerWakeNotice() {
  const [slow, setSlow] = useState(false)

  // Subscribe to the API client's "slow" signal (and unsubscribe on unmount).
  useEffect(() => onServerSlowChange(setSlow), [])

  if (!slow) return null
  return (
    <div className={styles.notice} role="status" aria-live="polite">
      <span className={styles.spinner} aria-hidden="true" />
      <div>
        <strong>Waking up the server…</strong>
        <span>The free server sleeps when nobody uses it. The first load can take up to a minute.</span>
      </div>
    </div>
  )
}
