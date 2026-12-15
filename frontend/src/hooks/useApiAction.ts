import { useCallback, useState } from 'react'
import { ApiError } from '../api/client'

// useApiAction tracks the lifecycle of one API call: loading, result or error.
export function useApiAction<T>() {
  const [data, setData] = useState<T | null>(null)
  const [error, setError] = useState<ApiError | null>(null)
  const [loading, setLoading] = useState(false)

  const run = useCallback(async (action: () => Promise<T>) => {
    setLoading(true)
    setData(null)
    setError(null)
    try {
      setData(await action())
    } catch (err) {
      setError(err instanceof ApiError ? err : new ApiError(0, 'Error inesperado'))
    } finally {
      setLoading(false)
    }
  }, [])

  return { data, error, loading, run }
}
