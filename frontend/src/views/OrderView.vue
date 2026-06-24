<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { usePosStore } from '../stores/pos'
import { transactionApi } from '../api/transaction'
import type { Transaction } from '../types/api'

const pos = usePosStore()

const statusFilter = ref<'all' | 'waiting' | 'complete'>('all')
const updatingId = ref<number | null>(null)
const expandedId = ref<number | null>(null)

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

function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString('id-ID', {
    weekday: 'short',
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  })
}

function formatTime(iso: string): string {
  return new Date(iso).toLocaleTimeString('id-ID', {
    hour: '2-digit',
    minute: '2-digit',
  })
}

function toggleExpand(id: number) {
  expandedId.value = expandedId.value === id ? null : id
}

const DEFAULT_STATUS = { card: 'border-l-gray-300', badge: 'bg-gray-100 text-gray-600', dot: 'bg-gray-400' }

const statusStyles: Record<string, { card: string; badge: string; dot: string }> = {
  waiting: { card: 'border-l-amber-400', badge: 'bg-amber-100 text-amber-700', dot: 'bg-amber-500' },
  complete: { card: 'border-l-green-400', badge: 'bg-green-100 text-green-700', dot: 'bg-green-500' },
}

const statusLabels: Record<string, string> = {
  waiting: 'Waiting',
  complete: 'Complete',
}

function getStatusStyle(status: string) {
  return statusStyles[status] || DEFAULT_STATUS
}

function getStatusLabel(status: string) {
  return statusLabels[status] || status || 'Unknown'
}

const paymentStyles: Record<string, string> = {
  cash: 'bg-emerald-50 text-emerald-700',
  qris: 'bg-sky-50 text-sky-700',
}

async function markComplete(order: Transaction) {
  if (order.status === 'complete') return
  updatingId.value = order.id
  try {
    const updated = await transactionApi.updateStatus(order.id, { status: 'complete' })
    const idx = pos.transactions.findIndex((t) => t.id === order.id)
    if (idx >= 0) pos.transactions[idx] = updated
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
    <!-- ======== HEADER ======== -->
    <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
      <div>
        <h2 class="text-lg font-bold text-gray-900">Order Management</h2>
        <p class="mt-0.5 text-sm text-gray-500">
          {{ waitingCount }} waiting · {{ completeCount }} completed
        </p>
      </div>

      <!-- Filter Pills -->
      <div class="flex items-center gap-1.5 rounded-xl bg-gray-100 p-1">
        <button
          v-for="f in (['all', 'waiting', 'complete'] as const)"
          :key="f"
          class="relative rounded-lg px-4 py-2 text-xs font-semibold capitalize transition-all"
          :class="
            statusFilter === f
              ? 'bg-white text-gray-900 shadow-sm'
              : 'text-gray-500 hover:text-gray-700'
          "
          @click="statusFilter = f"
        >
          {{ f === 'all' ? 'All' : f }}
          <span
            v-if="f !== 'all'"
            class="ml-1.5 inline-flex h-5 min-w-[20px] items-center justify-center rounded-full text-[10px] font-bold"
            :class="
              statusFilter === f
                ? 'bg-slate-900 text-white'
                : 'bg-gray-200 text-gray-500'
            "
          >
            {{ f === 'waiting' ? waitingCount : completeCount }}
          </span>
        </button>
      </div>
    </div>

    <!-- ======== LOADING ======== -->
    <div v-if="pos.isLoadingTransactions" class="mt-8 flex flex-col items-center gap-4 py-24">
      <div class="h-10 w-10 animate-spin rounded-full border-[3px] border-gray-200 border-t-slate-600"></div>
      <span class="text-sm text-gray-400">Loading orders...</span>
    </div>

    <!-- ======== ORDER CARDS ======== -->
    <div v-else-if="filteredOrders.length > 0" class="mt-6 grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
      <article
        v-for="order in filteredOrders"
        :key="order.id"
        class="group relative flex flex-col overflow-hidden rounded-2xl border border-gray-200 bg-white shadow-sm transition-all duration-200 hover:-translate-y-0.5 hover:shadow-md"
        :class="[getStatusStyle(order.status).card, 'border-l-4']"
      >
        <!-- Card Header: Status + Time -->
        <div class="flex items-center justify-between px-5 pt-4">
          <span
            class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-[11px] font-bold uppercase tracking-wide"
            :class="getStatusStyle(order.status).badge"
          >
            <span class="h-2 w-2 rounded-full" :class="getStatusStyle(order.status).dot"></span>
            {{ getStatusLabel(order.status) }}
          </span>
          <span class="text-[11px] text-gray-400">{{ formatTime(order.timestamp) }}</span>
        </div>

        <!-- Card Body -->
        <div class="flex flex-col gap-3 px-5 py-4">
          <!-- Order ID + Total -->
          <div class="flex items-start justify-between">
            <div>
              <span class="font-mono text-xs font-medium tracking-tight text-gray-400">
                {{ order.transaction_id }}
              </span>
            </div>
            <p class="text-lg font-extrabold text-gray-900">
              {{ formatRupiah(order.total) }}
            </p>
          </div>

          <!-- Customer + Table row -->
          <div class="flex items-center gap-3">
            <!-- Customer avatar + name -->
            <div class="flex min-w-0 flex-1 items-center gap-2">
              <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-slate-400 to-slate-600 text-xs font-bold text-white">
                {{ order.customer_name?.charAt(0)?.toUpperCase() || '?' }}
              </div>
              <span class="truncate text-sm font-semibold text-gray-900">
                {{ order.customer_name }}
              </span>
            </div>

            <!-- Table badge -->
            <span class="inline-flex shrink-0 items-center gap-1 rounded-lg bg-gray-100 px-2.5 py-1 text-[11px] font-semibold text-gray-600">
              <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M4 10h12"/><path d="M4 14h9"/><path d="M19 6a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h1"/>
              </svg>
              {{ order.table_number }}
            </span>
          </div>

          <!-- Footer: Payment + Items toggle -->
          <div class="flex items-center justify-between">
            <span
              class="inline-flex rounded-md px-2 py-0.5 text-[10px] font-bold uppercase tracking-wider"
              :class="paymentStyles[order.payment_method]"
            >
              {{ order.payment_method }}
            </span>

            <button
              class="inline-flex items-center gap-1 text-[11px] font-medium text-gray-400 transition-colors hover:text-gray-600"
              @click="toggleExpand(order.id)"
            >
              {{ order.items.length }} item{{ order.items.length > 1 ? 's' : '' }}
              <svg
                xmlns="http://www.w3.org/2000/svg"
                width="12"
                height="12"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
                class="transition-transform"
                :class="expandedId === order.id ? 'rotate-180' : ''"
              >
                <polyline points="6 9 12 15 18 9"/>
              </svg>
            </button>
          </div>

          <!-- Expandable Items List -->
          <div
            v-if="expandedId === order.id"
            class="space-y-1.5 rounded-xl bg-gray-50 p-3"
          >
            <div
              v-for="item in order.items"
              :key="item.id"
              class="flex items-center justify-between text-xs"
            >
              <span class="flex items-center gap-1.5 text-gray-700">
                <span class="flex h-4 w-4 items-center justify-center rounded bg-gray-200 text-[9px] font-bold text-gray-500">
                  {{ item.quantity }}
                </span>
                {{ item.name }}
              </span>
              <span class="font-medium text-gray-500">
                {{ formatRupiah(item.price * item.quantity) }}
              </span>
            </div>
          </div>
        </div>

        <!-- Complete button (waiting orders only) -->
        <div
          v-if="order.status === 'waiting'"
          class="border-t border-gray-100 px-5 py-3"
        >
          <button
            class="flex w-full items-center justify-center gap-2 rounded-xl bg-green-500 py-2.5 text-xs font-bold text-white transition-all hover:bg-green-600 active:scale-[0.98] disabled:opacity-50"
            :disabled="updatingId === order.id"
            @click="markComplete(order)"
          >
            <svg
              v-if="updatingId === order.id"
              class="h-4 w-4 animate-spin"
              xmlns="http://www.w3.org/2000/svg"
              fill="none"
              viewBox="0 0 24 24"
            >
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
            </svg>
            <svg
              v-else
              xmlns="http://www.w3.org/2000/svg"
              width="14"
              height="14"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <polyline points="20 6 9 17 4 12"/>
            </svg>
            {{ updatingId === order.id ? 'Updating...' : 'Mark Complete' }}
          </button>
        </div>

        <!-- Date at bottom -->
        <div class="mt-auto px-5 pb-3 pt-1">
          <span class="text-[10px] text-gray-350">{{ formatDate(order.timestamp) }}</span>
        </div>
      </article>
    </div>

    <!-- ======== EMPTY STATE ======== -->
    <div v-else class="mt-12 flex flex-col items-center gap-5 py-20">
      <div class="flex h-24 w-24 items-center justify-center rounded-3xl bg-gray-100">
        <svg
          xmlns="http://www.w3.org/2000/svg"
          width="44"
          height="44"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.5"
          stroke-linecap="round"
          stroke-linejoin="round"
          class="text-gray-300"
        >
          <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
          <polyline points="14 2 14 8 20 8"/>
          <line x1="12" y1="18" x2="12" y2="12"/>
          <line x1="9" y1="15" x2="15" y2="15"/>
        </svg>
      </div>
      <div class="text-center">
        <p class="text-base font-semibold text-gray-700">
          {{ statusFilter === 'all' ? 'No orders yet' : `No ${statusFilter} orders` }}
        </p>
        <p class="mt-1 text-sm text-gray-400">
          {{ statusFilter === 'all' ? 'Orders created from the Cashier will appear here.' : 'Try switching to a different filter.' }}
        </p>
      </div>
    </div>
  </div>
</template>
