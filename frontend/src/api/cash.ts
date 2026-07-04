import { api } from './client'
import type { CashRecord } from '../types/api'

export const cashApi = {
  async getToday(signal?: AbortSignal): Promise<CashRecord> {
    return api.get<CashRecord>('/cash/today', signal)
  },

  async setOpening(amount: number): Promise<CashRecord> {
    return api.post<CashRecord>('/cash/opening', { amount })
  },

  async setActual(amount: number): Promise<CashRecord> {
    return api.post<CashRecord>('/cash/actual', { amount })
  },

  async closeDay(closing_cash: number): Promise<CashRecord> {
    return api.post<CashRecord>('/cash/closing', { closing_cash })
  },

  async addExpense(description: string, amount: number): Promise<CashRecord> {
    return api.post<CashRecord>('/cash/expense', { description, amount })
  },
}
