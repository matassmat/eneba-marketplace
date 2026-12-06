// /wishlist (login required): my wishlisted products as normal product cards.
import { useCallback, useState } from 'react'
import { Link } from 'react-router'
import { fetchWishlist, removeFromWishlist } from '../../api/client.ts'
import { useApi } from '../../api/useApi.ts'
import { useAuth } from '../../auth/AuthContext.tsx'
import ProductCard from '../../components/ProductCard/ProductCard.tsx'
import { usePageTitle } from '../../utils/usePageTitle.ts'
import styles from './WishlistPage.module.css'

export default function WishlistPage() {
  const { token } = useAuth()
  usePageTitle('My wishlist')
  // useCallback keeps the same function between renders, so useApi only
  // reloads when the token changes (not on every render).
  const fetcher = useCallback((signal: AbortSignal) => fetchWishlist(token ?? '', signal), [token])
  const { data, error, loading, retry } = useApi(fetcher)

  // Products removed on this page: hidden right away, no reload needed.
  const [removed, setRemoved] = useState<number[]>([])
  const [removeError, setRemoveError] = useState<string | null>(null)

  async function handleRemove(productId: number) {
    setRemoveError(null)
    try {
      await removeFromWishlist(token ?? '', productId)
      setRemoved((ids) => [...ids, productId])
    } catch (err) {
      setRemoveError(err instanceof Error ? err.message : 'Could not remove')
    }
  }

  const items = (data ?? []).filter((p) => !removed.includes(p.id))

  return (
    <div className={`container ${styles.page}`}>
      <h1 className={styles.title}>My wishlist{data ? ` (${items.length})` : ''}</h1>

      {loading && <p className={styles.message}>Loading…</p>}

      {error && (
        <div className={styles.message} role="alert">
          <p>Couldn't load your wishlist ({error}).</p>
          <button className="btn-secondary" onClick={retry}>
            Try again
          </button>
        </div>
      )}

      {removeError && (
        <p className={styles.removeError} role="alert">
          {removeError}
        </p>
      )}

      {data && items.length === 0 && (
        <div className={styles.message}>
          <p>Your wishlist is empty. Tap the heart on any product to save it here.</p>
          <Link to="/store" className="btn-primary">
            Go to store
          </Link>
        </div>
      )}

      {items.length > 0 && (
        <div className={styles.grid}>
          {items.map((p) => (
            <div key={p.id} className={styles.item}>
              <ProductCard product={p} />
              <button className={styles.remove} onClick={() => handleRemove(p.id)}>
                Remove
              </button>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
