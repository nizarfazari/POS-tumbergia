<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { usePosStore } from '../stores/pos'

const pos = usePosStore()

const hasOpeningCash = computed(() => pos.todayCashRecord !== null)

const hasTransactions = computed(() => pos.todayTransactions.length > 0)

function formatRupiah(amount: number): string {
  return 'Rp ' + amount.toLocaleString('id-ID')
}

onMounted(() => {
  pos.loadDashboardStats()
  pos.loadCashRecords()
  pos.loadTransactions()
})
</script>

<template>
  <div>
    <!-- Stats Row -->
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <div class="rounded-2xl border border-gray-100 bg-surface p-5 shadow-sm">
        <p class="text-sm font-medium text-gray-500">Today&apos;s Revenue</p>
        <div class="mt-2 flex items-baseline gap-2">
          <span class="text-2xl font-bold text-gray-900">{{ formatRupiah(pos.todayRevenue) }}</span>
        </div>
      </div>
      <div class="rounded-2xl border border-gray-100 bg-surface p-5 shadow-sm">
        <p class="text-sm font-medium text-gray-500">Cash Transactions</p>
        <div class="mt-2 flex items-baseline gap-2">
          <span class="text-2xl font-bold text-gray-900">{{ pos.todayCashCount }}</span>
          <span class="text-sm font-medium text-gray-500">{{ formatRupiah(pos.todayCashRevenue) }}</span>
        </div>
      </div>
      <div class="rounded-2xl border border-gray-100 bg-surface p-5 shadow-sm">
        <p class="text-sm font-medium text-gray-500">QRIS Transactions</p>
        <div class="mt-2 flex items-baseline gap-2">
          <span class="text-2xl font-bold text-gray-900">{{ pos.todayQrisCount }}</span>
          <span class="text-sm font-medium text-gray-500">{{ formatRupiah(pos.todayQrisRevenue) }}</span>
        </div>
      </div>
      <div class="rounded-2xl border border-gray-100 bg-surface p-5 shadow-sm">
        <p class="text-sm font-medium text-gray-500">Total Orders</p>
        <div class="mt-2 flex items-baseline gap-2">
          <span class="text-2xl font-bold text-gray-900">{{ pos.todayTransactions.length }}</span>
        </div>
      </div>
    </div>

    <!-- Today's Sales Summary -->
    <div class="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-2">
      <div class="rounded-2xl border border-gray-100 bg-surface p-6 shadow-sm">
        <h2 class="text-lg font-semibold text-gray-900">Today&apos;s Sales</h2>
        <p class="text-sm text-gray-500">{{ pos.today }}</p>

        <div v-if="pos.todaySalesByItem.length === 0" class="mt-4 py-6 text-center text-sm text-gray-500">
          No sales recorded today. Go to the Cashier page to make a transaction.
        </div>
        <div v-else class="mt-4 space-y-3">
          <div
            v-for="item in pos.todaySalesByItem"
            :key="item.name"
            class="flex items-center justify-between rounded-xl border border-gray-100 p-3"
          >
            <div class="flex items-center gap-3">
              <div class="flex h-8 w-8 items-center justify-center rounded-full bg-primary-light text-xs font-bold text-primary">
                {{ item.quantity }}
              </div>
              <div>
                <p class="text-sm font-medium text-gray-900">{{ item.name }}</p>
                <p class="text-xs text-gray-500">{{ formatRupiah(item.revenue) }} revenue</p>
              </div>
            </div>
            <span class="text-sm font-medium text-gray-900">{{ item.quantity }} portions sold</span>
          </div>
        </div>

        <div class="mt-4 border-t border-gray-100 pt-4">
          <div class="flex items-center justify-between text-sm">
            <span class="font-medium text-gray-900">Today&apos;s Revenue</span>
            <span class="text-lg font-bold text-primary">{{ formatRupiah(pos.todayRevenue) }}</span>
          </div>
        </div>
      </div>

      <!-- Cash Status -->
      <div class="rounded-2xl border border-gray-100 bg-surface p-6 shadow-sm">
        <h2 class="text-lg font-semibold text-gray-900">Cash Status</h2>
        <p class="text-sm text-gray-500">Daily cash management</p>

        <div v-if="!hasOpeningCash" class="mt-4 py-6 text-center text-sm text-gray-500">
          No opening cash recorded for today.
          <br />
          <RouterLink to="/accounting" class="mt-2 inline-block text-sm font-medium text-primary underline">
            Go to Accounting to set Opening Cash
          </RouterLink>
        </div>
        <div v-else class="mt-4 space-y-3">
          <div class="flex items-center justify-between rounded-xl border border-gray-100 p-3">
            <span class="text-sm text-gray-500">Opening Cash</span>
            <span class="text-sm font-bold text-gray-900">{{ formatRupiah(pos.todayCashRecord!.opening_cash) }}</span>
          </div>
          <div class="flex items-center justify-between rounded-xl border border-gray-100 p-3">
            <span class="text-sm text-gray-500">Cash Revenue</span>
            <span class="text-sm font-bold text-success">{{ formatRupiah(pos.todayCashRevenue) }}</span>
          </div>
          <div class="flex items-center justify-between rounded-xl border border-gray-100 p-3">
            <span class="text-sm text-gray-500">QRIS Revenue</span>
            <span class="text-sm font-bold text-info">{{ formatRupiah(pos.todayQrisRevenue) }}</span>
          </div>
          <div class="flex items-center justify-between rounded-xl border border-gray-100 p-3">
            <span class="text-sm font-medium text-gray-900">Expected Closing Cash</span>
            <span class="text-sm font-bold text-primary">{{ formatRupiah(pos.expectedClosingCash) }}</span>
          </div>
          <div v-if="pos.cashDifference !== null" class="flex items-center justify-between rounded-xl border border-gray-100 p-3" :class="pos.cashDifference >= 0 ? 'bg-success-light' : 'bg-red-50'">
            <span class="text-sm font-medium text-gray-900">Cash Difference</span>
            <span class="text-sm font-bold" :class="pos.cashDifference >= 0 ? 'text-success-dark' : 'text-red-700'">
              {{ pos.cashDifference >= 0 ? '+' : '' }}{{ formatRupiah(pos.cashDifference) }}
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- Recent Transactions -->
    <div class="mt-6 rounded-2xl border border-gray-100 bg-surface p-6 shadow-sm">
      <div class="flex items-center justify-between">
        <h2 class="text-lg font-semibold text-gray-900">Recent Transactions</h2>
        <RouterLink to="/orders" class="text-sm font-medium text-primary hover:underline">View All</RouterLink>
      </div>
      <div class="mt-4 space-y-3">
        <div v-if="!hasTransactions" class="py-6 text-center text-sm text-gray-500">
          No transactions today.
        </div>
        <div
          v-for="txn in pos.todayTransactions.slice().reverse().slice(0, 5)"
          :key="txn.transaction_id"
          class="flex items-center justify-between rounded-xl border border-gray-100 p-3"
        >
          <div class="flex items-center gap-3">
            <div class="flex h-8 w-8 items-center justify-center rounded-full bg-primary-light text-primary">
              <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M6 2 3 6v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V6l-3-4Z"/><path d="M3 6h18"/><path d="M16 10a4 4 0 0 1-8 0"/>
              </svg>
            </div>
            <div>
              <p class="text-sm font-medium text-gray-900">{{ txn.transaction_id }}</p>
              <p class="text-xs text-gray-500">{{ txn.items.length }} items &middot; {{ txn.payment_method.toUpperCase() }}</p>
            </div>
          </div>
          <span class="text-sm font-medium text-gray-900">{{ formatRupiah(txn.total) }}</span>
        </div>
      </div>
    </div>
  </div>
</template>
