import { ref, computed } from 'vue'
import { defineStore } from 'pinia'

interface User {
  name: string
  email: string
}

const STORAGE_KEY = 'admin-pos-auth'

function getStoredUser(): User | null {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (raw) return JSON.parse(raw) as User
  } catch { /* ignore */ }
  return null
}

function setStoredUser(user: User | null) {
  if (user) {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(user))
  } else {
    localStorage.removeItem(STORAGE_KEY)
  }
}

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(getStoredUser())
  const isAuthenticated = computed(() => user.value !== null)

  function login(email: string, password: string) {
    // Accept any credentials for demo
    const name = email.split('@')[0] || 'User'
    const newUser: User = { name: name.charAt(0).toUpperCase() + name.slice(1), email }
    user.value = newUser
    setStoredUser(newUser)
    return true
  }

  function register(name: string, email: string, password: string) {
    const newUser: User = { name, email }
    user.value = newUser
    setStoredUser(newUser)
    return true
  }

  function logout() {
    user.value = null
    setStoredUser(null)
  }

  return { user, isAuthenticated, login, register, logout }
})
