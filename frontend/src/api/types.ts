// Shapes of the wallet API contract. Amounts are integers in cents.

export interface Account {
  id: string
  owner: string
  balance: number
}

export interface Transfer {
  id: string
  from_account_id: string
  to_account_id: string
  amount: number
  created_at: string
}

export interface CreateAccountInput {
  owner: string
  initial_balance: number
}

export interface CreateTransferInput {
  from_account_id: string
  to_account_id: string
  amount: number
}
