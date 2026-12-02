// Hero block (GET /api/home/banners), laid out like Eneba:
// the first banner (lowest position) is large, the others are tall tiles on the right.
import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { fetchBanners } from '../../api/client.ts'
import type { Banner } from '../../api/types.ts'
import { useApi } from '../../api/useApi.ts'
import ProductImage from '../../components/ProductImage/ProductImage.tsx'
import BlockError from './BlockError.tsx'
import styles from './HeroBanners.module.css'

export default function HeroBanners() {
  const { data, error, loading, retry } = useApi(fetchBanners)

  if (loading) {
    // Grey boxes with the same shape as the real hero, so nothing jumps when it loads.
    return (
      <section className={styles.hero} aria-busy="true" aria-label="Loading banners">
        <div className={`${styles.large} skeleton`} />
        <div className={styles.tiles}>
          {[1, 2, 3].map((i) => (
            <div key={i} className={`${styles.tile} skeleton`} />
          ))}
        </div>
      </section>
    )
  }

  if (error) {
    return (
      <div className={`container ${styles.errorWrap}`}>
        <BlockError what="banners" message={error} onRetry={retry} />
      </div>
    )
  }

  // No active banners: simply don't show the block.
  if (!data || data.length === 0) return null

  const [main, ...tiles] = data // the API already sorted them by position

  return (
    <section className={styles.hero} aria-label="Featured">
      <BannerLink banner={main} className={styles.large}>
        <div className={styles.largeText}>
          <h2>{main.title}</h2>
          {main.subtitle && <p>{main.subtitle}</p>}
          {/* A <span> styled as a button: the whole banner is already one link. */}
          <span className="btn-primary">Shop now</span>
        </div>
      </BannerLink>

      {tiles.length > 0 && (
        <div className={styles.tiles}>
          {tiles.map((banner) => (
            <BannerLink key={banner.id} banner={banner} className={styles.tile}>
              <span className={styles.tileTitle}>{banner.title}</span>
            </BannerLink>
          ))}
        </div>
      )}
    </section>
  )
}

// One clickable banner: image filling the box (with the usual onError fallback) + text on top.
function BannerLink({ banner, className, children }: { banner: Banner; className: string; children: ReactNode }) {
  return (
    <Link to={banner.link_url} className={`${styles.banner} ${className}`} title={banner.subtitle || banner.title}>
      <ProductImage src={banner.image_url} name={banner.title} className={styles.image} />
      <div className={styles.overlay}>{children}</div>
    </Link>
  )
}
