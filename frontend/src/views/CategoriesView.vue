<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { usePosStore } from '../stores/pos'
import type { Category } from '../types/api'

const pos = usePosStore()

// ---- Create ----
const isSubmitting = ref(false)
const formError = ref('')
const newCategory = reactive({ name: '' })

// ---- Edit ----
const showEditModal = ref(false)
const editingCategory = ref<Category | null>(null)
const editName = ref('')
const isEditing = ref(false)
const editError = ref('')

async function submitCategory() {
  formError.value = ''

  if (!newCategory.name.trim()) {
    formError.value = 'Category name is required.'
    return
  }

  isSubmitting.value = true
  try {
    await pos.createCategory(newCategory.name.trim())
    newCategory.name = ''
  } catch (err) {
    console.error('Failed to create category:', err)
    formError.value = 'Failed to add category. Please try again.'
  } finally {
    isSubmitting.value = false
  }
}

function openEditModal(cat: Category) {
  editingCategory.value = cat
  editName.value = cat.name
  editError.value = ''
  showEditModal.value = true
}

function closeEditModal() {
  showEditModal.value = false
  editingCategory.value = null
  editName.value = ''
  editError.value = ''
}

async function saveEdit() {
  if (!editingCategory.value) return
  if (!editName.value.trim()) {
    editError.value = 'Category name is required.'
    return
  }
  isEditing.value = true
  editError.value = ''
  try {
    await pos.updateCategory(editingCategory.value.id, editName.value.trim())
    closeEditModal()
  } catch (err: any) {
    editError.value = err?.message || 'Failed to update category.'
  } finally {
    isEditing.value = false
  }
}

async function removeCategory(id: number, name: string) {
  if (!confirm(`Are you sure you want to delete "${name}"?`)) return
  try {
    await pos.deleteCategory(id)
  } catch (err) {
    console.error('Failed to delete category:', err)
    alert('Failed to delete category. It may have linked menu items.')
  }
}

onMounted(() => {
  pos.loadCategories()
})
</script>

<template>
  <div>
    <h1 class="text-2xl font-bold text-gray-900">Categories</h1>
    <p class="mt-1 text-sm text-gray-500">Manage your menu categories.</p>

    <!-- Add Category Form -->
    <div class="mt-6 rounded-2xl border border-gray-100 bg-surface p-6 shadow-sm">
      <h2 class="text-sm font-semibold text-gray-900">Add New Category</h2>
      <div class="mt-3 flex gap-3">
        <input
          v-model="newCategory.name"
          type="text"
          placeholder="Category name"
          class="flex-1 rounded-xl border border-gray-200 bg-gray-50 px-3 py-2.5 text-sm text-gray-700 placeholder-gray-400 focus:border-primary focus:outline-none focus:ring-2 focus:ring-primary/20"
          @keydown.enter="submitCategory"
        />
        <button
          class="rounded-xl bg-primary px-4 py-2 text-sm font-bold text-white hover:bg-primary-dark active:scale-[0.98] transition-all disabled:cursor-not-allowed disabled:opacity-50"
          :disabled="isSubmitting"
          @click="submitCategory"
        >
          {{ isSubmitting ? 'Saving...' : 'Add' }}
        </button>
      </div>
      <p v-if="formError" class="mt-2 text-sm text-red-600">{{ formError }}</p>
    </div>

    <!-- Categories List -->
    <div class="mt-6 overflow-hidden rounded-2xl border border-gray-100 bg-surface shadow-sm">
      <div v-if="pos.isLoadingCategories" class="py-8 text-center text-sm text-gray-500">
        Loading categories...
      </div>

      <table v-else class="min-w-full divide-y divide-gray-200">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">ID</th>
            <th class="px-6 py-3 text-left text-xs font-medium uppercase tracking-wider text-gray-500">Name</th>
            <th class="px-6 py-3 text-right text-xs font-medium uppercase tracking-wider text-gray-500">Actions</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-200 bg-white">
          <tr v-for="cat in pos.categories" :key="cat.id">
            <td class="px-6 py-4 text-sm text-gray-500">{{ cat.id }}</td>
            <td class="px-6 py-4 text-sm font-medium text-gray-900">{{ cat.name }}</td>
            <td class="px-6 py-4 text-right">
              <div class="flex justify-end gap-2">
                <button
                  class="rounded-lg px-2.5 py-1.5 text-xs font-medium text-primary hover:bg-primary-light transition-colors"
                  @click="openEditModal(cat)"
                >
                  Edit
                </button>
                <button
                  class="rounded-lg px-2.5 py-1.5 text-xs font-medium text-red-500 hover:bg-red-50 transition-colors"
                  @click="removeCategory(cat.id, cat.name)"
                >
                  Delete
                </button>
              </div>
            </td>
          </tr>
          <tr v-if="pos.categories.length === 0">
            <td colspan="3" class="px-6 py-8 text-center text-sm text-gray-500">
              No categories found.
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Edit Category Modal -->
    <Teleport to="body">
      <div
        v-if="showEditModal"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
        @click.self="closeEditModal"
      >
        <div class="w-full max-w-sm rounded-2xl bg-white p-6 shadow-xl">
          <h3 class="text-lg font-bold text-gray-900">Edit Category</h3>
          <p class="mt-1 text-sm text-gray-500">
            Rename "{{ editingCategory?.name }}"
          </p>

          <div class="mt-5">
            <label class="mb-1.5 block text-sm font-medium text-gray-700">Category Name</label>
            <input
              v-model="editName"
              type="text"
              placeholder="Category name"
              class="w-full rounded-xl border border-gray-200 bg-gray-50 px-3 py-2.5 text-sm text-gray-900 placeholder-gray-400 transition-colors focus:border-primary focus:bg-white focus:outline-none focus:ring-2 focus:ring-primary-light"
              @keydown.enter="saveEdit"
            />
          </div>

          <p v-if="editError" class="mt-3 rounded-lg bg-red-50 px-3 py-2 text-xs font-medium text-red-600">
            {{ editError }}
          </p>

          <div class="mt-5 flex gap-3">
            <button
              class="flex-1 rounded-xl border border-gray-200 py-2.5 text-sm font-medium text-gray-700 transition-colors hover:bg-gray-50"
              @click="closeEditModal"
            >
              Cancel
            </button>
            <button
              class="flex flex-1 items-center justify-center gap-2 rounded-xl bg-primary py-2.5 text-sm font-bold text-white transition-all hover:bg-primary-dark active:scale-95 disabled:opacity-50"
              :disabled="isEditing"
              @click="saveEdit"
            >
              <svg
                v-if="isEditing"
                class="h-4 w-4 animate-spin"
                xmlns="http://www.w3.org/2000/svg"
                fill="none"
                viewBox="0 0 24 24"
              >
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path>
              </svg>
              {{ isEditing ? 'Saving...' : 'Save Changes' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>
