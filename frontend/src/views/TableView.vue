<script setup lang="ts">
const tables = [
  { id: 'T-01', seats: 4, status: 'Occupied', order: '#1004' },
  { id: 'T-02', seats: 2, status: 'Occupied', order: '#1002' },
  { id: 'T-03', seats: 6, status: 'Free', order: null },
  { id: 'T-04', seats: 4, status: 'Free', order: null },
  { id: 'T-05', seats: 2, status: 'Occupied', order: '#1001' },
  { id: 'T-06', seats: 8, status: 'Reserved', order: null },
  { id: 'T-07', seats: 4, status: 'Free', order: null },
  { id: 'T-08', seats: 2, status: 'Occupied', order: '#1003' },
  { id: 'T-09', seats: 4, status: 'Free', order: null },
  { id: 'T-10', seats: 6, status: 'Reserved', order: null },
  { id: 'T-11', seats: 2, status: 'Free', order: null },
  { id: 'T-12', seats: 4, status: 'Occupied', order: '#1005' },
]

const statusStyles: Record<string, string> = {
  Free: 'bg-green-50 border-green-200 text-green-800',
  Occupied: 'bg-red-50 border-red-200 text-red-800',
  Reserved: 'bg-yellow-50 border-yellow-200 text-yellow-800',
}
</script>

<template>
  <div>
    <div class="flex items-center justify-between">
      <button class="rounded-lg bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-800">
        + Reserve Table
      </button>
    </div>

    <div class="mt-6 grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">
      <div
        v-for="table in tables"
        :key="table.id"
        class="rounded-xl border-2 p-4 text-center transition-shadow hover:shadow-md"
        :class="statusStyles[table.status]"
      >
        <p class="text-lg font-bold">{{ table.id }}</p>
        <p class="mt-1 text-xs opacity-80">{{ table.seats }} seats</p>
        <p class="mt-2 text-xs font-semibold uppercase tracking-wide">{{ table.status }}</p>
        <p v-if="table.order" class="mt-1 text-xs opacity-75">{{ table.order }}</p>
      </div>
    </div>
  </div>
</template>
