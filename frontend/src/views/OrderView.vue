<script setup lang="ts">
import { computed } from 'vue'
import { usePosStore } from '../stores/pos'

const pos = usePosStore()

const allTransactions = computed(() =>
  [...pos.transactions].sort((a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime())
)

function formatRupiah(amount: number): string {
  return 'Rp ' + amount.toLocaleString('id-ID')
}

function formatTime(iso: string): string {
  const d = new Date(iso)
  return d.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })
}

function formatDate(iso: string): string {
  const d = new Date(iso)
  return d.toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })
}

const paymentStyles: Record<string, string> = {
  cash: 'bg-green-100 text-green-800',
  qris: 'bg-blue-100 text-blue-800',
}
</script>

<template>
  <div>
    <div class="flex items-center justify-between">
      <h2 class="text-lg font-semibold text-gray-900">Transaction History</h2>
      <span class="text-sm text-gray-500">{{ allTransactions.length }} total transactions</span>
    </div>

    <div class="mt-6 overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm">
      <table class="min-w-full divide-y divide-gray-200">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Transaction ID</th>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Date</th>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Time</th>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Items</th>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Payment</th>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Total</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-200 bg-white">
          <tr v-for="txn in allTransactions" :key="txn.id">
            <td class="px-6 py-4 text-sm font-medium text-gray-900">{{ txn.id }}</td>
            <td class="px-6 py-4 text-sm text-gray-500">{{ formatDate(txn.timestamp) }}</td>
            <td class="px-6 py-4 text-sm text-gray-500">{{ formatTime(txn.timestamp) }}</td>
            <td class="px-6 py-4 text-sm text-gray-500">
              {{ txn.items.reduce((sum, i) => sum + i.quantity, 0) }} items
              <span class="block text-xs text-gray-400">{{ txn.items.map(i => i.name).join(', ') }}</span>
            </td>
            <td class="px-6 py-4">
              <span class="inline-flex rounded-full px-2 py-1 text-xs font-medium capitalize" :class="paymentStyles[txn.paymentMethod]">
                {{ txn.paymentMethod }}
              </span>
            </td>
            <td class="px-6 py-4 text-sm font-medium text-gray-900">{{ formatRupiah(txn.total) }}</td>
          </tr>
          <tr v-if="allTransactions.length === 0">
            <td colspan="6" class="px-6 py-8 text-center text-sm text-gray-500">
              No transactions yet. Go to the Cashier page to create one.
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
