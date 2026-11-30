// The shopping cart: kept in React state, shared by every page through Context,
// and saved to localStorage so it survives a page refresh.
// There is no backend cart: at checkout the items will be sent to /api/checkout,
// and the backend will re-check prices and stock (never trust prices from the browser).
import { createContext, useContext, useEffect, useState, type ReactNode } from 'react'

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
  removeItem: (offerId: number) => void
  clear: () => void
}

const STORAGE_KEY = 'eneba-cart'
const CartContext = createContext<CartContextValue | null>(null)

// Read the saved cart. localStorage can be unavailable or contain garbage,
// so any problem just means "start with an empty cart".
function loadCart(): CartItem[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    const parsed = raw ? JSON.parse(raw) : []
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

export function CartProvider({ children }: { children: ReactNode }) {
  // The function form runs loadCart only once, on the first render.
  const [items, setItems] = useState<CartItem[]>(loadCart)

  // Every time items change, write them to localStorage.
  useEffect(() => {
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(items))
    } catch {
      // storage full or blocked: the cart still works until the page reloads
    }
  }, [items])

  function addItem(item: Omit<CartItem, 'quantity'>) {
    setItems((current) => {
      const existing = current.find((i) => i.offerId === item.offerId)
      if (!existing) return [...current, { ...item, quantity: 1 }]
      // Same offer again: +1, but never more than the keys in stock.
      return current.map((i) =>
        i.offerId === item.offerId ? { ...i, stock: item.stock, quantity: Math.min(i.quantity + 1, item.stock) } : i,
      )
    })
  }

  function setQuantity(offerId: number, quantity: number) {
    setItems((current) =>
      current.map((i) => (i.offerId === offerId ? { ...i, quantity: Math.max(1, Math.min(quantity, i.stock)) } : i)),
    )
  }

  function removeItem(offerId: number) {
    setItems((current) => current.filter((i) => i.offerId !== offerId))
  }

  function clear() {
    setItems([])
  }

  const count = items.reduce((sum, i) => sum + i.quantity, 0)
  const totalCents = items.reduce((sum, i) => sum + i.priceCents * i.quantity, 0)

  return (
    <CartContext.Provider value={{ items, count, totalCents, addItem, setQuantity, removeItem, clear }}>
      {children}
    </CartContext.Provider>
  )
}

// Hook used by components: const { items, addItem } = useCart()
// eslint-disable-next-line react/only-export-components
export function useCart(): CartContextValue {
  const ctx = useContext(CartContext)
  if (!ctx) throw new Error('useCart must be used inside <CartProvider>')
  return ctx
}
