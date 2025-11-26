<script setup lang="ts">
definePageMeta({ middleware: 'auth' })

const { $api } = useNuxtApp()
const articles = ref([])
const loading = ref(true)
const searchQuery = ref('')

const fetchArticles = async () => {
  loading.value = true
  try {
    const { data } = await $api('/admin/articles', { params: { keyword: searchQuery.value } })
    articles.value = data?.list || []
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

const deleteArticle = async (id: number) => {
  if (!confirm('确定删除此文章？')) return
  try {
    await $api(`/admin/articles/${id}`, { method: 'DELETE' })
    fetchArticles()
  } catch (e) {
    console.error(e)
  }
}

onMounted(fetchArticles)
</script>

<template>
  <div>
    <div class="flex justify-between items-center mb-6">
      <h1 class="text-2xl font-bold">文章管理</h1>
      <NuxtLink to="/articles/create" class="px-4 py-2 bg-primary text-white rounded-lg hover:bg-primary/90">
        添加文章
      </NuxtLink>
    </div>

    <div class="mb-4">
      <input v-model="searchQuery" @keyup.enter="fetchArticles" type="text" placeholder="搜索文章..." 
        class="w-full max-w-md px-4 py-2 border rounded-lg" />
    </div>

    <div class="bg-white rounded-lg shadow overflow-hidden">
      <table class="w-full">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">标题</th>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">状态</th>
            <th class="px-4 py-3 text-left text-sm font-medium text-gray-500">创建时间</th>
            <th class="px-4 py-3 text-right text-sm font-medium text-gray-500">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y">
          <tr v-if="loading">
            <td colspan="4" class="px-4 py-8 text-center text-gray-500">加载中...</td>
          </tr>
          <tr v-else-if="articles.length === 0">
            <td colspan="4" class="px-4 py-8 text-center text-gray-500">暂无数据</td>
          </tr>
          <tr v-for="article in articles" :key="article.id" class="hover:bg-gray-50">
            <td class="px-4 py-3">{{ article.title }}</td>
            <td class="px-4 py-3">
              <span :class="article.status === 'published' ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800'" 
                class="px-2 py-1 text-xs rounded-full">
                {{ article.status === 'published' ? '已发布' : '草稿' }}
              </span>
            </td>
            <td class="px-4 py-3 text-gray-500">{{ article.created_at }}</td>
            <td class="px-4 py-3 text-right space-x-2">
              <NuxtLink :to="`/articles/${article.id}`" class="text-blue-600 hover:underline">编辑</NuxtLink>
              <button @click="deleteArticle(article.id)" class="text-red-600 hover:underline">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
