<script setup lang="ts">
definePageMeta({ middleware: 'auth' })

const { $api } = useNuxtApp()
const reviews = ref([])
const loading = ref(true)
const showModal = ref(false)
const editingReview = ref<any>(null)
const form = ref({ name: '', company: '', content: '', rating: 5, avatar: '', is_approved: true, is_featured: false })

const fetchReviews = async () => {
  loading.value = true
  try {
    const { data } = await $api('/admin/reviews')
    reviews.value = data?.list || []
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

const openModal = (review?: any) => {
  if (review) {
    editingReview.value = review
    form.value = { ...review }
  } else {
    editingReview.value = null
    form.value = { name: '', company: '', content: '', rating: 5, avatar: '', is_approved: true, is_featured: false }
  }
  showModal.value = true
}

const saveReview = async () => {
  try {
    if (editingReview.value) {
      await $api(`/admin/reviews/${editingReview.value.id}`, { method: 'PUT', body: form.value })
    } else {
      await $api('/admin/reviews', { method: 'POST', body: form.value })
    }
    showModal.value = false
    fetchReviews()
  } catch (e) {
    console.error(e)
  }
}

const deleteReview = async (id: number) => {
  if (!confirm('确定删除此评价？')) return
  try {
    await $api(`/admin/reviews/${id}`, { method: 'DELETE' })
    fetchReviews()
  } catch (e) {
    console.error(e)
  }
}

onMounted(fetchReviews)
</script>

<template>
  <div>
    <div class="flex justify-between items-center mb-6">
      <h1 class="text-2xl font-bold">评价管理</h1>
      <button @click="openModal()" class="px-4 py-2 bg-primary text-white rounded-lg hover:bg-primary/90">
        添加评价
      </button>
    </div>

    <div class="bg-white rounded-lg shadow overflow-hidden">
      <table class="w-full">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">客户</th>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">公司</th>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">评分</th>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">状态</th>
            <th class="px-4 py-3 text-right text-sm font-medium text-gray-500">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y">
          <tr v-if="loading">
            <td colspan="5" class="px-4 py-8 text-center text-gray-500">加载中...</td>
          </tr>
          <tr v-else-if="reviews.length === 0">
            <td colspan="5" class="px-4 py-8 text-center text-gray-500">暂无数据</td>
          </tr>
          <tr v-for="review in reviews" :key="review.id" class="hover:bg-gray-50">
            <td class="px-4 py-3">{{ review.name }}</td>
            <td class="px-4 py-3">{{ review.company || '-' }}</td>
            <td class="px-4 py-3">
              <span class="text-yellow-500">{{ '★'.repeat(review.rating) }}</span>
            </td>
            <td class="px-4 py-3">
              <span :class="review.is_approved ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800'" 
                class="px-2 py-1 text-xs rounded-full">
                {{ review.is_approved ? '已发布' : '待审核' }}
              </span>
            </td>
            <td class="px-4 py-3 text-right space-x-2">
              <button @click="openModal(review)" class="text-blue-600 hover:underline">编辑</button>
              <button @click="deleteReview(review.id)" class="text-red-600 hover:underline">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div class="bg-white rounded-lg p-6 w-full max-w-md">
        <h2 class="text-xl font-bold mb-4">{{ editingReview ? '编辑评价' : '添加评价' }}</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium mb-1">客户姓名</label>
            <input v-model="form.name" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">公司</label>
            <input v-model="form.company" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">评分</label>
            <select v-model.number="form.rating" class="w-full px-3 py-2 border rounded-lg">
              <option :value="5">5星</option>
              <option :value="4">4星</option>
              <option :value="3">3星</option>
              <option :value="2">2星</option>
              <option :value="1">1星</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">评价内容</label>
            <textarea v-model="form.content" rows="3" class="w-full px-3 py-2 border rounded-lg"></textarea>
          </div>
          <div>
            <label class="flex items-center gap-2">
              <input v-model="form.is_approved" type="checkbox" />
              <span>审核通过</span>
            </label>
          </div>
          <div>
            <label class="flex items-center gap-2">
              <input v-model="form.is_featured" type="checkbox" />
              <span>精选评价</span>
            </label>
          </div>
        </div>
        <div class="flex justify-end gap-2 mt-6">
          <button @click="showModal = false" class="px-4 py-2 border rounded-lg">取消</button>
          <button @click="saveReview" class="px-4 py-2 bg-primary text-white rounded-lg">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>
