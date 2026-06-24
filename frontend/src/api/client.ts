import type { ApiResponse } from '../types/api'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api'

class ApiClient {
  private baseUrl: string

  constructor(baseUrl: string) {
    this.baseUrl = baseUrl
  }

  private getToken(): string | null {
    return localStorage.getItem('token')
  }

  private async request<T>(
    method: string,
    endpoint: string,
    body?: unknown,
    signal?: AbortSignal
  ): Promise<T> {
    const url = `${this.baseUrl}${endpoint}`
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
    }

    const token = this.getToken()
    if (token) {
      headers['Authorization'] = `Bearer ${token}`
    }

    const response = await fetch(url, {
      method,
      headers,
      body: body ? JSON.stringify(body) : undefined,
      signal,
    })

    const data = (await response.json()) as ApiResponse<T>

    if (!response.ok || !data.success) {
      const error = new Error(data.message || `HTTP ${response.status}`)
      ;(error as Error & { status: number }).status = response.status
      throw error
    }

    return data.data as T
  }

  get<T>(endpoint: string, signal?: AbortSignal): Promise<T> {
    return this.request<T>('GET', endpoint, undefined, signal)
  }

  post<T>(endpoint: string, body: unknown, signal?: AbortSignal): Promise<T> {
    return this.request<T>('POST', endpoint, body, signal)
  }

  put<T>(endpoint: string, body: unknown, signal?: AbortSignal): Promise<T> {
    return this.request<T>('PUT', endpoint, body, signal)
  }

  postFormData<T>(endpoint: string, formData: FormData, signal?: AbortSignal): Promise<T> {
    return this.requestFormData<T>('POST', endpoint, formData, signal)
  }

  putFormData<T>(endpoint: string, formData: FormData, signal?: AbortSignal): Promise<T> {
    return this.requestFormData<T>('PUT', endpoint, formData, signal)
  }

  delete<T>(endpoint: string, signal?: AbortSignal): Promise<T> {
    return this.request<T>('DELETE', endpoint, undefined, signal)
  }

  private async requestFormData<T>(
    method: string,
    endpoint: string,
    formData: FormData,
    signal?: AbortSignal
  ): Promise<T> {
    const url = `${this.baseUrl}${endpoint}`
    const headers: Record<string, string> = {}

    const token = this.getToken()
    if (token) {
      headers['Authorization'] = `Bearer ${token}`
    }

    const response = await fetch(url, {
      method,
      headers,
      body: formData,
      signal,
    })

    const data = (await response.json()) as ApiResponse<T>

    if (!response.ok || !data.success) {
      const error = new Error(data.message || `HTTP ${response.status}`)
      ;(error as Error & { status: number }).status = response.status
      throw error
    }

    return data.data as T
  }
}

export const api = new ApiClient(API_BASE_URL)
