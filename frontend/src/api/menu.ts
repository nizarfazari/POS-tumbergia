import { api } from './client'
import type { MenuItem, Category } from '../types/api'

export interface CreateMenuItemRequest {
  name: string
  category_id: number
  price: number
  status?: string
  is_favorite?: boolean
  image?: File
}

export interface UpdateMenuItemRequest {
  name?: string
  category_id?: number
  price?: number
  status?: string
  is_favorite?: boolean
  image?: File
  remove_image?: boolean
}

export const menuApi = {
  async getAll(signal?: AbortSignal): Promise<MenuItem[]> {
    return api.get<MenuItem[]>('/menu', signal)
  },

  async getById(id: number, signal?: AbortSignal): Promise<MenuItem> {
    return api.get<MenuItem>(`/menu/${id}`, signal)
  },

  async create(data: CreateMenuItemRequest): Promise<MenuItem> {
    if (data.image) {
      const formData = new FormData()
      formData.append('name', data.name)
      formData.append('category_id', String(data.category_id))
      formData.append('price', String(data.price))
      if (data.status) formData.append('status', data.status)
      if (data.is_favorite !== undefined) formData.append('is_favorite', String(data.is_favorite))
      formData.append('image', data.image)
      return api.postFormData<MenuItem>('/menu', formData)
    }
    return api.post<MenuItem>('/menu', data)
  },

  async update(id: number, data: UpdateMenuItemRequest): Promise<MenuItem> {
    const hasFile = data.image || data.remove_image
    if (hasFile) {
      const formData = new FormData()
      if (data.name) formData.append('name', data.name)
      if (data.category_id !== undefined) formData.append('category_id', String(data.category_id))
      if (data.price !== undefined) formData.append('price', String(data.price))
      if (data.status) formData.append('status', data.status)
      if (data.is_favorite !== undefined) formData.append('is_favorite', String(data.is_favorite))
      if (data.image) formData.append('image', data.image)
      if (data.remove_image) formData.append('remove_image', 'true')
      return api.putFormData<MenuItem>(`/menu/${id}`, formData)
    }
    return api.put<MenuItem>(`/menu/${id}`, data)
  },

  async delete(id: number): Promise<unknown> {
    return api.delete<unknown>(`/menu/${id}`)
  },
}

export const categoryApi = {
  async getAll(signal?: AbortSignal): Promise<Category[]> {
    return api.get<Category[]>('/categories', signal)
  },

  async create(name: string): Promise<Category> {
    return api.post<Category>('/categories', { name })
  },

  async update(id: number, name: string): Promise<Category> {
    return api.put<Category>(`/categories/${id}`, { name })
  },

  async delete(id: number): Promise<unknown> {
    return api.delete<unknown>(`/categories/${id}`)
  },
}
