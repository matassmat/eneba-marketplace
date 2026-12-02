// All calls to the Go backend live here, so pages never build URLs themselves.
import type { Banner, FilterOptions, ProductDetail, ProductPage, ProductSummary } from './types.ts'

// Set VITE_API_URL in .env.local to point somewhere else (e.g. a deployed API).
const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080'

// getJSON fetches a path and returns the parsed JSON, or throws an Error with
// the backend's {"error": "..."} message. `signal` lets a page cancel a request
// that is no longer needed (e.g. the user changed a filter before it finished).
async function getJSON<T>(path: string, signal?: AbortSignal): Promise<T> {
  const res = await fetch(API_URL + path, { signal })
  if (!res.ok) {
    const body = await res.json().catch(() => null)
    throw new Error(body?.error ?? `Request failed (${res.status})`)
  }
  return res.json() as Promise<T>
}

// The store page's URL query (?platform=steam&page=2...) uses exactly the same
// names as the API, so it is passed through unchanged.
export function fetchProducts(query: URLSearchParams, signal?: AbortSignal) {
  return getJSON<ProductPage>(`/api/products?${query.toString()}`, signal)
}

export function fetchProduct(slug: string, signal?: AbortSignal) {
  return getJSON<ProductDetail>(`/api/products/${encodeURIComponent(slug)}`, signal)
}

// Platforms, regions and types for the store filters.
export function fetchFilters(signal?: AbortSignal) {
  return getJSON<FilterOptions>('/api/filters', signal)
}

// ---------- Homepage blocks: one endpoint each ----------

export function fetchBanners(signal?: AbortSignal) {
  return getJSON<Banner[]>('/api/home/banners', signal)
}

export function fetchBestsellers(signal?: AbortSignal) {
  return getJSON<ProductSummary[]>('/api/home/bestsellers', signal)
}

export function fetchDeals(signal?: AbortSignal) {
  return getJSON<ProductSummary[]>('/api/home/deals', signal)
}
