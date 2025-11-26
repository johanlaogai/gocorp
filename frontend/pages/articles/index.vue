<script setup lang="ts">
import { Search, Calendar } from 'lucide-vue-next'
import type { Article, Category, PageData } from '~/types'

useSeoMeta({
  title: '新闻动态 - B2B企业官网',
  description: '了解最新的行业资讯和公司动态',
})

const api = useApi()

const keyword = ref('')
const selectedCategory = ref('')
const page = ref(1)
const pageSize = ref(9)

// 获取分类
const { data: categories } = await useAsyncData('articleCategories', () =>
  api.get<Category[]>('/categories?type=article')
)

// 获取文章
const { data: articlesData, refresh } = await useAsyncData(
  'articles',
  () => {
    const params = new URLSearchParams()
    params.set('page', page.value.toString())
    params.set('page_size', pageSize.value.toString())
    if (keyword.value) params.set('keyword', keyword.value)
    if (selectedCategory.value) params.set('category_id', selectedCategory.value)
    return api.get<PageData<Article>>(`/articles?${params.toString()}`)
  },
  { watch: [page, selectedCategory] }
)

const handleSearch = () => {
  page.value = 1
  refresh()
}

const selectCategory = (categoryId: string) => {
  selectedCategory.value = categoryId
  page.value = 1
}

const totalPages = computed(() => {
  if (!articlesData.value) return 0
  return Math.ceil(articlesData.value.total / pageSize.value)
})

const formatDate = (dateStr: string) => {
  return new Date(dateStr).toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
  })
}
</script>

<template>
  <div class="py-8">
    <div class="container mx-auto px-4">
      <!-- 页面标题 -->
      <div class="mb-8">
        <h1 class="text-3xl font-bold mb-2">新闻动态</h1>
        <p class="text-muted-foreground">了解最新的行业资讯和公司动态</p>
      </div>

      <!-- 分类和搜索 -->
      <div class="flex flex-col md:flex-row gap-4 mb-8">
        <div class="flex flex-wrap gap-2">
          <UiButton
            :variant="selectedCategory === '' ? 'default' : 'outline'"
            size="sm"
            @click="selectCategory('')"
          >
            全部
          </UiButton>
          <UiButton
            v-for="cat in categories"
            :key="cat.id"
            :variant="selectedCategory === cat.id.toString() ? 'default' : 'outline'"
            size="sm"
            @click="selectCategory(cat.id.toString())"
          >
            {{ cat.name }}
          </UiButton>
        </div>
        <div class="flex-1 md:max-w-xs ml-auto">
          <div class="relative">
            <Search class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
            <UiInput
              v-model="keyword"
              placeholder="搜索文章..."
              class="pl-10"
              @keyup.enter="handleSearch"
            />
          </div>
        </div>
      </div>

      <!-- 文章列表 -->
      <div class="grid md:grid-cols-2 lg:grid-cols-3 gap-6">
        <NuxtLink
          v-for="article in articlesData?.list"
          :key="article.id"
          :to="`/articles/${article.slug}`"
        >
          <UiCard class="overflow-hidden hover:shadow-lg transition-all hover:-translate-y-1 h-full flex flex-col">
            <div class="aspect-video bg-muted relative overflow-hidden">
              <img
                :src="article.cover_image || 'https://via.placeholder.com/400x300'"
                :alt="article.title"
                class="w-full h-full object-cover"
              />
              <UiBadge v-if="article.is_featured" class="absolute top-2 left-2">
                置顶
              </UiBadge>
            </div>
            <div class="p-4 flex-1 flex flex-col">
              <div class="flex items-center gap-2 text-sm text-muted-foreground mb-2">
                <Calendar class="h-4 w-4" />
                <span>{{ formatDate(article.published_at || article.created_at) }}</span>
              </div>
              <h3 class="font-semibold text-lg mb-2 line-clamp-2">{{ article.title }}</h3>
              <p class="text-sm text-muted-foreground line-clamp-2 flex-1">{{ article.excerpt }}</p>
              <div class="mt-3">
                <UiBadge v-if="article.category" variant="secondary">
                  {{ article.category.name }}
                </UiBadge>
              </div>
            </div>
          </UiCard>
        </NuxtLink>
      </div>

      <!-- 无数据 -->
      <div v-if="!articlesData?.list?.length" class="text-center py-12">
        <p class="text-muted-foreground">暂无文章</p>
      </div>

      <!-- 分页 -->
      <div v-if="totalPages > 1" class="mt-8 flex justify-center gap-2">
        <UiButton
          variant="outline"
          :disabled="page === 1"
          @click="page--"
        >
          上一页
        </UiButton>
        <span class="flex items-center px-4">
          {{ page }} / {{ totalPages }}
        </span>
        <UiButton
          variant="outline"
          :disabled="page === totalPages"
          @click="page++"
        >
          下一页
        </UiButton>
      </div>
    </div>
  </div>
</template>
