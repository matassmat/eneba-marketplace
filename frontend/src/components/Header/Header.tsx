// Top bar shown on every page: logo, search, cart with item count, login link.
import { useState, type FormEvent } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router'
import { useCart } from '../../cart/CartContext.tsx'
import styles from './Header.module.css'

export default function Header() {
  const { count } = useCart()
  const [searchParams] = useSearchParams()
  const urlSearch = searchParams.get('search') ?? ''

  return (
    <header className={styles.header}>
      <div className={`container ${styles.inner}`}>
        <Link to="/store" className={styles.logo}>
          eneba
        </Link>

        {/* key: when the URL's search changes (Back button, "Clear all"), React
            creates a fresh SearchForm, so its input starts from the new value. */}
        <SearchForm key={urlSearch} initial={urlSearch} />

        <nav className={styles.actions}>
          <Link to="/cart" className={styles.cart} aria-label={`Cart, ${count} items`}>
            {/* shopping cart icon */}
            <svg viewBox="0 0 24 24" width="26" height="26" aria-hidden="true">
              <path
                fill="currentColor"
                d="M7 18a2 2 0 1 1 0 4 2 2 0 0 1 0-4Zm10 0a2 2 0 1 1 0 4 2 2 0 0 1 0-4ZM1 2h3.3l.94 2H21a1 1 0 0 1 .9 1.45l-3.6 7A2 2 0 0 1 16.5 13.5H8.1l-1 1.5H19v2H5.3a1 1 0 0 1-.84-1.54L6.1 13 3.03 4H1V2Zm6.2 4 2.04 5.5h7.26L19.36 6H7.2Z"
              />
            </svg>
            {count > 0 && <span className={styles.badge}>{count}</span>}
          </Link>
          <Link to="/login" className={styles.login}>
            Log in
          </Link>
        </nav>
      </div>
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
      <input
        type="search"
        value={text}
        onChange={(e) => setText(e.target.value)}
        placeholder="Search for games, gift cards and more"
        aria-label="Search products"
      />
      <button type="submit" aria-label="Search">
        {/* magnifying glass icon */}
        <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
          <path
            fill="currentColor"
            d="M10 2a8 8 0 0 1 6.32 12.9l5.39 5.39-1.42 1.42-5.39-5.39A8 8 0 1 1 10 2Zm0 2a6 6 0 1 0 0 12 6 6 0 0 0 0-12Z"
          />
        </svg>
      </button>
    </form>
  )
}
