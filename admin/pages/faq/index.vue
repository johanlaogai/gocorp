<script setup lang="ts">
definePageMeta({ middleware: 'auth' })

const { $api } = useNuxtApp()
const faqs = ref([])
const loading = ref(true)
const showModal = ref(false)
const editingFaq = ref<any>(null)
const form = ref({ question: '', answer: '', sort: 0, is_active: true })

const fetchFaqs = async () => {
  loading.value = true
  try {
    const { data } = await $api('/admin/faq')
    faqs.value = data?.list || []
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

const openModal = (faq?: any) => {
  if (faq) {
    editingFaq.value = faq
    form.value = {
      question: faq.question || '',
      answer: faq.answer || '',
      sort: faq.sort ?? 0,
      is_active: faq.is_active ?? true
    }
  } else {
    editingFaq.value = null
    form.value = { question: '', answer: '', sort: 0, is_active: true }
  }
  showModal.value = true
}

const saveFaq = async () => {
  try {
    if (editingFaq.value) {
      await $api(`/admin/faq/${editingFaq.value.id}`, { method: 'PUT', body: form.value })
    } else {
      await $api('/admin/faq', { method: 'POST', body: form.value })
    }
    showModal.value = false
    fetchFaqs()
  } catch (e) {
    console.error(e)
  }
}

const deleteFaq = async (id: number) => {
  if (!confirm('确定删除此FAQ？')) return
  try {
    await $api(`/admin/faq/${id}`, { method: 'DELETE' })
    fetchFaqs()
  } catch (e) {
    console.error(e)
  }
}

onMounted(fetchFaqs)
</script>

<template>
  <div>
    <div class="flex justify-between items-center mb-6">
      <h1 class="text-2xl font-bold">FAQ管理</h1>
      <button @click="openModal()" class="px-4 py-2 bg-primary text-white rounded-lg hover:bg-primary/90">
        添加FAQ
      </button>
    </div>

    <div class="bg-white rounded-lg shadow overflow-hidden">
      <table class="w-full">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">问题</th>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">排序</th>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">状态</th>
            <th class="px-4 py-3 text-right text-sm font-medium text-gray-500">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y">
          <tr v-if="loading">
            <td colspan="4" class="px-4 py-8 text-center text-gray-500">加载中...</td>
          </tr>
          <tr v-else-if="faqs.length === 0">
            <td colspan="4" class="px-4 py-8 text-center text-gray-500">暂无数据</td>
          </tr>
          <tr v-for="faq in faqs" :key="faq.id" class="hover:bg-gray-50">
            <td class="px-4 py-3">{{ faq.question }}</td>
            <td class="px-4 py-3">{{ faq.sort }}</td>
            <td class="px-4 py-3">
              <span :class="faq.is_active ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800'" 
                class="px-2 py-1 text-xs rounded-full">
                {{ faq.is_active ? '启用' : '禁用' }}
              </span>
            </td>
            <td class="px-4 py-3 text-right space-x-2">
              <button @click="openModal(faq)" class="text-blue-600 hover:underline">编辑</button>
              <button @click="deleteFaq(faq.id)" class="text-red-600 hover:underline">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div class="bg-white rounded-lg p-6 w-full max-w-lg">
        <h2 class="text-xl font-bold mb-4">{{ editingFaq ? '编辑FAQ' : '添加FAQ' }}</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium mb-1">问题</label>
            <input v-model="form.question" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">答案</label>
            <textarea v-model="form.answer" rows="4" class="w-full px-3 py-2 border rounded-lg"></textarea>
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">排序</label>
            <input v-model.number="form.sort" type="number" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="flex items-center gap-2">
              <input v-model="form.is_active" type="checkbox" />
              <span>启用</span>
            </label>
          </div>
        </div>
        <div class="flex justify-end gap-2 mt-6">
          <button @click="showModal = false" class="px-4 py-2 border rounded-lg">取消</button>
          <button @click="saveFaq" class="px-4 py-2 bg-primary text-white rounded-lg">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>
