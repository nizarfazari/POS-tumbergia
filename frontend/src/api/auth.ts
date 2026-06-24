import { api } from './client'
import type { AuthResponse, User } from '../types/api'

export const authApi = {
  async login(email: string, password: string): Promise<AuthResponse> {
    return api.post<AuthResponse>('/auth/login', { email, password })
  },

  async register(name: string, email: string, password: string): Promise<AuthResponse> {
    return api.post<AuthResponse>('/auth/register', { name, email, password })
  },

  async me(signal?: AbortSignal): Promise<User> {
    return api.get<User>('/auth/me', signal)
  },
}
