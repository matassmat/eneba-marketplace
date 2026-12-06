// /checkout/success?session_id=cs_... (login required): where Stripe sends
// the buyer after paying.
//
// Landing here does NOT make the order paid. Only Stripe's webhook to our
// backend does. So this page asks the backend every 2 seconds until the order
// is "paid", then shows the keys (the same keys stay in My orders forever).
import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router'
import { ApiError, fetchOrderBySession } from '../../api/client.ts'
import type { Order } from '../../api/types.ts'
import { useAuth } from '../../auth/AuthContext.tsx'
import { useCart } from '../../cart/CartContext.tsx'
import { clearPendingCheckout } from '../../cart/pendingCheckout.ts'
import OrderCard from '../../components/OrderCard/OrderCard.tsx'
import styles from './CheckoutSuccessPage.module.css'

const POLL_EVERY_MS = 2000
const MAX_TRIES = 30 // about 60 seconds

interface PollState {
  order?: Order
  tries: number
  error?: string
}

export default function CheckoutSuccessPage() {
  const { token } = useAuth()
  const { clear } = useCart()
  const [searchParams] = useSearchParams()
  const sessionId = searchParams.get('session_id')
  const [state, setState] = useState<PollState>({ tries: 0 })

  useEffect(() => {
    if (!sessionId || !token) return
    let stopped = false // set by the cleanup when the page closes
    let timer: ReturnType<typeof setTimeout> | undefined
    let tries = 0

    async function check() {
      tries++
      try {
        const order = await fetchOrderBySession(token!, sessionId!)
        if (stopped) return
        // Stripe only sends buyers here after a successful payment, so the
        // cart can be emptied (not for a cancelled order: nothing was bought).
        if (order.status !== 'cancelled') clear()
        if (order.status !== 'pending') clearPendingCheckout() // finished: forget the note
        setState({ order, tries })
        if (order.status === 'pending' && tries < MAX_TRIES) timer = setTimeout(check, POLL_EVERY_MS)
      } catch (err) {
        if (stopped) return
        const notFound = err instanceof ApiError && err.status === 404
        if (notFound && tries < MAX_TRIES) {
          timer = setTimeout(check, POLL_EVERY_MS)
        } else {
          setState({ tries, error: err instanceof Error ? err.message : 'Could not load your order' })
        }
      }
    }
    check()

    return () => {
      stopped = true
      clearTimeout(timer)
    }
  }, [sessionId, token, clear])

  const { order, tries, error } = state
  const gaveUp = order?.status === 'pending' && tries >= MAX_TRIES

  let content
  if (!sessionId) {
    content = <Message title="Nothing to show" text="This page is opened by the payment provider after you pay." />
  } else if (error) {
    content = <Message title="Something went wrong" text={`We couldn't load your order (${error}). If you paid, it will appear in My orders.`} />
  } else if (!order || (order.status === 'pending' && !gaveUp)) {
    content = (
      <div className={styles.waiting} aria-busy="true">
        <span className={styles.spinner} aria-hidden="true" />
        <div>
          <h1>Confirming your payment…</h1>
          <p>Waiting for the payment provider to confirm. This usually takes a few seconds.</p>
        </div>
      </div>
    )
  } else if (gaveUp) {
    content = (
      <Message
        title="Payment received"
        text="Confirmation is taking longer than usual. Your keys will appear in My orders as soon as the payment is confirmed."
      />
    )
  } else if (order.status === 'cancelled') {
    content = <Message title="Payment not completed" text="This order was cancelled and nothing was charged. Your keys were released." />
  } else {
    content = (
      <>
        <div className={styles.thanks}>
          <h1>Thank you! Your keys are ready</h1>
          <p>Copy a key and redeem it on the platform shown on the product. You can always find them again in My orders.</p>
        </div>
        <OrderCard order={order} />
      </>
    )
  }

  return (
    <div className={`container ${styles.page}`}>
      {content}
      <div className={styles.links}>
        <Link to="/orders" className="btn-primary">
          Go to My orders
        </Link>
        <Link to="/store" className="btn-secondary">
          Continue shopping
        </Link>
      </div>
    </div>
  )
}

function Message({ title, text }: { title: string; text: string }) {
  return (
    <div className={styles.thanks}>
      <h1>{title}</h1>
      <p>{text}</p>
    </div>
  )
}
