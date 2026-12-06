// Invisible helper (renders nothing) that controls the scroll position:
// - opening a new page (link click)  -> start at the top
// - Back / Forward                    -> return to where you were on that page
// The browser can't restore it by itself here: our pages load their content
// AFTER they appear, so at that moment the page is still too short to scroll.
import { useEffect } from 'react'
import { useLocation, useNavigationType } from 'react-router'

// Scroll position per history entry (location.key is unique per entry).
const positions = new Map<string, number>()

export default function ScrollManager() {
  const location = useLocation()
  const navigationType = useNavigationType() // 'PUSH' (new page), 'POP' (back/forward), 'REPLACE'

  // We handle it ourselves, so tell the browser not to try.
  useEffect(() => {
    window.history.scrollRestoration = 'manual'
  }, [])

  // Remember the scroll position of the current page while the user scrolls.
  useEffect(() => {
    const key = location.key
    const save = () => positions.set(key, window.scrollY)
    window.addEventListener('scroll', save, { passive: true })
    return () => window.removeEventListener('scroll', save)
  }, [location.key])

  useEffect(() => {
    if (navigationType === 'PUSH') {
      window.scrollTo(0, 0)
      return
    }
    if (navigationType !== 'POP') return

    // Back/Forward: wait (up to ~2 s) until the page is tall enough, then jump.
    const target = positions.get(location.key) ?? 0
    let frame = 0
    let tries = 0
    const attempt = () => {
      const tallEnough = document.documentElement.scrollHeight - window.innerHeight >= target
      if (tallEnough || tries++ > 120) window.scrollTo(0, target)
      else frame = requestAnimationFrame(attempt)
    }
    attempt()
    return () => cancelAnimationFrame(frame)
  }, [location.key, navigationType])

  return null
}
