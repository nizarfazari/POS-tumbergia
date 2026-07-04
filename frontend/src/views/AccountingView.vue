<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { usePosStore } from '../stores/pos'
import type { ExpenseItem } from '../types/api'

const router = useRouter()
const pos = usePosStore()

const openingCashInput = ref('')
const actualCashInput = ref('')

// Formatted display with thousands separators for closing cash
const actualCashDisplay = computed({
  get: () => {
    if (!actualCashInput.value) return ''
    const num = parseInt(actualCashInput.value.replace(/\D/g, ''))
    return isNaN(num) ? actualCashInput.value : num.toLocaleString('id-ID')
  },
  set: (val: string) => {
    actualCashInput.value = val.replace(/\D/g, '')
  },
})

const showOpeningModal = ref(false)
const showClosingModal = ref(false)

// ---- Expense state ----
const showExpenseModal = ref(false)
const expenseDesc = ref('')
const expenseAmount = ref('')

// Report export
const reportDate = ref(new Date().toISOString().slice(0, 10))
function openReport() {
  const url = router.resolve({
    name: 'daily-report',
    query: { date: reportDate.value },
  })
  window.open(url.href, '_blank')
}

// Formatted display with thousands separators for expense amount
const expenseAmountDisplay = computed({
  get: () => {
    if (!expenseAmount.value) return ''
    const num = parseInt(expenseAmount.value.replace(/\D/g, ''))
    return isNaN(num) ? expenseAmount.value : num.toLocaleString('id-ID')
  },
  set: (val: string) => {
    expenseAmount.value = val.replace(/\D/g, '')
  },
})

const isSavingExpense = ref(false)
const expenseError = ref('')

const hasOpeningCash = computed(() => pos.todayCashRecord !== null)

const cashDifference = computed(() => {
  if (pos.todayCashRecord?.actual_cash === null || pos.todayCashRecord?.actual_cash === undefined) return null
  return (pos.todayCashRecord?.actual_cash ?? 0) - pos.expectedClosingCash
})

// Parse expenses from JSON string
const expenseList = computed<ExpenseItem[]>(() => {
  const raw = pos.todayCashRecord?.expenses
  if (!raw) return []
  try {
    const items = JSON.parse(raw)
    return Array.isArray(items) ? items : []
  } catch {
    return []
  }
})

const totalExpenses = computed(() =>
  expenseList.value.reduce((sum, e) => sum + e.amount, 0)
)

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

// ---- Expense methods ----
function openExpenseModal() {
  expenseDesc.value = ''
  expenseAmount.value = ''
  expenseError.value = ''
  showExpenseModal.value = true
}

function closeExpenseModal() {
  showExpenseModal.value = false
  expenseDesc.value = ''
  expenseAmount.value = ''
  expenseError.value = ''
}

async function saveExpense() {
  expenseError.value = ''
  if (!expenseDesc.value.trim()) {
    expenseError.value = 'Deskripsi pengeluaran harus diisi.'
    return
  }
  const amount = parseInt(expenseAmount.value.replace(/\D/g, ''))
  if (isNaN(amount) || amount <= 0) {
    expenseError.value = 'Jumlah pengeluaran harus lebih dari 0.'
    return
  }
  isSavingExpense.value = true
  try {
    await pos.addExpense(expenseDesc.value.trim(), amount)
    closeExpenseModal()
  } catch (err: any) {
    expenseError.value = err?.message || 'Gagal menyimpan pengeluaran.'
  } finally {
    isSavingExpense.value = false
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
    <div class="mb-6 rounded-2xl border border-gray-100 bg-surface p-6 shadow-sm">
      <div class="flex items-center justify-between">
        <h2 class="text-lg font-semibold text-gray-900">Daily Cash Management</h2>
        <div class="flex gap-2">
          <button
            v-if="!hasOpeningCash"
            class="rounded-xl bg-primary px-4 py-2 text-sm font-semibold text-white hover:bg-primary-dark active:scale-[0.98] transition-all"
            @click="showOpeningModal = true"
          >
            + Set Opening Cash
          </button>
          <button
            v-if="hasOpeningCash"
            class="rounded-xl bg-primary px-4 py-2 text-sm font-semibold text-white hover:bg-primary-dark active:scale-[0.98] transition-all"
            @click="showClosingModal = true"
          >
            + Set Closing Cash
          </button>
        </div>
      </div>

      <div class="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div class="rounded-2xl border border-gray-100 bg-surface p-5 shadow-sm">
          <p class="text-sm font-medium text-gray-500">Opening Cash</p>
          <p class="mt-2 text-2xl font-bold text-gray-900">
            {{ hasOpeningCash ? formatRupiah(pos.todayCashRecord!.opening_cash) : '-' }}
          </p>
        </div>
        <div class="rounded-2xl border border-gray-100 bg-surface p-5 shadow-sm">
          <p class="text-sm font-medium text-gray-500">Today&apos;s Cash Sales</p>
          <p class="mt-2 text-2xl font-bold text-success">{{ formatRupiah(pos.todayCashRevenue) }}</p>
        </div>
        <div class="rounded-2xl border border-gray-100 bg-surface p-5 shadow-sm">
          <p class="text-sm font-medium text-gray-500">Expected Closing Cash</p>
          <p class="mt-2 text-2xl font-bold text-primary">{{ formatRupiah(pos.expectedClosingCash) }}</p>
        </div>
        <div class="rounded-2xl border border-gray-100 bg-surface p-5 shadow-sm">
          <p class="text-sm font-medium text-gray-500">Actual Cash Counted</p>
          <p class="mt-2 text-2xl font-bold" :class="cashDifference !== null ? (cashDifference === 0 ? 'text-gray-900' : cashDifference! > 0 ? 'text-success' : 'text-red-600') : 'text-gray-900'">
            {{ pos.todayCashRecord?.actual_cash !== null && pos.todayCashRecord?.actual_cash !== undefined ? formatRupiah(pos.todayCashRecord!.actual_cash!) : '-' }}
          </p>
        </div>
      </div>

      <div v-if="cashDifference !== null" class="mt-4 rounded-xl border p-4" :class="cashDifference > 0 ? 'border-success-200 bg-success-light' : cashDifference < 0 ? 'border-red-200 bg-red-50' : 'border-gray-200 bg-gray-50'">
        <div class="flex items-center justify-between">
          <span class="text-sm font-medium" :class="cashDifference > 0 ? 'text-green-800' : cashDifference < 0 ? 'text-red-800' : 'text-gray-800'">
            {{ cashDifference > 0 ? 'Cash Overage' : cashDifference < 0 ? 'Cash Shortage' : 'Cash Balanced' }}
          </span>
          <span class="text-lg font-bold" :class="cashDifference > 0 ? 'text-success-dark' : cashDifference < 0 ? 'text-red-700' : 'text-gray-700'">
            {{ cashDifference >= 0 ? '+' : '' }}{{ formatRupiah(cashDifference) }}
          </span>
        </div>
      </div>
    </div>

    <!-- Payment Summary -->
    <div class="mb-6 rounded-2xl border border-gray-100 bg-surface p-6 shadow-sm">
      <h2 class="text-lg font-semibold text-gray-900">Payment Method Summary</h2>
      <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div class="flex items-center justify-between rounded-xl border border-gray-100 p-4">
          <div class="flex items-center gap-3">
            <div class="flex h-10 w-10 items-center justify-center rounded-full bg-success-light text-success">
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
        <div class="flex items-center justify-between rounded-xl border border-gray-100 p-4">
          <div class="flex items-center gap-3">
            <div class="flex h-10 w-10 items-center justify-center rounded-full bg-info-light text-info">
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

    <!-- Financial Summary + Expenses -->
    <div class="mb-6 rounded-2xl border border-gray-100 bg-surface p-6 shadow-sm">
      <div class="flex items-center justify-between">
        <h2 class="text-lg font-semibold text-gray-900">Financial Summary</h2>
        <div class="flex items-center gap-3">
          <div class="flex items-center gap-1.5">
            <input
              v-model="reportDate"
              type="date"
              class="rounded-lg border border-gray-200 bg-gray-50 px-2.5 py-1.5 text-xs text-gray-700 focus:border-primary focus:outline-none"
            />
            <button
              class="rounded-xl bg-primary px-3 py-1.5 text-xs font-semibold text-white hover:bg-primary-dark active:scale-[0.98] transition-all"
              @click="openReport"
            >
              <span class="flex items-center gap-1">
                <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/>
                </svg>
                PDF
              </span>
            </button>
          </div>
          <button
            class="rounded-xl bg-primary px-4 py-2 text-sm font-semibold text-white hover:bg-primary-dark active:scale-[0.98] transition-all"
            @click="openExpenseModal"
          >
            + Add Transaction
          </button>
        </div>
      </div>

      <div class="mt-4 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div class="rounded-2xl border border-gray-100 bg-surface p-5 shadow-sm">
          <p class="text-sm font-medium text-gray-500">Today&apos;s Sales</p>
          <p class="mt-2 text-2xl font-bold text-gray-900">{{ formatRupiah(pos.todayRevenue) }}</p>
        </div>
        <div class="rounded-2xl border border-gray-100 bg-surface p-5 shadow-sm">
          <p class="text-sm font-medium text-gray-500">Week&apos;s Sales</p>
          <p class="mt-2 text-2xl font-bold text-gray-900">{{ formatRupiah(pos.getWeekTransactions().reduce((s, t) => s + t.total, 0)) }}</p>
        </div>
        <div class="rounded-2xl border border-gray-100 bg-surface p-5 shadow-sm">
          <p class="text-sm font-medium text-gray-500">Month&apos;s Sales</p>
          <p class="mt-2 text-2xl font-bold text-gray-900">{{ formatRupiah(pos.getMonthTransactions().reduce((s, t) => s + t.total, 0)) }}</p>
        </div>
        <div class="rounded-2xl border border-gray-100 bg-surface p-5 shadow-sm">
          <p class="text-sm font-medium text-gray-500">Total Expenses</p>
          <p class="mt-2 text-2xl font-bold text-red-600">{{ totalExpenses > 0 ? formatRupiah(totalExpenses) : '-' }}</p>
        </div>
      </div>

      <!-- Expense list -->
      <div v-if="expenseList.length > 0" class="mt-4">
        <h3 class="mb-2 text-sm font-semibold text-gray-700">Daftar Pengeluaran Hari Ini</h3>
        <div class="overflow-hidden rounded-xl border border-gray-100">
          <table class="min-w-full divide-y divide-gray-100">
            <thead class="bg-gray-50">
              <tr>
                <th class="px-4 py-2 text-left text-xs font-medium uppercase text-gray-500">Deskripsi</th>
                <th class="px-4 py-2 text-right text-xs font-medium uppercase text-gray-500">Jumlah</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100 bg-white">
              <tr v-for="(exp, i) in expenseList" :key="i">
                <td class="px-4 py-2 text-sm text-gray-700">{{ exp.description }}</td>
                <td class="px-4 py-2 text-right text-sm font-medium text-red-600">-{{ formatRupiah(exp.amount) }}</td>
              </tr>
            </tbody>
          </table>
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
            class="mt-1 w-full rounded-xl border border-gray-200 px-3 py-2.5 text-sm text-gray-900 focus:border-primary focus:bg-white focus:outline-none focus:ring-2 focus:ring-primary/20"
          />
        </div>
        <div class="mt-6 flex gap-3">
          <button
            class="flex-1 rounded-xl border border-gray-200 py-2.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
            @click="showOpeningModal = false"
          >
            Cancel
          </button>
          <button
            class="flex-1 rounded-xl bg-primary py-2.5 text-sm font-bold text-white hover:bg-primary-dark active:scale-[0.98] transition-all"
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

        <div class="mt-4 space-y-3 rounded-xl bg-gray-50 p-3">
          <div class="flex items-center justify-between text-sm">
            <span class="text-gray-500">Opening Cash</span>
            <span class="font-medium text-gray-900">{{ formatRupiah(pos.todayCashRecord?.opening_cash ?? 0) }}</span>
          </div>
          <div class="flex items-center justify-between text-sm">
            <span class="text-gray-500">Cash Sales</span>
            <span class="font-medium text-success">{{ formatRupiah(pos.todayCashRevenue) }}</span>
          </div>
          <div v-if="totalExpenses > 0" class="flex items-center justify-between text-sm">
            <span class="text-gray-500">Expenses</span>
            <span class="font-medium text-red-500">-{{ formatRupiah(totalExpenses) }}</span>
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
            v-model="actualCashDisplay"
            type="text"
            inputmode="numeric"
            placeholder="1850000"
            class="mt-1 w-full rounded-xl border border-gray-200 px-3 py-2.5 text-sm text-gray-900 focus:border-primary focus:bg-white focus:outline-none focus:ring-2 focus:ring-primary/20"
          />
        </div>
        <div class="mt-6 flex gap-3">
          <button
            class="flex-1 rounded-xl border border-gray-200 py-2.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
            @click="showClosingModal = false"
          >
            Cancel
          </button>
          <button
            class="flex-1 rounded-xl bg-primary py-2.5 text-sm font-bold text-white hover:bg-primary-dark active:scale-[0.98] transition-all"
            @click="saveClosingCash"
          >
            Save
          </button>
        </div>
      </div>
    </div>

    <!-- Expense Modal -->
    <Teleport to="body">
      <div
        v-if="showExpenseModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
        @click.self="closeExpenseModal"
      >
        <div class="w-full max-w-sm rounded-2xl bg-white p-6 shadow-xl">
          <h3 class="text-lg font-bold text-gray-900">Tambah Pengeluaran</h3>
          <p class="mt-1 text-sm text-gray-500">Catat pengeluaran kas hari ini.</p>

          <!-- Description -->
          <div class="mt-5">
            <label class="mb-1.5 block text-sm font-medium text-gray-700">Deskripsi</label>
            <input
              v-model="expenseDesc"
              type="text"
              placeholder="Misal: Beli bahan baku, gaji karyawan"
              class="w-full rounded-xl border border-gray-200 bg-gray-50 px-3 py-2.5 text-sm text-gray-900 placeholder-gray-400 transition-colors focus:border-primary focus:bg-white focus:outline-none focus:ring-2 focus:ring-primary-light"
            />
          </div>

          <!-- Amount -->
          <div class="mt-4">
            <label class="mb-1.5 block text-sm font-medium text-gray-700">Jumlah (Rp)</label>
            <input
              v-model="expenseAmountDisplay"
              type="text"
              inputmode="numeric"
              placeholder="50000"
              class="w-full rounded-xl border border-gray-200 bg-gray-50 px-3 py-2.5 text-sm text-gray-900 placeholder-gray-400 transition-colors focus:border-primary focus:bg-white focus:outline-none focus:ring-2 focus:ring-primary-light"
            />
          </div>

          <p v-if="expenseError" class="mt-3 rounded-lg bg-red-50 px-3 py-2 text-xs font-medium text-red-600">
            {{ expenseError }}
          </p>

          <div class="mt-5 flex gap-3">
            <button
              class="flex-1 rounded-xl border border-gray-200 py-2.5 text-sm font-medium text-gray-700 transition-colors hover:bg-gray-50"
              @click="closeExpenseModal"
            >
              Batal
            </button>
            <button
              class="flex flex-1 items-center justify-center gap-2 rounded-xl bg-primary py-2.5 text-sm font-bold text-white transition-all hover:bg-primary-dark active:scale-95 disabled:opacity-50"
              :disabled="isSavingExpense"
              @click="saveExpense"
            >
              <svg
                v-if="isSavingExpense"
                class="h-4 w-4 animate-spin"
                xmlns="http://www.w3.org/2000/svg"
                fill="none"
                viewBox="0 0 24 24"
              >
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
              </svg>
              {{ isSavingExpense ? 'Menyimpan...' : 'Simpan' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
