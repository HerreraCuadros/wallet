import { useState, type FormEvent } from 'react'
import type { Account } from '../api/types'
import { getAccount } from '../api/wallet'
import { useApiAction } from '../hooks/useApiAction'
import { Field } from './Field'
import { ResultView } from './ResultView'
import { SubmitButton } from './SubmitButton'

export function GetAccountSection() {
  const [id, setId] = useState('')
  const { data, error, loading, run } = useApiAction<Account>()

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    const succeeded = await run(() => getAccount(id))
    if (succeeded) setId('')
  }

  return (
    <section>
      <h2>Consultar cuenta</h2>
      <form onSubmit={handleSubmit} noValidate>
        <Field label="Id de la cuenta" value={id} onChange={setId} />
        <SubmitButton label="Consultar" loading={loading} />
      </form>
      <ResultView title="Última consulta" data={data} error={error} />
    </section>
  )
}
