<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { usePosStore } from '../stores/pos'
import { transactionApi } from '../api/transaction'
import type { Transaction } from '../types/api'

const pos = usePosStore()

const statusFilter = ref<'all' | 'waiting' | 'complete'>('all')
const updatingId = ref<number | null>(null)

const filteredOrders = computed(() => {
  let orders = [...pos.transactions].sort(
    (a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime()
  )
  if (statusFilter.value !== 'all') {
    orders = orders.filter((o) => o.status === statusFilter.value)
  }
  return orders
})

const waitingCount = computed(() => pos.transactions.filter((o) => o.status === 'waiting').length)
const completeCount = computed(() => pos.transactions.filter((o) => o.status === 'complete').length)

function formatRupiah(amount: number): string {
  return 'Rp ' + amount.toLocaleString('id-ID')
}

function formatDateTime(iso: string): string {
  const d = new Date(iso)
  const date = d.toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })
  const time = d.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })
  return `${date}, ${time}`
}

function formatTime(iso: string): string {
  const d = new Date(iso)
  return d.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })
}

const statusStyles: Record<string, string> = {
  waiting: 'bg-amber-100 text-amber-800',
  complete: 'bg-green-100 text-green-800',
}

const statusLabels: Record<string, string> = {
  waiting: 'Waiting',
  complete: 'Complete',
}

const paymentStyles: Record<string, string> = {
  cash: 'bg-green-100 text-green-800',
  qris: 'bg-blue-100 text-blue-800',
}

async function markComplete(order: Transaction) {
  if (order.status === 'complete') return
  updatingId.value = order.id
  try {
    const updated = await transactionApi.updateStatus(order.id, { status: 'complete' })
    const idx = pos.transactions.findIndex((t) => t.id === order.id)
    if (idx >= 0) {
      pos.transactions[idx] = updated
    }
  } catch (err) {
    console.error('Failed to update order status:', err)
  } finally {
    updatingId.value = null
  }
}

onMounted(() => {
  pos.loadTransactions()
})
</script>

<template>
  <div>
    <!-- Header -->
    <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
      <div>
        <h2 class="text-lg font-semibold text-gray-900">Order Management</h2>
        <p class="mt-1 text-sm text-gray-500">
          {{ waitingCount }} waiting · {{ completeCount }} complete
        </p>
      </div>
      <div class="flex items-center gap-2">
        <span class="text-sm text-gray-500">Filter:</span>
        <div class="flex rounded-lg border border-gray-200 bg-white p-0.5">
          <button
            v-for="f in (['all', 'waiting', 'complete'] as const)"
            :key="f"
            class="rounded-md px-3 py-1.5 text-xs font-medium capitalize transition-all"
            :class="
              statusFilter === f
                ? 'bg-slate-900 text-white shadow-sm'
                : 'text-gray-600 hover:text-gray-900'
            "
            @click="statusFilter = f"
          >
            {{ f === 'all' ? 'All' : f }}
            <span
              v-if="f !== 'all'"
              class="ml-1 rounded-full bg-white/20 px-1.5 py-0.5 text-[10px]"
            >
              {{ f === 'waiting' ? waitingCount : completeCount }}
            </span>
          </button>
        </div>
      </div>
    </div>

    <!-- Loading -->
    <div v-if="pos.isLoadingTransactions" class="mt-6 flex flex-col items-center gap-3 py-16">
      <div class="h-8 w-8 animate-spin rounded-full border-2 border-slate-300 border-t-slate-600"></div>
      <span class="text-sm text-gray-500">Loading orders...</span>
    </div>

    <!-- Orders Table -->
    <div v-else class="mt-6 overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm">
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-5 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Order ID</th>
              <th class="px-5 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Customer</th>
              <th class="px-5 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Table</th>
              <th class="px-5 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Status</th>
              <th class="px-5 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Payment</th>
              <th class="px-5 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Total</th>
              <th class="px-5 py-3 text-left text-xs font-semibold uppercase tracking-wider text-gray-500">Time</th>
              <th class="px-5 py-3 text-right text-xs font-semibold uppercase tracking-wider text-gray-500">Action</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100 bg-white">
            <tr
              v-for="order in filteredOrders"
              :key="order.id"
              class="transition-colors hover:bg-gray-50"
            >
              <!-- Order ID -->
              <td class="whitespace-nowrap px-5 py-3.5">
                <span class="text-sm font-mono font-medium text-slate-700">{{ order.transaction_id }}</span>
              </td>

              <!-- Customer -->
              <td class="whitespace-nowrap px-5 py-3.5">
                <div class="flex items-center gap-2">
                  <div class="flex h-7 w-7 items-center justify-center rounded-full bg-slate-100 text-xs font-bold text-slate-600">
                    {{ order.customer_name?.charAt(0) || '?' }}
                  </div>
                  <span class="text-sm font-medium text-gray-900">{{ order.customer_name }}</span>
                </div>
              </td>

              <!-- Table -->
              <td class="whitespace-nowrap px-5 py-3.5">
                <span class="inline-flex items-center gap-1 rounded-md bg-gray-100 px-2 py-1 text-xs font-medium text-gray-700">
                  <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <path d="M4 10h12"/><path d="M4 14h9"/><path d="M19 6a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h1"/>
                  </svg>
                  {{ order.table_number }}
                </span>
              </td>

              <!-- Status -->
              <td class="whitespace-nowrap px-5 py-3.5">
                <span
                  class="inline-flex items-center gap-1 rounded-full px-2.5 py-1 text-xs font-semibold capitalize"
                  :class="statusStyles[order.status]"
                >
                  <span
                    class="h-1.5 w-1.5 rounded-full"
                    :class="order.status === 'waiting' ? 'bg-amber-500' : 'bg-green-500'"
                  ></span>
                  {{ statusLabels[order.status] }}
                </span>
              </td>

              <!-- Payment -->
              <td class="whitespace-nowrap px-5 py-3.5">
                <span
                  class="inline-flex rounded-full px-2 py-0.5 text-xs font-medium uppercase"
                  :class="paymentStyles[order.payment_method]"
                >
                  {{ order.payment_method }}
                </span>
              </td>

              <!-- Total -->
              <td class="whitespace-nowrap px-5 py-3.5">
                <span class="text-sm font-semibold text-gray-900">{{ formatRupiah(order.total) }}</span>
              </td>

              <!-- Time -->
              <td class="whitespace-nowrap px-5 py-3.5">
                <span class="text-xs text-gray-500">{{ formatDateTime(order.timestamp) }}</span>
              </td>

              <!-- Action -->
              <td class="whitespace-nowrap px-5 py-3.5 text-right">
                <button
                  v-if="order.status === 'waiting'"
                  class="inline-flex items-center gap-1 rounded-lg bg-green-50 px-3 py-1.5 text-xs font-semibold text-green-700 transition-all hover:bg-green-100 active:scale-95 disabled:opacity-50"
                  :disabled="updatingId === order.id"
                  @click="markComplete(order)"
                >
                  <svg
                    v-if="updatingId === order.id"
                    class="h-3.5 w-3.5 animate-spin"
                    xmlns="http://www.w3.org/2000/svg"
                    fill="none"
                    viewBox="0 0 24 24"
                  >
                    <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                    <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
                  </svg>
                  <svg v-else xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
                    <polyline points="20 6 9 17 4 12"/>
                  </svg>
                  {{ updatingId === order.id ? 'Updating...' : 'Complete' }}
                </button>
                <span v-else class="text-xs text-gray-400">—</span>
              </td>
            </tr>

            <!-- Empty state -->
            <tr v-if="filteredOrders.length === 0">
              <td colspan="8" class="px-6 py-16 text-center">
                <div class="flex flex-col items-center gap-3">
                  <svg xmlns="http://www.w3.org/2000/svg" width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" class="text-gray-300">
                    <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
                    <polyline points="14 2 14 8 20 8"/>
                    <line x1="12" y1="18" x2="12" y2="12"/>
                    <line x1="9" y1="15" x2="15" y2="15"/>
                  </svg>
                  <div>
                    <p class="text-sm font-medium text-gray-700">
                      {{ statusFilter === 'all' ? 'No orders yet' : `No ${statusFilter} orders` }}
                    </p>
                    <p class="text-xs text-gray-400 mt-1">
                      {{ statusFilter === 'all' ? 'Go to the Cashier page to create an order.' : 'Try changing the filter.' }}
                    </p>
                  </div>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
