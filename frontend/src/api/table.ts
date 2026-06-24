import { api } from './client'
import type { Table } from '../types/api'

export interface CreateTableRequest {
  table_id: string
  seats: number
  status?: string
  order_id?: string
}

export interface UpdateTableRequest {
  seats?: number
  status?: string
  order_id?: string | null
}

export const tableApi = {
  async getAll(signal?: AbortSignal): Promise<Table[]> {
    return api.get<Table[]>('/tables', signal)
  },

  async getById(id: number, signal?: AbortSignal): Promise<Table> {
    return api.get<Table>(`/tables/${id}`, signal)
  },

  async create(data: CreateTableRequest): Promise<Table> {
    return api.post<Table>('/tables', data)
  },

  async update(id: number, data: UpdateTableRequest): Promise<Table> {
    return api.put<Table>(`/tables/${id}`, data)
  },

  async delete(id: number): Promise<unknown> {
    return api.delete<unknown>(`/tables/${id}`)
  },
}
