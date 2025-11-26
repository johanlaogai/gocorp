<script setup lang="ts">
definePageMeta({ middleware: 'auth' })

const { $api } = useNuxtApp()
const inquiries = ref([])
const loading = ref(true)
const selectedInquiry = ref<any>(null)

const fetchInquiries = async () => {
  loading.value = true
  try {
    const { data } = await $api('/admin/inquiries')
    inquiries.value = data?.list || []
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

const updateStatus = async (id: number, status: string) => {
  try {
    await $api(`/admin/inquiries/${id}`, { method: 'PUT', body: { status } })
    fetchInquiries()
  } catch (e) {
    console.error(e)
  }
}

const deleteInquiry = async (id: number) => {
  if (!confirm('确定删除此咨询？')) return
  try {
    await $api(`/admin/inquiries/${id}`, { method: 'DELETE' })
    fetchInquiries()
  } catch (e) {
    console.error(e)
  }
}

const statusText = (status: string) => {
  const map: Record<string, string> = { pending: '待处理', processing: '处理中', completed: '已完成' }
  return map[status] || '未知'
}

const statusClass = (status: string) => {
  const map: Record<string, string> = { 
    pending: 'bg-yellow-100 text-yellow-800', 
    processing: 'bg-blue-100 text-blue-800', 
    completed: 'bg-green-100 text-green-800' 
  }
  return map[status] || 'bg-gray-100 text-gray-800'
}

onMounted(fetchInquiries)
</script>

<template>
  <div>
    <div class="flex justify-between items-center mb-6">
      <h1 class="text-2xl font-bold">咨询管理</h1>
    </div>

    <div class="bg-white rounded-lg shadow overflow-hidden">
      <table class="w-full">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">姓名</th>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">邮箱</th>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">电话</th>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">状态</th>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">时间</th>
            <th class="px-4 py-3 text-right text-sm font-medium text-gray-500">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y">
          <tr v-if="loading">
            <td colspan="6" class="px-4 py-8 text-center text-gray-500">加载中...</td>
          </tr>
          <tr v-else-if="inquiries.length === 0">
            <td colspan="6" class="px-4 py-8 text-center text-gray-500">暂无数据</td>
          </tr>
          <tr v-for="item in inquiries" :key="item.id" class="hover:bg-gray-50">
            <td class="px-4 py-3">{{ item.name }}</td>
            <td class="px-4 py-3">{{ item.email }}</td>
            <td class="px-4 py-3">{{ item.phone || '-' }}</td>
            <td class="px-4 py-3">
              <span :class="statusClass(item.status)" class="px-2 py-1 text-xs rounded-full">
                {{ statusText(item.status) }}
              </span>
            </td>
            <td class="px-4 py-3 text-gray-500">{{ item.created_at }}</td>
            <td class="px-4 py-3 text-right space-x-2">
              <button @click="selectedInquiry = item" class="text-blue-600 hover:underline">查看</button>
              <button @click="deleteInquiry(item.id)" class="text-red-600 hover:underline">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Detail Modal -->
    <div v-if="selectedInquiry" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div class="bg-white rounded-lg p-6 w-full max-w-lg">
        <h2 class="text-xl font-bold mb-4">咨询详情</h2>
        <div class="space-y-3">
          <p><strong>姓名:</strong> {{ selectedInquiry.name }}</p>
          <p><strong>邮箱:</strong> {{ selectedInquiry.email }}</p>
          <p><strong>电话:</strong> {{ selectedInquiry.phone || '-' }}</p>
          <p><strong>公司:</strong> {{ selectedInquiry.company || '-' }}</p>
          <p><strong>内容:</strong></p>
          <p class="bg-gray-50 p-3 rounded">{{ selectedInquiry.message }}</p>
          <div>
            <strong>状态:</strong>
            <select v-model="selectedInquiry.status" @change="updateStatus(selectedInquiry.id, selectedInquiry.status)" 
              class="ml-2 px-2 py-1 border rounded">
              <option value="pending">待处理</option>
              <option value="processing">处理中</option>
              <option value="completed">已完成</option>
            </select>
          </div>
        </div>
        <div class="flex justify-end mt-6">
          <button @click="selectedInquiry = null" class="px-4 py-2 border rounded-lg">关闭</button>
        </div>
      </div>
    </div>
  </div>
</template>
