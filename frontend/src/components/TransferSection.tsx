import { useState, type FormEvent } from 'react'
import type { Transfer } from '../api/types'
import { createTransfer } from '../api/wallet'
import { useApiAction } from '../hooks/useApiAction'
import { Field } from './Field'
import { ResultView } from './ResultView'
import { SubmitButton } from './SubmitButton'

export function TransferSection() {
  const [fromAccountId, setFromAccountId] = useState('')
  const [toAccountId, setToAccountId] = useState('')
  const [amount, setAmount] = useState('')
  const { data, error, loading, run } = useApiAction<Transfer>()

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    const succeeded = await run(() =>
      createTransfer({
        from_account_id: fromAccountId,
        to_account_id: toAccountId,
        amount: Number(amount),
      }),
    )
    if (succeeded) {
      setFromAccountId('')
      setToAccountId('')
      setAmount('')
    }
  }

  return (
    <section>
      <h2>Transferir</h2>
      <form onSubmit={handleSubmit} noValidate>
        <Field
          label="Cuenta de origen"
          value={fromAccountId}
          onChange={setFromAccountId}
        />
        <Field
          label="Cuenta de destino"
          value={toAccountId}
          onChange={setToAccountId}
        />
        <Field
          label="Monto (centavos)"
          type="number"
          value={amount}
          onChange={setAmount}
        />
        <SubmitButton label="Transferir" loading={loading} />
      </form>
      <ResultView title="Última transferencia" data={data} error={error} />
    </section>
  )
}
