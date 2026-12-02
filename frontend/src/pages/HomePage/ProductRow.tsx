// A titled row of product cards (used for "Best sellers" and "Deals"), with a
// "See all" button. It loads its own endpoint through `fetcher`.
import { Link } from 'react-router'
import type { ProductSummary } from '../../api/types.ts'
import { useApi } from '../../api/useApi.ts'
import ProductCard from '../../components/ProductCard/ProductCard.tsx'
import BlockError from './BlockError.tsx'
import styles from './ProductRow.module.css'

interface Props {
  title: string
  fetcher: (signal: AbortSignal) => Promise<ProductSummary[]>
  seeAllTo: string // store link with the matching sort
}

export default function ProductRow({ title, fetcher, seeAllTo }: Props) {
  const { data, error, loading, retry } = useApi(fetcher)

  return (
    <section className={styles.section}>
      <h2 className={styles.title}>{title}</h2>

      {loading && (
        <div className={styles.row} aria-busy="true" aria-label={`Loading ${title}`}>
          {[1, 2, 3, 4, 5].map((i) => (
            <div key={i} className={styles.skeletonCard}>
              <div className={`${styles.skeletonImage} skeleton`} />
              <div className={`${styles.skeletonLine} skeleton`} />
              <div className={`${styles.skeletonLine} ${styles.short} skeleton`} />
            </div>
          ))}
        </div>
      )}

      {error && <BlockError what={title.toLowerCase()} message={error} onRetry={retry} />}

      {data && data.length === 0 && <p className={styles.empty}>Nothing here yet.</p>}

      {data && data.length > 0 && (
        <div className={styles.row}>
          {data.map((p) => (
            <ProductCard key={p.id} product={p} />
          ))}
        </div>
      )}

      <div className={styles.seeAll}>
        <Link to={seeAllTo} className="btn-secondary">
          See all
        </Link>
      </div>
    </section>
  )
}
