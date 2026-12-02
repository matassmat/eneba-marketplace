// Two-row header shown on every page:
// row 1 = logo, search, cart with item count, login/register; row 2 = category links.
import { startTransition, useState, type FormEvent } from 'react'
import { Link, useLocation, useNavigate, useSearchParams } from 'react-router'
import { useAuth } from '../../auth/AuthContext.tsx'
import { useCart } from '../../cart/CartContext.tsx'
import { loginUrl, safeRedirect } from '../../utils/redirect.ts'
import styles from './Header.module.css'

// Category strip links. They only open the store with existing filters
// (same query params the Filters sidebar uses), so there is no new logic here.
const NAV_LINKS = [
  { label: 'Games', to: '/store?type=game' },
  { label: 'DLC', to: '/store?type=dlc' },
  { label: 'Gift Cards', to: '/store?type=gift_card' },
  { label: 'Steam', to: '/store?platform=Steam' },
  { label: 'Xbox', to: '/store?platform=Xbox+Live' },
  { label: 'PlayStation', to: '/store?platform=PSN' },
]

export default function Header() {
  const { count } = useCart()
  const { user, logout } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const [searchParams] = useSearchParams()
  const urlSearch = searchParams.get('search') ?? ''

  // Log in / Register send you back to the page you were on. On the login or
  // register page itself, keep the redirect that is already in the URL
  // (otherwise switching between the two would forget where to go back to).
  const onAuthPage = location.pathname === '/login' || location.pathname === '/register'
  const here = onAuthPage ? safeRedirect(searchParams.get('redirect')) : location.pathname + location.search
  const redirectQuery = loginUrl(here).slice('/login'.length) // "?redirect=..."

  // Log out and go home. Both updates run in ONE transition, so React applies
  // them in the same render. Otherwise React would first render the current
  // page without a user, and on /orders or /wishlist RequireAuth would
  // redirect to /login before the navigation to "/" happens.
  function handleLogout() {
    startTransition(() => {
      logout()
      navigate('/')
    })
  }

  return (
    <header className={styles.header}>
      {/* Row 1: logo, search, cart, login */}
      <div className={`container ${styles.top}`}>
        <Link to="/" className={styles.logo} aria-label="eneba home">
          {/* Original logo: a CSS gradient blob + text wordmark. */}
          <span className={styles.logoMark} aria-hidden="true" />
          eneba
        </Link>

        {/* key: when the URL's search changes (Back button, "Clear all"), React
            creates a fresh SearchForm, so its input starts from the new value. */}
        <SearchForm key={urlSearch} initial={urlSearch} />

        <nav className={styles.actions}>
          {user && (
            <Link to="/wishlist" className={styles.iconButton} aria-label="My wishlist" title="My wishlist">
              {/* heart outline icon */}
              <svg viewBox="0 0 24 24" width="28" height="28" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.6">
                <path d="M12 20s-7-4.4-7-10a4 4 0 0 1 7-2.6A4 4 0 0 1 19 10c0 5.6-7 10-7 10Z" strokeLinejoin="round" />
              </svg>
            </Link>
          )}
          <Link to="/cart" className={styles.iconButton} aria-label={`Cart, ${count} items`}>
            {/* shopping cart outline icon */}
            <svg viewBox="0 0 24 24" width="28" height="28" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.6">
              <path d="M2 3h3l2.4 11.2a1 1 0 0 0 1 .8h9.7a1 1 0 0 0 1-.76L21 7H6" strokeLinejoin="round" />
              <circle cx="9" cy="19.5" r="1.5" />
              <circle cx="18" cy="19.5" r="1.5" />
            </svg>
            {count > 0 && <span className={styles.badge}>{count}</span>}
          </Link>
          {user ? (
            <div className={styles.auth}>
              <span className={styles.email} title={user.email}>
                {user.email}
              </span>
              <span aria-hidden="true">|</span>
              <Link to="/orders">Orders</Link>
              <span aria-hidden="true">|</span>
              <button className={styles.logout} onClick={handleLogout}>
                Log out
              </button>
            </div>
          ) : (
            <div className={styles.auth}>
              <Link to={`/login${redirectQuery}`}>Log in</Link>
              <span aria-hidden="true">|</span>
              <Link to={`/register${redirectQuery}`}>Register</Link>
            </div>
          )}
        </nav>
      </div>

      {/* Row 2: darker category strip */}
      <nav className={styles.navBar} aria-label="Categories">
        <div className={`container ${styles.navInner}`}>
          <Link to="/store" className={styles.navLink}>
            {/* hamburger icon */}
            <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="2">
              <path d="M3 6h18M3 12h18M3 18h18" />
            </svg>
            Store
          </Link>
          {NAV_LINKS.map((link) => (
            <Link key={link.to} to={link.to} className={styles.navLink}>
              {link.label}
            </Link>
          ))}
          <Link to="/store?sort=price_asc" className={styles.promo}>
            Best deals
          </Link>
        </div>
      </nav>
    </header>
  )
}

function SearchForm({ initial }: { initial: string }) {
  const navigate = useNavigate()
  const [text, setText] = useState(initial)

  function handleSubmit(e: FormEvent) {
    e.preventDefault() // stop the browser's full page reload
    const term = text.trim()
    // A new search starts on a clean store page (no old filters, page 1).
    navigate(term ? `/store?search=${encodeURIComponent(term)}` : '/store')
  }

  return (
    <form className={styles.search} onSubmit={handleSubmit} role="search">
      <button type="submit" aria-label="Search">
        {/* magnifying glass outline icon, on the left like Eneba */}
        <svg viewBox="0 0 24 24" width="26" height="26" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.8">
          <circle cx="10.5" cy="10.5" r="7" />
          <path d="m16 16 5 5" strokeLinecap="round" />
        </svg>
      </button>
      <input
        type="search"
        value={text}
        onChange={(e) => setText(e.target.value)}
        placeholder="Search for games, gift cards and more"
        aria-label="Search products"
      />
    </form>
  )
}
