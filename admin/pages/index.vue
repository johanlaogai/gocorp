<script setup lang="ts">
import { Package, FileText, MessageSquare, Star, Eye, TrendingUp } from 'lucide-vue-next'

definePageMeta({
  middleware: 'auth',
})

const api = useAdminApi()

// 统计数据
const stats = ref([
  { label: '产品数量', value: 0, icon: Package, color: 'text-blue-500' },
  { label: '文章数量', value: 0, icon: FileText, color: 'text-green-500' },
  { label: '咨询数量', value: 0, icon: MessageSquare, color: 'text-orange-500' },
  { label: '评价数量', value: 0, icon: Star, color: 'text-purple-500' },
])

// 最新咨询
const recentInquiries = ref<any[]>([])

onMounted(async () => {
  try {
    // 获取产品数量
    const products = await api.get<any>('/admin/products?page_size=1')
    stats.value[0].value = products.total || 0

    // 获取文章数量
    const articles = await api.get<any>('/admin/articles?page_size=1')
    stats.value[1].value = articles.total || 0

    // 获取咨询数量
    const inquiries = await api.get<any>('/admin/inquiries?page_size=5')
    stats.value[2].value = inquiries.total || 0
    recentInquiries.value = inquiries.list || []

    // 获取评价数量
    const reviews = await api.get<any>('/admin/reviews?page_size=1')
    stats.value[3].value = reviews.total || 0
  } catch (e) {
    console.error('Failed to load stats:', e)
  }
})
</script>

<template>
  <div>
    <h1 class="text-2xl font-bold mb-6">仪表盘</h1>

    <!-- 统计卡片 -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <div
        v-for="stat in stats"
        :key="stat.label"
        class="bg-card border rounded-lg p-6"
      >
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm text-muted-foreground">{{ stat.label }}</p>
            <p class="text-3xl font-bold mt-1">{{ stat.value }}</p>
          </div>
          <div class="h-12 w-12 rounded-full bg-muted flex items-center justify-center">
            <component :is="stat.icon" class="h-6 w-6" :class="stat.color" />
          </div>
        </div>
      </div>
    </div>

    <!-- 最新咨询 -->
    <div class="bg-card border rounded-lg">
      <div class="p-4 border-b flex items-center justify-between">
        <h2 class="font-semibold">最新咨询</h2>
        <NuxtLink to="/inquiries" class="text-sm text-primary hover:underline">
          查看全部
        </NuxtLink>
      </div>
      <div class="divide-y">
        <div
          v-for="inquiry in recentInquiries"
          :key="inquiry.id"
          class="p-4 hover:bg-muted/50"
        >
          <div class="flex items-start justify-between">
            <div>
              <p class="font-medium">{{ inquiry.name }}</p>
              <p class="text-sm text-muted-foreground">{{ inquiry.email }}</p>
            </div>
            <span
              class="px-2 py-1 rounded-full text-xs"
              :class="{
                'bg-yellow-100 text-yellow-800 dark:bg-yellow-900/20 dark:text-yellow-400': inquiry.status === 'pending',
                'bg-green-100 text-green-800 dark:bg-green-900/20 dark:text-green-400': inquiry.status === 'replied',
                'bg-gray-100 text-gray-800 dark:bg-gray-800 dark:text-gray-400': inquiry.status === 'closed',
              }"
            >
              {{ inquiry.status === 'pending' ? '待处理' : inquiry.status === 'replied' ? '已回复' : '已关闭' }}
            </span>
          </div>
          <p class="text-sm text-muted-foreground mt-2 line-clamp-2">{{ inquiry.message }}</p>
          <p class="text-xs text-muted-foreground mt-2">
            {{ new Date(inquiry.created_at).toLocaleString('zh-CN') }}
          </p>
        </div>
        <div v-if="!recentInquiries.length" class="p-8 text-center text-muted-foreground">
          暂无咨询
        </div>
      </div>
    </div>
  </div>
</template>
