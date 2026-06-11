<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const isDropdownOpen = ref(false)

const pageTitle = computed(() => {
  const titles: Record<string, string> = {
    dashboard: 'Dashboard',
    menu: 'Menu',
    cashier: 'Cashier',
    orders: 'Orders',
    reports: 'Reports',
    tables: 'Tables',
    accounting: 'Accounting',
    settings: 'Settings',
  }
  return titles[route.name as string] || 'Dashboard'
})

const breadcrumb = computed(() => {
  return ['Home', pageTitle.value]
})

function logout() {
  auth.logout()
  router.push('/login')
}

function getInitials(name: string) {
  return name
    .split(' ')
    .map((n) => n[0])
    .join('')
    .toUpperCase()
    .slice(0, 2)
}
</script>

<template>
  <div class="flex items-center justify-between border-b border-gray-200 bg-white px-6 py-4">
    <!-- Left: Title + Breadcrumb -->
    <div>
      <nav class="flex items-center gap-2 text-sm text-gray-500">
        <span v-for="(crumb, idx) in breadcrumb" :key="idx" class="flex items-center gap-2">
          <span v-if="idx > 0" class="text-gray-300">/</span>
          <span :class="idx === breadcrumb.length - 1 ? 'font-medium text-gray-900' : ''">
            {{ crumb }}
          </span>
        </span>
      </nav>
      <h1 class="mt-1 text-xl font-bold text-gray-900">{{ pageTitle }}</h1>
    </div>

    <!-- Right: Search + Avatar -->
    <div class="flex items-center gap-4">
      <!-- Search -->
      <div class="hidden items-center rounded-lg border border-gray-200 bg-gray-50 px-3 py-1.5 md:flex">
        <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-gray-400">
          <circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>
        </svg>
        <input
          type="text"
          placeholder="Search..."
          class="ml-2 bg-transparent text-sm text-gray-700 placeholder-gray-400 focus:outline-none"
        />
      </div>

      <!-- Avatar Dropdown -->
      <div class="relative">
        <button
          class="flex items-center gap-2 rounded-lg p-1 hover:bg-gray-100"
          @click="isDropdownOpen = !isDropdownOpen"
        >
          <div class="flex h-8 w-8 items-center justify-center rounded-full bg-slate-900 text-xs font-medium text-white">
            {{ getInitials(auth.user?.name || 'U') }}
          </div>
          <span class="hidden text-sm font-medium text-gray-700 md:block">{{ auth.user?.name || 'User' }}</span>
          <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-gray-400">
            <path d="m6 9 6 6 6-6"/>
          </svg>
        </button>

        <!-- Dropdown -->
        <div
          v-if="isDropdownOpen"
          class="absolute right-0 z-50 mt-2 w-48 rounded-lg border border-gray-200 bg-white py-1 shadow-lg"
        >
          <div class="border-b border-gray-100 px-4 py-2">
            <p class="text-sm font-medium text-gray-900">{{ auth.user?.name || 'User' }}</p>
            <p class="text-xs text-gray-500">{{ auth.user?.email || '' }}</p>
          </div>
          <RouterLink
            to="/settings"
            class="flex items-center gap-2 px-4 py-2 text-sm text-gray-700 hover:bg-gray-50"
            @click="isDropdownOpen = false"
          >
            <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-gray-400">
              <path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.1a2 2 0 0 1-1-1.72v-.51a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/>
            </svg>
            Settings
          </RouterLink>
          <button
            class="flex w-full items-center gap-2 px-4 py-2 text-sm text-red-600 hover:bg-gray-50"
            @click="logout(); isDropdownOpen = false"
          >
            <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-red-400">
              <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" x2="9" y1="12" y2="12"/>
            </svg>
            Logout
          </button>
        </div>
      </div>
    </div>
  </div>

  <!-- Click outside to close dropdown -->
  <div v-if="isDropdownOpen" class="fixed inset-0 z-40" @click="isDropdownOpen = false" />
</template>
