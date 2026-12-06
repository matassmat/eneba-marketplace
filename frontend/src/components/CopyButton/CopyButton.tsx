// "Copy" button next to a key. Shows "Copied!" for 2 seconds.
// The clipboard API only works on https (or localhost); if it fails, the
// button says so and the key can still be selected by hand (one click
// selects the whole key, see .key in OrderCard.module.css).
import { useEffect, useState } from 'react'
import styles from './CopyButton.module.css'

export default function CopyButton({ text, label }: { text: string; label: string }) {
  const [state, setState] = useState<'idle' | 'copied' | 'failed'>('idle')

  async function copy() {
    try {
      await navigator.clipboard.writeText(text)
      setState('copied')
    } catch {
      setState('failed')
    }
  }

  // Go back to "Copy" a moment later.
  useEffect(() => {
    if (state === 'idle') return
    const timer = setTimeout(() => setState('idle'), 2000)
    return () => clearTimeout(timer)
  }, [state])

  return (
    <button className={`${styles.button} ${state === 'copied' ? styles.copied : ''}`} onClick={copy} aria-label={`Copy ${label}`}>
      {state === 'copied' ? 'Copied!' : state === 'failed' ? 'Select & copy' : 'Copy'}
    </button>
  )
}
