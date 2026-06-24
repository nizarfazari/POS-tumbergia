<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { usePosStore } from '../stores/pos'

const pos = usePosStore()

const isSubmitting = ref(false)
const formError = ref('')
const newCategory = reactive({ name: '' })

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
    <div class="mt-6 rounded-xl border border-gray-200 bg-white p-6 shadow-sm">
      <h2 class="text-sm font-semibold text-gray-900">Add New Category</h2>
      <div class="mt-3 flex gap-3">
        <input
          v-model="newCategory.name"
          type="text"
          placeholder="Category name"
          class="flex-1 rounded-lg border border-gray-200 bg-gray-50 px-3 py-2 text-sm text-gray-700 placeholder-gray-400 focus:border-slate-500 focus:outline-none"
          @keydown.enter="submitCategory"
        />
        <button
          class="rounded-lg bg-slate-900 px-4 py-2 text-sm font-bold text-white hover:bg-slate-800 disabled:cursor-not-allowed disabled:opacity-50"
          :disabled="isSubmitting"
          @click="submitCategory"
        >
          {{ isSubmitting ? 'Saving...' : 'Add' }}
        </button>
      </div>
      <p v-if="formError" class="mt-2 text-sm text-red-600">{{ formError }}</p>
    </div>

    <!-- Categories List -->
    <div class="mt-6 overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm">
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
              <button
                class="text-sm font-medium text-red-600 hover:text-red-800"
                @click="removeCategory(cat.id, cat.name)"
              >
                Delete
              </button>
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
  </div>
</template>
