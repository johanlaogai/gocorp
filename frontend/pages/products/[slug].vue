<script setup lang="ts">
import { ArrowLeft, Share2, Heart, ChevronLeft, ChevronRight } from 'lucide-vue-next'
import type { Product } from '~/types'

const route = useRoute()
const api = useApi()

const { data: product, error } = await useAsyncData(
  `product-${route.params.slug}`,
  () => api.get<Product>(`/products/${route.params.slug}`)
)

if (error.value || !product.value) {
  throw createError({
    statusCode: 404,
    statusMessage: '产品不存在',
  })
}

// SEO
useSeoMeta({
  title: `${product.value.meta_title || product.value.name} - B2B企业官网`,
  description: product.value.meta_description || product.value.short_desc,
  keywords: product.value.meta_keywords,
})

// 图片画廊
const currentImageIndex = ref(0)
const images = computed(() => product.value?.images?.length ? product.value.images : [product.value?.cover_image])

const prevImage = () => {
  if (currentImageIndex.value > 0) {
    currentImageIndex.value--
  }
}

const nextImage = () => {
  if (currentImageIndex.value < images.value.length - 1) {
    currentImageIndex.value++
  }
}

// 咨询表单
const showInquiryForm = ref(false)
</script>

<template>
  <div class="py-8">
    <div class="container mx-auto px-4">
      <!-- 返回 -->
      <NuxtLink to="/products" class="inline-flex items-center text-muted-foreground hover:text-primary mb-6">
        <ArrowLeft class="h-4 w-4 mr-2" />
        返回产品列表
      </NuxtLink>

      <div class="grid lg:grid-cols-2 gap-12">
        <!-- 图片画廊 -->
        <div class="space-y-4">
          <div class="relative aspect-square bg-muted rounded-lg overflow-hidden">
            <img
              :src="images[currentImageIndex] || 'https://via.placeholder.com/600'"
              :alt="product?.name"
              class="w-full h-full object-cover"
            />
            <button
              v-if="images.length > 1 && currentImageIndex > 0"
              class="absolute left-2 top-1/2 -translate-y-1/2 h-10 w-10 rounded-full bg-background/80 flex items-center justify-center hover:bg-background"
              @click="prevImage"
            >
              <ChevronLeft class="h-6 w-6" />
            </button>
            <button
              v-if="images.length > 1 && currentImageIndex < images.length - 1"
              class="absolute right-2 top-1/2 -translate-y-1/2 h-10 w-10 rounded-full bg-background/80 flex items-center justify-center hover:bg-background"
              @click="nextImage"
            >
              <ChevronRight class="h-6 w-6" />
            </button>
          </div>
          <!-- 缩略图 -->
          <div v-if="images.length > 1" class="flex gap-2 overflow-x-auto">
            <button
              v-for="(img, idx) in images"
              :key="idx"
              class="w-20 h-20 rounded-md overflow-hidden flex-shrink-0 border-2 transition-colors"
              :class="currentImageIndex === idx ? 'border-primary' : 'border-transparent'"
              @click="currentImageIndex = idx"
            >
              <img :src="img" :alt="`${product?.name} ${idx + 1}`" class="w-full h-full object-cover" />
            </button>
          </div>
        </div>

        <!-- 产品信息 -->
        <div class="space-y-6">
          <div>
            <div class="flex items-center gap-2 mb-2">
              <UiBadge v-if="product?.category" variant="secondary">
                {{ product.category.name }}
              </UiBadge>
              <UiBadge v-if="product?.is_featured">精选</UiBadge>
            </div>
            <h1 class="text-3xl font-bold mb-4">{{ product?.name }}</h1>
            <p v-if="product?.sku" class="text-sm text-muted-foreground">SKU: {{ product.sku }}</p>
          </div>

          <p class="text-lg text-muted-foreground">{{ product?.short_desc }}</p>

          <!-- 标签 -->
          <div v-if="product?.tags?.length" class="flex flex-wrap gap-2">
            <UiBadge v-for="tag in product.tags" :key="tag.id" variant="outline">
              {{ tag.name }}
            </UiBadge>
          </div>

          <!-- 操作按钮 -->
          <div class="flex gap-4">
            <NuxtLink to="/contact" class="flex-1">
              <UiButton class="w-full" size="lg">立即咨询</UiButton>
            </NuxtLink>
            <UiButton variant="outline" size="lg">
              <Heart class="h-5 w-5" />
            </UiButton>
            <UiButton variant="outline" size="lg">
              <Share2 class="h-5 w-5" />
            </UiButton>
          </div>

          <!-- 规格参数 -->
          <UiCard v-if="product?.specifications" class="p-6">
            <h3 class="font-semibold mb-4">产品规格</h3>
            <div class="prose prose-sm max-w-none" v-html="product.specifications" />
          </UiCard>
        </div>
      </div>

      <!-- 产品详情 -->
      <div class="mt-12">
        <UiCard class="p-8">
          <h2 class="text-2xl font-bold mb-6">产品详情</h2>
          <div class="prose max-w-none" v-html="product?.description" />
        </UiCard>
      </div>
    </div>
  </div>
</template>
