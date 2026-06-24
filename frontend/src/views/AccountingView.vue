<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { usePosStore } from '../stores/pos'

const pos = usePosStore()

const openingCashInput = ref('')
const actualCashInput = ref('')
const showOpeningModal = ref(false)
const showClosingModal = ref(false)

const hasOpeningCash = computed(() => pos.todayCashRecord !== null)

const cashDifference = computed(() => {
  if (pos.todayCashRecord?.actual_cash === null || pos.todayCashRecord?.actual_cash === undefined) return null
  return (pos.todayCashRecord?.actual_cash ?? 0) - pos.expectedClosingCash
})

function formatRupiah(amount: number): string {
  return 'Rp ' + amount.toLocaleString('id-ID')
}

async function saveOpeningCash() {
  const amount = parseInt(openingCashInput.value.replace(/\D/g, ''))
  if (!isNaN(amount) && amount >= 0) {
    await pos.setOpeningCash(amount)
    showOpeningModal.value = false
    openingCashInput.value = ''
  }
}

async function saveClosingCash() {
  const amount = parseInt(actualCashInput.value.replace(/\D/g, ''))
  if (!isNaN(amount) && amount >= 0) {
    await pos.setActualCash(amount)
    showClosingModal.value = false
    actualCashInput.value = ''
  }
}

onMounted(() => {
  pos.loadCashRecords()
  pos.loadTransactions()
})
</script>

<template>
  <div>
    <!-- Cash Management Section -->
    <div class="mb-6 rounded-xl border border-gray-200 bg-white p-6 shadow-sm">
      <div class="flex items-center justify-between">
        <h2 class="text-lg font-semibold text-gray-900">Daily Cash Management</h2>
        <div class="flex gap-2">
          <button
            v-if="!hasOpeningCash"
            class="rounded-lg bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-800"
            @click="showOpeningModal = true"
          >
            + Set Opening Cash
          </button>
          <button
            v-if="hasOpeningCash"
            class="rounded-lg bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-800"
            @click="showClosingModal = true"
          >
            + Set Closing Cash
          </button>
        </div>
      </div>

      <div class="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
          <p class="text-sm font-medium text-gray-500">Opening Cash</p>
          <p class="mt-2 text-2xl font-bold text-gray-900">
            {{ hasOpeningCash ? formatRupiah(pos.todayCashRecord!.opening_cash) : '-' }}
          </p>
        </div>
        <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
          <p class="text-sm font-medium text-gray-500">Today&apos;s Cash Sales</p>
          <p class="mt-2 text-2xl font-bold text-green-600">{{ formatRupiah(pos.todayCashRevenue) }}</p>
        </div>
        <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
          <p class="text-sm font-medium text-gray-500">Expected Closing Cash</p>
          <p class="mt-2 text-2xl font-bold text-slate-900">{{ formatRupiah(pos.expectedClosingCash) }}</p>
        </div>
        <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
          <p class="text-sm font-medium text-gray-500">Actual Cash Counted</p>
          <p class="mt-2 text-2xl font-bold" :class="cashDifference !== null ? (cashDifference === 0 ? 'text-gray-900' : cashDifference! > 0 ? 'text-green-600' : 'text-red-600') : 'text-gray-900'">
            {{ pos.todayCashRecord?.actual_cash !== null && pos.todayCashRecord?.actual_cash !== undefined ? formatRupiah(pos.todayCashRecord!.actual_cash!) : '-' }}
          </p>
        </div>
      </div>

      <div v-if="cashDifference !== null" class="mt-4 rounded-lg border p-4" :class="cashDifference > 0 ? 'border-green-200 bg-green-50' : cashDifference < 0 ? 'border-red-200 bg-red-50' : 'border-gray-200 bg-gray-50'">
        <div class="flex items-center justify-between">
          <span class="text-sm font-medium" :class="cashDifference > 0 ? 'text-green-800' : cashDifference < 0 ? 'text-red-800' : 'text-gray-800'">
            {{ cashDifference > 0 ? 'Cash Overage' : cashDifference < 0 ? 'Cash Shortage' : 'Cash Balanced' }}
          </span>
          <span class="text-lg font-bold" :class="cashDifference > 0 ? 'text-green-700' : cashDifference < 0 ? 'text-red-700' : 'text-gray-700'">
            {{ cashDifference >= 0 ? '+' : '' }}{{ formatRupiah(cashDifference) }}
          </span>
        </div>
      </div>
    </div>

    <!-- Payment Summary -->
    <div class="mb-6 rounded-xl border border-gray-200 bg-white p-6 shadow-sm">
      <h2 class="text-lg font-semibold text-gray-900">Payment Method Summary</h2>
      <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div class="flex items-center justify-between rounded-lg border border-gray-100 p-4">
          <div class="flex items-center gap-3">
            <div class="flex h-10 w-10 items-center justify-center rounded-full bg-green-100 text-green-600">
              <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <rect width="20" height="12" x="2" y="6" rx="2"/><circle cx="12" cy="12" r="2"/><path d="M6 12h.01M18 12h.01"/>
              </svg>
            </div>
            <div>
              <p class="text-sm font-medium text-gray-900">Cash</p>
              <p class="text-xs text-gray-500">{{ pos.todayCashCount }} transactions</p>
            </div>
          </div>
          <span class="text-lg font-bold text-gray-900">{{ formatRupiah(pos.todayCashRevenue) }}</span>
        </div>
        <div class="flex items-center justify-between rounded-lg border border-gray-100 p-4">
          <div class="flex items-center gap-3">
            <div class="flex h-10 w-10 items-center justify-center rounded-full bg-blue-100 text-blue-600">
              <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <rect width="20" height="20" x="2" y="2" rx="5" ry="5"/><path d="M2 12h20"/><path d="M12 2v20"/>
              </svg>
            </div>
            <div>
              <p class="text-sm font-medium text-gray-900">QRIS</p>
              <p class="text-xs text-gray-500">{{ pos.todayQrisCount }} transactions</p>
            </div>
          </div>
          <span class="text-lg font-bold text-gray-900">{{ formatRupiah(pos.todayQrisRevenue) }}</span>
        </div>
      </div>
    </div>

    <!-- Financial Summary -->
    <div class="mb-6 rounded-xl border border-gray-200 bg-white p-6 shadow-sm">
      <div class="flex items-center justify-between">
        <h2 class="text-lg font-semibold text-gray-900">Financial Summary</h2>
        <button class="rounded-lg bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-800">
          + Add Transaction
        </button>
      </div>

      <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
          <p class="text-sm font-medium text-gray-500">Today&apos;s Sales</p>
          <p class="mt-2 text-2xl font-bold text-gray-900">{{ formatRupiah(pos.todayRevenue) }}</p>
        </div>
        <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
          <p class="text-sm font-medium text-gray-500">Week&apos;s Sales</p>
          <p class="mt-2 text-2xl font-bold text-gray-900">{{ formatRupiah(pos.getWeekTransactions().reduce((s, t) => s + t.total, 0)) }}</p>
        </div>
        <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
          <p class="text-sm font-medium text-gray-500">Month&apos;s Sales</p>
          <p class="mt-2 text-2xl font-bold text-gray-900">{{ formatRupiah(pos.getMonthTransactions().reduce((s, t) => s + t.total, 0)) }}</p>
        </div>
        <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm">
          <p class="text-sm font-medium text-gray-500">Total Expenses</p>
          <p class="mt-2 text-2xl font-bold text-gray-900">-</p>
        </div>
      </div>
    </div>

    <!-- Opening Cash Modal -->
    <div v-if="showOpeningModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
      <div class="w-full max-w-sm rounded-xl bg-white p-6 shadow-xl">
        <h3 class="text-lg font-bold text-gray-900">Set Opening Cash</h3>
        <p class="mt-1 text-sm text-gray-500">Enter the starting cash for {{ pos.today }}</p>
        <div class="mt-4">
          <label class="block text-sm font-medium text-gray-700">Amount (Rp)</label>
          <input
            v-model="openingCashInput"
            type="text"
            inputmode="numeric"
            placeholder="300000"
            class="mt-1 w-full rounded-lg border border-gray-200 px-3 py-2 text-sm text-gray-900 focus:border-slate-500 focus:outline-none"
          />
        </div>
        <div class="mt-6 flex gap-3">
          <button
            class="flex-1 rounded-lg border border-gray-200 py-2.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
            @click="showOpeningModal = false"
          >
            Cancel
          </button>
          <button
            class="flex-1 rounded-lg bg-slate-900 py-2.5 text-sm font-bold text-white hover:bg-slate-800"
            @click="saveOpeningCash"
          >
            Save
          </button>
        </div>
      </div>
    </div>

    <!-- Closing Cash Modal -->
    <div v-if="showClosingModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
      <div class="w-full max-w-sm rounded-xl bg-white p-6 shadow-xl">
        <h3 class="text-lg font-bold text-gray-900">Set Closing Cash</h3>
        <p class="mt-1 text-sm text-gray-500">Enter the actual cash counted at the end of the day</p>

        <div class="mt-4 space-y-3 rounded-lg bg-gray-50 p-3">
          <div class="flex items-center justify-between text-sm">
            <span class="text-gray-500">Opening Cash</span>
            <span class="font-medium text-gray-900">{{ formatRupiah(pos.todayCashRecord?.opening_cash ?? 0) }}</span>
          </div>
          <div class="flex items-center justify-between text-sm">
            <span class="text-gray-500">Cash Sales</span>
            <span class="font-medium text-green-600">{{ formatRupiah(pos.todayCashRevenue) }}</span>
          </div>
          <div class="border-t border-gray-200 pt-2 text-sm font-bold text-gray-900">
            <div class="flex items-center justify-between">
              <span>Expected</span>
              <span>{{ formatRupiah(pos.expectedClosingCash) }}</span>
            </div>
          </div>
        </div>

        <div class="mt-4">
          <label class="block text-sm font-medium text-gray-700">Actual Cash Counted (Rp)</label>
          <input
            v-model="actualCashInput"
            type="text"
            inputmode="numeric"
            placeholder="1850000"
            class="mt-1 w-full rounded-lg border border-gray-200 px-3 py-2 text-sm text-gray-900 focus:border-slate-500 focus:outline-none"
          />
        </div>
        <div class="mt-6 flex gap-3">
          <button
            class="flex-1 rounded-lg border border-gray-200 py-2.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
            @click="showClosingModal = false"
          >
            Cancel
          </button>
          <button
            class="flex-1 rounded-lg bg-slate-900 py-2.5 text-sm font-bold text-white hover:bg-slate-800"
            @click="saveClosingCash"
          >
            Save
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
