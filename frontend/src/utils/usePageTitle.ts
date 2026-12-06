// Sets the browser tab title, e.g. "Elden Ring | Eneba Marketplace".
import { useEffect } from 'react'

export function usePageTitle(title: string | null | undefined) {
  useEffect(() => {
    document.title = title ? `${title} | Eneba Marketplace` : 'Eneba Marketplace'
  }, [title])
}
