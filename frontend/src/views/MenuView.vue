<script setup lang="ts">
import { ref, computed } from 'vue'
import { usePosStore } from '../stores/pos'

const pos = usePosStore()

const categories = ['All', 'Main Course', 'Appetizers', 'Desserts', 'Beverages']
const selectedCategory = ref('All')

const filteredItems = computed(() => {
  if (selectedCategory.value === 'All') return pos.menuItems
  return pos.menuItems.filter((item) => item.category === selectedCategory.value)
})

function formatRupiah(amount: number): string {
  return 'Rp ' + amount.toLocaleString('id-ID')
}
</script>

<template>
  <div>
    <div class="flex items-center justify-between">
      <button class="rounded-lg bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-800">
        + Add Item
      </button>
    </div>

    <div class="mt-4 flex gap-2">
      <button
        v-for="cat in categories"
        :key="cat"
        class="rounded-full px-3 py-1 text-sm font-medium transition-colors"
        :class="selectedCategory === cat ? 'bg-slate-900 text-white' : 'bg-gray-100 text-gray-600 hover:bg-gray-200'"
        @click="selectedCategory = cat"
      >
        {{ cat }}
      </button>
    </div>

    <div class="mt-6 overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm">
      <table class="min-w-full divide-y divide-gray-200">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Name</th>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Category</th>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Price</th>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Status</th>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Favorite</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-200 bg-white">
          <tr v-for="item in filteredItems" :key="item.id">
            <td class="px-6 py-4 text-sm font-medium text-gray-900">{{ item.name }}</td>
            <td class="px-6 py-4 text-sm text-gray-500">{{ item.category }}</td>
            <td class="px-6 py-4 text-sm font-medium text-gray-900">{{ formatRupiah(item.price) }}</td>
            <td class="px-6 py-4">
              <span
                class="inline-flex rounded-full px-2 py-1 text-xs font-medium"
                :class="item.status === 'Available' ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800'"
              >
                {{ item.status }}
              </span>
            </td>
            <td class="px-6 py-4">
              <span
                v-if="item.isFavorite"
                class="inline-flex rounded-full bg-slate-100 px-2 py-1 text-xs font-medium text-slate-800"
              >
                Favorite
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
