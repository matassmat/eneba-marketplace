// All calls to the Go backend live here, so pages never build URLs themselves.
import type {
  AuthResponse,
  CheckoutResponse,
  Banner,
  FilterOptions,
  Order,
  ProductDetail,
  ProductPage,
  ProductSummary,
  User,
  WishlistChange,
} from './types.ts'

// Set VITE_API_URL in .env.local to point somewhere else (e.g. a deployed API).
// Trailing slashes are removed: "https://x.onrender.com/" + "/api/..." would
// give "//api/...", which the server answers with an extra redirect.
const API_URL = (import.meta.env.VITE_API_URL ?? 'http://localhost:8080').replace(/\/+$/, '')

// An Error that also remembers the HTTP status (e.g. 401, 409) and the full
// JSON body (e.g. the "problems" list of a 409 from checkout).
export class ApiError extends Error {
  status: number
  details: unknown
  constructor(message: string, status: number, details?: unknown) {
    super(message)
    this.status = status
    this.details = details
  }
}

interface RequestOptions {
  signal?: AbortSignal // lets a page cancel a request that is no longer needed
  method?: string // default GET
  body?: unknown // sent as JSON
  token?: string | null // login token -> "Authorization: Bearer <token>" header
}

// AuthContext registers a function here that logs the user out. It runs when a
// request that SENT a token gets 401 (token expired, invalid, or user deleted).
let onUnauthorized: (() => void) | null = null
export function setUnauthorizedHandler(handler: (() => void) | null) {
  onUnauthorized = handler
}

// ---------- "Is the server slow right now?" ----------
// The free API server sleeps when unused and needs up to a minute to wake up.
// If any request takes longer than SLOW_AFTER_MS, we tell listeners (the
// ServerWakeNotice component), which shows "Waking up the server…".
const SLOW_AFTER_MS = 4000
let slowRequests = 0
const slowListeners = new Set<(slow: boolean) => void>()

export function onServerSlowChange(listener: (slow: boolean) => void): () => void {
  slowListeners.add(listener)
  return () => {
    slowListeners.delete(listener)
  }
}

function changeSlowCount(delta: number) {
  slowRequests += delta
  slowListeners.forEach((listener) => listener(slowRequests > 0))
}

// request sends one API call and returns the parsed JSON, or throws an ApiError
// with the backend's {"error": "..."} message.
async function request<T>(path: string, { signal, method = 'GET', body, token }: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = {}
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  if (token) headers['Authorization'] = `Bearer ${token}`

  let markedSlow = false
  const slowTimer = setTimeout(() => {
    markedSlow = true
    changeSlowCount(+1)
  }, SLOW_AFTER_MS)

  try {
    const res = await fetch(API_URL + path, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
      signal,
    })
    if (!res.ok) {
      const data = await res.json().catch(() => null)
      if (res.status === 401 && token) onUnauthorized?.()
      throw new ApiError(data?.error ?? `Request failed (${res.status})`, res.status, data)
    }
    return (await res.json()) as T
  } finally {
    // Runs on success, error and cancel: this request is no longer slow.
    clearTimeout(slowTimer)
    if (markedSlow) changeSlowCount(-1)
  }
}

// Short form for the public GET calls below.
function getJSON<T>(path: string, signal?: AbortSignal): Promise<T> {
  return request<T>(path, { signal })
}

// The store page's URL query (?platform=steam&page=2...) uses exactly the same
// names as the API, so it is passed through unchanged.
export function fetchProducts(query: URLSearchParams, signal?: AbortSignal) {
  return getJSON<ProductPage>(`/api/products?${query.toString()}`, signal)
}

// With a token the response also says whether the product is in MY wishlist.
export function fetchProduct(slug: string, signal?: AbortSignal, token?: string | null) {
  return request<ProductDetail>(`/api/products/${encodeURIComponent(slug)}`, { signal, token })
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

// ---------- Accounts ----------

export function loginRequest(email: string, password: string) {
  return request<AuthResponse>('/api/auth/login', { method: 'POST', body: { email, password } })
}

export function registerRequest(email: string, password: string) {
  return request<AuthResponse>('/api/auth/register', { method: 'POST', body: { email, password } })
}

export function fetchMe(token: string, signal?: AbortSignal) {
  return request<User>('/api/auth/me', { token, signal })
}

// ---------- Wishlist (login required) ----------

export function fetchWishlist(token: string, signal?: AbortSignal) {
  return request<ProductSummary[]>('/api/wishlist', { token, signal })
}

export function addToWishlist(token: string, productId: number) {
  return request<WishlistChange>(`/api/wishlist/${productId}`, { method: 'PUT', token })
}

export function removeFromWishlist(token: string, productId: number) {
  return request<WishlistChange>(`/api/wishlist/${productId}`, { method: 'DELETE', token })
}

// ---------- Orders (login required) ----------

export function fetchOrders(token: string, signal?: AbortSignal) {
  return request<Order[]>('/api/orders', { token, signal })
}

export function fetchOrderBySession(token: string, sessionId: string, signal?: AbortSignal) {
  return request<Order>(`/api/orders/by-session/${encodeURIComponent(sessionId)}`, { token, signal })
}

// ---------- Checkout (login required) ----------

// Only offer ids and quantities are sent: the backend reads prices and stock
// from the database itself and never trusts the browser.
export function startCheckout(token: string, items: { offer_id: number; quantity: number }[]) {
  return request<CheckoutResponse>('/api/checkout', { method: 'POST', token, body: { items } })
}

// The buyer came back from Stripe without paying: close that payment page
// and put the reserved keys back on sale.
export function cancelCheckout(token: string, sessionId: string) {
  return request<{ cancelled: boolean }>('/api/checkout/cancel', {
    method: 'POST',
    token,
    body: { session_id: sessionId },
  })
}
