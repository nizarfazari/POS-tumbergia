<script setup lang="ts">
const settings = [
  {
    title: 'General',
    items: [
      { label: 'Restaurant Name', value: 'Tumbergia Bistro' },
      { label: 'Currency', value: 'USD ($)' },
      { label: 'Tax Rate', value: '8.5%' },
    ],
  },
  {
    title: 'Notifications',
    items: [
      { label: 'Email Alerts', value: 'Enabled' },
      { label: 'SMS Alerts', value: 'Disabled' },
      { label: 'Low Stock Alerts', value: 'Enabled' },
    ],
  },
  {
    title: 'Integrations',
    items: [
      { label: 'Payment Gateway', value: 'Stripe' },
      { label: 'Printer', value: 'Connected' },
      { label: 'POS Terminal', value: 'Connected' },
    ],
  },
]
</script>

<template>
  <div>
    <div class="space-y-6">
      <div
        v-for="group in settings"
        :key="group.title"
        class="rounded-xl border border-gray-200 bg-white shadow-sm"
      >
        <div class="border-b border-gray-200 px-6 py-4">
          <h2 class="text-lg font-semibold text-gray-900">{{ group.title }}</h2>
        </div>
        <div class="divide-y divide-gray-100">
          <div
            v-for="item in group.items"
            :key="item.label"
            class="flex items-center justify-between px-6 py-4"
          >
            <div>
              <p class="text-sm font-medium text-gray-900">{{ item.label }}</p>
            </div>
            <div class="flex items-center gap-3">
              <span class="text-sm text-gray-500">{{ item.value }}</span>
              <button class="rounded-lg border border-gray-200 px-3 py-1 text-xs font-medium text-gray-600 hover:bg-gray-50">
                Edit
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
