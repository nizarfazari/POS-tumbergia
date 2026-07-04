<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { usePosStore } from '../stores/pos'
import { categoryApi } from '../api/menu'
import type { BestSellerItem, PaymentBreakdown, Category } from '../types/api'

const pos = usePosStore()

type FilterPeriod = 'today' | 'week' | 'month'
const period = ref<FilterPeriod>('today')

const categories = ref<Category[]>([])
const selectedCategory = ref<number>(0)

const bestSellers = ref<BestSellerItem[]>([])
const paymentBreakdown = ref<PaymentBreakdown | null>(null)

// Group best sellers by category for the per-category view
interface CategoryGroup {
  name: string
  items: BestSellerItem[]
  totalQuantity: number
}

const groupedBestSellers = computed<CategoryGroup[]>(() => {
  const groups = new Map<string, BestSellerItem[]>()
  for (const item of bestSellers.value) {
    const cat = item.category_name || 'Uncategorized'
    if (!groups.has(cat)) groups.set(cat, [])
    groups.get(cat)!.push(item)
  }
  return Array.from(groups.entries())
    .map(([name, items]) => ({
      name,
      items: items.sort((a, b) => b.quantity - a.quantity),
      totalQuantity: items.reduce((s, i) => s + i.quantity, 0),
    }))
    .sort((a, b) => b.totalQuantity - a.totalQuantity)
})

const topFive = computed(() => bestSellers.value.slice(0, 5))

const totalRevenue = computed(() =>
  bestSellers.value.reduce((sum, item) => sum + item.revenue, 0)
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

async function loadData() {
  bestSellers.value = await pos.loadBestSellers(period.value, selectedCategory.value || undefined)
  paymentBreakdown.value = await pos.loadPaymentBreakdown(period.value)
}

onMounted(async () => {
  categories.value = await pos.loadCategories()
  loadData()
})

watch([period, selectedCategory], () => {
  loadData()
})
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
          :class="period === key ? 'bg-primary text-white' : 'text-gray-600 hover:bg-gray-50'"
          @click="period = key as FilterPeriod"
        >
          {{ label }}
        </button>
      </div>
    </div>

    <!-- Summary Cards -->
    <div class="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-3">
      <div class="rounded-2xl border border-gray-100 bg-surface p-5 shadow-sm">
        <p class="text-sm font-medium text-gray-500">Total Revenue</p>
        <p class="mt-2 text-2xl font-bold text-gray-900">{{ formatRupiah(totalRevenue) }}</p>
      </div>
      <div class="rounded-2xl border border-gray-100 bg-surface p-5 shadow-sm">
        <p class="text-sm font-medium text-gray-500">Total Items Sold</p>
        <p class="mt-2 text-2xl font-bold text-gray-900">{{ totalItemsSold }} portions</p>
      </div>
      <div class="rounded-2xl border border-gray-100 bg-surface p-5 shadow-sm">
        <p class="text-sm font-medium text-gray-500">Total Transactions</p>
        <p class="mt-2 text-2xl font-bold text-gray-900">{{ bestSellers.length > 0 ? '—' : '0' }}</p>
      </div>
    </div>

    <!-- Category Filter -->
    <div class="mt-6 flex flex-wrap items-center gap-2">
      <span class="text-xs font-medium text-gray-400">Kategori:</span>
      <button
        class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-medium transition-all"
        :class="
          selectedCategory === 0
            ? 'border-primary bg-primary text-white shadow-sm'
            : 'border-gray-200 bg-white text-gray-600 hover:border-gray-300 hover:text-gray-900'
        "
        @click="selectedCategory = 0"
      >
        Semua
      </button>
      <button
        v-for="cat in categories"
        :key="cat.id"
        class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-medium transition-all"
        :class="
          selectedCategory === cat.id
            ? 'border-primary bg-primary text-white shadow-sm'
            : 'border-gray-200 bg-white text-gray-600 hover:border-gray-300 hover:text-gray-900'
        "
        @click="selectedCategory = cat.id"
      >
        {{ cat.name }}
      </button>
    </div>

    <!-- Best Selling Products -->
    <div class="mt-6 rounded-2xl border border-gray-100 bg-surface p-6 shadow-sm">
      <h2 class="text-lg font-semibold text-gray-900">
        Best-Selling Products
        <span class="ml-2 text-sm font-normal text-gray-500">({{ periodLabels[period] }})</span>
        <span v-if="selectedCategory > 0" class="ml-1.5 text-sm font-normal text-primary">
          · {{ categories.find(c => c.id === selectedCategory)?.name }}
        </span>
      </h2>

      <!-- Empty state -->
      <div v-if="bestSellers.length === 0" class="mt-4 py-6 text-center text-sm text-gray-500">
        No sales data for this period.
      </div>

      <!-- Per-category grouped view (when "Semua" is selected) -->
      <template v-else-if="selectedCategory === 0">
        <div
          v-for="group in groupedBestSellers"
          :key="group.name"
          class="mt-6 first:mt-4"
        >
          <!-- Category header -->
          <div class="mb-3 flex items-center gap-2">
            <div class="h-4 w-1 rounded-full bg-primary"></div>
            <h3 class="text-sm font-bold uppercase tracking-wider text-gray-700">{{ group.name }}</h3>
            <span class="text-xs text-gray-400">({{ group.totalQuantity }} terjual)</span>
          </div>

          <div class="space-y-3">
            <div
              v-for="(item, index) in group.items.slice(0, 3)"
              :key="item.name"
              class="rounded-xl border border-gray-100 bg-white px-4 py-3 transition-all hover:border-gray-200 hover:shadow-sm"
            >
              <div class="flex items-center justify-between">
                <div class="flex items-center gap-3">
                  <span
                    class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-xs font-bold text-white"
                    :class="index === 0 ? 'bg-primary' : index === 1 ? 'bg-primary-400' : 'bg-primary-300'"
                  >
                    {{ index + 1 }}
                  </span>
                  <span class="text-sm font-semibold text-gray-900">{{ item.name }}</span>
                </div>
                <div class="text-right">
                  <span class="text-sm font-bold text-gray-900">{{ item.quantity }} sold</span>
                  <span class="ml-1.5 text-xs text-gray-500">({{ item.percentage }}%)</span>
                </div>
              </div>
              <!-- Visual bar -->
              <div class="mt-2 flex items-center gap-3">
                <div class="h-2 flex-1 overflow-hidden rounded-full bg-gray-100">
                  <div
                    class="h-full rounded-full transition-all"
                    :class="index === 0 ? 'bg-primary' : index === 1 ? 'bg-primary-400' : 'bg-primary-300'"
                    :style="{
                      width:
                        (group.items[0]?.quantity > 0
                          ? (item.quantity / group.items[0].quantity) * 100
                          : 0) + '%',
                    }"
                  />
                </div>
                <span class="w-20 text-right text-xs text-gray-500">{{ formatRupiah(item.revenue) }}</span>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- Flat ranked view (when a specific category is selected) -->
      <template v-else>
        <div class="mt-6 space-y-5">
          <div
            v-for="(item, index) in topFive"
            :key="item.name"
            class="space-y-2"
          >
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-3">
                <span class="flex h-6 w-6 items-center justify-center rounded-full bg-primary text-xs font-bold text-white">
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
                  class="h-full rounded-full bg-primary transition-all"
                  :style="{ width: (maxQuantity > 0 ? (item.quantity / maxQuantity) * 100 : 0) + '%' }"
                />
              </div>
              <span class="w-24 text-right text-xs text-gray-500">{{ formatRupiah(item.revenue) }}</span>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- Payment Method Breakdown -->
    <div v-if="paymentBreakdown" class="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-2">
      <div class="rounded-2xl border border-gray-100 bg-surface p-6 shadow-sm">
        <h2 class="text-lg font-semibold text-gray-900">Payment Method Breakdown</h2>
        <div class="mt-4 space-y-3">
          <div class="flex items-center justify-between rounded-xl border border-gray-100 p-3">
            <div class="flex items-center gap-3">
              <div class="flex h-8 w-8 items-center justify-center rounded-full bg-success-light text-success">
                <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <rect width="20" height="12" x="2" y="6" rx="2"/><circle cx="12" cy="12" r="2"/><path d="M6 12h.01M18 12h.01"/>
                </svg>
              </div>
              <span class="text-sm font-medium text-gray-900">Cash</span>
            </div>
            <div class="text-right">
              <p class="text-sm font-bold text-gray-900">
                {{ formatRupiah(paymentBreakdown.cash.revenue) }}
              </p>
              <p class="text-xs text-gray-500">
                {{ paymentBreakdown.cash.transactions }} transactions
              </p>
            </div>
          </div>
          <div class="flex items-center justify-between rounded-xl border border-gray-100 p-3">
            <div class="flex items-center gap-3">
              <div class="flex h-8 w-8 items-center justify-center rounded-full bg-info-light text-info">
                <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <rect width="20" height="20" x="2" y="2" rx="5" ry="5"/><path d="M2 12h20"/><path d="M12 2v20"/>
                </svg>
              </div>
              <span class="text-sm font-medium text-gray-900">QRIS</span>
            </div>
            <div class="text-right">
              <p class="text-sm font-bold text-gray-900">
                {{ formatRupiah(paymentBreakdown.qris.revenue) }}
              </p>
              <p class="text-xs text-gray-500">
                {{ paymentBreakdown.qris.transactions }} transactions
              </p>
            </div>
          </div>
        </div>
      </div>

      <!-- All Products Table -->
      <div class="rounded-2xl border border-gray-100 bg-surface p-6 shadow-sm">
        <h2 class="text-lg font-semibold text-gray-900">All Products Performance</h2>
        <div class="mt-4 overflow-hidden rounded-lg border border-gray-100">
          <table class="min-w-full divide-y divide-gray-100">
            <thead class="bg-gray-50">
              <tr>
                <th class="px-4 py-2 text-left text-xs font-medium uppercase text-gray-500">Product</th>
                <th class="px-4 py-2 text-left text-xs font-medium uppercase text-gray-500">Category</th>
                <th class="px-4 py-2 text-right text-xs font-medium uppercase text-gray-500">Sold</th>
                <th class="px-4 py-2 text-right text-xs font-medium uppercase text-gray-500">%</th>
                <th class="px-4 py-2 text-right text-xs font-medium uppercase text-gray-500">Revenue</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100 bg-white">
              <tr v-for="item in bestSellers" :key="item.name">
                <td class="px-4 py-2 text-sm font-medium text-gray-900">{{ item.name }}</td>
                <td class="px-4 py-2 text-sm text-gray-500">{{ item.category_name }}</td>
                <td class="px-4 py-2 text-right text-sm text-gray-700">{{ item.quantity }}</td>
                <td class="px-4 py-2 text-right text-sm text-gray-700">{{ item.percentage }}%</td>
                <td class="px-4 py-2 text-right text-sm font-medium text-gray-900">{{ formatRupiah(item.revenue) }}</td>
              </tr>
              <tr v-if="bestSellers.length === 0">
                <td colspan="5" class="px-4 py-4 text-center text-sm text-gray-500">No data available.</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>
</template>
