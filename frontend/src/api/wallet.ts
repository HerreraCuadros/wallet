import { request } from './client'
import type {
  Account,
  CreateAccountInput,
  CreateTransferInput,
  Transfer,
} from './types'

function postJson(body: unknown): RequestInit {
  return {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  }
}

export function createAccount(input: CreateAccountInput): Promise<Account> {
  return request<Account>('/accounts', postJson(input))
}

export function getAccount(id: string): Promise<Account> {
  return request<Account>(`/accounts/${encodeURIComponent(id)}`)
}

export function createTransfer(input: CreateTransferInput): Promise<Transfer> {
  return request<Transfer>('/transfers', postJson(input))
}
