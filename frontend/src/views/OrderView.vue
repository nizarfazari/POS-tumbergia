<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { usePosStore } from '../stores/pos'
import { transactionApi } from '../api/transaction'
import type { Transaction } from '../types/api'

const pos = usePosStore()

const statusFilter = ref<'all' | 'waiting' | 'completed'>('all')
const updatingId = ref<number | null>(null)
const expandedId = ref<number | null>(null)

// Search & filters
const searchQuery = ref('')
const dateFrom = ref('')
const dateTo = ref('')

// Payment method selection on complete
const showPaymentModal = ref(false)
const selectedPayment = ref<'cash' | 'qris'>('cash')
const pendingOrder = ref<Transaction | null>(null)

// Cash payment tracking (for receipt)
const cashAmount = ref<number | null>(null)

// Formatted display with thousands separators for cash input
const cashAmountDisplay = computed({
  get: () => {
    if (cashAmount.value === null) return ''
    return cashAmount.value.toLocaleString('id-ID')
  },
  set: (val: string) => {
    const digits = val.replace(/\D/g, '')
    cashAmount.value = digits ? Number(digits) : null
  },
})

const cashPayments = ref<Record<number, { cash_amount: number; change: number }>>({})

// Date filter preset
const activeDatePreset = ref<'today' | 'week' | 'month' | null>(null)

function applyDatePreset(preset: 'today' | 'week' | 'month') {
  const today = new Date()
  const yyyy = today.getFullYear()
  const mm = String(today.getMonth() + 1).padStart(2, '0')
  const dd = String(today.getDate()).padStart(2, '0')
  const todayStr = `${yyyy}-${mm}-${dd}`
  dateTo.value = todayStr

  if (preset === 'today') {
    dateFrom.value = todayStr
  } else if (preset === 'week') {
    const weekAgo = new Date(today)
    weekAgo.setDate(weekAgo.getDate() - 6)
    dateFrom.value = weekAgo.toISOString().split('T')[0] as string
  } else if (preset === 'month') {
    const monthAgo = new Date(today)
    monthAgo.setDate(monthAgo.getDate() - 29)
    dateFrom.value = monthAgo.toISOString().split('T')[0] as string
  }
  activeDatePreset.value = preset
}

const filteredOrders = computed(() => {
  let orders = [...pos.transactions].sort(
    (a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime(),
  )

  // Status filter
  if (statusFilter.value !== 'all') {
    orders = orders.filter((o) => o.status === statusFilter.value)
  }

  // Date range filter
  if (dateFrom.value) {
    orders = orders.filter((o) => o.date >= dateFrom.value)
  }
  if (dateTo.value) {
    orders = orders.filter((o) => o.date <= dateTo.value)
  }

  // Search by table or customer name
  if (searchQuery.value.trim()) {
    const q = searchQuery.value.trim().toLowerCase()
    orders = orders.filter(
      (o) =>
        o.table_number.toLowerCase().includes(q) ||
        o.customer_name.toLowerCase().includes(q) ||
        o.transaction_id.toLowerCase().includes(q),
    )
  }

  return orders
})

const waitingCount = computed(() => pos.transactions.filter((o) => o.status === 'waiting').length)
const completeCount = computed(
  () => pos.transactions.filter((o) => o.status === 'completed').length,
)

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

const DEFAULT_STATUS = {
  card: 'border-l-gray-300',
  badge: 'bg-gray-100 text-gray-600',
  dot: 'bg-gray-400',
}

const statusStyles: Record<string, { card: string; badge: string; dot: string }> = {
  waiting: {
    card: 'border-l-secondary',
    badge: 'bg-secondary-light text-secondary-700',
    dot: 'bg-secondary',
  },
  completed: {
    card: 'border-l-green-400',
    badge: 'bg-success-light text-success-dark',
    dot: 'bg-success',
  },
}

const statusLabels: Record<string, string> = {
  waiting: 'Waiting',
  completed: 'Completed',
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
  '': 'bg-gray-100 text-gray-400',
}

function markComplete(order: Transaction) {
  if (order.status === 'completed') return
  // If order already has a payment method, complete directly
  if (order.payment_method) {
    confirmComplete(order, order.payment_method)
    return
  }
  // Otherwise, show payment method selection
  pendingOrder.value = order
  selectedPayment.value = 'cash'
  cashAmount.value = null
  showPaymentModal.value = true
}

async function confirmComplete(order: Transaction, paymentMethod: 'cash' | 'qris') {
  updatingId.value = order.id
  showPaymentModal.value = false
  try {
    const updated = await transactionApi.updateStatus(order.id, {
      status: 'completed',
      payment_method: paymentMethod,
    })
    // Store cash payment info for receipt printing
    if (paymentMethod === 'cash' && cashAmount.value && cashAmount.value >= order.total) {
      cashPayments.value[order.id] = {
        cash_amount: cashAmount.value,
        change: cashAmount.value - order.total,
      }
    }
    const idx = pos.transactions.findIndex((t) => t.id === order.id)
    if (idx >= 0) pos.transactions[idx] = updated
    pendingOrder.value = null
  } catch (err) {
    console.error('Failed to update order status:', err)
  } finally {
    updatingId.value = null
  }
}

// ---- Print Receipt ----
function printReceipt(order: Transaction) {
  const cashInfo = cashPayments.value[order.id]
  const isCash = order.payment_method === 'cash'
  const cashAmount = isCash && cashInfo ? cashInfo.cash_amount : undefined
  const change = isCash && cashInfo ? cashInfo.change : undefined

  const itemRows = order.items
    .map(
      (item) => `
        <tr>
          <td style="text-align:left;padding:4px 0;">
            <span style="font-weight:600;">${item.quantity}x</span> ${item.name}
          </td>
          <td style="text-align:right;padding:4px 0;white-space:nowrap;">
            ${formatRupiah(item.price * item.quantity)}
          </td>
        </tr>`,
    )
    .join('')

  const receiptHTML = `
<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>Nota - ${order.transaction_id}</title>
<style scoped>
  @page { margin: 0; size: 80mm auto; }

  @media print {
    :global(*) {
      margin: 0;
      padding: 0;
      box-sizing: border-box;
    }

    :global(body) {
      width: 80mm;
      padding: 10px;
      font-family: 'Courier New', monospace;
      font-size: 12px;
      line-height: 1.35;
      color: #000;
    }
  }

  .header {
    text-align: center;
    margin-bottom: 8px;
  }

  .header h1 {
    font-size: 22px;
    font-weight: 900;
    letter-spacing: 2px;
    margin-bottom: 2px;
  }

  .header .tagline,
  .header .address {
    font-size: 8px;
    line-height: 1.2;
  }

  .divider {
    border-top: 1px dashed #000;
    margin: 8px 0;
  }

  .divider-solid {
    border-top: 2px solid #000;
    margin: 8px 0;
  }

  .order-info,
  .payment-info,
  .totals,
  .items {
    width: 100%;
    border-collapse: collapse;
  }

  .order-info td,
  .payment-info td,
  .totals td {
    padding: 2px 0;
  }

  .order-info td:last-child,
  .payment-info td:last-child,
  .totals td:last-child {
    text-align: right;
  }

  .items {
    font-size: 11px;
  }

  .items td {
    padding: 2px 0;
    vertical-align: top;
  }

  .grand-total {
    border-top: 1px solid #000;
    border-bottom: 1px solid #000;
  }

  .grand-total td {
    padding: 5px 0;
    font-size: 15px;
    font-weight: 900;
  }

  .footer {
    text-align: center;
    margin-top: 10px;
    font-size: 10px;
  }

  .footer .thanks {
    font-weight: bold;
    margin-bottom: 4px;
  }

  .footer .emoji {
    font-size: 11px;
  }
</style>

</head>
<body>
 <div class="header">
  <h1>TUMBERGIA</h1>
  <p class="tagline">Tumbuh Bersama &amp; Bahagia</p>
  <p class="address">Sembungan, Wukirsari, Sleman</p>
</div>

  <div class="divider"></div>
  <table class="order-info" style="width:100%;">
    <tr><td>No. Nota</td><td>${order.transaction_id}</td></tr>
    <tr><td>Tanggal</td><td>${formatDate(order.timestamp)} ${formatTime(order.timestamp)}</td></tr>
    <tr><td>Meja</td><td>${order.table_number}</td></tr>
    <tr><td>Pelanggan</td><td>${order.customer_name}</td></tr>
  </table>
  <div class="divider"></div>
  <table class="items">
    ${itemRows}
  </table>
  <div class="divider"></div>
  <table class="totals" style="width:100%;">
    <tr class="grand-total">
      <td>Total</td>
      <td>${formatRupiah(order.total)}</td>
    </tr>
  </table>
  <div class="divider"></div>
  <table class="payment-info" style="width:100%;">
    <tr><td>Pembayaran</td><td>${isCash ? 'Tunai' : 'QRIS'}</td></tr>
    ${isCash && cashAmount ? `<tr><td>Uang Tunai</td><td>${formatRupiah(cashAmount)}</td></tr>` : ''}
    ${isCash && change !== undefined && change >= 0 ? `<tr><td>Kembalian</td><td>${formatRupiah(change)}</td></tr>` : ''}
  </table>
  <div class="divider-solid"></div>
 <div class="footer">
  <p class="thanks">Terima Kasih</p>
  <p>Atas Kunjungan Anda</p>

  <div style="margin:6px 0;">
    <p style="font-size:8px;">Kritik &amp; Saran</p>
    <p style="font-size:9px;">🎵 TikTok : @warungtumbergia</p>
    <p style="font-size:9px;">📸 Instagram : @tumbergia</p>
  </div>
</div>
</div>

</body>
</html>`

  const printWindow = window.open('', '_blank', 'width=400,height=600')
  if (!printWindow) return

  printWindow.document.write(receiptHTML)
  printWindow.document.close()
  printWindow.focus()

  // Auto-trigger print after content loads
  printWindow.onload = () => {
    printWindow.print()
  }

  // Fallback: print immediately for already-loaded content
  setTimeout(() => {
    printWindow.print()
  }, 500)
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
          v-for="f in ['all', 'waiting', 'completed'] as const"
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
            :class="statusFilter === f ? 'bg-primary text-white' : 'bg-gray-200 text-gray-500'"
          >
            {{ f === 'waiting' ? waitingCount : completeCount }}
          </span>
        </button>
      </div>
    </div>

    <!-- ======== FILTER TOOLBAR ======== -->
    <div class="mt-4 rounded-2xl border border-gray-100 bg-white p-4 shadow-sm sm:p-5">
      <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:gap-5">
        <!-- Search -->
        <div class="relative min-w-0 flex-1">
          <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3.5">
            <svg
              xmlns="http://www.w3.org/2000/svg"
              width="16"
              height="16"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="text-gray-400"
            >
              <circle cx="11" cy="11" r="8" />
              <path d="m21 21-4.3-4.3" />
            </svg>
          </div>
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Cari meja, pelanggan, atau nota..."
            class="w-full rounded-xl border border-gray-200 bg-gray-50 py-2.5 pl-10 pr-4 text-sm text-gray-800 placeholder-gray-400 transition-all hover:border-gray-300 focus:border-primary-400 focus:bg-white focus:outline-none focus:ring-2 focus:ring-primary-light"
          />
        </div>

        <!-- Quick date presets + Range -->
        <div class="flex flex-wrap items-center gap-2">
          <!-- Quick filter pills -->
          <button
            v-for="preset in ['today', 'week', 'month'] as const"
            :key="preset"
            class="inline-flex items-center gap-1.5 rounded-lg border px-3 py-2 text-[12px] font-semibold transition-all active:scale-95"
            :class="
              activeDatePreset === preset
                ? 'border-primary bg-primary-light text-primary-dark shadow-sm'
                : 'border-gray-200 bg-white text-gray-500 hover:border-gray-300 hover:bg-gray-50 hover:text-gray-700'
            "
            @click="applyDatePreset(preset)"
          >
            <svg
              xmlns="http://www.w3.org/2000/svg"
              width="13"
              height="13"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <rect width="18" height="18" x="3" y="4" rx="2" ry="2" />
              <line x1="16" x2="16" y1="2" y2="6" />
              <line x1="8" x2="8" y1="2" y2="6" />
              <line x1="3" x2="21" y1="10" y2="10" />
            </svg>
            {{ preset === 'today' ? 'Hari Ini' : preset === 'week' ? '7 Hari' : '30 Hari' }}
          </button>

          <!-- Custom date pickers -->
          <div class="flex items-center gap-1.5">
            <input
              v-model="dateFrom"
              type="date"
              class="w-[135px] rounded-lg border border-gray-200 bg-gray-50 py-2 pl-2.5 pr-2 text-[12px] text-gray-700 transition-all hover:border-gray-300 focus:border-primary-400 focus:bg-white focus:outline-none focus:ring-2 focus:ring-primary-light"
              title="Dari tanggal"
            />
            <span class="text-xs text-gray-300">—</span>
            <input
              v-model="dateTo"
              type="date"
              class="w-[135px] rounded-lg border border-gray-200 bg-gray-50 py-2 pl-2.5 pr-2 text-[12px] text-gray-700 transition-all hover:border-gray-300 focus:border-primary-400 focus:bg-white focus:outline-none focus:ring-2 focus:ring-primary-light"
              title="Ke tanggal"
            />
          </div>

          <!-- Clear filters -->
          <button
            v-if="activeDatePreset || searchQuery || dateFrom || dateTo"
            class="inline-flex items-center gap-1.5 rounded-lg border border-red-200 px-3 py-2 text-[12px] font-semibold text-red-500 transition-all hover:border-red-300 hover:bg-red-50 active:scale-95"
            @click="
              searchQuery = '';
              dateFrom = '';
              dateTo = '';
              activeDatePreset = null
            "
          >
            <svg
              xmlns="http://www.w3.org/2000/svg"
              width="13"
              height="13"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <path d="M18 6 6 18" />
              <path d="m6 6 12 12" />
            </svg>
            Reset
          </button>
        </div>
      </div>
    </div>

    <!-- ======== LOADING ======== -->
    <div v-if="pos.isLoadingTransactions" class="mt-8 flex flex-col items-center gap-4 py-24">
      <div
        class="h-10 w-10 animate-spin rounded-full border-[3px] border-gray-200 border-t-primary"
      ></div>
      <span class="text-sm text-gray-400">Loading orders...</span>
    </div>

    <!-- ======== ORDER CARDS ======== -->
    <div
      v-else-if="filteredOrders.length > 0"
      class="mt-6 grid gap-4 sm:grid-cols-2 xl:grid-cols-3"
    >
      <article
        v-for="order in filteredOrders"
        :key="order.id"
        class="group relative flex h-fit flex-col overflow-hidden rounded-2xl border border-gray-200 bg-white shadow-sm transition-all duration-200 hover:-translate-y-0.5 hover:shadow-md"
        :class="[getStatusStyle(order.status).card, 'border-l-4']"
      >
        <!-- Card Header: Status + Time -->
        <div class="flex items-center justify-between px-4 pt-3">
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
        <div class="flex flex-col gap-2 px-4 py-3">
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
          <div class="flex items-center gap-2">
            <!-- Customer avatar + name -->
            <div class="flex min-w-0 flex-1 items-center gap-2">
              <div
                class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-primary-300 to-primary text-xs font-bold text-white"
              >
                {{ order.customer_name?.charAt(0)?.toUpperCase() || '?' }}
              </div>
              <span class="truncate text-sm font-semibold text-gray-900">
                {{ order.customer_name }}
              </span>
            </div>

            <!-- Table badge -->
            <span
              class="inline-flex shrink-0 items-center gap-1 rounded-lg bg-gray-100 px-2.5 py-1 text-[11px] font-semibold text-gray-600"
            >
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
              >
                <path d="M4 10h12" />
                <path d="M4 14h9" />
                <path d="M19 6a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h1" />
              </svg>
              {{ order.table_number }}
            </span>
          </div>

          <!-- Footer: Payment + Items toggle -->
          <div class="flex items-center justify-between pt-0.5">
            <span
              class="inline-flex rounded-md px-2 py-0.5 text-[10px] font-bold uppercase tracking-wider"
              :class="paymentStyles[order.payment_method] || 'bg-gray-100 text-gray-400'"
            >
              {{ order.payment_method || 'Pending' }}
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
                <polyline points="6 9 12 15 18 9" />
              </svg>
            </button>
          </div>

          <!-- Expandable Items List -->
          <div v-if="expandedId === order.id" class="space-y-2 rounded-xl bg-gray-50 p-3">
            <div
              v-for="item in order.items"
              :key="item.id"
              class="flex items-center justify-between text-sm"
            >
              <span class="flex items-center gap-2 text-gray-800">
                <span
                  class="flex h-5 w-5 items-center justify-center rounded bg-gray-200 text-[10px] font-bold text-gray-600"
                >
                  {{ item.quantity }}
                </span>
                <span class="font-semibold">{{ item.name }}</span>
              </span>
              <span class="font-semibold text-gray-700">
                {{ formatRupiah(item.price * item.quantity) }}
              </span>
            </div>
          </div>
        </div>

        <!-- Complete button (waiting orders only) -->
        <div v-if="order.status === 'waiting'" class="border-t border-gray-100 px-4 py-2">
          <button
            class="flex w-full items-center justify-center gap-2 rounded-xl bg-success py-2.5 text-xs font-bold text-white transition-all hover:bg-success-dark active:scale-[0.98] disabled:opacity-50"
            :class="
              order.payment_method
                ? 'bg-success'
                : 'bg-secondary text-primary-800 hover:bg-secondary-dark'
            "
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
              <circle
                class="opacity-25"
                cx="12"
                cy="12"
                r="10"
                stroke="currentColor"
                stroke-width="4"
              ></circle>
              <path
                class="opacity-75"
                fill="currentColor"
                d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"
              ></path>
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
              <polyline points="20 6 9 17 4 12" />
            </svg>
            {{
              updatingId === order.id
                ? 'Updating...'
                : order.payment_method
                  ? 'Mark Complete'
                  : 'Pilih Pembayaran'
            }}
          </button>
        </div>

        <!-- Footer: Date + Print (completed only) -->
        <div class="mt-auto flex items-center justify-between px-4 pb-2">
          <span class="text-[10px] text-gray-350">{{ formatDate(order.timestamp) }}</span>
          <button
            v-if="order.status === 'completed' && order.payment_method"
            class="inline-flex items-center gap-1 rounded-lg bg-gray-100 px-2.5 py-1 text-[10px] font-semibold text-gray-500 transition-all hover:bg-gray-200 hover:text-gray-700 active:scale-95"
            @click.stop="printReceipt(order)"
          >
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
            >
              <polyline points="6 9 6 2 18 2 18 9" />
              <path
                d="M6 18H4a2 2 0 0 1-2-2v-5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2h-2"
              />
              <rect width="12" height="8" x="6" y="14" />
            </svg>
            Cetak Nota
          </button>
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
          <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" />
          <polyline points="14 2 14 8 20 8" />
          <line x1="12" y1="18" x2="12" y2="12" />
          <line x1="9" y1="15" x2="15" y2="15" />
        </svg>
      </div>
      <div class="text-center">
        <p class="text-base font-semibold text-gray-700">
          {{ statusFilter === 'all' ? 'No orders yet' : `No ${statusFilter} orders` }}
        </p>
        <p class="mt-1 text-sm text-gray-400">
          {{
            statusFilter === 'all'
              ? 'Orders created from the Cashier will appear here.'
              : 'Try switching to a different filter.'
          }}
        </p>
      </div>
    </div>
  </div>
  <!-- ============ PAYMENT METHOD MODAL ============ -->
  <Teleport to="body">
    <div
      v-if="showPaymentModal && pendingOrder"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
      @click.self="showPaymentModal = false"
    >
      <div class="w-full max-w-sm rounded-2xl bg-white p-6 shadow-xl">
        <!-- Header -->
        <div class="text-center">
          <h3 class="text-lg font-bold text-gray-900">Selesaikan Pesanan</h3>
          <div class="mt-1 flex items-center justify-center gap-2 text-sm">
            <span class="text-gray-500">Meja</span>
            <span
              class="rounded-md bg-primary-light px-2 py-0.5 text-xs font-bold text-primary-dark"
            >
              {{ pendingOrder.table_number }}
            </span>
            <span class="text-gray-400">·</span>
            <span class="text-gray-500">{{ pendingOrder.customer_name }}</span>
          </div>
        </div>

        <!-- Total -->
        <div class="mt-4 rounded-xl bg-primary-light p-4 text-center">
          <p class="text-xs text-gray-500">Total Pembayaran</p>
          <p class="mt-1 text-2xl font-extrabold text-primary">
            {{ formatRupiah(pendingOrder.total) }}
          </p>
        </div>

        <!-- Ordered Items -->
        <div class="mt-4">
          <div class="mb-2 flex items-center gap-2">
            <svg
              xmlns="http://www.w3.org/2000/svg"
              width="14"
              height="14"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="text-gray-400"
            >
              <circle cx="8" cy="21" r="1" />
              <circle cx="19" cy="21" r="1" />
              <path
                d="M2.05 2.05h2l2.66 12.42a2 2 0 0 0 2 1.58h9.78a2 2 0 0 0 1.95-1.57l1.65-7.43H5.12"
              />
            </svg>
            <span class="text-[11px] font-semibold uppercase tracking-wider text-gray-400"
              >Pesanan</span
            >
          </div>
          <div
            class="divide-y divide-gray-100 rounded-xl border border-gray-100 bg-gray-50/60 px-3"
          >
            <div
              v-for="item in pendingOrder.items"
              :key="item.id"
              class="flex items-center gap-3 py-2.5"
            >
              <span
                class="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg bg-primary-light text-[11px] font-bold text-primary-dark"
              >
                {{ item.quantity }}
              </span>
              <span class="flex-1 truncate text-[13px] font-medium text-gray-800">
                {{ item.name }}
              </span>
              <span class="text-[13px] font-semibold text-gray-600 tabular-nums">
                {{ formatRupiah(item.price * item.quantity) }}
              </span>
            </div>
          </div>
        </div>

        <!-- Payment Method -->
        <div class="mt-5">
          <label class="mb-2.5 block text-xs font-semibold text-gray-600">Metode Pembayaran</label>
          <div class="grid grid-cols-2 gap-3">
            <button
              class="flex flex-col items-center gap-2 rounded-xl border-2 p-4 transition-all"
              :class="
                selectedPayment === 'cash'
                  ? 'border-primary bg-primary-light shadow-sm'
                  : 'border-gray-200 hover:border-gray-300 hover:bg-gray-50'
              "
              @click="selectedPayment = 'cash'"
            >
              <svg
                xmlns="http://www.w3.org/2000/svg"
                width="28"
                height="28"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
                class="text-gray-700"
              >
                <rect width="20" height="12" x="2" y="6" rx="2" />
                <circle cx="12" cy="12" r="2" />
                <path d="M6 12h.01M18 12h.01" />
              </svg>
              <span class="text-sm font-bold text-gray-800">Cash</span>
            </button>
            <button
              class="flex flex-col items-center gap-2 rounded-xl border-2 p-4 transition-all"
              :class="
                selectedPayment === 'qris'
                  ? 'border-primary bg-primary-light shadow-sm'
                  : 'border-gray-200 hover:border-gray-300 hover:bg-gray-50'
              "
              @click="selectedPayment = 'qris'"
            >
              <svg
                xmlns="http://www.w3.org/2000/svg"
                width="28"
                height="28"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
                class="text-gray-700"
              >
                <rect width="20" height="20" x="2" y="2" rx="5" ry="5" />
                <path d="M2 12h20" />
                <path d="M12 2v20" />
              </svg>
              <span class="text-sm font-bold text-gray-800">QRIS</span>
            </button>
          </div>
        </div>

        <!-- Cash Input (only for cash payments) -->
        <div v-if="selectedPayment === 'cash'" class="mt-4">
          <label class="mb-1.5 block text-xs font-semibold text-gray-600">
            Jumlah Uang Tunai
            <span class="font-normal text-gray-400">(dari pelanggan)</span>
          </label>
          <div class="relative">
            <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3.5">
              <span class="text-sm font-medium text-gray-400">Rp</span>
            </div>
            <input
              v-model="cashAmountDisplay"
              type="text"
              inputmode="numeric"
              placeholder="0"
              class="w-full rounded-xl border border-gray-200 bg-gray-50 py-2.5 pl-9 pr-4 text-sm font-semibold text-gray-900 placeholder-gray-300 transition-colors focus:border-primary-400 focus:bg-white focus:outline-none focus:ring-2 focus:ring-primary-light"
            />
          </div>
          <!-- Change display -->
          <div
            v-if="cashAmount !== null && cashAmount > 0"
            class="mt-2.5 flex items-center justify-between rounded-xl px-3.5 py-2.5 text-sm"
            :class="
              cashAmount >= pendingOrder.total
                ? 'bg-success-light text-success-dark'
                : 'bg-red-50 text-red-600'
            "
          >
            <span class="font-semibold">
              {{ cashAmount >= pendingOrder.total ? 'Kembalian' : 'Kurang' }}
            </span>
            <span class="font-bold tabular-nums">
              {{
                formatRupiah(
                  cashAmount >= pendingOrder.total
                    ? cashAmount - pendingOrder.total
                    : pendingOrder.total - cashAmount,
                )
              }}
            </span>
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
            class="flex-1 rounded-xl py-2.5 text-sm font-bold text-white transition-all active:scale-[0.98] disabled:cursor-not-allowed disabled:opacity-40"
            :class="
              selectedPayment === 'cash' && (!cashAmount || cashAmount < pendingOrder.total)
                ? 'bg-gray-300'
                : 'bg-success hover:bg-success-dark'
            "
            :disabled="
              selectedPayment === 'cash' && (!cashAmount || cashAmount < pendingOrder.total)
            "
            @click="confirmComplete(pendingOrder, selectedPayment)"
          >
            <span
              v-if="selectedPayment === 'cash' && (!cashAmount || cashAmount < pendingOrder.total)"
            >
              {{
                !cashAmount
                  ? 'Masukkan Uang Tunai'
                  : 'Uang Kurang ' + formatRupiah(pendingOrder.total - cashAmount)
              }}
            </span>
            <span v-else>Selesaikan Pesanan</span>
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
