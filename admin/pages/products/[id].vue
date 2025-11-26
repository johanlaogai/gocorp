<script setup lang="ts">
import { ArrowLeft, Upload, X } from 'lucide-vue-next'

definePageMeta({
  middleware: 'auth',
})

const route = useRoute()
const router = useRouter()
const { $api } = useNuxtApp()

const productId = computed(() => route.params.id as string)

const form = ref({
  name: '',
  slug: '',
  sku: '',
  short_desc: '',
  description: '',
  cover_image: '',
  images: [] as string[],
  category_id: null as number | null,
  tag_ids: [] as number[],
  status: 'draft',
  sort: 0,
  meta_title: '',
  meta_description: '',
  meta_keywords: '',
})

const categories = ref<any[]>([])
const tags = ref<any[]>([])
const isLoading = ref(true)
const isSubmitting = ref(false)
const toast = ref({ show: false, message: '', type: 'info' as 'success' | 'error' | 'warning' | 'info' })

const showToast = (message: string, type: 'success' | 'error' | 'warning' | 'info' = 'info') => {
  toast.value = { show: true, message, type }
}

const fetchProduct = async () => {
  try {
    const { data } = await $api(`/admin/products/${productId.value}`)
    if (data) {
      form.value = {
        name: data.name || '',
        slug: data.slug || '',
        sku: data.sku || '',
        short_desc: data.short_desc || '',
        description: data.description || '',
        cover_image: data.cover_image || '',
        images: data.images || [],
        category_id: data.category_id || null,
        tag_ids: data.tags?.map((t: any) => t.id) || [],
        status: data.status || 'draft',
        sort: data.sort || 0,
        meta_title: data.meta_title || '',
        meta_description: data.meta_description || '',
        meta_keywords: data.meta_keywords || '',
      }
    }
  } catch (e) {
    console.error('Failed to fetch product:', e)
    showToast('获取产品信息失败', 'error')
    setTimeout(() => router.push('/products'), 1500)
  } finally {
    isLoading.value = false
  }
}

const fetchCategories = async () => {
  try {
    const { data } = await $api('/categories/tree')
    categories.value = data || []
  } catch (e) {
    console.error('Failed to fetch categories:', e)
  }
}

const fetchTags = async () => {
  try {
    const { data } = await $api('/tags')
    tags.value = data || []
  } catch (e) {
    console.error('Failed to fetch tags:', e)
  }
}

const handleImageUpload = async (event: Event, type: 'cover' | 'gallery') => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return

  try {
    const formData = new FormData()
    formData.append('file', file)
    formData.append('folder', 'products')

    const config = useRuntimeConfig()
    const authStore = useAuthStore()
    
    const response = await fetch(`${config.public.apiBase}/admin/upload`, {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${authStore.token}`,
      },
      body: formData,
    })

    const result = await response.json()
    if (result.code === 0) {
      if (type === 'cover') {
        form.value.cover_image = result.data.url
      } else {
        form.value.images.push(result.data.url)
      }
    } else {
      showToast(result.message || '上传失败', 'error')
    }
  } catch (e: any) {
    showToast(e.message || '上传失败', 'error')
  }
  
  input.value = ''
}

const removeImage = (index: number) => {
  form.value.images.splice(index, 1)
}

const handleSubmit = async () => {
  if (!form.value.name) {
    showToast('请输入产品名称', 'warning')
    return
  }

  isSubmitting.value = true
  try {
    const submitData = {
      ...form.value,
      category_id: form.value.category_id || undefined,
    }
    await $api(`/admin/products/${productId.value}`, {
      method: 'PUT',
      body: submitData,
    })
    showToast('产品更新成功', 'success')
    setTimeout(() => router.push('/products'), 1000)
  } catch (e: any) {
    showToast(e.message || '更新失败，请检查表单信息', 'error')
  } finally {
    isSubmitting.value = false
  }
}

onMounted(() => {
  fetchCategories()
  fetchTags()
  fetchProduct()
})
</script>

<template>
  <div>
    <Toast :show="toast.show" :message="toast.message" :type="toast.type" @close="toast.show = false" />
    <div class="flex items-center gap-4 mb-6">
      <NuxtLink to="/products" class="h-9 w-9 rounded-md border flex items-center justify-center hover:bg-muted">
        <ArrowLeft class="h-4 w-4" />
      </NuxtLink>
      <h1 class="text-2xl font-bold">编辑产品</h1>
    </div>

    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="text-muted-foreground">加载中...</div>
    </div>

    <form v-else @submit.prevent="handleSubmit" class="space-y-6">
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- 主要信息 -->
        <div class="lg:col-span-2 space-y-6">
          <div class="bg-card border rounded-lg p-6">
            <h2 class="text-lg font-semibold mb-4">基本信息</h2>
            <div class="space-y-4">
              <div>
                <label class="block text-sm font-medium mb-1">产品名称 *</label>
                <input v-model="form.name" type="text" class="w-full h-9 px-3 rounded-md border bg-background" />
              </div>
              <div class="grid grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm font-medium mb-1">Slug</label>
                  <input v-model="form.slug" type="text" class="w-full h-9 px-3 rounded-md border bg-background" />
                </div>
                <div>
                  <label class="block text-sm font-medium mb-1">SKU</label>
                  <input v-model="form.sku" type="text" class="w-full h-9 px-3 rounded-md border bg-background" />
                </div>
              </div>
              <div>
                <label class="block text-sm font-medium mb-1">简短描述</label>
                <textarea v-model="form.short_desc" rows="3" class="w-full px-3 py-2 rounded-md border bg-background resize-none"></textarea>
              </div>
              <div>
                <label class="block text-sm font-medium mb-1">详细内容</label>
                <textarea v-model="form.description" rows="10" class="w-full px-3 py-2 rounded-md border bg-background resize-none"></textarea>
              </div>
            </div>
          </div>

          <!-- 图片 -->
          <div class="bg-card border rounded-lg p-6">
            <h2 class="text-lg font-semibold mb-4">产品图片</h2>
            <div class="space-y-4">
              <div>
                <label class="block text-sm font-medium mb-2">封面图片</label>
                <div class="flex items-center gap-4">
                  <div v-if="form.cover_image" class="relative w-32 h-32 rounded-lg overflow-hidden border">
                    <img :src="form.cover_image" class="w-full h-full object-cover" />
                    <button type="button" class="absolute top-1 right-1 h-6 w-6 bg-red-500 text-white rounded-full flex items-center justify-center" @click="form.cover_image = ''">
                      <X class="h-3 w-3" />
                    </button>
                  </div>
                  <label class="cursor-pointer h-32 w-32 border-2 border-dashed rounded-lg flex flex-col items-center justify-center hover:border-primary">
                    <Upload class="h-8 w-8 text-muted-foreground" />
                    <span class="text-sm text-muted-foreground mt-1">上传图片</span>
                    <input type="file" class="hidden" accept="image/*" @change="handleImageUpload($event, 'cover')" />
                  </label>
                </div>
              </div>
              <div>
                <label class="block text-sm font-medium mb-2">产品相册</label>
                <div class="flex flex-wrap gap-4">
                  <div v-for="(img, index) in form.images" :key="index" class="relative w-24 h-24 rounded-lg overflow-hidden border">
                    <img :src="img" class="w-full h-full object-cover" />
                    <button type="button" class="absolute top-1 right-1 h-5 w-5 bg-red-500 text-white rounded-full flex items-center justify-center" @click="removeImage(index)">
                      <X class="h-3 w-3" />
                    </button>
                  </div>
                  <label class="cursor-pointer h-24 w-24 border-2 border-dashed rounded-lg flex flex-col items-center justify-center hover:border-primary">
                    <Upload class="h-6 w-6 text-muted-foreground" />
                    <input type="file" class="hidden" accept="image/*" @change="handleImageUpload($event, 'gallery')" />
                  </label>
                </div>
              </div>
            </div>
          </div>

          <!-- SEO -->
          <div class="bg-card border rounded-lg p-6">
            <h2 class="text-lg font-semibold mb-4">SEO 设置</h2>
            <div class="space-y-4">
              <div>
                <label class="block text-sm font-medium mb-1">SEO 标题</label>
                <input v-model="form.meta_title" type="text" class="w-full h-9 px-3 rounded-md border bg-background" />
              </div>
              <div>
                <label class="block text-sm font-medium mb-1">SEO 描述</label>
                <textarea v-model="form.meta_description" rows="2" class="w-full px-3 py-2 rounded-md border bg-background resize-none"></textarea>
              </div>
              <div>
                <label class="block text-sm font-medium mb-1">SEO 关键词</label>
                <input v-model="form.meta_keywords" type="text" class="w-full h-9 px-3 rounded-md border bg-background" placeholder="关键词用逗号分隔" />
              </div>
            </div>
          </div>
        </div>

        <!-- 侧边栏 -->
        <div class="space-y-6">
          <div class="bg-card border rounded-lg p-6">
            <h2 class="text-lg font-semibold mb-4">发布</h2>
            <div class="space-y-4">
              <div>
                <label class="block text-sm font-medium mb-1">状态</label>
                <select v-model="form.status" class="w-full h-9 px-3 rounded-md border bg-background">
                  <option value="draft">草稿</option>
                  <option value="published">已发布</option>
                </select>
              </div>
              <div>
                <label class="block text-sm font-medium mb-1">排序</label>
                <input v-model.number="form.sort" type="number" class="w-full h-9 px-3 rounded-md border bg-background" />
              </div>
              <button type="submit" class="w-full h-9 bg-primary text-primary-foreground rounded-md font-medium hover:bg-primary/90" :disabled="isSubmitting">
                {{ isSubmitting ? '保存中...' : '更新产品' }}
              </button>
            </div>
          </div>

          <div class="bg-card border rounded-lg p-6">
            <h2 class="text-lg font-semibold mb-4">分类</h2>
            <select v-model="form.category_id" class="w-full h-9 px-3 rounded-md border bg-background">
              <option :value="null" disabled>请选择分类</option>
              <option v-for="cat in categories" :key="cat.id" :value="cat.id">{{ cat.name }}</option>
            </select>
          </div>

          <div class="bg-card border rounded-lg p-6">
            <h2 class="text-lg font-semibold mb-4">标签</h2>
            <div class="space-y-2 max-h-48 overflow-y-auto">
              <label v-for="tag in tags" :key="tag.id" class="flex items-center gap-2">
                <input type="checkbox" :value="tag.id" v-model="form.tag_ids" class="rounded" />
                <span class="text-sm">{{ tag.name }}</span>
              </label>
            </div>
          </div>
        </div>
      </div>
    </form>
  </div>
</template>
