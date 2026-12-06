// The shopping cart: kept in React state, shared by every page through Context,
// and saved to localStorage so it survives a page refresh.
// There is no backend cart: at checkout the items will be sent to /api/checkout,
// and the backend will re-check prices and stock (never trust prices from the browser).
import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'

export interface CartItem {
  offerId: number // what we buy is an OFFER (seller + price), not a product
  productSlug: string
  productName: string
  imageUrl: string
  sellerName: string
  priceCents: number // price when added, for display only
  stock: number // available keys when added, caps the quantity
  quantity: number
}

interface CartContextValue {
  items: CartItem[]
  count: number // total quantity, for the header badge
  totalCents: number
  addItem: (item: Omit<CartItem, 'quantity'>) => void
  setQuantity: (offerId: number, quantity: number) => void
  limitToStock: (offerId: number, available: number) => void
  removeItem: (offerId: number) => void
  clear: () => void
}

const STORAGE_KEY = 'eneba-cart'
const CartContext = createContext<CartContextValue | null>(null)

// Is this saved object a usable cart item? (localStorage can be edited by
// hand or hold data from an older version of the site.)
function isCartItem(x: unknown): x is CartItem {
  const i = x as CartItem
  return (
    typeof i === 'object' && i !== null &&
    Number.isInteger(i.offerId) && i.offerId > 0 &&
    Number.isInteger(i.quantity) && i.quantity > 0 &&
    Number.isInteger(i.stock) && i.stock > 0 &&
    Number.isInteger(i.priceCents) && i.priceCents >= 0 &&
    typeof i.productSlug === 'string' && typeof i.productName === 'string' &&
    typeof i.imageUrl === 'string' && typeof i.sellerName === 'string'
  )
}

// Read the saved cart. localStorage can be unavailable or contain garbage,
// so broken entries are dropped and any other problem means "empty cart".
function loadCart(): CartItem[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    const parsed = raw ? JSON.parse(raw) : []
    return Array.isArray(parsed) ? parsed.filter(isCartItem) : []
  } catch {
    return []
  }
}

export function CartProvider({ children }: { children: ReactNode }) {
  // The function form runs loadCart only once, on the first render.
  const [items, setItems] = useState<CartItem[]>(loadCart)

  // Another tab changed the cart: load its version, so both tabs agree and
  // neither one overwrites the other's items. (The browser fires "storage"
  // only in OTHER tabs, and only when the saved text really changed.)
  useEffect(() => {
    function onStorage(e: StorageEvent) {
      if (e.key === STORAGE_KEY) setItems(loadCart())
    }
    window.addEventListener('storage', onStorage)
    return () => window.removeEventListener('storage', onStorage)
  }, [])

  // Every time items change, write them to localStorage.
  useEffect(() => {
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(items))
    } catch {
      // storage full or blocked: the cart still works until the page reloads
    }
  }, [items])

  // useCallback keeps the SAME function between renders (they only use the
  // setItems(current => ...) form, so they need nothing from the render).
  // Pages can then safely use them inside useEffect without restarting it.
  const addItem = useCallback((item: Omit<CartItem, 'quantity'>) => {
    setItems((current) => {
      const existing = current.find((i) => i.offerId === item.offerId)
      if (!existing) return [...current, { ...item, quantity: 1 }]
      // Same offer again: +1, but never more than the keys in stock.
      return current.map((i) =>
        i.offerId === item.offerId ? { ...i, stock: item.stock, quantity: Math.min(i.quantity + 1, item.stock) } : i,
      )
    })
  }, [])

  const setQuantity = useCallback((offerId: number, quantity: number) => {
    setItems((current) =>
      current.map((i) => (i.offerId === offerId ? { ...i, quantity: Math.max(1, Math.min(quantity, i.stock)) } : i)),
    )
  }, [])

  // Checkout found fewer keys than we remembered: store the new stock (so "+"
  // can't go above it) and lower the quantity if needed.
  const limitToStock = useCallback((offerId: number, available: number) => {
    setItems((current) =>
      current.map((i) =>
        i.offerId === offerId ? { ...i, stock: available, quantity: Math.min(i.quantity, available) } : i,
      ),
    )
  }, [])

  const removeItem = useCallback((offerId: number) => {
    setItems((current) => current.filter((i) => i.offerId !== offerId))
  }, [])

  const clear = useCallback(() => setItems([]), [])

  const count = items.reduce((sum, i) => sum + i.quantity, 0)
  const totalCents = items.reduce((sum, i) => sum + i.priceCents * i.quantity, 0)

  const value = useMemo(
    () => ({ items, count, totalCents, addItem, setQuantity, limitToStock, removeItem, clear }),
    [items, count, totalCents, addItem, setQuantity, limitToStock, removeItem, clear],
  )

  return <CartContext.Provider value={value}>{children}</CartContext.Provider>
}

// Hook used by components: const { items, addItem } = useCart()
// eslint-disable-next-line react/only-export-components
export function useCart(): CartContextValue {
  const ctx = useContext(CartContext)
  if (!ctx) throw new Error('useCart must be used inside <CartProvider>')
  return ctx
}
