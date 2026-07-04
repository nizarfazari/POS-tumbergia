<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { settingApi } from '../api/setting'
import type { Setting } from '../types/api'

const settings = ref<Setting[]>([])
const isLoading = ref(false)
const editingKey = ref<string | null>(null)
const editValue = ref('')

const groupedSettings = ref<Record<string, Setting[]>>({})

const groupNames: Record<string, string> = {
  restaurant_name: 'General',
  currency: 'General',
  tax_rate: 'General',
  email_alerts: 'Notifications',
  sms_alerts: 'Notifications',
  low_stock_alerts: 'Notifications',
  payment_gateway: 'Integrations',
  printer: 'Integrations',
  pos_terminal: 'Integrations',
}

const labelNames: Record<string, string> = {
  restaurant_name: 'Restaurant Name',
  currency: 'Currency',
  tax_rate: 'Tax Rate',
  email_alerts: 'Email Alerts',
  sms_alerts: 'SMS Alerts',
  low_stock_alerts: 'Low Stock Alerts',
  payment_gateway: 'Payment Gateway',
  printer: 'Printer',
  pos_terminal: 'POS Terminal',
}

async function loadSettings() {
  isLoading.value = true
  try {
    settings.value = await settingApi.getAll()
    groupSettings()
  } catch (err) {
    console.error('Failed to load settings:', err)
  } finally {
    isLoading.value = false
  }
}

function groupSettings() {
  const groups: Record<string, Setting[]> = {}
  for (const setting of settings.value) {
    const group = groupNames[setting.key] || 'General'
    if (!groups[group]) groups[group] = []
    groups[group].push(setting)
  }
  groupedSettings.value = groups
}

function startEdit(key: string, value: string) {
  editingKey.value = key
  editValue.value = value
}

async function saveEdit(key: string) {
  try {
    await settingApi.upsert(key, editValue.value)
    const setting = settings.value.find(s => s.key === key)
    if (setting) setting.value = editValue.value
    editingKey.value = null
  } catch (err) {
    console.error('Failed to save setting:', err)
  }
}

function cancelEdit() {
  editingKey.value = null
  editValue.value = ''
}

onMounted(() => {
  loadSettings()
})
</script>

<template>
  <div>
    <div v-if="isLoading" class="py-8 text-center text-sm text-gray-500">
      Loading settings...
    </div>

    <div v-else class="space-y-6">
      <div
        v-for="(groupSettings, groupName) in groupedSettings"
        :key="groupName"
        class="rounded-2xl border border-gray-100 bg-surface shadow-sm"
      >
        <div class="border-b border-gray-200 px-6 py-4">
          <h2 class="text-lg font-semibold text-gray-900">{{ groupName }}</h2>
        </div>
        <div class="divide-y divide-gray-100">
          <div
            v-for="item in groupSettings"
            :key="item.key"
            class="flex items-center justify-between px-6 py-4"
          >
            <div>
              <p class="text-sm font-medium text-gray-900">{{ labelNames[item.key] || item.key }}</p>
            </div>
            <div class="flex items-center gap-3">
              <div v-if="editingKey === item.key" class="flex items-center gap-2">
                <input
                  v-model="editValue"
                  type="text"
                  class="rounded-xl border border-gray-200 px-3 py-1 text-sm text-gray-900 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20"
                  @keyup.enter="saveEdit(item.key)"
                  @keyup.esc="cancelEdit"
                />
                <button
                  class="rounded-xl bg-primary px-3 py-1 text-xs font-medium text-white hover:bg-primary-dark active:scale-[0.98] transition-all"
                  @click="saveEdit(item.key)"
                >
                  Save
                </button>
                <button
                  class="rounded-xl border border-gray-200 px-3 py-1 text-xs font-medium text-gray-600 hover:bg-gray-50"
                  @click="cancelEdit"
                >
                  Cancel
                </button>
              </div>
              <template v-else>
                <span class="text-sm text-gray-500">{{ item.value }}</span>
                <button
                  class="rounded-xl border border-gray-200 px-3 py-1 text-xs font-medium text-gray-600 hover:bg-gray-50"
                  @click="startEdit(item.key, item.value)"
                >
                  Edit
                </button>
              </template>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
