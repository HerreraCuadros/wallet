import type { ApiError } from '../api/client'

interface ResultViewProps {
  data: object | null
  error: ApiError | null
}

// Shows the API error message, or the returned resource field by field.
export function ResultView({ data, error }: ResultViewProps) {
  if (error) {
    const prefix = error.status > 0 ? `Error ${error.status}: ` : 'Error: '
    return (
      <p className="result error" role="alert">
        {prefix}
        {error.message}
      </p>
    )
  }

  if (data) {
    return (
      <dl className="result success">
        {Object.entries(data).map(([key, value]) => (
          <div key={key}>
            <dt>{key}:</dt>
            <dd>{String(value)}</dd>
          </div>
        ))}
      </dl>
    )
  }

  return null
}
