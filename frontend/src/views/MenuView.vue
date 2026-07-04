<script setup lang="ts">
import { ref, computed, onMounted, reactive, onUnmounted } from 'vue'
import { usePosStore } from '../stores/pos'
import type { CreateMenuItemRequest, UpdateMenuItemRequest } from '../api/menu'
import type { MenuItem } from '../types/api'

// FilePond
import vueFilePond, { type FilePond as FilePondInstance } from 'vue-filepond'
import 'filepond/dist/filepond.min.css'
import 'filepond-plugin-image-preview/dist/filepond-plugin-image-preview.min.css'

// Register plugins
import FilePondPluginImagePreview from 'filepond-plugin-image-preview'
import FilePondPluginFileValidateType from 'filepond-plugin-file-validate-type'
import FilePondPluginFileValidateSize from 'filepond-plugin-file-validate-size'
import FilePondPluginImageExifOrientation from 'filepond-plugin-image-exif-orientation'

const FilePond = vueFilePond(
  FilePondPluginImagePreview,
  FilePondPluginFileValidateType,
  FilePondPluginFileValidateSize,
  FilePondPluginImageExifOrientation,
)

const pos = usePosStore()

const selectedCategory = ref('All')
const showModal = ref(false)
const isSubmitting = ref(false)
const formError = ref('')

const modalMode = ref<'create' | 'edit'>('create')
const editingItem = ref<MenuItem | null>(null)

const form = reactive({
  name: '',
  category_id: 0,
  price: 0,
  status: 'Available',
  is_favorite: false,
})

const categoryList = computed(() => {
  const list = pos.categories.map((c) => c.name)
  return ['All', ...list]
})

const filteredItems = computed(() => {
  if (selectedCategory.value === 'All') return pos.menuItems
  return pos.menuItems.filter((item) => item.category?.name === selectedCategory.value)
})

function formatRupiah(amount: number): string {
  return 'Rp ' + amount.toLocaleString('id-ID')
}

// ---- FilePond state ----
const pondRef = ref<FilePondInstance | null>(null)
const selectedFile = ref<File | null>(null)
const existingImageUrl = ref<string | null>(null)
const imageRemoved = ref(false)
const uploadError = ref('')

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api'
const BASE_URL = API_BASE_URL.replace('/api', '')

function getImageUrl(path?: string): string {
  if (!path) return ''
  if (path.startsWith('http')) return path
  return `${BASE_URL}${path}`
}

// FilePond event handlers
function handlePondInit() {
  // Pond initialized
}

function handleAddFile(_error: unknown, file: { file: File }) {
  uploadError.value = ''
  selectedFile.value = file.file
  imageRemoved.value = false
}

function handleRemoveFile() {
  selectedFile.value = null
  if (editingItem.value?.image) {
    imageRemoved.value = true
  }
}

// ---- Delete confirmation ----
const showDeleteConfirm = ref(false)
const deletingItem = ref<MenuItem | null>(null)
const isDeleting = ref(false)
const deleteError = ref('')

function confirmDelete(item: MenuItem) {
  deletingItem.value = item
  deleteError.value = ''
  showDeleteConfirm.value = true
}

function cancelDelete() {
  showDeleteConfirm.value = false
  deletingItem.value = null
  deleteError.value = ''
}

async function executeDelete() {
  if (!deletingItem.value) return
  isDeleting.value = true
  deleteError.value = ''
  try {
    await pos.deleteMenuItem(deletingItem.value.id)
    showDeleteConfirm.value = false
    deletingItem.value = null
  } catch (err: any) {
    deleteError.value = err?.message || 'Gagal menghapus item'
  } finally {
    isDeleting.value = false
  }
}

// ---- Modal operations ----
function resetPondFiles() {
  if (pondRef.value) {
    pondRef.value.removeFiles()
  }
  selectedFile.value = null
  uploadError.value = ''
}

function openCreateModal() {
  modalMode.value = 'create'
  editingItem.value = null
  formError.value = ''
  existingImageUrl.value = null
  imageRemoved.value = false
  resetPondFiles()

  form.name = ''
  form.category_id = pos.categories[0]?.id ?? 0
  form.price = 0
  form.status = 'Available'
  form.is_favorite = false

  showModal.value = true
}

function openEditModal(item: MenuItem) {
  modalMode.value = 'edit'
  editingItem.value = item
  formError.value = ''
  imageRemoved.value = false
  resetPondFiles()

  form.name = item.name
  form.category_id = item.category_id
  form.price = item.price
  form.status = item.status
  form.is_favorite = item.is_favorite

  if (item.image) {
    existingImageUrl.value = getImageUrl(item.image)
  } else {
    existingImageUrl.value = null
  }

  showModal.value = true
}

function closeModal() {
  showModal.value = false
  editingItem.value = null
  existingImageUrl.value = null
  resetPondFiles()
}

async function submitForm() {
  formError.value = ''

  if (!form.name.trim()) {
    formError.value = 'Name is required.'
    return
  }
  if (form.category_id <= 0) {
    formError.value = 'Please select a category.'
    return
  }
  if (form.price <= 0) {
    formError.value = 'Price must be greater than 0.'
    return
  }

  isSubmitting.value = true
  try {
    if (modalMode.value === 'create') {
      const payload: CreateMenuItemRequest = {
        name: form.name.trim(),
        category_id: form.category_id,
        price: form.price,
        status: form.status,
        is_favorite: form.is_favorite,
        image: selectedFile.value || undefined,
      }
      await pos.createMenuItem(payload)
    } else if (editingItem.value) {
      const payload: UpdateMenuItemRequest = {
        name: form.name.trim(),
        category_id: form.category_id,
        price: form.price,
        status: form.status,
        is_favorite: form.is_favorite,
        image: selectedFile.value || undefined,
        remove_image: imageRemoved.value || undefined,
      }
      await pos.updateMenuItem(editingItem.value.id, payload)
    }
    closeModal()
  } catch (err) {
    console.error('Failed to save menu item:', err)
    formError.value = 'Failed to save item. Please try again.'
  } finally {
    isSubmitting.value = false
  }
}

onMounted(() => {
  pos.loadMenu()
  pos.loadCategories()
})
</script>

<template>
  <div>
    <div class="flex items-center justify-between">
      <button
        class="rounded-xl bg-primary px-4 py-2 text-sm font-semibold text-white hover:bg-primary-dark active:scale-[0.98] transition-all"
        @click="openCreateModal"
      >
        + Add Item
      </button>
    </div>

    <div class="mt-4 flex flex-wrap gap-2">
      <button
        v-for="cat in categoryList"
        :key="cat"
        class="rounded-full px-3 py-1 text-sm font-medium transition-colors"
        :class="selectedCategory === cat ? 'bg-primary text-white' : 'bg-gray-100 text-gray-600 hover:bg-gray-200'"
        @click="selectedCategory = cat"
      >
        {{ cat }}
      </button>
    </div>

    <div v-if="pos.isLoadingMenu" class="mt-6 py-8 text-center text-sm text-gray-500">
      Loading menu items...
    </div>

    <div v-else class="mt-6 overflow-hidden rounded-2xl border border-gray-100 bg-surface shadow-sm">
      <table class="min-w-full divide-y divide-gray-200">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Image</th>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Name</th>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Category</th>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Price</th>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Status</th>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Favorite</th>
            <th class="px-6 py-3 text-right text-xs font-medium uppercase tracking-wider text-gray-500">Actions</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-200 bg-white">
          <tr v-for="item in filteredItems" :key="item.id" class="group hover:bg-gray-50">
            <td class="px-6 py-4">
              <img
                v-if="item.image"
                :src="getImageUrl(item.image)"
                :alt="item.name"
                class="h-12 w-12 rounded-lg object-cover"
              />
              <div v-else class="flex h-12 w-12 items-center justify-center rounded-lg bg-gray-100 text-xs text-gray-400">
                No img
              </div>
            </td>
            <td class="px-6 py-4 text-sm font-medium text-gray-900">{{ item.name }}</td>
            <td class="px-6 py-4 text-sm text-gray-500">{{ item.category?.name || 'Uncategorized' }}</td>
            <td class="px-6 py-4 text-sm font-medium text-gray-900">{{ formatRupiah(item.price) }}</td>
            <td class="px-6 py-4">
              <span
                class="inline-flex rounded-full px-2 py-1 text-xs font-medium"
                :class="item.status === 'Available' ? 'bg-success-light text-green-800' : 'bg-red-100 text-red-800'"
              >
                {{ item.status }}
              </span>
            </td>
            <td class="px-6 py-4">
              <span
                v-if="item.is_favorite"
                class="inline-flex rounded-full bg-primary-light px-2 py-1 text-xs font-medium text-primary-dark"
              >
                Favorite
              </span>
            </td>
            <td class="px-6 py-4 text-right">
              <div class="flex justify-end gap-2">
                <button
                  class="rounded-lg px-2.5 py-1.5 text-xs font-medium text-primary hover:bg-primary-light hover:text-primary transition-colors"
                  @click="openEditModal(item)"
                >
                  Edit
                </button>
                <button
                  class="rounded-lg px-2.5 py-1.5 text-xs font-medium text-red-500 hover:bg-red-50 hover:text-red-700 transition-colors"
                  @click="confirmDelete(item)"
                >
                  Delete
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Create / Edit Modal -->
    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
      <div class="w-full max-w-md rounded-xl bg-white p-6 shadow-xl max-h-[90vh] overflow-y-auto">
        <h3 class="text-lg font-bold text-gray-900">
          {{ modalMode === 'create' ? 'Add Menu Item' : 'Edit Menu Item' }}
        </h3>

        <div class="mt-4 space-y-4">
          <!-- Name -->
          <div>
            <label class="mb-1 block text-sm font-medium text-gray-700">Name</label>
            <input
              v-model="form.name"
              type="text"
              placeholder="Item name"
              class="w-full rounded-lg border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-700 placeholder-gray-400 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20"
            />
          </div>

          <!-- Category -->
          <div>
            <label class="mb-1 block text-sm font-medium text-gray-700">Category</label>
            <select
              v-model.number="form.category_id"
              class="w-full rounded-lg border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-700 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20"
            >
              <option v-for="cat in pos.categories" :key="cat.id" :value="cat.id">
                {{ cat.name }}
              </option>
            </select>
          </div>

          <!-- Price -->
          <div>
            <label class="mb-1 block text-sm font-medium text-gray-700">Price (Rp)</label>
            <input
              v-model.number="form.price"
              type="number"
              min="0"
              placeholder="0"
              class="w-full rounded-lg border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-700 placeholder-gray-400 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20"
            />
          </div>

          <!-- Status -->
          <div>
            <label class="mb-1 block text-sm font-medium text-gray-700">Status</label>
            <select
              v-model="form.status"
              class="w-full rounded-lg border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-700 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20"
            >
              <option value="Available">Available</option>
              <option value="Out of Stock">Out of Stock</option>
            </select>
          </div>

          <!-- Image Upload via FilePond -->
          <div>
            <label class="mb-1 block text-sm font-medium text-gray-700">Image</label>

            <!-- Existing image (edit mode) -->
            <div v-if="existingImageUrl && !imageRemoved && !selectedFile" class="mb-3">
              <div class="relative inline-block">
                <img
                  :src="existingImageUrl"
                  alt="Current"
                  class="h-28 w-28 rounded-xl object-cover border border-gray-200"
                />
                <button
                  class="absolute -top-2 -right-2 flex h-6 w-6 items-center justify-center rounded-full bg-red-500 text-white shadow hover:bg-red-600 transition-colors"
                  title="Remove image"
                  @click="imageRemoved = true; existingImageUrl = null"
                >
                  <svg class="h-3.5 w-3.5" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24">
                    <path d="M6 18L18 6M6 6l12 12" />
                  </svg>
                </button>
              </div>
              <p class="mt-1 text-xs text-gray-400">Current image · upload a new one to replace</p>
            </div>

            <FilePond
              ref="pondRef"
              name="image"
              :allow-multiple="false"
              :max-files="1"
              accepted-file-types="image/jpeg, image/png, image/webp"
              :max-file-size="'5MB'"
              :label-idle="'<span class=\'filepond--label-action\'>Choose an image</span> or drag &amp; drop'"
              :credits="false"
              :instant-upload="false"
              :server="null"
              @init="handlePondInit"
              @addfile="handleAddFile"
              @removefile="handleRemoveFile"
              class="!mb-0"
            />
            <p v-if="uploadError" class="mt-1 text-xs text-red-600">{{ uploadError }}</p>
          </div>

          <!-- Favorite -->
          <div class="flex items-center gap-2">
            <input
              id="isFavorite"
              v-model="form.is_favorite"
              type="checkbox"
              class="h-4 w-4 rounded border-gray-300 text-primary focus:ring-primary"
            />
            <label for="isFavorite" class="text-sm font-medium text-gray-700">Mark as Favorite</label>
          </div>
        </div>

        <p v-if="formError" class="mt-3 text-sm text-red-600">{{ formError }}</p>

        <div class="mt-6 flex gap-3">
          <button
            class="flex-1 rounded-xl border border-gray-200 py-2.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
            @click="closeModal"
          >
            Cancel
          </button>
          <button
            class="flex-1 rounded-xl bg-primary py-2.5 text-sm font-bold text-white hover:bg-primary-dark active:scale-[0.98] transition-all disabled:cursor-not-allowed disabled:opacity-50"
            :disabled="isSubmitting"
            @click="submitForm"
          >
            {{ isSubmitting ? 'Saving...' : (modalMode === 'create' ? 'Save' : 'Update') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Delete Confirmation Modal -->
    <div v-if="showDeleteConfirm" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
      <div class="w-full max-w-sm rounded-xl bg-white p-6 shadow-xl">
        <div class="flex items-center gap-3">
          <div class="flex h-10 w-10 items-center justify-center rounded-full bg-red-100">
            <svg class="h-5 w-5 text-red-600" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24">
              <path d="M12 9v2m0 4h.01M12 3l9.66 16.5H2.34L12 3z" />
            </svg>
          </div>
          <div>
            <h3 class="text-sm font-bold text-gray-900">Delete Item</h3>
            <p class="text-sm text-gray-500">
              Are you sure you want to delete "{{ deletingItem?.name }}"?
            </p>
          </div>
        </div>
        <p v-if="deleteError" class="mt-3 rounded-lg bg-red-50 px-3 py-2 text-xs font-medium text-red-700">
          {{ deleteError }}
        </p>
        <div class="mt-4 flex gap-3">
          <button
            class="flex-1 rounded-xl border border-gray-200 py-2.5 text-sm font-medium text-gray-700 hover:bg-gray-50"
            :disabled="isDeleting"
            @click="cancelDelete"
          >
            Cancel
          </button>
          <button
            class="flex-1 rounded-lg bg-red-600 py-2.5 text-sm font-bold text-white hover:bg-red-700 disabled:cursor-not-allowed disabled:opacity-50"
            :disabled="isDeleting"
            @click="executeDelete"
          >
            {{ isDeleting ? 'Deleting...' : 'Delete' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
