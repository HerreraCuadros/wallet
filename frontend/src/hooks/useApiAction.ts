import { useCallback, useState } from 'react'
import { ApiError } from '../api/client'

// useApiAction tracks the lifecycle of one API call: loading, result or error.
// run resolves to true when the call succeeded, so callers can react to it
// (for example, clearing a form).
export function useApiAction<T>() {
  const [data, setData] = useState<T | null>(null)
  const [error, setError] = useState<ApiError | null>(null)
  const [loading, setLoading] = useState(false)

  const run = useCallback(async (action: () => Promise<T>): Promise<boolean> => {
    setLoading(true)
    setData(null)
    setError(null)
    try {
      setData(await action())
      return true
    } catch (err) {
      setError(err instanceof ApiError ? err : new ApiError(0, 'Error inesperado'))
      return false
    } finally {
      setLoading(false)
    }
  }, [])

  return { data, error, loading, run }
}
