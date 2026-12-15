import { useState, type FormEvent } from 'react'
import type { Account } from '../api/types'
import { createAccount } from '../api/wallet'
import { useApiAction } from '../hooks/useApiAction'
import { Field } from './Field'
import { ResultView } from './ResultView'
import { SubmitButton } from './SubmitButton'

export function CreateAccountSection() {
  const [owner, setOwner] = useState('')
  const [initialBalance, setInitialBalance] = useState('')
  const { data, error, loading, run } = useApiAction<Account>()

  function handleSubmit(event: FormEvent) {
    event.preventDefault()
    void run(() =>
      createAccount({ owner, initial_balance: Number(initialBalance) }),
    )
  }

  return (
    <section>
      <h2>Crear cuenta</h2>
      <form onSubmit={handleSubmit} noValidate>
        <Field label="Titular" value={owner} onChange={setOwner} />
        <Field
          label="Saldo inicial (centavos)"
          type="number"
          value={initialBalance}
          onChange={setInitialBalance}
        />
        <SubmitButton label="Crear cuenta" loading={loading} />
      </form>
      <ResultView data={data} error={error} />
    </section>
  )
}
