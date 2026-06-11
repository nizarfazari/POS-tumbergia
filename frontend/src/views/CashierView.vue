<script setup lang="ts">
import { ref, computed } from 'vue'
import { usePosStore } from '../stores/pos'

const pos = usePosStore()

const searchQuery = ref('')
const selectedPayment = ref<'cash' | 'qris'>('cash')
const showPaymentModal = ref(false)
const showSuccess = ref(false)

const favorites = computed(() => pos.menuItems.filter((m) => m.isFavorite && m.status === 'Available'))

const filteredMenu = computed(() => {
  if (!searchQuery.value.trim()) return []
  const q = searchQuery.value.toLowerCase()
  return pos.menuItems.filter(
    (m) =>
      m.status === 'Available' &&
      m.name.toLowerCase().includes(q)
  )
})

const cartTotal = computed(() =>
  pos.cart.reduce((sum, item) => sum + item.price * item.quantity, 0)
)

const cartItemCount = computed(() =>
  pos.cart.reduce((sum, item) => sum + item.quantity, 0)
)

function formatRupiah(amount: number): string {
  return 'Rp ' + amount.toLocaleString('id-ID')
}

function addItem(item: { id: string; name: string; price: number }) {
  pos.addToCart({ id: item.id, name: item.name, price: item.price, category: '', status: 'Available', isFavorite: false })
  searchQuery.value = ''
}

function openPaymentModal() {
  if (pos.cart.length === 0) return
  showPaymentModal.value = true
  selectedPayment.value = 'cash'
}

function completeTransaction() {
  pos.completeTransaction(selectedPayment.value)
  showPaymentModal.value = false
  showSuccess.value = true
  setTimeout(() => {
    showSuccess.value = false
  }, 2000)
}
</script>

<template>
  <div class="flex h-full flex-col gap-4 lg:flex-row">
    <!-- Left: Menu & Search -->
    <div class="flex-1">
      <!-- Quick Search -->
      <div class="rounded-xl border border-gray-200 bg-white p-4 shadow-sm">
        <label class="mb-2 block text-sm font-medium text-gray-700">Quick Search</label>
        <div class="relative">
          <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400">
            <circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>
          </svg>
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Search menu item..."
            class="w-full rounded-lg border border-gray-200 bg-gray-50 py-3 pl-10 pr-4 text-sm text-gray-700 placeholder-gray-400 focus:border-slate-500 focus:outline-none"
          />
        </div>
        <!-- Search Results -->
        <div v-if="filteredMenu.length > 0" class="mt-2 space-y-1">
          <button
            v-for="item in filteredMenu"
            :key="item.id"
            class="flex w-full items-center justify-between rounded-lg px-3 py-2 text-left text-sm hover:bg-gray-50"
            @click="addItem(item)"
          >
            <span class="font-medium text-gray-900">{{ item.name }}</span>
            <span class="text-sm text-gray-500">{{ formatRupiah(item.price) }}</span>
          </button>
        </div>
        <p v-else-if="searchQuery.trim()" class="mt-2 text-sm text-gray-500">No items found.</p>
      </div>

      <!-- Favorite Buttons -->
      <div class="mt-4 rounded-xl border border-gray-200 bg-white p-4 shadow-sm">
        <label class="mb-3 block text-sm font-medium text-gray-700">Favorite Items</label>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <button
            v-for="item in favorites"
            :key="item.id"
            class="flex flex-col items-center justify-center gap-1 rounded-xl border-2 border-slate-100 bg-slate-50 p-6 text-center transition-all hover:border-slate-300 hover:bg-slate-100 active:scale-95"
            @click="addItem(item)"
          >
            <span class="text-lg font-bold text-slate-900">{{ item.name }}</span>
            <span class="text-sm text-slate-600">{{ formatRupiah(item.price) }}</span>
          </button>
        </div>
      </div>

      <!-- All Menu (for browsing) -->
      <div class="mt-4 rounded-xl border border-gray-200 bg-white p-4 shadow-sm">
        <label class="mb-3 block text-sm font-medium text-gray-700">All Menu</label>
        <div class="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-4">
          <button
            v-for="item in pos.menuItems.filter(m => m.status === 'Available')"
            :key="item.id"
            class="flex flex-col items-center justify-center gap-1 rounded-lg border border-gray-200 bg-white p-4 text-center transition-all hover:bg-gray-50 active:scale-95"
            @click="addItem(item)"
          >
            <span class="text-sm font-medium text-gray-900">{{ item.name }}</span>
            <span class="text-xs text-gray-500">{{ formatRupiah(item.price) }}</span>
          </button>
        </div>
      </div>
    </div>

    <!-- Right: Cart -->
    <div class="w-full lg:w-96">
      <div class="sticky top-4 rounded-xl border border-gray-200 bg-white shadow-sm">
        <div class="border-b border-gray-200 p-4">
          <div class="flex items-center justify-between">
            <h2 class="text-lg font-bold text-gray-900">
              Cart
              <span v-if="cartItemCount > 0" class="ml-1 rounded-full bg-slate-900 px-2 py-0.5 text-xs text-white">{{ cartItemCount }}</span>
            </h2>
            <button
              v-if="pos.cart.length > 0"
              class="text-xs text-red-500 hover:text-red-700"
              @click="pos.clearCart()"
            >
              Clear
            </button>
          </div>
        </div>

        <div class="max-h-80 overflow-y-auto p-4">
          <div v-if="pos.cart.length === 0" class="py-8 text-center text-sm text-gray-500">
            Tap a menu item to add it to the cart.
          </div>
          <div v-else class="space-y-3">
            <div
              v-for="item in pos.cart"
              :key="item.menuItemId"
              class="flex items-center justify-between rounded-lg border border-gray-100 bg-gray-50 p-3"
            >
              <div>
                <p class="text-sm font-medium text-gray-900">{{ item.name }}</p>
                <p class="text-xs text-gray-500">{{ formatRupiah(item.price) }} / each</p>
              </div>
              <div class="flex items-center gap-2">
                <button
                  class="flex h-7 w-7 items-center justify-center rounded-full border border-gray-200 bg-white text-sm font-medium text-gray-700 hover:bg-gray-100"
                  @click="pos.updateCartQuantity(item.menuItemId, item.quantity - 1)"
                >
                  -
                </button>
                <span class="w-6 text-center text-sm font-medium text-gray-900">{{ item.quantity }}</span>
                <button
                  class="flex h-7 w-7 items-center justify-center rounded-full border border-gray-200 bg-white text-sm font-medium text-gray-700 hover:bg-gray-100"
                  @click="pos.updateCartQuantity(item.menuItemId, item.quantity + 1)"
                >
                  +
                </button>
                <button
                  class="ml-1 text-gray-400 hover:text-red-500"
                  @click="pos.removeFromCart(item.menuItemId)"
                >
                  <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <path d="M18 6 6 18"/><path d="m6 6 12 12"/>
                  </svg>
                </button>
              </div>
            </div>
          </div>
        </div>

        <div class="border-t border-gray-200 p-4">
          <div class="flex items-center justify-between text-sm">
            <span class="text-gray-500">Subtotal</span>
            <span class="font-medium text-gray-900">{{ formatRupiah(cartTotal) }}</span>
          </div>
          <div class="mt-2 flex items-center justify-between text-lg font-bold">
            <span class="text-gray-900">Total</span>
            <span class="text-slate-900">{{ formatRupiah(cartTotal) }}</span>
          </div>
          <button
            class="mt-4 w-full rounded-lg bg-slate-900 py-3 text-sm font-bold text-white hover:bg-slate-800 disabled:cursor-not-allowed disabled:opacity-50"
            :disabled="pos.cart.length === 0"
            @click="openPaymentModal"
          >
            Pay Now
          </button>
        </div>
      </div>
    </div>

    <!-- Payment Modal -->
    <div v-if="showPaymentModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
      <div class="w-full max-w-sm rounded-xl bg-white p-6 shadow-xl">
        <h3 class="text-lg font-bold text-gray-900">Select Payment Method</h3>
        <p class="mt-1 text-sm text-gray-500">Total: {{ formatRupiah(cartTotal) }}</p>

        <div class="mt-4 grid grid-cols-2 gap-3">
          <button
            class="flex flex-col items-center gap-2 rounded-lg border-2 p-4 transition-all"
            :class="selectedPayment === 'cash' ? 'border-slate-900 bg-slate-50' : 'border-gray-200 hover:bg-gray-50'"
            @click="selectedPayment = 'cash'"
          >
            <svg xmlns="http://www.w3.org/2000/svg" width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <rect width="20" height="12" x="2" y="6" rx="2"/><circle cx="12" cy="12" r="2"/><path d="M6 12h.01M18 12h.01"/>
            </svg>
            <span class="text-sm font-medium">Cash</span>
          </button>
          <button
            class="flex flex-col items-center gap-2 rounded-lg border-2 p-4 transition-all"
            :class="selectedPayment === 'qris' ? 'border-slate-900 bg-slate-50' : 'border-gray-200 hover:bg-gray-50'"
            @click="selectedPayment = 'qris'"
          >
            <svg xmlns="http://www.w3.org/2000/svg" width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <rect width="20" height="20" x="2" y="2" rx="5" ry="5"/><path d="M2 12h20"/><path d="M12 2v20"/>
            </svg>
            <span class="text-sm font-medium">QRIS</span>
          </button>
        </div>

        <div class="mt-6 flex gap-3">
          <button
            class="flex-1 rounded-lg border border-gray-200 py-2.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
            @click="showPaymentModal = false"
          >
            Cancel
          </button>
          <button
            class="flex-1 rounded-lg bg-slate-900 py-2.5 text-sm font-bold text-white hover:bg-slate-800"
            @click="completeTransaction"
          >
            Complete
          </button>
        </div>
      </div>
    </div>

    <!-- Success Toast -->
    <div
      v-if="showSuccess"
      class="fixed bottom-6 left-1/2 z-50 -translate-x-1/2 transform rounded-lg bg-green-600 px-6 py-3 text-sm font-medium text-white shadow-lg"
    >
      Transaction completed successfully!
    </div>
  </div>
</template>
