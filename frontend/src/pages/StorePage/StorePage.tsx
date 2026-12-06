// /store: product grid with filters, sort and pagination.
// The URL query string is the single source of truth for filters
// (/store?platform=Steam&sort=price_asc&page=2), so a filtered page can be
// shared, bookmarked, refreshed, and the Back button works.
import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router'
import { fetchProducts } from '../../api/client.ts'
import type { ProductPage } from '../../api/types.ts'
import ProductCard from '../../components/ProductCard/ProductCard.tsx'
import Pagination from '../../components/Pagination/Pagination.tsx'
import Filters from './Filters.tsx'
import { usePageTitle } from '../../utils/usePageTitle.ts'
import styles from './StorePage.module.css'

const SORT_OPTIONS = [
  { value: '', label: 'Recommended' },
  { value: 'price_asc', label: 'Price: low to high' },
  { value: 'price_desc', label: 'Price: high to low' },
  { value: 'newest', label: 'Newest' },
  { value: 'bestselling', label: 'Best selling' },
  { value: 'discount', label: 'Biggest discount' },
]

// The last finished request: which query it was for, and its data or error.
interface Result {
  query: string
  data?: ProductPage
  error?: string
}

export default function StorePage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const [result, setResult] = useState<Result | null>(null)

  // A string version of the query, so the effect below re-runs only when it really changes.
  const query = searchParams.toString()

  // Load products whenever the URL query changes.
  useEffect(() => {
    // If the query changes again before this request finishes, abort it,
    // so an old, slower response can never overwrite newer results.
    const controller = new AbortController()
    fetchProducts(new URLSearchParams(query), controller.signal)
      .then((data) => setResult({ query, data }))
      .catch((err: Error) => {
        if (err.name !== 'AbortError') setResult({ query, error: err.message })
      })
    return () => controller.abort() // cleanup = runs before the next effect / on unmount
  }, [query])

  // Derived values (no extra state needed):
  // loading = the last finished result is for a different (older) query.
  const loading = result?.query !== query
  const data = result?.data // while loading, this is still the previous page
  const error = loading ? null : result?.error

  // Change some query params. null or '' removes a param.
  // Any change other than the page itself goes back to page 1.
  function updateParams(changes: Record<string, string | null>) {
    const next = new URLSearchParams(searchParams)
    for (const [key, value] of Object.entries(changes)) {
      if (value) next.set(key, value)
      else next.delete(key)
    }
    if (!('page' in changes)) next.delete('page')
    setSearchParams(next)
  }

  function changePage(page: number) {
    updateParams({ page: String(page) })
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }

  const search = searchParams.get('search')
  usePageTitle(search ? `Search: ${search}` : 'Store')
  const totalPages = data ? Math.ceil(data.total / data.page_size) : 0

  return (
    <div className={`container ${styles.page}`}>
      <Filters params={searchParams} onChange={updateParams} onClear={() => setSearchParams({})} />

      <section className={styles.results}>
        <div className={styles.toolbar}>
          <div>
            <h1 className={styles.title}>{search ? `Results for “${search}”` : 'Store'}</h1>
            {data && <p className={styles.count}>{data.total} results</p>}
          </div>

          <label className={styles.sort}>
            Sort by
            <select value={searchParams.get('sort') ?? ''} onChange={(e) => updateParams({ sort: e.target.value })}>
              {SORT_OPTIONS.map((o) => (
                <option key={o.value} value={o.value}>
                  {o.label}
                </option>
              ))}
            </select>
          </label>
        </div>

        {error && <p className={styles.message}>Could not load products: {error}</p>}

        {!error && data && data.items.length === 0 && !loading && (
          <p className={styles.message}>
            {data.total > 0 ? (
              // e.g. ?page=99 when there are only 2 pages
              <>
                This page doesn't exist.{' '}
                <button className="btn-secondary" onClick={() => changePage(1)}>
                  Go to page 1
                </button>
              </>
            ) : (
              'No products match these filters.'
            )}
          </p>
        )}

        {/* While loading new results, keep the old ones visible but faded. */}
        {data && (
          <div className={`${styles.grid} ${loading ? styles.loading : ''}`}>
            {data.items.map((p) => (
              <ProductCard key={p.id} product={p} />
            ))}
          </div>
        )}

        {!data && loading && <p className={styles.message}>Loading…</p>}

        {data && <Pagination page={data.page} totalPages={totalPages} onChange={changePage} />}
      </section>
    </div>
  )
}
