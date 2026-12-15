interface FieldProps {
  label: string
  value: string
  onChange: (value: string) => void
  type?: 'text' | 'number'
}

export function Field({ label, value, onChange, type = 'text' }: FieldProps) {
  return (
    <label>
      {label}
      <input type={type} value={value} onChange={(e) => onChange(e.target.value)} />
    </label>
  )
}
