<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { tableApi } from '../api/table'
import type { Table } from '../types/api'

// ---- State ----
const tables = ref<Table[]>([])
const isLoading = ref(false)
const statusFilter = ref<'all' | 'Free' | 'Occupied' | 'Reserved'>('all')
const searchQuery = ref('')

// Modal state
const showFormModal = ref(false)
const showDeleteModal = ref(false)
const isEditing = ref(false)
const tableToDelete = ref<Table | null>(null)
const isSaving = ref(false)
const isDeleting = ref(false)

// Toast
const toast = ref<{ message: string; type: 'success' | 'error' } | null>(null)

// Form
const form = ref({
  table_id: '',
  seats: 4,
  status: 'Free' as string,
  order_id: '',
})
const editingId = ref<number | null>(null)
const formError = ref('')

// ---- Computed ----
const filteredTables = computed(() => {
  let result = [...tables.value]
  if (statusFilter.value !== 'all') {
    result = result.filter((t) => t.status === statusFilter.value)
  }
  if (searchQuery.value.trim()) {
    const q = searchQuery.value.toLowerCase()
    result = result.filter(
      (t) =>
        t.table_id.toLowerCase().includes(q) ||
        (t.order_id && t.order_id.toLowerCase().includes(q))
    )
  }
  return result
})

const freeCount = computed(() => tables.value.filter((t) => t.status === 'Free').length)
const occupiedCount = computed(() => tables.value.filter((t) => t.status === 'Occupied').length)
const reservedCount = computed(() => tables.value.filter((t) => t.status === 'Reserved').length)

const statusStyles: Record<string, { card: string; badge: string; dot: string; icon: string; gradient: string; glow: string }> = {
  Free: {
    card: 'hover:shadow-green-200/60',
    badge: 'bg-green-100 text-green-700',
    dot: 'bg-green-500',
    icon: 'text-green-600',
    gradient: 'from-green-50 via-green-50/30 to-white',
    glow: 'shadow-green-200/40',
  },
  Occupied: {
    card: 'hover:shadow-rose-200/60',
    badge: 'bg-rose-100 text-rose-700',
    dot: 'bg-rose-500',
    icon: 'text-rose-600',
    gradient: 'from-rose-50 via-rose-50/30 to-white',
    glow: 'shadow-rose-200/40',
  },
  Reserved: {
    card: 'hover:shadow-amber-200/60',
    badge: 'bg-amber-100 text-amber-700',
    dot: 'bg-amber-500',
    icon: 'text-amber-600',
    gradient: 'from-amber-50 via-amber-50/30 to-white',
    glow: 'shadow-amber-200/40',
  },
}

// ---- Methods ----
function showToast(message: string, type: 'success' | 'error') {
  toast.value = { message, type }
  setTimeout(() => {
    toast.value = null
  }, 3000)
}

async function loadTables() {
  isLoading.value = true
  try {
    tables.value = await tableApi.getAll()
  } catch (err) {
    console.error('Failed to load tables:', err)
    showToast('Failed to load tables', 'error')
  } finally {
    isLoading.value = false
  }
}

function openCreateModal() {
  isEditing.value = false
  editingId.value = null
  form.value = { table_id: '', seats: 4, status: 'Free', order_id: '' }
  formError.value = ''
  showFormModal.value = true
}

function openEditModal(table: Table) {
  isEditing.value = true
  editingId.value = table.id
  form.value = {
    table_id: table.table_id,
    seats: table.seats,
    status: table.status,
    order_id: table.order_id || '',
  }
  formError.value = ''
  showFormModal.value = true
}

function closeFormModal() {
  showFormModal.value = false
  formError.value = ''
}

async function saveTable() {
  if (!form.value.table_id.trim()) {
    formError.value = 'Table ID is required'
    return
  }
  if (form.value.seats < 1) {
    formError.value = 'Seats must be at least 1'
    return
  }

  isSaving.value = true
  formError.value = ''

  try {
    if (isEditing.value && editingId.value !== null) {
      const updated = await tableApi.update(editingId.value, {
        seats: form.value.seats,
        status: form.value.status,
        order_id: form.value.order_id || null,
      })
      const idx = tables.value.findIndex((t) => t.id === editingId.value)
      if (idx >= 0) tables.value[idx] = updated
      showToast(`Table ${form.value.table_id} updated`, 'success')
    } else {
      const created = await tableApi.create({
        table_id: form.value.table_id.trim().toUpperCase(),
        seats: form.value.seats,
        status: form.value.status,
        order_id: form.value.order_id || undefined,
      })
      tables.value.push(created)
      showToast(`Table ${form.value.table_id} created`, 'success')
    }
    closeFormModal()
  } catch (err: any) {
    formError.value = err?.message || 'Failed to save table'
  } finally {
    isSaving.value = false
  }
}

function confirmDelete(table: Table) {
  tableToDelete.value = table
  showDeleteModal.value = true
}

function closeDeleteModal() {
  showDeleteModal.value = false
  tableToDelete.value = null
}

async function deleteTable() {
  if (!tableToDelete.value) return
  isDeleting.value = true

  try {
    await tableApi.delete(tableToDelete.value.id)
    tables.value = tables.value.filter((t) => t.id !== tableToDelete.value!.id)
    showToast(`Table ${tableToDelete.value.table_id} deleted`, 'success')
    closeDeleteModal()
  } catch (err: any) {
    showToast(err?.message || 'Failed to delete table', 'error')
  } finally {
    isDeleting.value = false
  }
}

onMounted(() => {
  loadTables()
})
</script>

<template>
  <div>
    <!-- Header -->
    <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
      <div>
        <h2 class="text-lg font-semibold text-gray-900">Table Management</h2>
        <p class="mt-1 text-sm text-gray-500">
          {{ tables.length }} tables · {{ freeCount }} free · {{ occupiedCount }} occupied · {{ reservedCount }} reserved
        </p>
      </div>
      <div class="flex items-center gap-3">
        <!-- Search -->
        <div class="relative">
          <svg
            xmlns="http://www.w3.org/2000/svg"
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
            class="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400"
          >
            <circle cx="11" cy="11" r="8" /><path d="m21 21-4.3-4.3" />
          </svg>
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Search tables..."
            class="w-44 rounded-lg border border-gray-200 bg-white py-2 pl-9 pr-3 text-sm text-gray-700 placeholder-gray-400 focus:border-primary focus:outline-none"
          />
        </div>
        <button
          class="inline-flex items-center gap-2 rounded-lg bg-primary px-4 py-2 text-sm font-semibold text-white transition-all hover:bg-primary-dark active:scale-95"
          @click="openCreateModal"
        >
          <svg
            xmlns="http://www.w3.org/2000/svg"
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="M5 12h14" /><path d="M12 5v14" />
          </svg>
          Add Table
        </button>
      </div>
    </div>

    <!-- Status Filter Tabs -->
    <div class="mt-4 flex flex-wrap items-center gap-2">
      <span class="text-xs font-medium text-gray-400">Filter:</span>
      <button
        v-for="f in (['all', 'Free', 'Occupied', 'Reserved'] as const)"
        :key="f"
        class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-medium transition-all"
        :class="
          statusFilter === f
            ? 'border-primary bg-primary text-white shadow-sm'
            : 'border-gray-200 bg-white text-gray-600 hover:border-gray-300 hover:text-gray-900'
        "
        @click="statusFilter = f"
      >
        <span
          v-if="f !== 'all'"
          class="h-1.5 w-1.5 rounded-full"
          :class="statusStyles[f].dot"
        ></span>
        {{ f === 'all' ? 'All' : f }}
        <span
          v-if="f !== 'all'"
          class="ml-0.5 opacity-70"
        >
          ({{ f === 'Free' ? freeCount : f === 'Occupied' ? occupiedCount : reservedCount }})
        </span>
      </button>
    </div>

    <!-- Loading -->
    <div v-if="isLoading" class="mt-8 flex flex-col items-center gap-3 py-16">
      <div class="h-8 w-8 animate-spin rounded-full border-2 border-primary-300 border-t-primary"></div>
      <span class="text-sm text-gray-500">Loading tables...</span>
    </div>

    <!-- Table Grid -->
    <div v-else-if="filteredTables.length > 0" class="mt-6 grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6">
      <div
        v-for="table in filteredTables"
        :key="table.id"
        class="group relative flex flex-col rounded-2xl border border-gray-100 bg-gradient-to-br p-5 shadow-md transition-all duration-300 hover:-translate-y-1.5"
        :class="[statusStyles[table.status].gradient, statusStyles[table.status].glow, statusStyles[table.status].card]"
      >
        <!-- Decorative top-right shape -->
        <div
          class="absolute -right-6 -top-6 h-16 w-16 rounded-full opacity-15"
          :class="statusStyles[table.status].dot + '/30'"
        ></div>

        <!-- Action buttons (hover reveal) -->
        <div class="absolute right-3 top-3 z-10 flex gap-1.5 opacity-0 transition-all duration-200 group-hover:opacity-100">
          <button
            class="flex h-7 w-7 items-center justify-center rounded-lg border border-gray-200 bg-white text-gray-400 shadow-sm transition-all hover:border-gray-300 hover:text-primary hover:shadow-md"
            title="Edit table"
            @click="openEditModal(table)"
          >
            <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z"/>
            </svg>
          </button>
          <button
            class="flex h-7 w-7 items-center justify-center rounded-lg border border-gray-200 bg-white text-gray-400 shadow-sm transition-all hover:border-red-200 hover:bg-red-50 hover:text-red-500 hover:shadow-md"
            title="Delete table"
            @click="confirmDelete(table)"
          >
            <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/>
            </svg>
          </button>
        </div>

        <!-- Status badge (top-left) -->
        <div class="flex items-start justify-between">
          <span
            class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-[10px] font-bold uppercase tracking-widest shadow-sm"
            :class="statusStyles[table.status].badge"
          >
            <span class="h-2 w-2 rounded-full" :class="statusStyles[table.status].dot"></span>
            {{ table.status }}
          </span>
        </div>

        <!-- Icon + Table ID (hero) -->
        <div class="mt-4 flex flex-col items-center gap-1.5">
          <div
            class="flex h-10 w-10 items-center justify-center rounded-xl shadow-sm"
            :class="statusStyles[table.status].badge"
          >
            <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" :class="statusStyles[table.status].icon">
              <path d="M4 10h12"/><path d="M4 14h9"/><path d="M19 6a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h1"/>
            </svg>
          </div>
          <p class="text-2xl font-extrabold tracking-tight text-gray-900">{{ table.table_id }}</p>
        </div>

        <!-- Divider -->
        <div class="my-3 border-t border-gray-200/60"></div>

        <!-- Details row: Seats | Order -->
        <div class="flex items-center justify-between gap-2">
          <!-- Seats -->
          <div class="flex items-center gap-1.5 text-sm">
            <div
              class="flex h-6 w-6 items-center justify-center rounded-md"
              :class="statusStyles[table.status].badge"
            >
              <svg xmlns="http://www.w3.org/2000/svg" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" :class="statusStyles[table.status].icon">
                <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>
              </svg>
            </div>
            <span class="font-semibold text-gray-700">{{ table.seats }}</span>
            <span class="text-gray-400">kursi</span>
          </div>

          <!-- Order ID (if any) -->
          <div v-if="table.order_id" class="flex items-center gap-1.5">
            <span class="inline-flex items-center gap-1 rounded-lg bg-white/80 px-2 py-1 text-[10px] font-bold text-gray-500 shadow-sm">
              <svg xmlns="http://www.w3.org/2000/svg" width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" class="text-gray-400">
                <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/>
              </svg>
              {{ table.order_id }}
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else class="mt-12 flex flex-col items-center gap-4 py-16">
      <div class="flex h-20 w-20 items-center justify-center rounded-full bg-gray-100">
        <svg xmlns="http://www.w3.org/2000/svg" width="36" height="36" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" class="text-gray-400">
          <path d="M4 10h12"/><path d="M4 14h9"/><path d="M19 6a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h1"/>
        </svg>
      </div>
      <div class="text-center">
        <p class="text-sm font-medium text-gray-700">
          {{ statusFilter === 'all' ? 'No tables yet' : `No ${statusFilter.toLowerCase()} tables` }}
        </p>
        <p class="mt-1 text-xs text-gray-400">
          {{ statusFilter === 'all' ? 'Click "Add Table" to create your first table.' : 'Try changing the filter.' }}
        </p>
      </div>
      <button
        v-if="statusFilter === 'all'"
        class="mt-2 inline-flex items-center gap-2 rounded-lg bg-primary px-4 py-2 text-sm font-semibold text-white transition-all hover:bg-primary-dark active:scale-95"
        @click="openCreateModal"
      >
        <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <path d="M5 12h14"/><path d="M12 5v14"/>
        </svg>
        Add Table
      </button>
    </div>

    <!-- ============ CREATE / EDIT MODAL ============ -->
    <Teleport to="body">
      <div
        v-if="showFormModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
        @click.self="closeFormModal"
      >
        <div class="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl">
          <h3 class="text-lg font-bold text-gray-900">
            {{ isEditing ? 'Edit Table' : 'Add New Table' }}
          </h3>
          <p class="mt-1 text-sm text-gray-500">
            {{ isEditing ? 'Update table details below.' : 'Fill in the details for the new table.' }}
          </p>

          <!-- Table ID -->
          <div class="mt-5">
            <label class="mb-1.5 block text-sm font-medium text-gray-700">
              Table ID <span class="text-red-500">*</span>
            </label>
            <input
              v-model="form.table_id"
              type="text"
              placeholder="e.g. T-13"
              :disabled="isEditing"
              class="w-full rounded-lg border border-gray-200 bg-gray-50 px-3 py-2.5 text-sm text-gray-900 placeholder-gray-400 transition-colors focus:border-primary focus:bg-white focus:outline-none disabled:cursor-not-allowed disabled:opacity-60"
            />
            <p v-if="isEditing" class="mt-1 text-[11px] text-gray-400">Table ID cannot be changed.</p>
          </div>

          <!-- Seats -->
          <div class="mt-4">
            <label class="mb-1.5 block text-sm font-medium text-gray-700">
              Number of Seats <span class="text-red-500">*</span>
            </label>
            <div class="flex items-center gap-2">
              <button
                class="flex h-9 w-9 items-center justify-center rounded-lg border border-gray-200 bg-white text-gray-600 transition-colors hover:bg-gray-100 active:scale-95"
                @click="form.seats = Math.max(1, form.seats - 1)"
              >
                <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/></svg>
              </button>
              <input
                v-model.number="form.seats"
                type="number"
                min="1"
                max="20"
                class="w-20 rounded-lg border border-gray-200 bg-gray-50 px-3 py-2 text-center text-sm font-semibold text-gray-900 transition-colors focus:border-primary focus:bg-white focus:outline-none"
              />
              <button
                class="flex h-9 w-9 items-center justify-center rounded-lg border border-gray-200 bg-white text-gray-600 transition-colors hover:bg-gray-100 active:scale-95"
                @click="form.seats = Math.min(20, form.seats + 1)"
              >
                <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="M12 5v14"/></svg>
              </button>
            </div>
          </div>

          <!-- Status -->
          <div class="mt-4">
            <label class="mb-1.5 block text-sm font-medium text-gray-700">Status</label>
            <div class="grid grid-cols-3 gap-2">
              <button
                v-for="s in (['Free', 'Occupied', 'Reserved'] as const)"
                :key="s"
                class="rounded-lg border-2 px-3 py-2 text-xs font-semibold transition-all"
                :class="
                  form.status === s
                    ? statusStyles[s].badge + ' border-current'
                    : 'border-gray-200 bg-white text-gray-500 hover:border-gray-300'
                "
                @click="form.status = s"
              >
                {{ s }}
              </button>
            </div>
          </div>

          <!-- Order ID (optional) -->
          <div class="mt-4">
            <label class="mb-1.5 block text-sm font-medium text-gray-700">
              Order ID <span class="text-xs font-normal text-gray-400">(optional)</span>
            </label>
            <input
              v-model="form.order_id"
              type="text"
              placeholder="e.g. #1001"
              class="w-full rounded-lg border border-gray-200 bg-gray-50 px-3 py-2.5 text-sm text-gray-900 placeholder-gray-400 transition-colors focus:border-primary focus:bg-white focus:outline-none"
            />
          </div>

          <!-- Error -->
          <p v-if="formError" class="mt-4 rounded-lg bg-red-50 px-3 py-2 text-xs font-medium text-red-600">
            {{ formError }}
          </p>

          <!-- Actions -->
          <div class="mt-6 flex gap-3">
            <button
              class="flex-1 rounded-lg border border-gray-200 py-2.5 text-sm font-medium text-gray-700 transition-colors hover:bg-gray-50"
              @click="closeFormModal"
            >
              Cancel
            </button>
            <button
              class="flex flex-1 items-center justify-center gap-2 rounded-lg bg-primary py-2.5 text-sm font-bold text-white transition-all hover:bg-primary-dark active:scale-95 disabled:opacity-50"
              :disabled="isSaving"
              @click="saveTable"
            >
              <svg
                v-if="isSaving"
                class="h-4 w-4 animate-spin"
                xmlns="http://www.w3.org/2000/svg"
                fill="none"
                viewBox="0 0 24 24"
              >
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
              </svg>
              {{ isEditing ? 'Save Changes' : 'Create Table' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- ============ DELETE CONFIRMATION MODAL ============ -->
    <Teleport to="body">
      <div
        v-if="showDeleteModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
        @click.self="closeDeleteModal"
      >
        <div class="w-full max-w-sm rounded-2xl bg-white p-6 shadow-xl">
          <div class="flex items-center gap-3">
            <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-red-100">
              <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-red-600">
                <path d="M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/>
              </svg>
            </div>
            <div>
              <h3 class="text-lg font-bold text-gray-900">Delete Table</h3>
              <p class="text-sm text-gray-500">
                Are you sure you want to delete <strong>{{ tableToDelete?.table_id }}</strong>? This action cannot be undone.
              </p>
            </div>
          </div>
          <div class="mt-6 flex gap-3">
            <button
              class="flex-1 rounded-lg border border-gray-200 py-2.5 text-sm font-medium text-gray-700 transition-colors hover:bg-gray-50"
              @click="closeDeleteModal"
            >
              Cancel
            </button>
            <button
              class="flex flex-1 items-center justify-center gap-2 rounded-lg bg-red-600 py-2.5 text-sm font-bold text-white transition-all hover:bg-red-700 active:scale-95 disabled:opacity-50"
              :disabled="isDeleting"
              @click="deleteTable"
            >
              <svg
                v-if="isDeleting"
                class="h-4 w-4 animate-spin"
                xmlns="http://www.w3.org/2000/svg"
                fill="none"
                viewBox="0 0 24 24"
              >
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
              </svg>
              {{ isDeleting ? 'Deleting...' : 'Delete' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- ============ TOAST ============ -->
    <Teleport to="body">
      <Transition name="toast">
        <div
          v-if="toast"
          class="fixed bottom-6 left-1/2 z-50 -translate-x-1/2 transform rounded-lg px-6 py-3 text-sm font-medium text-white shadow-lg"
          :class="toast.type === 'success' ? 'bg-success-dark' : 'bg-red-600'"
        >
          {{ toast.message }}
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<style scoped>
.toast-enter-active {
  transition: all 0.3s ease-out;
}
.toast-leave-active {
  transition: all 0.2s ease-in;
}
.toast-enter-from {
  opacity: 0;
  transform: translate(-50%, 20px);
}
.toast-leave-to {
  opacity: 0;
  transform: translate(-50%, 10px);
}
</style>
