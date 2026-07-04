<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { reportApi } from '../api/report'
import type { DailyReport, TransactionItem } from '../types/api'

const route = useRoute()
const router = useRouter()

const report = ref<DailyReport | null>(null)
const isLoading = ref(true)
const error = ref('')

const dateParam = computed(() => {
  const d = (route.query.date as string) || new Date().toISOString().slice(0, 10)
  return d
})

const dateLabel = computed(() => {
  if (!report.value) return ''
  const d = new Date(report.value.date + 'T00:00:00')
  return d.toLocaleDateString('id-ID', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  })
})

function formatRupiah(amount: number): string {
  return 'Rp ' + amount.toLocaleString('id-ID')
}

// Aggregate all items across transactions (by name)
const aggregatedItems = computed<{ name: string; price: number; quantity: number; total: number }[]>(() => {
  if (!report.value) return []
  const map = new Map<string, { name: string; price: number; quantity: number; total: number }>()
  for (const txn of report.value.transactions) {
    for (const item of txn.items) {
      const key = item.name
      const existing = map.get(key)
      if (existing) {
        existing.quantity += item.quantity
        existing.total += item.price * item.quantity
      } else {
        map.set(key, {
          name: item.name,
          price: item.price,
          quantity: item.quantity,
          total: item.price * item.quantity,
        })
      }
    }
  }
  return Array.from(map.values())
})

const totalAllItems = computed(() =>
  aggregatedItems.value.reduce((sum, item) => sum + item.total, 0)
)

const totalQuantity = computed(() =>
  aggregatedItems.value.reduce((sum, item) => sum + item.quantity, 0)
)

async function loadReport() {
  isLoading.value = true
  error.value = ''
  try {
    report.value = await reportApi.dailyReport(dateParam.value)
  } catch (err: any) {
    error.value = err?.message || 'Gagal memuat laporan'
  } finally {
    isLoading.value = false
  }
}

onMounted(async () => {
  await loadReport()
  // Auto-trigger print after data loads
  setTimeout(() => {
    window.print()
  }, 500)
})
</script>

<template>
  <div class="print-layout">
    <!-- Loading -->
    <div v-if="isLoading" class="flex items-center justify-center min-h-screen">
      <p class="text-gray-500">Memuat laporan...</p>
    </div>

    <!-- Error -->
    <div v-else-if="error" class="flex flex-col items-center justify-center min-h-screen gap-4 p-8">
      <p class="text-red-600 font-medium">{{ error }}</p>
      <button
        class="rounded-lg bg-primary px-4 py-2 text-sm font-semibold text-white"
        @click="loadReport"
      >
        Coba Lagi
      </button>
      <button
        class="text-sm text-gray-500 underline"
        @click="router.back()"
      >
        Kembali
      </button>
    </div>

    <!-- Report Content -->
    <div v-else-if="report" class="report-page">
      <!-- Header -->
      <div class="report-header">
        <h1 class="report-title">LAPORAN KAS HARIAN</h1>
        <p class="report-date">{{ dateLabel }}</p>
      </div>

      <!-- Summary -->
      <table class="summary-table">
        <tbody>
          <tr>
          <td class="summary-label">Total Penjualan</td>
          <td class="summary-value">{{ formatRupiah(report.summary.total_sales) }}</td>
        </tr>
        <tr>
          <td class="summary-label">Total Cash</td>
          <td class="summary-value">{{ formatRupiah(report.summary.total_cash_sales) }}</td>
        </tr>
        <tr>
          <td class="summary-label">Total QRIS</td>
          <td class="summary-value">{{ formatRupiah(report.summary.total_qris_sales) }}</td>
        </tr>
        <tr>
          <td class="summary-label">Total Pengeluaran</td>
          <td class="summary-value expense">({{ formatRupiah(report.summary.total_expenses) }})</td>
        </tr>
        <tr class="summary-total-row">
          <td class="summary-label font-bold">Pendapatan Bersih</td>
          <td class="summary-value font-bold text-lg">{{ formatRupiah(report.summary.net_income) }}</td>
        </tr>
        </tbody>
      </table>

      <div class="section-divider"></div>

      <!-- Cash Record -->
      <div v-if="report.cash_record" class="section">
        <h2 class="section-title">Rekap Kas</h2>
        <table class="data-table">
          <tbody>
            <tr>
              <td class="data-label">Kas Awal</td>
              <td class="data-value">{{ formatRupiah(report.cash_record.opening_cash) }}</td>
            </tr>
            <tr v-if="report.cash_record.actual_cash !== null && report.cash_record.actual_cash !== undefined">
              <td class="data-label">Kas Aktual</td>
              <td class="data-value">{{ formatRupiah(report.cash_record.actual_cash) }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="section-divider"></div>

      <!-- Expenses -->
      <div v-if="report.expenses && report.expenses.length > 0" class="section">
        <h2 class="section-title">Pengeluaran</h2>
        <table class="data-table">
          <thead>
            <tr>
              <th class="table-th text-left">Deskripsi</th>
              <th class="table-th text-right">Jumlah</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(exp, i) in report.expenses" :key="i">
              <td class="table-td">{{ exp.description }}</td>
              <td class="table-td text-right expense">{{ formatRupiah(exp.amount) }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="section-divider"></div>

      <!-- Transactions Summary -->
      <div class="section">
        <h2 class="section-title">
          Rincian Menu Terjual
          <span class="text-sm font-normal text-gray-500">({{ totalQuantity }} item terjual)</span>
        </h2>

        <div v-if="aggregatedItems.length === 0" class="text-center text-gray-500 py-4">
          Tidak ada transaksi pada hari ini.
        </div>

        <table v-else class="txn-summary-table">
          <thead>
            <tr>
              <th class="txn-summary-th">#</th>
              <th class="txn-summary-th">Menu</th>
              <th class="txn-summary-th text-right">Harga</th>
              <th class="txn-summary-th text-right">Qty</th>
              <th class="txn-summary-th text-right">Subtotal</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(item, i) in aggregatedItems" :key="item.name">
              <td class="txn-summary-td">{{ i + 1 }}</td>
              <td class="txn-summary-td font-medium">{{ item.name }}</td>
              <td class="txn-summary-td text-right">{{ formatRupiah(item.price) }}</td>
              <td class="txn-summary-td text-right">{{ item.quantity }}</td>
              <td class="txn-summary-td text-right font-semibold">{{ formatRupiah(item.total) }}</td>
            </tr>
          </tbody>
          <tfoot>
            <tr class="summary-total-row">
              <td colspan="4" class="txn-summary-td text-right font-bold">Total</td>
              <td class="txn-summary-td text-right font-bold text-lg">{{ formatRupiah(totalAllItems) }}</td>
            </tr>
          </tfoot>
        </table>
      </div>

      <!-- Footer -->
      <div class="report-footer">
        <p>Laporan ini digenerate otomatis oleh POS Tumbergia</p>
        <p>{{ new Date().toLocaleString('id-ID') }}</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* ── Reset & Print Styles ── */
:global(@page) {
  size: A4;
  margin: 15mm;
}

@media print {
  :global(*) {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
  }

  :global(body) {
    font-family: 'Inter', 'Segoe UI', system-ui, -apple-system, sans-serif;
    background: white;
    color: #111827;
    line-height: 1.5;
    -webkit-print-color-adjust: exact;
    print-color-adjust: exact;
  }
  .report-page {
    box-shadow: none !important;
    padding: 0 !important;
  }
}

/* ── Layout ── */
.print-layout {
  min-height: 100vh;
}

.report-page {
  max-width: 800px;
  margin: 0 auto;
  padding: 32px 24px;
  background: white;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  min-height: 100vh;
}

.report-header {
  text-align: center;
  border-bottom: 2px solid #1f2937;
  padding-bottom: 16px;
  margin-bottom: 24px;
}

.report-title {
  font-size: 20px;
  font-weight: 800;
  letter-spacing: 2px;
  text-transform: uppercase;
  color: #111827;
}

.report-date {
  font-size: 14px;
  color: #6b7280;
  margin-top: 4px;
}

/* ── Summary ── */
.summary-table {
  width: 100%;
  border-collapse: collapse;
  margin-bottom: 24px;
}

.summary-table td {
  padding: 6px 12px;
  border-bottom: 1px solid #e5e7eb;
}

.summary-label {
  text-align: left;
  font-size: 14px;
  color: #374151;
}

.summary-value {
  text-align: right;
  font-size: 14px;
  color: #111827;
  font-weight: 600;
}

.summary-value.expense {
  color: #dc2626;
}

.summary-total-row td {
  border-top: 2px solid #111827;
  padding-top: 10px;
}

/* ── Sections ── */
.section-divider {
  height: 1px;
  background: #e5e7eb;
  margin: 20px 0;
}

.section {
  margin-bottom: 20px;
}

.section-title {
  font-size: 15px;
  font-weight: 700;
  color: #111827;
  margin-bottom: 12px;
  text-transform: uppercase;
  letter-spacing: 1px;
}

/* ── Data Tables ── */
.data-table {
  width: 100%;
  border-collapse: collapse;
}

.data-table td {
  padding: 6px 12px;
  border-bottom: 1px solid #e5e7eb;
  font-size: 13px;
}

.data-label {
  color: #6b7280;
  width: 50%;
}

.data-value {
  text-align: right;
  font-weight: 600;
  color: #111827;
}

/* ── Transaction Summary Table ── */
.txn-summary-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
  page-break-inside: avoid;
}

.txn-summary-table thead {
  display: table-header-group;
}

.txn-summary-th {
  padding: 6px 8px;
  border-bottom: 2px solid #1f2937;
  color: #374151;
  font-weight: 700;
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  text-align: left;
}

.txn-summary-th.text-right {
  text-align: right;
}

.txn-summary-td {
  padding: 5px 8px;
  border-bottom: 1px solid #e5e7eb;
  color: #374151;
  font-size: 12px;
}

.txn-summary-td.text-right {
  text-align: right;
}

.txn-summary-td.text-right.font-semibold {
  font-weight: 600;
  color: #111827;
}

.txn-summary-td.font-medium {
  font-weight: 500;
}

.txn-summary-table tfoot .summary-total-row td {
  border-top: 2px solid #1f2937;
  padding-top: 8px;
}

.txn-summary-td.font-bold.text-lg {
  font-size: 14px;
}

/* ── Table Header ── */
.table-th {
  padding: 6px 12px;
  border-bottom: 1px solid #d1d5db;
  color: #6b7280;
  font-weight: 600;
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.table-td {
  padding: 6px 12px;
  border-bottom: 1px solid #f3f4f6;
  font-size: 13px;
  color: #374151;
}

.table-td.text-right.expense {
  color: #dc2626;
  font-weight: 600;
}

/* ── Footer ── */
.report-footer {
  text-align: center;
  padding-top: 24px;
  margin-top: 32px;
  border-top: 1px solid #e5e7eb;
  font-size: 11px;
  color: #9ca3af;
}
</style>
