// Remembers which checkout is in progress, in localStorage:
// { sessionId, offerIds }. Saved just before we leave for Stripe.
//
// Why: the cart used to be emptied only by the success page. If the buyer
// never sees that page (wrong return URL, closed tab, lost connection), the
// bought items stayed in the cart. With this note, any later visit can ask the
// backend "was that payment completed?" and remove the bought items.
const KEY = 'eneba-pending-checkout'

export interface PendingCheckout {
  sessionId: string
  offerIds: number[]
}

export function savePendingCheckout(pending: PendingCheckout) {
  try {
    localStorage.setItem(KEY, JSON.stringify(pending))
  } catch {
    // storage blocked: the success page still empties the cart
  }
}

export function loadPendingCheckout(): PendingCheckout | null {
  try {
    const value = JSON.parse(localStorage.getItem(KEY) ?? 'null')
    return value && typeof value.sessionId === 'string' && Array.isArray(value.offerIds) ? value : null
  } catch {
    return null
  }
}

export function clearPendingCheckout() {
  try {
    localStorage.removeItem(KEY)
  } catch {
    // ignore
  }
}
