import { CreateAccountSection } from './components/CreateAccountSection'
import { GetAccountSection } from './components/GetAccountSection'
import { TransferSection } from './components/TransferSection'

export default function App() {
  return (
    <main>
      <h1>Billetera digital</h1>
      <CreateAccountSection />
      <GetAccountSection />
      <TransferSection />
    </main>
  )
}
