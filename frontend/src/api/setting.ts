import { api } from './client'
import type { Setting } from '../types/api'

export const settingApi = {
  async getAll(signal?: AbortSignal): Promise<Setting[]> {
    return api.get<Setting[]>('/settings', signal)
  },

  async getByKey(key: string, signal?: AbortSignal): Promise<Setting> {
    return api.get<Setting>(`/settings/${key}`, signal)
  },

  async upsert(key: string, value: string): Promise<Setting> {
    return api.post<Setting>('/settings', { key, value })
  },

  async delete(key: string): Promise<unknown> {
    return api.delete<unknown>(`/settings/${key}`)
  },
}
