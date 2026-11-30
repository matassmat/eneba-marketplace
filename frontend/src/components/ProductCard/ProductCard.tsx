// One product tile in the store grid: image on top, then name, platform/region,
// and the lowest price ("From"), with the discount vs. the original price.
import { Link } from 'react-router'
import type { ProductSummary } from '../../api/types.ts'
import { discountPercent, formatPrice } from '../../utils/format.ts'
import ProductImage from '../ProductImage/ProductImage.tsx'
import styles from './ProductCard.module.css'

export default function ProductCard({ product }: { product: ProductSummary }) {
  const price = product.from_price_cents
  const discount = price === null ? 0 : discountPercent(product.original_price_cents, price)

  return (
    <Link to={`/product/${product.slug}`} className={styles.card}>
      <ProductImage src={product.image_url} name={product.name} />

      <div className={styles.body}>
        <h3 className={styles.name}>{product.name}</h3>
        <p className={styles.meta}>
          {product.platform} · {product.region}
        </p>

        <div className={styles.priceBlock}>
          {price === null ? (
            <span className={styles.soldOut}>Sold out</span>
          ) : (
            <>
              <span className={styles.from}>From</span>
              <div className={styles.priceRow}>
                <span className={styles.price}>{formatPrice(price)}</span>
                {discount > 0 && <span className={styles.discount}>-{discount}%</span>}
              </div>
              {discount > 0 && (
                <span className={styles.original}>{formatPrice(product.original_price_cents)}</span>
              )}
            </>
          )}
        </div>

        <p className={styles.wishlist}>♥ {product.wishlist_count}</p>
      </div>
    </Link>
  )
}
