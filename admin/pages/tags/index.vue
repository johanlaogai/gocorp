<script setup lang="ts">
definePageMeta({ middleware: 'auth' })

const { $api } = useNuxtApp()
const tags = ref([])
const loading = ref(true)
const showModal = ref(false)
const editingTag = ref<any>(null)
const form = ref({ name: '', slug: '' })

const fetchTags = async () => {
  loading.value = true
  try {
    const { data } = await $api('/admin/tags')
    tags.value = data || []
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

const openModal = (tag?: any) => {
  if (tag) {
    editingTag.value = tag
    form.value = { name: tag.name, slug: tag.slug }
  } else {
    editingTag.value = null
    form.value = { name: '', slug: '' }
  }
  showModal.value = true
}

const saveTag = async () => {
  try {
    if (editingTag.value) {
      await $api(`/admin/tags/${editingTag.value.id}`, { method: 'PUT', body: form.value })
    } else {
      await $api('/admin/tags', { method: 'POST', body: form.value })
    }
    showModal.value = false
    fetchTags()
  } catch (e) {
    console.error(e)
  }
}

const deleteTag = async (id: number) => {
  if (!confirm('确定删除此标签？')) return
  try {
    await $api(`/admin/tags/${id}`, { method: 'DELETE' })
    fetchTags()
  } catch (e) {
    console.error(e)
  }
}

onMounted(fetchTags)
</script>

<template>
  <div>
    <div class="flex justify-between items-center mb-6">
      <h1 class="text-2xl font-bold">标签管理</h1>
      <button @click="openModal()" class="px-4 py-2 bg-primary text-white rounded-lg hover:bg-primary/90">
        添加标签
      </button>
    </div>

    <div class="bg-white rounded-lg shadow overflow-hidden">
      <table class="w-full">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">名称</th>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">Slug</th>
            <th class="px-4 py-3 text-right text-sm font-medium text-gray-500">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y">
          <tr v-if="loading">
            <td colspan="3" class="px-4 py-8 text-center text-gray-500">加载中...</td>
          </tr>
          <tr v-else-if="tags.length === 0">
            <td colspan="3" class="px-4 py-8 text-center text-gray-500">暂无数据</td>
          </tr>
          <tr v-for="tag in tags" :key="tag.id" class="hover:bg-gray-50">
            <td class="px-4 py-3">{{ tag.name }}</td>
            <td class="px-4 py-3 text-gray-500">{{ tag.slug }}</td>
            <td class="px-4 py-3 text-right space-x-2">
              <button @click="openModal(tag)" class="text-blue-600 hover:underline">编辑</button>
              <button @click="deleteTag(tag.id)" class="text-red-600 hover:underline">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div class="bg-white rounded-lg p-6 w-full max-w-md">
        <h2 class="text-xl font-bold mb-4">{{ editingTag ? '编辑标签' : '添加标签' }}</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium mb-1">名称</label>
            <input v-model="form.name" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">Slug</label>
            <input v-model="form.slug" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
        </div>
        <div class="flex justify-end gap-2 mt-6">
          <button @click="showModal = false" class="px-4 py-2 border rounded-lg">取消</button>
          <button @click="saveTag" class="px-4 py-2 bg-primary text-white rounded-lg">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>
