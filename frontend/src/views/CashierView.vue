<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { usePosStore } from '../stores/pos'
import { tableApi } from '../api/table'
import type { Table } from '../types/api'

const pos = usePosStore()

// ---- State ----
const searchQuery = ref('')
const selectedPayment = ref<'cash' | 'qris'>('cash')
const selectedTable = ref<Table | null>(null)
const customerName = ref('')
const activeCategory = ref<number | 'all' | 'favorites'>('all')
const showPaymentModal = ref(false)
const showSuccess = ref(false)

// Tables
const tables = ref<Table[]>([])

// ---- Computed ----
const availableTables = computed(() =>
  tables.value.filter((t) => t.status === 'Free')
)

const categories = computed(() => pos.categories)

const favorites = computed(() =>
  pos.menuItems.filter((m) => m.is_favorite && m.status === 'Available')
)

const filteredMenu = computed(() => {
  if (searchQuery.value.trim()) {
    const q = searchQuery.value.toLowerCase()
    return pos.menuItems.filter(
      (m) => m.status === 'Available' && m.name.toLowerCase().includes(q)
    )
  }
  if (activeCategory.value === 'favorites') return favorites.value
  if (activeCategory.value === 'all') return pos.menuItems.filter((m) => m.status === 'Available')
  return pos.menuItems.filter(
    (m) => m.status === 'Available' && m.category_id === activeCategory.value
  )
})

const cartTotal = computed(() =>
  pos.cart.reduce((sum, item) => sum + item.price * item.quantity, 0)
)

const cartItemCount = computed(() =>
  pos.cart.reduce((sum, item) => sum + item.quantity, 0)
)

// ---- Helpers ----
function formatRupiah(amount: number): string {
  return 'Rp ' + amount.toLocaleString('id-ID')
}

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api'
const BASE_URL = API_BASE_URL.replace('/api', '')

function getImageUrl(path?: string): string {
  if (!path) return ''
  if (path.startsWith('http')) return path
  return `${BASE_URL}${path}`
}

// ---- Actions ----
function addItem(item: { id: number; name: string; price: number; image?: string }) {
  pos.addToCart({
    id: item.id,
    name: item.name,
    price: item.price,
    category_id: 0,
    status: 'Available',
    is_favorite: false,
  })
  searchQuery.value = ''
}

function selectTable(table: Table) {
  selectedTable.value = table
}

function openPaymentModal() {
  if (pos.cart.length === 0) return
  if (!selectedTable.value) return
  showPaymentModal.value = true
  selectedPayment.value = 'cash'
  customerName.value = ''
}

async function completeTransaction() {
  if (!selectedTable.value) return
  await pos.completeTransaction(
    selectedPayment.value,
    selectedTable.value.table_id,
    customerName.value.trim() || undefined
  )
  showPaymentModal.value = false
  showSuccess.value = true
  selectedTable.value = null
  setTimeout(() => {
    showSuccess.value = false
  }, 2500)
}

async function loadTables() {
  try {
    tables.value = await tableApi.getAll()
  } catch (err) {
    console.error('Failed to load tables:', err)
  }
}

onMounted(() => {
  pos.loadMenu()
  pos.loadCategories()
  loadTables()
})
</script>

<template>
  <div class="flex h-full flex-col gap-4 lg:flex-row">
    <!-- ========== LEFT: Menu Area ========== -->
    <div class="flex flex-1 flex-col gap-4 overflow-hidden">
      <!-- Search Bar -->
      <div class="relative shrink-0">
        <svg
          xmlns="http://www.w3.org/2000/svg"
          width="18"
          height="18"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
          class="absolute left-3.5 top-1/2 -translate-y-1/2 text-gray-400"
        >
          <circle cx="11" cy="11" r="8" /><path d="m21 21-4.3-4.3" />
        </svg>
        <input
          v-model="searchQuery"
          type="text"
          placeholder="Cari menu..."
          class="w-full rounded-xl border border-gray-200 bg-white py-3 pl-10 pr-4 text-sm text-gray-700 placeholder-gray-400 shadow-sm transition-all focus:border-slate-400 focus:outline-none focus:ring-2 focus:ring-slate-100"
        />
      </div>

      <!-- Category Tabs -->
      <div v-if="!searchQuery.trim()" class="flex shrink-0 items-center gap-1.5 overflow-x-auto pb-1">
        <button
          class="shrink-0 rounded-lg px-3.5 py-2 text-xs font-semibold transition-all"
          :class="
            activeCategory === 'all'
              ? 'bg-slate-900 text-white shadow-sm'
              : 'bg-white text-gray-600 hover:bg-gray-100 hover:text-gray-900 border border-gray-200'
          "
          @click="activeCategory = 'all'"
        >
          All
        </button>
        <button
          class="shrink-0 rounded-lg px-3.5 py-2 text-xs font-semibold transition-all"
          :class="
            activeCategory === 'favorites'
              ? 'bg-amber-400 text-amber-900 shadow-sm'
              : 'bg-white text-gray-600 hover:bg-gray-100 hover:text-gray-900 border border-gray-200'
          "
          @click="activeCategory = 'favorites'"
        >
          ⭐ Favorites
        </button>
        <button
          v-for="cat in categories"
          :key="cat.id"
          class="shrink-0 rounded-lg border border-gray-200 px-3.5 py-2 text-xs font-semibold transition-all"
          :class="
            activeCategory === cat.id
              ? 'border-slate-400 bg-slate-50 text-slate-900 shadow-sm'
              : 'bg-white text-gray-600 hover:bg-gray-100 hover:text-gray-900'
          "
          @click="activeCategory = cat.id"
        >
          {{ cat.name }}
        </button>
      </div>

      <!-- Menu Grid -->
      <div class="flex-1 overflow-y-auto">
        <!-- Loading -->
        <div v-if="pos.isLoadingMenu" class="flex flex-col items-center gap-3 py-20">
          <div class="h-8 w-8 animate-spin rounded-full border-2 border-slate-300 border-t-slate-600"></div>
          <span class="text-sm text-gray-400">Memuat menu...</span>
        </div>

        <!-- Empty search -->
        <div v-else-if="searchQuery.trim() && filteredMenu.length === 0" class="flex flex-col items-center gap-3 py-20">
          <svg xmlns="http://www.w3.org/2000/svg" width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" class="text-gray-300">
            <circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>
          </svg>
          <p class="text-sm text-gray-400">Menu tidak ditemukan</p>
        </div>

        <!-- Menu Items -->
        <div v-else class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-3 xl:grid-cols-4">
          <button
            v-for="item in filteredMenu"
            :key="item.id"
            class="group relative flex flex-col overflow-hidden rounded-2xl border border-gray-200/80 bg-white shadow-sm transition-all duration-200 hover:-translate-y-1 hover:shadow-lg hover:shadow-slate-200/50 active:scale-[0.97]"
            @click="addItem(item)"
          >
            <!-- Image -->
            <div class="relative aspect-[4/3] w-full overflow-hidden bg-gray-100">
              <img
                v-if="item.image"
                :src="getImageUrl(item.image)"
                :alt="item.name"
                class="h-full w-full object-cover transition-transform duration-300 group-hover:scale-105"
              />
              <div v-else class="flex h-full w-full items-center justify-center">
                <div class="flex flex-col items-center gap-2 text-gray-400">
                  <svg xmlns="http://www.w3.org/2000/svg" width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
                    <rect width="18" height="18" x="3" y="3" rx="2" ry="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-3.086-3.086a2 2 0 0 0-2.828 0L6 21"/>
                  </svg>
                  <span class="text-[10px]">No Image</span>
                </div>
              </div>
              <!-- Favorite badge -->
              <div v-if="item.is_favorite" class="absolute right-2 top-2 rounded-full bg-amber-400 p-1 shadow">
                <svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 24 24" fill="currentColor" stroke="none" class="text-white">
                  <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/>
                </svg>
              </div>
            </div>
            <!-- Info -->
            <div class="flex flex-col gap-0.5 p-3">
              <span class="text-[13px] font-semibold leading-tight text-gray-900 line-clamp-2">{{ item.name }}</span>
              <span class="text-xs font-medium text-slate-500">{{ formatRupiah(item.price) }}</span>
            </div>
          </button>
        </div>
      </div>
    </div>

    <!-- ========== RIGHT: Cart & Table ========== -->
    <div class="flex w-full shrink-0 flex-col gap-4 lg:w-80">
      <!-- Table Selector -->
      <div class="rounded-2xl border border-gray-200 bg-white p-4 shadow-sm">
        <div class="mb-3 flex items-center gap-2">
          <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-slate-500">
            <path d="M4 10h12"/><path d="M4 14h9"/><path d="M19 6a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h1"/>
          </svg>
          <span class="text-sm font-semibold text-gray-800">Pilih Meja</span>
          <span v-if="!selectedTable" class="ml-auto rounded-full bg-red-100 px-2 py-0.5 text-[10px] font-bold text-red-600">Required</span>
          <span v-else class="ml-auto rounded-full bg-green-100 px-2 py-0.5 text-[10px] font-bold text-green-700">Selected</span>
        </div>

        <!-- Selected table display -->
        <div v-if="selectedTable" class="mb-3 flex items-center gap-3 rounded-xl border-2 border-slate-300 bg-slate-50 p-3">
          <div class="flex h-10 w-10 items-center justify-center rounded-lg bg-green-100 text-green-700">
            <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M4 10h12"/><path d="M4 14h9"/><path d="M19 6a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h1"/>
            </svg>
          </div>
          <div>
            <p class="text-sm font-bold text-gray-900">{{ selectedTable.table_id }}</p>
            <p class="text-xs text-gray-500">{{ selectedTable.seats }} kursi</p>
          </div>
          <button
            class="ml-auto rounded-lg p-1.5 text-gray-400 hover:bg-gray-200 hover:text-gray-600"
            @click="selectedTable = null"
          >
            <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M18 6 6 18"/><path d="m6 6 12 12"/>
            </svg>
          </button>
        </div>

        <!-- Available tables grid -->
        <div v-if="availableTables.length > 0" class="grid grid-cols-4 gap-2">
          <button
            v-for="table in availableTables"
            :key="table.id"
            class="flex flex-col items-center gap-1 rounded-xl border-2 p-2.5 transition-all"
            :class="
              selectedTable?.id === table.id
                ? 'border-slate-900 bg-slate-50 shadow-sm'
                : 'border-gray-100 bg-gray-50 hover:border-slate-300 hover:bg-white'
            "
            @click="selectTable(table)"
          >
            <span class="text-xs font-bold text-gray-800">{{ table.table_id }}</span>
            <span class="text-[10px] text-gray-400">{{ table.seats }}k</span>
          </button>
        </div>
        <p v-else class="text-center text-xs text-gray-400 py-2">
          Tidak ada meja tersedia
        </p>
      </div>

      <!-- Cart -->
      <div class="flex flex-1 flex-col overflow-hidden rounded-2xl border border-gray-200 bg-white shadow-sm">
        <!-- Cart Header -->
        <div class="flex items-center justify-between border-b border-gray-100 px-4 py-3">
          <h2 class="flex items-center gap-2 text-sm font-bold text-gray-900">
            Pesanan
            <span
              v-if="cartItemCount > 0"
              class="inline-flex h-5 min-w-[20px] items-center justify-center rounded-full bg-slate-900 px-1.5 text-[10px] font-bold text-white"
            >
              {{ cartItemCount }}
            </span>
          </h2>
          <button
            v-if="pos.cart.length > 0"
            class="text-[11px] font-medium text-red-500 transition-colors hover:text-red-700"
            @click="pos.clearCart()"
          >
            Hapus Semua
          </button>
        </div>

        <!-- Cart Items -->
        <div class="flex-1 overflow-y-auto p-3">
          <div v-if="pos.cart.length === 0" class="flex flex-col items-center gap-2 py-12">
            <svg xmlns="http://www.w3.org/2000/svg" width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" class="text-gray-300">
              <circle cx="8" cy="21" r="1"/><circle cx="19" cy="21" r="1"/><path d="M2.05 2.05h2l2.66 12.42a2 2 0 0 0 2 1.58h9.78a2 2 0 0 0 1.95-1.57l1.65-7.43H5.12"/>
            </svg>
            <p class="text-xs text-gray-400">Ketuk menu untuk menambah pesanan</p>
          </div>
          <div v-else class="space-y-2">
            <div
              v-for="item in pos.cart"
              :key="item.menuItemId"
              class="flex items-center gap-3 rounded-xl border border-gray-100 bg-gray-50/70 p-2.5"
            >
              <div class="flex-1 min-w-0">
                <p class="text-[13px] font-semibold text-gray-900 truncate">{{ item.name }}</p>
                <p class="text-[11px] text-gray-500">{{ formatRupiah(item.price) }}</p>
              </div>
              <div class="flex items-center gap-1.5">
                <button
                  class="flex h-6 w-6 items-center justify-center rounded-full border border-gray-200 bg-white text-xs font-bold text-gray-600 transition-colors hover:bg-gray-100"
                  @click="pos.updateCartQuantity(item.menuItemId, item.quantity - 1)"
                >
                  −
                </button>
                <span class="w-5 text-center text-xs font-bold text-gray-900">{{ item.quantity }}</span>
                <button
                  class="flex h-6 w-6 items-center justify-center rounded-full border border-gray-200 bg-white text-xs font-bold text-gray-600 transition-colors hover:bg-gray-100"
                  @click="pos.updateCartQuantity(item.menuItemId, item.quantity + 1)"
                >
                  +
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Cart Footer -->
        <div class="border-t border-gray-100 p-4">
          <div class="flex items-center justify-between text-sm">
            <span class="text-gray-500">Subtotal</span>
            <span class="font-semibold text-gray-900">{{ formatRupiah(cartTotal) }}</span>
          </div>
          <button
            class="mt-3 w-full rounded-xl py-3 text-sm font-bold text-white transition-all active:scale-[0.98] disabled:cursor-not-allowed disabled:opacity-40"
            :class="
              pos.cart.length > 0 && selectedTable
                ? 'bg-slate-900 hover:bg-slate-800 shadow-md shadow-slate-200'
                : 'bg-gray-300'
            "
            :disabled="pos.cart.length === 0 || !selectedTable"
            @click="openPaymentModal"
          >
            {{ !selectedTable ? 'Pilih Meja Dulu' : 'Bayar Sekarang' }}
          </button>
        </div>
      </div>
    </div>

    <!-- ============ PAYMENT MODAL ============ -->
    <Teleport to="body">
      <div
        v-if="showPaymentModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
        @click.self="showPaymentModal = false"
      >
        <div class="w-full max-w-sm rounded-2xl bg-white p-6 shadow-xl">
          <!-- Header -->
          <div class="text-center">
            <h3 class="text-lg font-bold text-gray-900">Konfirmasi Pesanan</h3>
            <div class="mt-1 flex items-center justify-center gap-1 text-sm">
              <span class="text-gray-500">Meja</span>
              <span class="rounded-md bg-slate-100 px-2 py-0.5 text-xs font-bold text-slate-700">
                {{ selectedTable?.table_id }}
              </span>
            </div>
          </div>

          <!-- Total -->
          <div class="mt-4 rounded-xl bg-slate-50 p-4 text-center">
            <p class="text-xs text-gray-500">Total Pembayaran</p>
            <p class="mt-1 text-2xl font-extrabold text-slate-900">{{ formatRupiah(cartTotal) }}</p>
          </div>

          <!-- Customer Name -->
          <div class="mt-4">
            <label class="mb-1.5 block text-xs font-semibold text-gray-600">
              Nama Pelanggan
              <span class="font-normal text-gray-400">(opsional)</span>
            </label>
            <input
              v-model="customerName"
              type="text"
              placeholder="Kosongkan untuk Pelanggan-XX"
              class="w-full rounded-xl border border-gray-200 bg-gray-50 px-3 py-2.5 text-sm text-gray-900 placeholder-gray-400 transition-colors focus:border-slate-400 focus:bg-white focus:outline-none focus:ring-2 focus:ring-slate-100"
            />
          </div>

          <!-- Payment Method -->
          <div class="mt-4">
            <label class="mb-2 block text-xs font-semibold text-gray-600">Metode Pembayaran</label>
            <div class="grid grid-cols-2 gap-2">
              <button
                class="flex flex-col items-center gap-1.5 rounded-xl border-2 p-3.5 transition-all"
                :class="
                  selectedPayment === 'cash'
                    ? 'border-slate-900 bg-slate-50 shadow-sm'
                    : 'border-gray-200 hover:border-gray-300 hover:bg-gray-50'
                "
                @click="selectedPayment = 'cash'"
              >
                <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <rect width="20" height="12" x="2" y="6" rx="2"/><circle cx="12" cy="12" r="2"/><path d="M6 12h.01M18 12h.01"/>
                </svg>
                <span class="text-xs font-bold">Cash</span>
              </button>
              <button
                class="flex flex-col items-center gap-1.5 rounded-xl border-2 p-3.5 transition-all"
                :class="
                  selectedPayment === 'qris'
                    ? 'border-slate-900 bg-slate-50 shadow-sm'
                    : 'border-gray-200 hover:border-gray-300 hover:bg-gray-50'
                "
                @click="selectedPayment = 'qris'"
              >
                <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <rect width="20" height="20" x="2" y="2" rx="5" ry="5"/><path d="M2 12h20"/><path d="M12 2v20"/>
                </svg>
                <span class="text-xs font-bold">QRIS</span>
              </button>
            </div>
          </div>

          <!-- Actions -->
          <div class="mt-6 flex gap-3">
            <button
              class="flex-1 rounded-xl border border-gray-200 py-2.5 text-sm font-semibold text-gray-600 transition-colors hover:bg-gray-50"
              @click="showPaymentModal = false"
            >
              Batal
            </button>
            <button
              class="flex-1 rounded-xl bg-slate-900 py-2.5 text-sm font-bold text-white transition-all hover:bg-slate-800 active:scale-[0.98]"
              @click="completeTransaction"
            >
              Buat Pesanan
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- ============ SUCCESS OVERLAY ============ -->
    <Teleport to="body">
      <Transition name="success">
        <div
          v-if="showSuccess"
          class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
        >
          <div class="flex flex-col items-center gap-4 rounded-3xl bg-white p-8 shadow-2xl">
            <div class="flex h-16 w-16 items-center justify-center rounded-full bg-green-100">
              <svg xmlns="http://www.w3.org/2000/svg" width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" class="text-green-600">
                <polyline points="20 6 9 17 4 12"/>
              </svg>
            </div>
            <div class="text-center">
              <p class="text-lg font-bold text-gray-900">Pesanan Berhasil!</p>
              <p class="mt-1 text-sm text-gray-500">Pesanan telah dibuat dan masuk ke daftar antrian.</p>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<style scoped>
.success-enter-active {
  transition: all 0.3s ease-out;
}
.success-leave-active {
  transition: all 0.2s ease-in;
}
.success-enter-from {
  opacity: 0;
}
.success-enter-from > div {
  transform: scale(0.9);
}
.success-leave-to {
  opacity: 0;
}
</style>
