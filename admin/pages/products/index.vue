<script setup lang="ts">
import { Plus, Search, Edit, Trash2, Eye } from 'lucide-vue-next'

definePageMeta({
  middleware: 'auth',
})

const api = useAdminApi()

const products = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(10)
const keyword = ref('')
const isLoading = ref(false)

const loadProducts = async () => {
  isLoading.value = true
  try {
    const params = new URLSearchParams()
    params.set('page', page.value.toString())
    params.set('page_size', pageSize.value.toString())
    if (keyword.value) params.set('keyword', keyword.value)

    const data = await api.get<any>(`/admin/products?${params.toString()}`)
    products.value = data.list || []
    total.value = data.total || 0
  } catch (e) {
    console.error('Failed to load products:', e)
  } finally {
    isLoading.value = false
  }
}

const handleSearch = () => {
  page.value = 1
  loadProducts()
}

const handleDelete = async (id: number) => {
  if (!confirm('确定要删除这个产品吗？')) return

  try {
    await api.del(`/admin/products/${id}`)
    loadProducts()
  } catch (e: any) {
    alert(e.message || '删除失败')
  }
}

const totalPages = computed(() => Math.ceil(total.value / pageSize.value))

onMounted(loadProducts)
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-bold">产品管理</h1>
      <NuxtLink to="/products/create">
        <button class="h-9 px-4 bg-primary text-primary-foreground rounded-md text-sm font-medium flex items-center gap-2 hover:bg-primary/90">
          <Plus class="h-4 w-4" />
          添加产品
        </button>
      </NuxtLink>
    </div>

    <!-- 搜索 -->
    <div class="bg-card border rounded-lg p-4 mb-6">
      <div class="flex gap-4">
        <div class="flex-1 relative">
          <Search class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
          <input
            v-model="keyword"
            placeholder="搜索产品名称..."
            class="w-full h-9 pl-10 pr-3 rounded-md border bg-background"
            @keyup.enter="handleSearch"
          />
        </div>
        <button
          class="h-9 px-4 bg-primary text-primary-foreground rounded-md text-sm"
          @click="handleSearch"
        >
          搜索
        </button>
      </div>
    </div>

    <!-- 表格 -->
    <div class="bg-card border rounded-lg overflow-hidden">
      <table class="w-full">
        <thead class="bg-muted/50">
          <tr>
            <th class="px-4 py-3 text-left text-sm font-medium">产品</th>
            <th class="px-4 py-3 text-left text-sm font-medium">分类</th>
            <th class="px-4 py-3 text-left text-sm font-medium">状态</th>
            <th class="px-4 py-3 text-left text-sm font-medium">浏览量</th>
            <th class="px-4 py-3 text-left text-sm font-medium">创建时间</th>
            <th class="px-4 py-3 text-right text-sm font-medium">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y">
          <tr v-for="product in products" :key="product.id" class="hover:bg-muted/50">
            <td class="px-4 py-3">
              <div class="flex items-center gap-3">
                <img
                  :src="product.cover_image || 'https://via.placeholder.com/40'"
                  class="h-10 w-10 rounded object-cover"
                />
                <div>
                  <div class="font-medium">{{ product.name }}</div>
                  <div class="text-sm text-muted-foreground">{{ product.sku }}</div>
                </div>
              </div>
            </td>
            <td class="px-4 py-3 text-sm">{{ product.category?.name || '-' }}</td>
            <td class="px-4 py-3">
              <span
                class="px-2 py-1 rounded-full text-xs"
                :class="{
                  'bg-green-100 text-green-800 dark:bg-green-900/20 dark:text-green-400': product.status === 'published',
                  'bg-yellow-100 text-yellow-800 dark:bg-yellow-900/20 dark:text-yellow-400': product.status === 'draft',
                }"
              >
                {{ product.status === 'published' ? '已发布' : '草稿' }}
              </span>
            </td>
            <td class="px-4 py-3 text-sm">{{ product.view_count }}</td>
            <td class="px-4 py-3 text-sm text-muted-foreground">
              {{ new Date(product.created_at).toLocaleDateString('zh-CN') }}
            </td>
            <td class="px-4 py-3 text-right">
              <div class="flex items-center justify-end gap-2">
                <NuxtLink :to="`/products/${product.id}`">
                  <button class="h-8 w-8 rounded-md border flex items-center justify-center hover:bg-muted">
                    <Edit class="h-4 w-4" />
                  </button>
                </NuxtLink>
                <button
                  class="h-8 w-8 rounded-md border flex items-center justify-center hover:bg-red-50 hover:border-red-200 hover:text-red-600"
                  @click="handleDelete(product.id)"
                >
                  <Trash2 class="h-4 w-4" />
                </button>
              </div>
            </td>
          </tr>
          <tr v-if="!products.length && !isLoading">
            <td colspan="6" class="px-4 py-8 text-center text-muted-foreground">
              暂无数据
            </td>
          </tr>
        </tbody>
      </table>

      <!-- 分页 -->
      <div v-if="totalPages > 1" class="px-4 py-3 border-t flex items-center justify-between">
        <div class="text-sm text-muted-foreground">
          共 {{ total }} 条
        </div>
        <div class="flex gap-2">
          <button
            class="h-8 px-3 rounded-md border text-sm disabled:opacity-50"
            :disabled="page === 1"
            @click="page--; loadProducts()"
          >
            上一页
          </button>
          <span class="flex items-center px-2 text-sm">
            {{ page }} / {{ totalPages }}
          </span>
          <button
            class="h-8 px-3 rounded-md border text-sm disabled:opacity-50"
            :disabled="page === totalPages"
            @click="page++; loadProducts()"
          >
            下一页
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
