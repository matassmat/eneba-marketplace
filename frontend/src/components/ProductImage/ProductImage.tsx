// An <img> that never shows the browser's "broken image" icon:
// if the URL fails to load (onError), it is replaced by an Eneba-style
// placeholder: a purple gradient with the product name on it.
import { useState } from 'react'
import styles from './ProductImage.module.css'

interface Props {
  src: string
  name: string // used for alt text and the placeholder text
  className?: string
}

export default function ProductImage({ src, name, className = '' }: Props) {
  // Remember WHICH url failed, so a new src (another product) is tried again.
  const [failedSrc, setFailedSrc] = useState<string | null>(null)

  if (!src || failedSrc === src) {
    return (
      <div className={`${styles.placeholder} ${className}`} role="img" aria-label={name}>
        <span>{name}</span>
      </div>
    )
  }

  return (
    <img
      src={src}
      alt={name}
      loading="lazy" // only download when it scrolls near the screen
      className={`${styles.image} ${className}`}
      onError={() => setFailedSrc(src)}
    />
  )
}
