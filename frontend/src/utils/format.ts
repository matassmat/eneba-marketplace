// Prices come from the API as integer cents (1999). Only here do we turn them into text.
const euro = new Intl.NumberFormat('en-IE', { style: 'currency', currency: 'EUR' })

export function formatPrice(cents: number): string {
  return euro.format(cents / 100) // 1999 -> "€19.99"
}

// Percent saved compared to the original price, e.g. 5999 -> 3599 = 40.
export function discountPercent(originalCents: number, priceCents: number): number {
  if (originalCents <= 0 || priceCents >= originalCents) return 0
  return Math.round((1 - priceCents / originalCents) * 100)
}

// API product type -> label shown in the UI.
const TYPE_LABELS: Record<string, string> = { game: 'Game', dlc: 'DLC', gift_card: 'Gift card' }

export function typeLabel(type: string): string {
  return TYPE_LABELS[type] ?? type
}
