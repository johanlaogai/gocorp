<script setup lang="ts">
import { Search, Filter, Grid, List } from 'lucide-vue-next'
import type { Product, Category, PageData } from '~/types'

useSeoMeta({
  title: '产品中心 - B2B企业官网',
  description: '浏览我们的产品目录，找到适合您需求的解决方案',
})

const api = useApi()
const route = useRoute()

// 状态
const viewMode = ref<'grid' | 'list'>('grid')
const keyword = ref('')
const selectedCategory = ref('')
const page = ref(1)
const pageSize = ref(12)

// 获取分类
const { data: categories } = await useAsyncData('productCategories', () =>
  api.get<Category[]>('/categories?type=product')
)

// 获取产品
const { data: productsData, refresh } = await useAsyncData(
  'products',
  () => {
    const params = new URLSearchParams()
    params.set('page', page.value.toString())
    params.set('page_size', pageSize.value.toString())
    if (keyword.value) params.set('keyword', keyword.value)
    if (selectedCategory.value) params.set('category_id', selectedCategory.value)
    return api.get<PageData<Product>>(`/products?${params.toString()}`)
  },
  { watch: [page, selectedCategory] }
)

// 搜索
const handleSearch = () => {
  page.value = 1
  refresh()
}

// 选择分类
const selectCategory = (categoryId: string) => {
  selectedCategory.value = categoryId
  page.value = 1
}

// 分页
const totalPages = computed(() => {
  if (!productsData.value) return 0
  return Math.ceil(productsData.value.total / pageSize.value)
})
</script>

<template>
  <div class="py-8">
    <div class="container mx-auto px-4">
      <!-- 页面标题 -->
      <div class="mb-8">
        <h1 class="text-3xl font-bold mb-2">产品中心</h1>
        <p class="text-muted-foreground">浏览我们的产品目录</p>
      </div>

      <div class="flex flex-col lg:flex-row gap-8">
        <!-- 侧边栏 -->
        <aside class="lg:w-64 flex-shrink-0">
          <UiCard class="p-4">
            <h3 class="font-semibold mb-4">产品分类</h3>
            <ul class="space-y-2">
              <li>
                <button
                  class="w-full text-left px-3 py-2 rounded-md transition-colors"
                  :class="selectedCategory === '' ? 'bg-primary text-primary-foreground' : 'hover:bg-muted'"
                  @click="selectCategory('')"
                >
                  全部产品
                </button>
              </li>
              <li v-for="cat in categories" :key="cat.id">
                <button
                  class="w-full text-left px-3 py-2 rounded-md transition-colors"
                  :class="selectedCategory === cat.id.toString() ? 'bg-primary text-primary-foreground' : 'hover:bg-muted'"
                  @click="selectCategory(cat.id.toString())"
                >
                  {{ cat.name }}
                </button>
              </li>
            </ul>
          </UiCard>
        </aside>

        <!-- 主内容 -->
        <div class="flex-1">
          <!-- 工具栏 -->
          <div class="flex flex-col sm:flex-row gap-4 mb-6">
            <div class="flex-1 relative">
              <Search class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
              <UiInput
                v-model="keyword"
                placeholder="搜索产品..."
                class="pl-10"
                @keyup.enter="handleSearch"
              />
            </div>
            <div class="flex gap-2">
              <UiButton variant="outline" size="icon" @click="handleSearch">
                <Search class="h-4 w-4" />
              </UiButton>
              <UiButton
                variant="outline"
                size="icon"
                :class="{ 'bg-muted': viewMode === 'grid' }"
                @click="viewMode = 'grid'"
              >
                <Grid class="h-4 w-4" />
              </UiButton>
              <UiButton
                variant="outline"
                size="icon"
                :class="{ 'bg-muted': viewMode === 'list' }"
                @click="viewMode = 'list'"
              >
                <List class="h-4 w-4" />
              </UiButton>
            </div>
          </div>

          <!-- 产品数量 -->
          <div class="mb-4 text-sm text-muted-foreground">
            共 {{ productsData?.total || 0 }} 个产品
          </div>

          <!-- 产品列表 - Grid -->
          <div
            v-if="viewMode === 'grid'"
            class="grid md:grid-cols-2 lg:grid-cols-3 gap-6"
          >
            <NuxtLink
              v-for="product in productsData?.list"
              :key="product.id"
              :to="`/products/${product.slug}`"
            >
              <UiCard class="overflow-hidden hover:shadow-lg transition-all hover:-translate-y-1 h-full">
                <div class="aspect-video bg-muted relative overflow-hidden">
                  <img
                    :src="product.cover_image || 'https://via.placeholder.com/400x300'"
                    :alt="product.name"
                    class="w-full h-full object-cover"
                  />
                  <UiBadge v-if="product.is_featured" class="absolute top-2 left-2">
                    精选
                  </UiBadge>
                </div>
                <div class="p-4">
                  <h3 class="font-semibold text-lg mb-2 line-clamp-1">{{ product.name }}</h3>
                  <p class="text-sm text-muted-foreground line-clamp-2 mb-3">{{ product.short_desc }}</p>
                  <div class="flex items-center gap-2">
                    <UiBadge v-if="product.category" variant="secondary">
                      {{ product.category.name }}
                    </UiBadge>
                  </div>
                </div>
              </UiCard>
            </NuxtLink>
          </div>

          <!-- 产品列表 - List -->
          <div v-else class="space-y-4">
            <NuxtLink
              v-for="product in productsData?.list"
              :key="product.id"
              :to="`/products/${product.slug}`"
            >
              <UiCard class="overflow-hidden hover:shadow-lg transition-shadow">
                <div class="flex flex-col sm:flex-row">
                  <div class="sm:w-48 aspect-video sm:aspect-square bg-muted flex-shrink-0">
                    <img
                      :src="product.cover_image || 'https://via.placeholder.com/200'"
                      :alt="product.name"
                      class="w-full h-full object-cover"
                    />
                  </div>
                  <div class="p-4 flex-1">
                    <h3 class="font-semibold text-lg mb-2">{{ product.name }}</h3>
                    <p class="text-sm text-muted-foreground mb-3">{{ product.short_desc }}</p>
                    <div class="flex items-center gap-2">
                      <UiBadge v-if="product.category" variant="secondary">
                        {{ product.category.name }}
                      </UiBadge>
                      <UiBadge v-if="product.is_featured">精选</UiBadge>
                    </div>
                  </div>
                </div>
              </UiCard>
            </NuxtLink>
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
    </div>
  </div>
</template>
