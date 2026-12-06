// / (homepage): built from independent blocks. Each block loads its own
// endpoint and shows its own loading/error state, so if one endpoint fails,
// only that block shows an error and the rest of the page still works.
// Nothing about the content is hardcoded here, only which blocks exist.
import { fetchBestsellers, fetchDeals } from '../../api/client.ts'
import HeroBanners from './HeroBanners.tsx'
import ProductRow from './ProductRow.tsx'
import { usePageTitle } from '../../utils/usePageTitle.ts'

export default function HomePage() {
  usePageTitle('Game keys, DLC and gift cards')
  return (
    <>
      <HeroBanners />
      <div className="container">
        <ProductRow title="Best sellers" fetcher={fetchBestsellers} seeAllTo="/store?sort=bestselling" />
        <ProductRow title="Deals" fetcher={fetchDeals} seeAllTo="/store?sort=discount" />
      </div>
    </>
  )
}
