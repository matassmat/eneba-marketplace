// /product/:slug: product details + every seller's offer with "Add to cart".
import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router'
import { fetchProduct } from '../../api/client.ts'
import type { Offer, ProductDetail } from '../../api/types.ts'
import { useCart } from '../../cart/CartContext.tsx'
import ProductImage from '../../components/ProductImage/ProductImage.tsx'
import { discountPercent, formatPrice, typeLabel } from '../../utils/format.ts'
import styles from './ProductPage.module.css'

export default function ProductPage() {
  const { slug = '' } = useParams() // the :slug part of the URL
  // The last finished request and which slug it was for.
  const [result, setResult] = useState<{ slug: string; product?: ProductDetail; error?: string } | null>(null)

  useEffect(() => {
    const controller = new AbortController()
    fetchProduct(slug, controller.signal)
      .then((product) => setResult({ slug, product }))
      .catch((err: Error) => {
        if (err.name !== 'AbortError') setResult({ slug, error: err.message })
      })
    return () => controller.abort()
  }, [slug])

  // Only use a result that belongs to the slug in the URL right now;
  // otherwise (first load, or navigating to another product) we are loading.
  const current = result?.slug === slug ? result : null
  const product = current?.product
  const error = current?.error

  if (error) {
    return (
      <div className={`container ${styles.status}`}>
        <h1>{error === 'product not found' ? 'Product not found' : 'Something went wrong'}</h1>
        <p>{error}</p>
        <Link to="/store" className="btn-primary">
          Back to store
        </Link>
      </div>
    )
  }

  if (!product) {
    return <p className={`container ${styles.status}`}>Loading…</p>
  }

  const from = product.from_price_cents
  const discount = from === null ? 0 : discountPercent(product.original_price_cents, from)

  return (
    <div className={`container ${styles.page}`}>
      <Link to="/store" className={styles.back}>
        ‹ Back to store
      </Link>

      <div className={styles.top}>
        <ProductImage src={product.image_url} name={product.name} className={styles.image} />

        <div className={styles.info}>
          <h1>{product.name}</h1>

          <div className={styles.chips}>
            <span>{product.platform}</span>
            <span>{product.region}</span>
            <span>{typeLabel(product.type)}</span>
          </div>

          <dl className={styles.details}>
            {product.publisher && (
              <>
                <dt>Publisher</dt>
                <dd>{product.publisher}</dd>
              </>
            )}
            {product.release_date && (
              <>
                <dt>Release date</dt>
                <dd>{product.release_date}</dd>
              </>
            )}
            {product.genres.length > 0 && (
              <>
                <dt>Genres</dt>
                <dd>{product.genres.join(', ')}</dd>
              </>
            )}
          </dl>

          <p className={styles.wishlist}>♥ {product.wishlist_count} people have this on their wishlist</p>

          <div className={styles.priceBox}>
            {from === null ? (
              <span className={styles.price}>Sold out</span>
            ) : (
              <>
                <span className={styles.from}>From</span>
                <span className={styles.price}>{formatPrice(from)}</span>
                {discount > 0 && (
                  <>
                    <span className={styles.original}>{formatPrice(product.original_price_cents)}</span>
                    <span className={styles.discount}>-{discount}%</span>
                  </>
                )}
              </>
            )}
          </div>
        </div>
      </div>

      <section className={styles.section}>
        <h2>Offers ({product.offers.length})</h2>
        <ul className={styles.offers}>
          {product.offers.map((offer) => (
            <OfferRow key={offer.id} offer={offer} product={product} />
          ))}
        </ul>
      </section>

      {product.description && (
        <section className={styles.section}>
          <h2>Description</h2>
          <p className={styles.description}>{product.description}</p>
        </section>
      )}
    </div>
  )
}

// One seller's offer. Sold-out offers are grayed out and can't be added.
function OfferRow({ offer, product }: { offer: Offer; product: ProductDetail }) {
  const { items, addItem } = useCart()
  const inCart = items.find((i) => i.offerId === offer.id)?.quantity ?? 0
  const soldOut = offer.stock === 0
  const maxReached = inCart >= offer.stock

  function handleAdd() {
    addItem({
      offerId: offer.id,
      productSlug: product.slug,
      productName: product.name,
      imageUrl: product.image_url,
      sellerName: offer.seller_name,
      priceCents: offer.price_cents,
      stock: offer.stock,
    })
  }

  return (
    <li className={`${styles.offer} ${soldOut ? styles.offerSoldOut : ''}`}>
      <div className={styles.seller}>
        <span className={styles.sellerName}>
          {offer.seller_name}
          {offer.seller_verified && (
            <span className={styles.verified} title="Verified seller">
              ✔
            </span>
          )}
        </span>
        <span className={styles.rating}>★ {offer.seller_rating.toFixed(2)}</span>
      </div>

      <span className={styles.stock}>{soldOut ? 'Sold out' : `${offer.stock} in stock`}</span>

      <span className={styles.offerPrice}>{formatPrice(offer.price_cents)}</span>

      <div className={styles.offerAction}>
        <button className="btn-primary" onClick={handleAdd} disabled={soldOut || maxReached}>
          {soldOut ? 'Sold out' : maxReached ? 'Max in cart' : 'Add to cart'}
        </button>
        {inCart > 0 && <span className={styles.inCart}>{inCart} in cart</span>}
      </div>
    </li>
  )
}
