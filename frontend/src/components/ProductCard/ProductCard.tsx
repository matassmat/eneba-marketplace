// One product tile in the store grid (Eneba style): portrait cover with a
// platform strip, then name, region tag, "From <old price> -X%" and the big price.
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
      <div className={styles.imageWrap}>
        <ProductImage src={product.image_url} name={product.name} />
        {/* Dark strip over the bottom of the image with the platform. */}
        <span className={styles.platform}>{product.platform}</span>
      </div>

      <div className={styles.info}>
        <h3 className={styles.name}>{product.name}</h3>
        <span className={styles.region}>{product.region}</span>

        {price === null ? (
          <span className={styles.soldOut}>Sold out</span>
        ) : (
          <div className={styles.priceBlock}>
            <div className={styles.priceMeta}>
              From
              {discount > 0 && (
                <>
                  <s>{formatPrice(product.original_price_cents)}</s>
                  <span className={styles.discount}>-{discount}%</span>
                </>
              )}
            </div>
            <span className={styles.price}>{formatPrice(price)}</span>
          </div>
        )}
      </div>
    </Link>
  )
}
