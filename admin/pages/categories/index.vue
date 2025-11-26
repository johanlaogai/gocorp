<script setup lang="ts">
definePageMeta({ middleware: 'auth' })

const { $api } = useNuxtApp()
const categories = ref([])
const loading = ref(true)
const showModal = ref(false)
const editingCategory = ref<any>(null)
const form = ref({ name: '', slug: '', parent_id: 0, sort: 0 })

const fetchCategories = async () => {
  loading.value = true
  try {
    const { data } = await $api('/admin/categories')
    categories.value = data || []
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

const openModal = (category?: any) => {
  if (category) {
    editingCategory.value = category
    form.value = { ...category }
  } else {
    editingCategory.value = null
    form.value = { name: '', slug: '', parent_id: 0, sort: 0 }
  }
  showModal.value = true
}

const saveCategory = async () => {
  try {
    if (editingCategory.value) {
      await $api(`/admin/categories/${editingCategory.value.id}`, { method: 'PUT', body: form.value })
    } else {
      await $api('/admin/categories', { method: 'POST', body: form.value })
    }
    showModal.value = false
    fetchCategories()
  } catch (e) {
    console.error(e)
  }
}

const deleteCategory = async (id: number) => {
  if (!confirm('确定删除此分类？')) return
  try {
    await $api(`/admin/categories/${id}`, { method: 'DELETE' })
    fetchCategories()
  } catch (e) {
    console.error(e)
  }
}

onMounted(fetchCategories)
</script>

<template>
  <div>
    <div class="flex justify-between items-center mb-6">
      <h1 class="text-2xl font-bold">分类管理</h1>
      <button @click="openModal()" class="px-4 py-2 bg-primary text-white rounded-lg hover:bg-primary/90">
        添加分类
      </button>
    </div>

    <div class="bg-white rounded-lg shadow overflow-hidden">
      <table class="w-full">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">名称</th>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">Slug</th>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">排序</th>
            <th class="px-4 py-3 text-right text-sm font-medium text-gray-500">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y">
          <tr v-if="loading">
            <td colspan="4" class="px-4 py-8 text-center text-gray-500">加载中...</td>
          </tr>
          <tr v-else-if="categories.length === 0">
            <td colspan="4" class="px-4 py-8 text-center text-gray-500">暂无数据</td>
          </tr>
          <tr v-for="cat in categories" :key="cat.id" class="hover:bg-gray-50">
            <td class="px-4 py-3">{{ cat.name }}</td>
            <td class="px-4 py-3 text-gray-500">{{ cat.slug }}</td>
            <td class="px-4 py-3">{{ cat.sort }}</td>
            <td class="px-4 py-3 text-right space-x-2">
              <button @click="openModal(cat)" class="text-blue-600 hover:underline">编辑</button>
              <button @click="deleteCategory(cat.id)" class="text-red-600 hover:underline">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div class="bg-white rounded-lg p-6 w-full max-w-md">
        <h2 class="text-xl font-bold mb-4">{{ editingCategory ? '编辑分类' : '添加分类' }}</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium mb-1">名称</label>
            <input v-model="form.name" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">Slug</label>
            <input v-model="form.slug" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">排序</label>
            <input v-model.number="form.sort" type="number" class="w-full px-3 py-2 border rounded-lg" />
          </div>
        </div>
        <div class="flex justify-end gap-2 mt-6">
          <button @click="showModal = false" class="px-4 py-2 border rounded-lg">取消</button>
          <button @click="saveCategory" class="px-4 py-2 bg-primary text-white rounded-lg">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>
