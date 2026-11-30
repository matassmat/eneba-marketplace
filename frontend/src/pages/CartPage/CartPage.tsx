// /cart: what's in the cart (from localStorage), change quantity, remove, total.
// Checkout comes in the Stripe step.
import { Link } from 'react-router'
import { useCart } from '../../cart/CartContext.tsx'
import ProductImage from '../../components/ProductImage/ProductImage.tsx'
import { formatPrice } from '../../utils/format.ts'
import styles from './CartPage.module.css'

export default function CartPage() {
  const { items, count, totalCents, setQuantity, removeItem } = useCart()

  if (items.length === 0) {
    return (
      <div className={`container ${styles.empty}`}>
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
          <button className="btn-primary" disabled title="Checkout comes in the Stripe step">
            Checkout (coming soon)
          </button>
        </aside>
      </div>
    </div>
  )
}
