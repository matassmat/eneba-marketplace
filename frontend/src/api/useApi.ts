// useApi: load data for ONE block of a page, with its own loading and error state.
// Usage: const { data, error, loading, retry } = useApi(fetchBanners)
// It uses the same idea as StorePage: remember which request a result belongs
// to, and derive "loading" from that instead of keeping extra state.
import { useEffect, useState } from 'react'

type Fetcher<T> = (signal: AbortSignal) => Promise<T>

interface Result<T> {
  attempt: number // which try this result belongs to (goes up on retry)
  data?: T
  error?: string
}

export function useApi<T>(fetcher: Fetcher<T>) {
  const [attempt, setAttempt] = useState(0)
  const [result, setResult] = useState<Result<T> | null>(null)

  useEffect(() => {
    // Abort the request if the component disappears (or retries) before it finishes.
    const controller = new AbortController()
    fetcher(controller.signal)
      .then((data) => setResult({ attempt, data }))
      .catch((err: Error) => {
        if (err.name !== 'AbortError') setResult({ attempt, error: err.message })
      })
    return () => controller.abort()
  }, [fetcher, attempt]) // fetcher must be a stable function, e.g. fetchBanners from client.ts

  // A result from an older attempt doesn't count: we are loading again.
  const current = result?.attempt === attempt ? result : null

  return {
    data: current?.data,
    error: current?.error,
    loading: current === null,
    retry: () => setAttempt((a) => a + 1),
  }
}
