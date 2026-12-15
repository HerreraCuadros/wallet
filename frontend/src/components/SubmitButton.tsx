interface SubmitButtonProps {
  label: string
  loading: boolean
}

// The button is disabled while the request is in flight, which also blocks
// submitting the form again with the Enter key.
export function SubmitButton({ label, loading }: SubmitButtonProps) {
  return (
    <button type="submit" disabled={loading}>
      {loading ? 'Enviando…' : label}
    </button>
  )
}
