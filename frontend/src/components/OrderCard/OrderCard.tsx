// One order: number, date, status tag, total, and its items with the keys
// (key codes only arrive for PAID orders). Used by My orders and the
// checkout success page, so both look the same.
import { Link } from 'react-router'
import type { Order } from '../../api/types.ts'
import { formatPrice } from '../../utils/format.ts'
import CopyButton from '../CopyButton/CopyButton.tsx'
import ProductImage from '../ProductImage/ProductImage.tsx'
import styles from './OrderCard.module.css'

const dateFormat = new Intl.DateTimeFormat('en-IE', { dateStyle: 'medium', timeStyle: 'short' })

const STATUS_LABELS: Record<Order['status'], string> = {
  paid: 'Paid',
  pending: 'Waiting for payment',
  cancelled: 'Cancelled',
}

export default function OrderCard({ order }: { order: Order }) {
  return (
    <section className={styles.order}>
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
              <div className={styles.keyBox}>
                <code className={styles.key} aria-label="Activation key">
                  {item.key_code}
                </code>
                <CopyButton text={item.key_code} label={`key for ${item.product_name}`} />
              </div>
            ) : (
              <span className={styles.noKey}>
                {order.status === 'cancelled' ? 'Not charged' : 'Key appears after payment'}
              </span>
            )}
          </li>
        ))}
      </ul>
    </section>
  )
}
