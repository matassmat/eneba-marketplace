// /cart: what's in the cart (from localStorage), change quantity, remove, total,
// and Checkout -> Stripe's payment page.
import { useEffect, useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { ApiError, cancelCheckout, startCheckout } from '../../api/client.ts'
import type { StockProblem } from '../../api/types.ts'
import { useAuth } from '../../auth/AuthContext.tsx'
import { useCart } from '../../cart/CartContext.tsx'
import { clearPendingCheckout, loadPendingCheckout, savePendingCheckout } from '../../cart/pendingCheckout.ts'
import ProductImage from '../../components/ProductImage/ProductImage.tsx'
import { formatPrice } from '../../utils/format.ts'
import { loginUrl } from '../../utils/redirect.ts'
import { usePageTitle } from '../../utils/usePageTitle.ts'
import styles from './CartPage.module.css'

export default function CartPage() {
  const { items, count, totalCents, setQuantity, limitToStock, removeItem } = useCart()
  const { user, token } = useAuth()
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  usePageTitle('Cart')

  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [changes, setChanges] = useState<string[]>([]) // what we fixed after a 409
  const [cancelConfirmed, setCancelConfirmed] = useState(false) // backend really cancelled a payment

  // Stripe's "back" link brings the buyer here as /cart?cancelled=<session id>.
  // Tell the backend, so it closes that payment page and gives the keys back.
  const cancelledSession = searchParams.get('cancelled')
  useEffect(() => {
    if (!cancelledSession || !token) return
    if (loadPendingCheckout()?.sessionId === cancelledSession) clearPendingCheckout()
    cancelCheckout(token, cancelledSession)
      .then((res) => {
        // Only say "cancelled" when the backend actually cancelled a pending
        // payment of THIS user (not for a made-up or already finished link).
        if (res.cancelled) setCancelConfirmed(true)
      })
      .catch(() => {
        // Not critical: if this fails, the keys come back when the session expires.
      })
  }, [cancelledSession, token])

  async function handleCheckout() {
    if (!user || !token) {
      navigate(loginUrl('/cart')) // log in first, then come back to the cart
      return
    }
    setBusy(true)
    setError(null)
    setChanges([])
    try {
      // Only ids and quantities: the backend uses its own prices and stock.
      const res = await startCheckout(
        token,
        items.map((i) => ({ offer_id: i.offerId, quantity: i.quantity })),
      )
      // Remember what is being paid for, so the cart can be cleaned up later
      // even if the buyer never comes back to the success page.
      savePendingCheckout({ sessionId: res.session_id, offerIds: items.map((i) => i.offerId) })
      window.location.assign(res.checkout_url) // leave our site for Stripe's payment page
    } catch (err) {
      setBusy(false)
      const problems = (err instanceof ApiError && err.status === 409
        ? (err.details as { problems?: StockProblem[] } | null)?.problems
        : undefined) ?? []
      if (problems.length > 0) {
        // Not enough keys: fix the cart to what's really available, and say what changed.
        const messages: string[] = []
        for (const p of problems) {
          const item = items.find((i) => i.offerId === p.offer_id)
          if (!item) continue
          if (p.available === 0) {
            removeItem(p.offer_id)
            messages.push(`${item.productName} (${item.sellerName}) is sold out and was removed.`)
          } else {
            limitToStock(p.offer_id, p.available)
            messages.push(`${item.productName} (${item.sellerName}): only ${p.available} left, quantity changed.`)
          }
        }
        setChanges(messages)
      } else {
        setError(err instanceof Error ? err.message : 'Checkout failed')
      }
    }
  }

  const cancelledNotice = cancelConfirmed && (
    <p className={styles.cancelled} role="status">
      Payment cancelled. Nothing was charged{items.length > 0 ? ', and your items are still in the cart' : ''}.
    </p>
  )

  // After a 409 the cart may have become empty: still explain what happened.
  const changesNotice = changes.length > 0 && (
    <div className={styles.notice} role="alert">
      <strong>Your cart was updated:</strong>
      <ul>
        {changes.map((m) => (
          <li key={m}>{m}</li>
        ))}
      </ul>
      {items.length > 0 ? 'Please check it and try again.' : 'Nothing is left to buy right now.'}
    </div>
  )

  if (items.length === 0) {
    return (
      <div className={`container ${styles.empty}`}>
        {cancelledNotice}
        {changesNotice}
        <h1>Your cart is empty</h1>
        <p>Find something you like in the store.</p>
        <Link to="/store" className="btn-primary">
          Go to store
        </Link>
      </div>
    )
  }

  return (
    <div className={`container ${styles.page}`}>
      <h1 className={styles.title}>Cart ({count})</h1>
      {cancelledNotice}

      <div className={styles.layout}>
        <ul className={styles.items}>
          {items.map((item) => (
            <li key={item.offerId} className={styles.item}>
              <Link to={`/product/${item.productSlug}`} className={styles.thumb}>
                <ProductImage src={item.imageUrl} name={item.productName} />
              </Link>

              <div className={styles.itemInfo}>
                <Link to={`/product/${item.productSlug}`} className={styles.itemName}>
                  {item.productName}
                </Link>
                <span className={styles.seller}>Seller: {item.sellerName}</span>
                <span className={styles.unit}>{formatPrice(item.priceCents)} each</span>
              </div>

              <div className={styles.quantity}>
                <button
                  className="btn-secondary"
                  onClick={() => setQuantity(item.offerId, item.quantity - 1)}
                  disabled={item.quantity <= 1}
                  aria-label="Decrease quantity"
                >
                  −
                </button>
                <span>{item.quantity}</span>
                <button
                  className="btn-secondary"
                  onClick={() => setQuantity(item.offerId, item.quantity + 1)}
                  disabled={item.quantity >= item.stock}
                  aria-label="Increase quantity"
                >
                  +
                </button>
              </div>

              <span className={styles.lineTotal}>{formatPrice(item.priceCents * item.quantity)}</span>

              <button className={styles.remove} onClick={() => removeItem(item.offerId)}>
                Remove
              </button>
            </li>
          ))}
        </ul>

        <aside className={styles.summary}>
          <h2>Summary</h2>
          <div className={styles.totalRow}>
            <span>Total</span>
            <span className={styles.total}>{formatPrice(totalCents)}</span>
          </div>
          <p className={styles.note}>Prices and stock are confirmed at checkout.</p>

          {changesNotice}
          {error && (
            <p className={styles.error} role="alert">
              {error}
            </p>
          )}

          <button className={`btn-primary ${styles.checkout}`} onClick={handleCheckout} disabled={busy}>
            {busy ? 'Redirecting to payment…' : user ? 'Checkout' : 'Log in to check out'}
          </button>
        </aside>
      </div>
    </div>
  )
}
