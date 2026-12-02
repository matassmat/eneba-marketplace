// TypeScript shapes of the JSON our Go API returns.
// They mirror the Go structs in backend/internal/handlers/products.go.

export type ProductType = 'game' | 'dlc' | 'gift_card'

export interface ProductSummary {
  id: number
  slug: string
  name: string
  type: ProductType
  platform: string
  region: string
  genres: string[]
  image_url: string
  release_date: string | null // "YYYY-MM-DD"
  original_price_cents: number
  from_price_cents: number | null // null = no offer in stock
  offer_count: number
  wishlist_count: number
}

export interface ProductPage {
  items: ProductSummary[]
  total: number
  page: number
  page_size: number
}

export interface Offer {
  id: number
  price_cents: number
  stock: number
  seller_id: number
  seller_name: string
  seller_rating: number
  seller_verified: boolean
}

export interface ProductDetail extends ProductSummary {
  description: string
  publisher: string
  offers: Offer[]
}

// One homepage banner (GET /api/home/banners). link_url is a frontend route.
export interface Banner {
  id: number
  title: string
  subtitle: string
  image_url: string
  link_url: string
  position: number
}

// Values the store filters can offer (GET /api/filters).
export interface FilterOptions {
  platforms: string[]
  regions: string[]
  types: string[]
}
