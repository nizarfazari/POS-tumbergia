import { api } from './client'
import type { Transaction } from '../types/api'

export interface CreateTransactionRequest {
  items: { menu_item_id: number; quantity: number }[]
  payment_method?: 'cash' | 'qris'
  table_number: string
  table_id?: number
  customer_name?: string
}

export interface UpdateStatusRequest {
  status: 'waiting' | 'completed'
  payment_method?: 'cash' | 'qris'
}

export const transactionApi = {
  async getAll(status?: string, signal?: AbortSignal): Promise<Transaction[]> {
    const query = status ? `?status=${status}` : ''
    return api.get<Transaction[]>(`/transactions${query}`, signal)
  },

  async getToday(signal?: AbortSignal): Promise<Transaction[]> {
    return api.get<Transaction[]>('/transactions/today', signal)
  },

  async getById(id: number, signal?: AbortSignal): Promise<Transaction> {
    return api.get<Transaction>(`/transactions/${id}`, signal)
  },

  async create(data: CreateTransactionRequest): Promise<Transaction> {
    return api.post<Transaction>('/transactions', data)
  },

  async updateStatus(id: number, data: UpdateStatusRequest): Promise<Transaction> {
    return api.put<Transaction>(`/transactions/${id}/status`, data)
  },
}
