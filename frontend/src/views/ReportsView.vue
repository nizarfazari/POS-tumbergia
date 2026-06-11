<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { usePosStore } from '../stores/pos'

const pos = usePosStore()

type FilterPeriod = 'today' | 'week' | 'month'
const period = ref<FilterPeriod>('today')

const filteredTransactions = computed(() => {
  if (period.value === 'today') return pos.todayTransactions
  if (period.value === 'week') return pos.getWeekTransactions()
  return pos.getMonthTransactions()
})

const bestSellers = computed(() => {
  return pos.getBestSellers(filteredTransactions.value)
})

const topFive = computed(() => bestSellers.value.slice(0, 5))

const totalRevenue = computed(() =>
  filteredTransactions.value.reduce((sum, t) => sum + t.total, 0)
)

const totalItemsSold = computed(() =>
  bestSellers.value.reduce((sum, item) => sum + item.quantity, 0)
)

const maxQuantity = computed(() => {
  if (topFive.value.length === 0) return 1
  return Math.max(...topFive.value.map((i) => i.quantity))
})

function formatRupiah(amount: number): string {
  return 'Rp ' + amount.toLocaleString('id-ID')
}

const periodLabels: Record<FilterPeriod, string> = {
  today: 'Today',
  week: 'This Week',
  month: 'This Month',
}
</script>

<template>
  <div>
    <!-- Filter Tabs -->
    <div class="flex items-center justify-between">
      <div class="inline-flex rounded-lg border border-gray-200 bg-white p-1 shadow-sm">
        <button
          v-for="(label, key) in periodLabels"
          :key="key"
          class="rounded-md px-4 py-2 text-sm font-medium transition-colors"
          :class="period === key ? 'bg-slate-900 text-white' : 'text-gray-600 hover:bg-gray-50'"
          @click="period = key as FilterPeriod"
        >
          {{ label }}
        </button>
      </div>
    </div>

    <!-- Summary Cards -->
    <div class="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-3">
      <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
        <p class="text-sm font-medium text-gray-500">Total Revenue</p>
        <p class="mt-2 text-2xl font-bold text-gray-900">{{ formatRupiah(totalRevenue) }}</p>
      </div>
      <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
        <p class="text-sm font-medium text-gray-500">Total Items Sold</p>
        <p class="mt-2 text-2xl font-bold text-gray-900">{{ totalItemsSold }} portions</p>
      </div>
      <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
        <p class="text-sm font-medium text-gray-500">Total Transactions</p>
        <p class="mt-2 text-2xl font-bold text-gray-900">{{ filteredTransactions.length }}</p>
      </div>
    </div>

    <!-- Best Selling Products -->
    <div class="mt-6 rounded-xl border border-gray-200 bg-white p-6 shadow-sm">
      <h2 class="text-lg font-semibold text-gray-900">
        Top {{ Math.min(5, topFive.length) }} Best-Selling Products
        <span class="ml-2 text-sm font-normal text-gray-500">({{ periodLabels[period] }})</span>
      </h2>

      <div v-if="topFive.length === 0" class="mt-4 py-6 text-center text-sm text-gray-500">
        No sales data for this period.
      </div>
      <div v-else class="mt-6 space-y-5">
        <div
          v-for="(item, index) in topFive"
          :key="item.name"
          class="space-y-2"
        >
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-3">
              <span class="flex h-6 w-6 items-center justify-center rounded-full bg-slate-900 text-xs font-bold text-white">
                {{ index + 1 }}
              </span>
              <span class="text-sm font-medium text-gray-900">{{ item.name }}</span>
            </div>
            <div class="text-right">
              <span class="text-sm font-bold text-gray-900">{{ item.quantity }} sold</span>
              <span class="ml-2 text-xs text-gray-500">({{ item.percentage }}%)</span>
            </div>
          </div>
          <!-- Visual bar -->
          <div class="flex items-center gap-3">
            <div class="h-3 flex-1 overflow-hidden rounded-full bg-gray-100">
              <div
                class="h-full rounded-full bg-slate-900 transition-all"
                :style="{ width: (maxQuantity > 0 ? (item.quantity / maxQuantity) * 100 : 0) + '%' }"
              />
            </div>
            <span class="w-24 text-right text-xs text-gray-500">{{ formatRupiah(item.revenue) }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Payment Method Breakdown -->
    <div class="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-2">
      <div class="rounded-xl border border-gray-200 bg-white p-6 shadow-sm">
        <h2 class="text-lg font-semibold text-gray-900">Payment Method Breakdown</h2>
        <div class="mt-4 space-y-3">
          <div class="flex items-center justify-between rounded-lg border border-gray-100 p-3">
            <div class="flex items-center gap-3">
              <div class="flex h-8 w-8 items-center justify-center rounded-full bg-green-100 text-green-600">
                <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <rect width="20" height="12" x="2" y="6" rx="2"/><circle cx="12" cy="12" r="2"/><path d="M6 12h.01M18 12h.01"/>
                </svg>
              </div>
              <span class="text-sm font-medium text-gray-900">Cash</span>
            </div>
            <div class="text-right">
              <p class="text-sm font-bold text-gray-900">
                {{ formatRupiah(
                  filteredTransactions
                    .filter(t => t.paymentMethod === 'cash')
                    .reduce((sum, t) => sum + t.total, 0)
                ) }}
              </p>
              <p class="text-xs text-gray-500">
                {{ filteredTransactions.filter(t => t.paymentMethod === 'cash').length }} transactions
              </p>
            </div>
          </div>
          <div class="flex items-center justify-between rounded-lg border border-gray-100 p-3">
            <div class="flex items-center gap-3">
              <div class="flex h-8 w-8 items-center justify-center rounded-full bg-blue-100 text-blue-600">
                <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <rect width="20" height="20" x="2" y="2" rx="5" ry="5"/><path d="M2 12h20"/><path d="M12 2v20"/>
                </svg>
              </div>
              <span class="text-sm font-medium text-gray-900">QRIS</span>
            </div>
            <div class="text-right">
              <p class="text-sm font-bold text-gray-900">
                {{ formatRupiah(
                  filteredTransactions
                    .filter(t => t.paymentMethod === 'qris')
                    .reduce((sum, t) => sum + t.total, 0)
                ) }}
              </p>
              <p class="text-xs text-gray-500">
                {{ filteredTransactions.filter(t => t.paymentMethod === 'qris').length }} transactions
              </p>
            </div>
          </div>
        </div>
      </div>

      <!-- All Products Table -->
      <div class="rounded-xl border border-gray-200 bg-white p-6 shadow-sm">
        <h2 class="text-lg font-semibold text-gray-900">All Products Performance</h2>
        <div class="mt-4 overflow-hidden rounded-lg border border-gray-100">
          <table class="min-w-full divide-y divide-gray-100">
            <thead class="bg-gray-50">
              <tr>
                <th class="px-4 py-2 text-left text-xs font-medium uppercase text-gray-500">Product</th>
                <th class="px-4 py-2 text-right text-xs font-medium uppercase text-gray-500">Sold</th>
                <th class="px-4 py-2 text-right text-xs font-medium uppercase text-gray-500">%</th>
                <th class="px-4 py-2 text-right text-xs font-medium uppercase text-gray-500">Revenue</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100 bg-white">
              <tr v-for="item in bestSellers" :key="item.name">
                <td class="px-4 py-2 text-sm font-medium text-gray-900">{{ item.name }}</td>
                <td class="px-4 py-2 text-right text-sm text-gray-700">{{ item.quantity }}</td>
                <td class="px-4 py-2 text-right text-sm text-gray-700">{{ item.percentage }}%</td>
                <td class="px-4 py-2 text-right text-sm font-medium text-gray-900">{{ formatRupiah(item.revenue) }}</td>
              </tr>
              <tr v-if="bestSellers.length === 0">
                <td colspan="4" class="px-4 py-4 text-center text-sm text-gray-500">No data available.</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>
</template>
