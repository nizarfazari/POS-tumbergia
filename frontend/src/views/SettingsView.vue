<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { settingApi } from '../api/setting'
import { printerApi } from '../api/transaction'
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

// Printer settings
const printerPorts = ref<{ name: string; description: string; is_usb: boolean }[]>([])
const selectedPort = ref('')
const isPortsLoading = ref(false)
const isTestPrinting = ref(false)
const printerStatus = ref<'idle' | 'success' | 'error'>('idle')
const printerMessage = ref('')

async function loadSettings() {
  isLoading.value = true
  try {
    settings.value = await settingApi.getAll()
    groupSettings()
    loadPrinterPort()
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

async function loadPrinterPort() {
  const printerPortSetting = settings.value.find(s => s.key === 'printer_port')
  if (printerPortSetting) {
    selectedPort.value = printerPortSetting.value
  }
}

async function scanPorts() {
  isPortsLoading.value = true
  printerMessage.value = ''
  try {
    printerPorts.value = await printerApi.listPorts()
    if (printerPorts.value.length === 0) {
      printerMessage.value = 'No serial ports found. Pastikan printer terhubung.'
    }
  } catch (err) {
    console.error('Failed to scan ports:', err)
    printerMessage.value = 'Gagal scan ports.'
  } finally {
    isPortsLoading.value = false
  }
}

async function savePort() {
  if (!selectedPort.value) return
  try {
    await settingApi.upsert('printer_port', selectedPort.value)
    printerStatus.value = 'success'
    printerMessage.value = 'Port berhasil disimpan!'
    setTimeout(() => { printerStatus.value = 'idle'; printerMessage.value = '' }, 2000)
  } catch (err) {
    console.error('Failed to save port:', err)
  }
}

async function testPrint() {
  if (!selectedPort.value) return
  isTestPrinting.value = true
  printerMessage.value = ''
  try {
    await printerApi.testPrint(selectedPort.value)
    printerStatus.value = 'success'
    printerMessage.value = 'Test print berhasil! Cek printer Anda.'
  } catch (err) {
    console.error('Test print failed:', err)
    printerStatus.value = 'error'
    printerMessage.value = 'Test print gagal. Periksa koneksi printer.'
  } finally {
    isTestPrinting.value = false
    setTimeout(() => { printerStatus.value = 'idle'; printerMessage.value = '' }, 3000)
  }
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
      <!-- Printer Configuration (special section) -->
      <div class="rounded-2xl border border-gray-100 bg-surface shadow-sm">
        <div class="border-b border-gray-200 px-6 py-4">
          <h2 class="text-lg font-semibold text-gray-900">Printer</h2>
        </div>
        <div class="space-y-4 p-6">
          <!-- Scan + Select Port -->
          <div>
            <label class="mb-1.5 block text-sm font-medium text-gray-700">Port Printer</label>
            <div class="flex items-center gap-3">
              <button
                class="inline-flex items-center gap-1.5 rounded-xl border border-gray-200 bg-white px-4 py-2 text-xs font-semibold text-gray-600 transition-all hover:border-primary hover:text-primary active:scale-95"
                :disabled="isPortsLoading"
                @click="scanPorts"
              >
                <svg
                  v-if="isPortsLoading"
                  class="h-3.5 w-3.5 animate-spin"
                  xmlns="http://www.w3.org/2000/svg"
                  fill="none"
                  viewBox="0 0 24 24"
                >
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
                </svg>
                <svg
                  v-else
                  xmlns="http://www.w3.org/2000/svg"
                  width="14"
                  height="14"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                >
                  <circle cx="11" cy="11" r="8" />
                  <path d="m21 21-4.3-4.3" />
                </svg>
                {{ isPortsLoading ? 'Scanning...' : 'Scan Ports' }}
              </button>
              <select
                v-model="selectedPort"
                class="flex-1 rounded-xl border border-gray-200 bg-white px-3 py-2 text-sm text-gray-800 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20"
              >
                <option value="" disabled>Pilih port printer...</option>
                <option
                  v-for="port in printerPorts"
                  :key="port.name"
                  :value="port.name"
                >
                  {{ port.description }}
                </option>
              </select>
            </div>
          </div>

          <!-- Actions -->
          <div class="flex items-center gap-3">
            <button
              class="rounded-xl bg-primary px-5 py-2 text-xs font-bold text-white transition-all hover:bg-primary-dark active:scale-[0.98] disabled:opacity-50"
              :disabled="!selectedPort"
              @click="savePort"
            >
              Simpan Port
            </button>
            <button
              class="rounded-xl border border-gray-200 bg-white px-5 py-2 text-xs font-semibold text-gray-600 transition-all hover:border-primary hover:text-primary active:scale-[0.98] disabled:opacity-50"
              :disabled="!selectedPort || isTestPrinting"
              @click="testPrint"
            >
              <span v-if="isTestPrinting" class="inline-flex items-center gap-1.5">
                <svg class="h-3 h-3 w-3 animate-spin" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
                </svg>
                Mencetak...
              </span>
              <span v-else>Test Print</span>
            </button>
          </div>

          <!-- Status Message -->
          <div
            v-if="printerMessage"
            class="rounded-xl px-4 py-2.5 text-xs font-medium"
            :class="{
              'bg-success-light text-success-dark': printerStatus === 'success',
              'bg-red-50 text-red-600': printerStatus === 'error',
              'bg-gray-100 text-gray-500': printerStatus === 'idle',
            }"
          >
            {{ printerMessage }}
          </div>
        </div>
      </div>

      <!-- Other Settings -->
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
