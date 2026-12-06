// Invisible helper (renders nothing), mounted once in App.
// When the site loads (or the user logs in) and a checkout was started
// earlier, ask the backend how it ended:
//   paid      -> remove the bought offers from the cart
//   cancelled -> nothing was bought, just forget the note
//   pending   -> keep the note, check again on the next visit
// This works even if the buyer never reached the success page.
import { useEffect } from 'react'
import { ApiError, fetchOrderBySession } from '../api/client.ts'
import { useAuth } from '../auth/AuthContext.tsx'
import { useCart } from '../cart/CartContext.tsx'
import { clearPendingCheckout, loadPendingCheckout } from '../cart/pendingCheckout.ts'

export default function PendingCheckoutSync() {
  const { token } = useAuth()
  const { removeItem } = useCart()

  useEffect(() => {
    const pending = loadPendingCheckout()
    if (!pending || !token) return
    const controller = new AbortController()

    fetchOrderBySession(token, pending.sessionId, controller.signal)
      .then((order) => {
        if (order.status === 'paid') {
          pending.offerIds.forEach(removeItem)
          clearPendingCheckout()
        } else if (order.status === 'cancelled') {
          clearPendingCheckout()
        }
      })
      .catch((err) => {
        // 404 = not this user's order (e.g. someone else logged in): forget it.
        if (err instanceof ApiError && err.status === 404) clearPendingCheckout()
        // network errors: keep the note and try again next time
      })

    return () => controller.abort()
  }, [token, removeItem])

  return null
}
