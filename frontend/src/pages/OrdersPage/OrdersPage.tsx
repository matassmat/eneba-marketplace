// /orders (login required): my orders, newest first, with the bought keys.
import { useCallback } from 'react'
import { Link } from 'react-router'
import { fetchOrders } from '../../api/client.ts'
import { useApi } from '../../api/useApi.ts'
import { useAuth } from '../../auth/AuthContext.tsx'
import OrderCard from '../../components/OrderCard/OrderCard.tsx'
import { usePageTitle } from '../../utils/usePageTitle.ts'
import styles from './OrdersPage.module.css'

export default function OrdersPage() {
  const { token } = useAuth()
  usePageTitle('My orders')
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
          <OrderCard key={order.id} order={order} />
        ))}
      </div>
    </div>
  )
}
