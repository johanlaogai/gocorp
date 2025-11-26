<script setup lang="ts">
import { ArrowLeft, Upload, X } from 'lucide-vue-next'

definePageMeta({
  middleware: 'auth',
})

const route = useRoute()
const router = useRouter()
const { $api } = useNuxtApp()

const articleId = computed(() => route.params.id as string)

const form = ref({
  title: '',
  slug: '',
  excerpt: '',
  content: '',
  cover_image: '',
  category_id: null as number | null,
  tag_ids: [] as number[],
  status: 'draft',
  is_featured: false,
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

const fetchArticle = async () => {
  try {
    const { data } = await $api(`/admin/articles/${articleId.value}`)
    if (data) {
      form.value = {
        title: data.title || '',
        slug: data.slug || '',
        excerpt: data.excerpt || '',
        content: data.content || '',
        cover_image: data.cover_image || '',
        category_id: data.category_id || null,
        tag_ids: data.tags?.map((t: any) => t.id) || [],
        status: data.status || 'draft',
        is_featured: data.is_featured || false,
        meta_title: data.meta_title || '',
        meta_description: data.meta_description || '',
        meta_keywords: data.meta_keywords || '',
      }
    }
  } catch (e) {
    console.error('Failed to fetch article:', e)
    showToast('获取文章信息失败', 'error')
    setTimeout(() => router.push('/articles'), 1500)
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

const handleImageUpload = async (event: Event) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return

  try {
    const formData = new FormData()
    formData.append('file', file)
    formData.append('folder', 'articles')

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
      form.value.cover_image = result.data.url
    } else {
      showToast(result.message || '上传失败', 'error')
    }
  } catch (e: any) {
    showToast(e.message || '上传失败', 'error')
  }
  
  input.value = ''
}

const handleSubmit = async () => {
  if (!form.value.title) {
    showToast('请输入文章标题', 'warning')
    return
  }

  isSubmitting.value = true
  try {
    const submitData = {
      ...form.value,
      category_id: form.value.category_id || undefined,
    }
    await $api(`/admin/articles/${articleId.value}`, {
      method: 'PUT',
      body: submitData,
    })
    showToast('文章更新成功', 'success')
    setTimeout(() => router.push('/articles'), 1000)
  } catch (e: any) {
    showToast(e.message || '更新失败，请检查表单信息', 'error')
  } finally {
    isSubmitting.value = false
  }
}

onMounted(() => {
  fetchCategories()
  fetchTags()
  fetchArticle()
})
</script>

<template>
  <div>
    <Toast :show="toast.show" :message="toast.message" :type="toast.type" @close="toast.show = false" />
    <div class="flex items-center gap-4 mb-6">
      <NuxtLink to="/articles" class="h-9 w-9 rounded-md border flex items-center justify-center hover:bg-muted">
        <ArrowLeft class="h-4 w-4" />
      </NuxtLink>
      <h1 class="text-2xl font-bold">编辑文章</h1>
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
                <label class="block text-sm font-medium mb-1">文章标题 *</label>
                <input v-model="form.title" type="text" class="w-full h-9 px-3 rounded-md border bg-background" />
              </div>
              <div>
                <label class="block text-sm font-medium mb-1">Slug</label>
                <input v-model="form.slug" type="text" class="w-full h-9 px-3 rounded-md border bg-background" />
              </div>
              <div>
                <label class="block text-sm font-medium mb-1">摘要</label>
                <textarea v-model="form.excerpt" rows="3" class="w-full px-3 py-2 rounded-md border bg-background resize-none"></textarea>
              </div>
              <div>
                <label class="block text-sm font-medium mb-1">文章内容</label>
                <textarea v-model="form.content" rows="15" class="w-full px-3 py-2 rounded-md border bg-background resize-none"></textarea>
              </div>
            </div>
          </div>

          <!-- 封面图片 -->
          <div class="bg-card border rounded-lg p-6">
            <h2 class="text-lg font-semibold mb-4">封面图片</h2>
            <div class="flex items-center gap-4">
              <div v-if="form.cover_image" class="relative w-40 h-24 rounded-lg overflow-hidden border">
                <img :src="form.cover_image" class="w-full h-full object-cover" />
                <button type="button" class="absolute top-1 right-1 h-6 w-6 bg-red-500 text-white rounded-full flex items-center justify-center" @click="form.cover_image = ''">
                  <X class="h-3 w-3" />
                </button>
              </div>
              <label class="cursor-pointer h-24 w-40 border-2 border-dashed rounded-lg flex flex-col items-center justify-center hover:border-primary">
                <Upload class="h-8 w-8 text-muted-foreground" />
                <span class="text-sm text-muted-foreground mt-1">上传封面</span>
                <input type="file" class="hidden" accept="image/*" @change="handleImageUpload" />
              </label>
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
                <div>
                <label class="flex items-center gap-2">
                  <input type="checkbox" v-model="form.is_featured" class="rounded" />
                  <span class="text-sm">精选文章</span>
                </label>
              </div>
              </div>
              <button type="submit" class="w-full h-9 bg-primary text-primary-foreground rounded-md font-medium hover:bg-primary/90" :disabled="isSubmitting">
                {{ isSubmitting ? '保存中...' : '更新文章' }}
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
