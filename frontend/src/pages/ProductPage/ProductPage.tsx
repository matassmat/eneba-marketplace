// /product/:slug: Eneba-style 3-column layout (cover | title + features | featured offer)
// followed by every seller's offer with "Add to cart".
import { useEffect, useState } from 'react'
import { Link, useLocation, useNavigate, useParams } from 'react-router'
import { addToWishlist, fetchProduct, removeFromWishlist } from '../../api/client.ts'
import { useAuth } from '../../auth/AuthContext.tsx'
import { loginUrl } from '../../utils/redirect.ts'
import type { Offer, ProductDetail } from '../../api/types.ts'
import { useCart } from '../../cart/CartContext.tsx'
import { useToast } from '../../components/Toast/ToastContext.tsx'
import ProductImage from '../../components/ProductImage/ProductImage.tsx'
import { discountPercent, formatPrice, typeLabel } from '../../utils/format.ts'
import { usePageTitle } from '../../utils/usePageTitle.ts'
import styles from './ProductPage.module.css'

export default function ProductPage() {
  const { slug = '' } = useParams() // the :slug part of the URL
  const { token } = useAuth()
  // The last finished request and which slug it was for.
  const [result, setResult] = useState<{ slug: string; product?: ProductDetail; error?: string } | null>(null)

  useEffect(() => {
    const controller = new AbortController()
    // With the token, the response also says if it's in MY wishlist (in_wishlist).
    fetchProduct(slug, controller.signal, token)
      .then((product) => setResult({ slug, product }))
      .catch((err: Error) => {
        if (err.name !== 'AbortError') setResult({ slug, error: err.message })
      })
    return () => controller.abort()
  }, [slug, token]) // reload after login/logout so in_wishlist is right

  // Only use a result that belongs to the slug in the URL right now;
  // otherwise (first load, or navigating to another product) we are loading.
  const current = result?.slug === slug ? result : null
  const product = current?.product
  const error = current?.error
  usePageTitle(product?.name ?? (error ? 'Product not found' : 'Loading…'))

  if (error) {
    return (
      <div className={`container ${styles.status}`}>
        <h1>{error === 'product not found' ? 'Product not found' : 'Something went wrong'}</h1>
        <p>
          {error === 'product not found'
            ? 'This product may have been removed, or the link is wrong.'
            : `We couldn't load this product (${error}).`}
        </p>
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

  // The backend returns offers with in-stock ones first, cheapest first.
  // So the first in-stock offer is the cheapest: show it as the "featured offer".
  const inStock = product.offers.filter((o) => o.stock > 0)
  const featured = inStock[0]
  const others = inStock.slice(1)

  return (
    <div className={`container ${styles.page}`}>
      <nav className={styles.breadcrumbs} aria-label="Breadcrumb">
        <Link to="/store">Store</Link>
        <span aria-hidden="true">›</span>
        <Link to={`/store?type=${product.type}`}>{typeLabel(product.type)}</Link>
        <span aria-hidden="true">›</span>
        <span className={styles.crumbCurrent}>{product.name}</span>
      </nav>

      <div className={styles.layout}>
        {/* Column 1: cover */}
        <ProductImage src={product.image_url} name={product.name} className={styles.cover} />

        {/* Column 2: title + feature rows */}
        <div className={styles.main}>
          <div className={styles.titleRow}>
            <h1>{product.name}</h1>
            {/* key: start fresh when the product (or its wishlist data) is reloaded */}
            <WishlistButton
              key={`${product.id}-${product.in_wishlist}-${product.wishlist_count}`}
              product={product}
            />
          </div>

          <ul className={styles.features}>
            <li>
              <svg viewBox="0 0 40 40" width="40" height="40" aria-hidden="true" fill="none" stroke="var(--color-region)" strokeWidth="2">
                <circle cx="20" cy="20" r="18" />
                <path d="m12 20 6 6 10-12" strokeLinecap="round" strokeLinejoin="round" />
              </svg>
              <div>
                <strong>{regionTitle(product.region)}</strong>
                <span>{regionText(product.region)}</span>
              </div>
            </li>
            <li>
              <svg viewBox="0 0 40 40" width="40" height="40" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="2">
                <rect x="4" y="12" width="32" height="18" rx="9" />
                <path d="M12 18v6M9 21h6" strokeLinecap="round" />
                <circle cx="27" cy="19" r="1.5" fill="currentColor" />
                <circle cx="30" cy="23" r="1.5" fill="currentColor" />
              </svg>
              <div>
                <strong>{product.platform}</strong>
                <span>
                  Activate/redeem on <em className={styles.link}>{product.platform}</em>
                </span>
              </div>
            </li>
            <li>
              <svg viewBox="0 0 40 40" width="40" height="40" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="2">
                <circle cx="13" cy="27" r="7" />
                <path d="m18 22 14-14m-4 4 4 4m-8 0 3 3" strokeLinecap="round" strokeLinejoin="round" />
              </svg>
              <div>
                <strong>Digital key</strong>
                <span>This is a digital edition of the product (CD-KEY)</span>
                <span className={styles.instant}>Instant delivery</span>
              </div>
            </li>
          </ul>

          <dl className={styles.details}>
            {product.publisher && (
              <div>
                <dt>Publisher:</dt>
                <dd>{product.publisher}</dd>
              </div>
            )}
            {product.release_date && (
              <div>
                <dt>Release date:</dt>
                <dd>{product.release_date}</dd>
              </div>
            )}
            {product.genres.length > 0 && (
              <div>
                <dt>Genres:</dt>
                <dd>{product.genres.join(', ')}</dd>
              </div>
            )}
          </dl>
        </div>

        {/* Column 3: featured offer panel */}
        <aside className={styles.offerPanel}>
          {featured ? (
            <>
              <span className={styles.featuredLabel}>Featured offer</span>
              <div className={styles.panelPrice}>
                <span>{formatPrice(featured.price_cents)}</span>
                {discount > 0 && from === featured.price_cents && (
                  <span className={styles.panelDiscount}>
                    <s>{formatPrice(product.original_price_cents)}</s> -{discount}%
                  </span>
                )}
              </div>
              <span className={styles.soldBy}>Sold by {featured.seller_name}</span>
              <AddToCartButton offer={featured} product={product} />
              {others.length > 0 && (
                <a href="#offers" className={styles.moreOffers}>
                  +{others.length} {others.length === 1 ? 'offer' : 'offers'} from {formatPrice(others[0].price_cents)}
                </a>
              )}
            </>
          ) : (
            <>
              <span className={styles.featuredLabel}>Out of stock</span>
              <span className={styles.panelPrice}>Sold out</span>
            </>
          )}
        </aside>
      </div>

      <section id="offers" className={styles.section}>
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

// Ribbon-shaped heart button: adds/removes the product from MY wishlist and
// shows how many people have it. Logged out -> go to login and come back here.
function WishlistButton({ product }: { product: ProductDetail }) {
  const { token } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const [state, setState] = useState({ inWishlist: product.in_wishlist, count: product.wishlist_count })
  const [busy, setBusy] = useState(false)
  const [failed, setFailed] = useState(false)

  async function toggle() {
    if (!token) {
      navigate(loginUrl(location.pathname))
      return
    }
    setBusy(true)
    setFailed(false)
    try {
      const res = state.inWishlist
        ? await removeFromWishlist(token, product.id)
        : await addToWishlist(token, product.id)
      // Use the server's answer (it also has the new total count).
      setState({ inWishlist: res.in_wishlist, count: res.wishlist_count })
    } catch {
      setFailed(true) // keep the old state, show a hint
    } finally {
      setBusy(false)
    }
  }

  const label = state.inWishlist ? 'Remove from wishlist' : 'Add to wishlist'
  return (
    <div className={styles.wishlistWrap}>
      <button
        className={`${styles.wishlist} ${state.inWishlist ? styles.wishlistActive : ''}`}
        onClick={toggle}
        disabled={busy}
        aria-pressed={state.inWishlist}
        aria-label={`${label} (${state.count} ${state.count === 1 ? 'person has' : 'people have'} it)`}
        title={label}
      >
        <svg viewBox="0 0 24 24" width="24" height="24" aria-hidden="true" fill={state.inWishlist ? 'currentColor' : 'none'} stroke="currentColor" strokeWidth="1.6">
          <path d="M12 20s-7-4.4-7-10a4 4 0 0 1 7-2.6A4 4 0 0 1 19 10c0 5.6-7 10-7 10Z" strokeLinejoin="round" />
        </svg>
        <span>{state.count}</span>
      </button>
      {failed && <span className={styles.wishlistError} role="alert">Try again</span>}
    </div>
  )
}

// Display text for the region feature row.
function regionTitle(region: string): string {
  return region === 'GLOBAL' ? 'Global' : region.charAt(0) + region.slice(1).toLowerCase()
}
function regionText(region: string): string {
  return region === 'GLOBAL' ? 'Can be activated worldwide' : `Can be activated in ${regionTitle(region)}`
}

// One seller's offer. Sold-out offers are grayed out and can't be added.
function OfferRow({ offer, product }: { offer: Offer; product: ProductDetail }) {
  const soldOut = offer.stock === 0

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

      <AddToCartButton offer={offer} product={product} />
    </li>
  )
}

// "Add to cart" for one offer, used by the featured panel and by every offer row.
// Disabled when sold out or when the cart already holds all available keys.
function AddToCartButton({ offer, product }: { offer: Offer; product: ProductDetail }) {
  const { items, addItem } = useCart()
  const { showToast } = useToast()
  const inCart = items.find((i) => i.offerId === offer.id)?.quantity ?? 0
  const soldOut = offer.stock === 0
  const maxReached = inCart >= offer.stock

  function handleAdd() {
    showToast(`${product.name} (${offer.seller_name}) added to cart`, { label: 'View cart', to: '/cart' })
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
    <div className={styles.addToCart}>
      <button className="btn-primary" onClick={handleAdd} disabled={soldOut || maxReached}>
        {soldOut ? 'Sold out' : maxReached ? 'Max in cart' : 'Add to cart'}
      </button>
      {inCart > 0 && <span className={styles.inCart}>{inCart} in cart</span>}
    </div>
  )
}
