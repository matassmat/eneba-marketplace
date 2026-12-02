// /orders (login required): my orders, newest first, with the bought keys.
import { useCallback } from 'react'
import { Link } from 'react-router'
import { fetchOrders } from '../../api/client.ts'
import type { Order } from '../../api/types.ts'
import { useApi } from '../../api/useApi.ts'
import { useAuth } from '../../auth/AuthContext.tsx'
import ProductImage from '../../components/ProductImage/ProductImage.tsx'
import { formatPrice } from '../../utils/format.ts'
import styles from './OrdersPage.module.css'

const dateFormat = new Intl.DateTimeFormat('en-IE', { dateStyle: 'medium', timeStyle: 'short' })

const STATUS_LABELS: Record<Order['status'], string> = {
  paid: 'Paid',
  pending: 'Waiting for payment',
  cancelled: 'Cancelled',
}

export default function OrdersPage() {
  const { token } = useAuth()
  const fetcher = useCallback((signal: AbortSignal) => fetchOrders(token ?? '', signal), [token])
  const { data, error, loading, retry } = useApi(fetcher)

  return (
    <div className={`container ${styles.page}`}>
      <h1 className={styles.title}>My orders</h1>

      {loading && <p className={styles.message}>Loading…</p>}

      {error && (
        <div className={styles.message} role="alert">
          <p>Couldn't load your orders ({error}).</p>
          <button className="btn-secondary" onClick={retry}>
            Try again
          </button>
        </div>
      )}

      {data && data.length === 0 && (
        <div className={styles.message}>
          <p>You haven't ordered anything yet.</p>
          <Link to="/store" className="btn-primary">
            Go to store
          </Link>
        </div>
      )}

      <div className={styles.orders}>
        {data?.map((order) => (
          <section key={order.id} className={styles.order}>
            <header className={styles.orderHeader}>
              <div>
                <h2>Order #{order.id}</h2>
                <span className={styles.date}>{dateFormat.format(new Date(order.created_at))}</span>
              </div>
              <span className={`${styles.status} ${styles[order.status]}`}>{STATUS_LABELS[order.status]}</span>
              <span className={styles.total}>{formatPrice(order.total_cents)}</span>
            </header>

            <ul className={styles.items}>
              {order.items.map((item) => (
                <li key={item.id} className={styles.item}>
                  <Link to={`/product/${item.product_slug}`} className={styles.thumb}>
                    <ProductImage src={item.image_url} name={item.product_name} />
                  </Link>
                  <div className={styles.itemInfo}>
                    <Link to={`/product/${item.product_slug}`} className={styles.itemName}>
                      {item.product_name}
                    </Link>
                    <span className={styles.seller}>
                      Seller: {item.seller_name} · {formatPrice(item.price_cents)}
                    </span>
                  </div>
                  {item.key_code ? (
                    <code className={styles.key} aria-label="Activation key">
                      {item.key_code}
                    </code>
                  ) : (
                    <span className={styles.noKey}>Key appears after payment</span>
                  )}
                </li>
              ))}
            </ul>
          </section>
        ))}
      </div>
    </div>
  )
}
