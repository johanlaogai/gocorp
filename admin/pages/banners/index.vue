<script setup lang="ts">
definePageMeta({ middleware: 'auth' })

const { $api } = useNuxtApp()
const banners = ref([])
const loading = ref(true)
const showModal = ref(false)
const editingBanner = ref<any>(null)
const form = ref({ title: '', image: '', link: '', sort: 0, is_active: true })

const fetchBanners = async () => {
  loading.value = true
  try {
    const { data } = await $api('/admin/banners')
    banners.value = data?.list || []
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

const openModal = (banner?: any) => {
  if (banner) {
    editingBanner.value = banner
    form.value = {
      title: banner.title || '',
      image: banner.image || '',
      link: banner.link || '',
      sort: banner.sort ?? 0,
      is_active: banner.is_active ?? true
    }
  } else {
    editingBanner.value = null
    form.value = { title: '', image: '', link: '', sort: 0, is_active: true }
  }
  showModal.value = true
}

const saveBanner = async () => {
  try {
    if (editingBanner.value) {
      await $api(`/admin/banners/${editingBanner.value.id}`, { method: 'PUT', body: form.value })
    } else {
      await $api('/admin/banners', { method: 'POST', body: form.value })
    }
    showModal.value = false
    fetchBanners()
  } catch (e) {
    console.error(e)
  }
}

const deleteBanner = async (id: number) => {
  if (!confirm('确定删除此Banner？')) return
  try {
    await $api(`/admin/banners/${id}`, { method: 'DELETE' })
    fetchBanners()
  } catch (e) {
    console.error(e)
  }
}

onMounted(fetchBanners)
</script>

<template>
  <div>
    <div class="flex justify-between items-center mb-6">
      <h1 class="text-2xl font-bold">Banner管理</h1>
      <button @click="openModal()" class="px-4 py-2 bg-primary text-white rounded-lg hover:bg-primary/90">
        添加Banner
      </button>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      <div v-if="loading" class="col-span-full text-center py-8 text-gray-500">加载中...</div>
      <div v-else-if="banners.length === 0" class="col-span-full text-center py-8 text-gray-500">暂无数据</div>
      <div v-for="banner in banners" :key="banner.id" class="bg-white rounded-lg shadow overflow-hidden">
        <div class="aspect-video bg-gray-100 flex items-center justify-center">
          <img v-if="banner.image" :src="banner.image" :alt="banner.title" class="w-full h-full object-cover" />
          <span v-else class="text-gray-400">无图片</span>
        </div>
        <div class="p-4">
          <h3 class="font-medium">{{ banner.title || '无标题' }}</h3>
          <p class="text-sm text-gray-500 mt-1">排序: {{ banner.sort }}</p>
          <div class="flex justify-between items-center mt-3">
            <span :class="banner.is_active ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800'" 
              class="px-2 py-1 text-xs rounded-full">
              {{ banner.is_active ? '启用' : '禁用' }}
            </span>
            <div class="space-x-2">
              <button @click="openModal(banner)" class="text-blue-600 hover:underline text-sm">编辑</button>
              <button @click="deleteBanner(banner.id)" class="text-red-600 hover:underline text-sm">删除</button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div class="bg-white rounded-lg p-6 w-full max-w-md">
        <h2 class="text-xl font-bold mb-4">{{ editingBanner ? '编辑Banner' : '添加Banner' }}</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium mb-1">标题</label>
            <input v-model="form.title" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">图片URL</label>
            <input v-model="form.image" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">链接</label>
            <input v-model="form.link" type="text" class="w-full px-3 py-2 border rounded-lg" />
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
          <button @click="saveBanner" class="px-4 py-2 bg-primary text-white rounded-lg">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>
