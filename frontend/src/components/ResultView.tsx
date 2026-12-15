import type { ApiError } from '../api/client'

interface ResultViewProps {
  // Says what the result is, e.g. "Última consulta".
  title: string
  data: object | null
  error: ApiError | null
}

// Shows the API error message, or the returned resource field by field.
export function ResultView({ title, data, error }: ResultViewProps) {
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
      <div className="result success" role="status">
        <p className="result-title">{title}</p>
        <dl>
          {Object.entries(data).map(([key, value]) => (
            <div key={key}>
              <dt>{key}:</dt>
              <dd>{String(value)}</dd>
            </div>
          ))}
        </dl>
      </div>
    )
  }

  return null
}
