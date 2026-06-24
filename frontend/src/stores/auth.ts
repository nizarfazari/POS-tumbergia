import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import { authApi } from '../api/auth'
import type { User } from '../types/api'

const TOKEN_KEY = 'token'

function getStoredToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const isLoading = ref(false)
  const error = ref<string | null>(null)
  const isAuthenticated = computed(() => !!getStoredToken())

  async function loadUser(signal?: AbortSignal) {
    if (!getStoredToken()) return
    try {
      isLoading.value = true
      error.value = null
      user.value = await authApi.me(signal)
    } catch (err) {
      error.value = (err as Error).message
      logout()
    } finally {
      isLoading.value = false
    }
  }

  async function login(email: string, password: string) {
    try {
      isLoading.value = true
      error.value = null
      const resp = await authApi.login(email, password)
      localStorage.setItem(TOKEN_KEY, resp.token)
      user.value = resp.user
      return true
    } catch (err) {
      error.value = (err as Error).message
      return false
    } finally {
      isLoading.value = false
    }
  }

  async function register(name: string, email: string, password: string) {
    try {
      isLoading.value = true
      error.value = null
      const resp = await authApi.register(name, email, password)
      localStorage.setItem(TOKEN_KEY, resp.token)
      user.value = resp.user
      return true
    } catch (err) {
      error.value = (err as Error).message
      return false
    } finally {
      isLoading.value = false
    }
  }

  function logout() {
    user.value = null
    localStorage.removeItem(TOKEN_KEY)
  }

  return { user, isAuthenticated, isLoading, error, login, register, logout, loadUser }
})
