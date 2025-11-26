<script setup lang="ts">
import { ArrowRight, CheckCircle, Users, Award, Truck } from 'lucide-vue-next'
import type { Product, Article, Review, Banner } from '~/types'

// SEO
useSeoMeta({
  title: '首页 - B2B企业官网',
  description: '专业的B2B企业服务平台，为您提供优质的产品和服务',
})

const api = useApi()

// 获取数据
const { data: banners } = await useAsyncData('banners', () =>
  api.get<Banner[]>('/banners?position=home')
)

const { data: featuredProducts } = await useAsyncData('featuredProducts', () =>
  api.get<{ list: Product[] }>('/products?featured=true&page_size=6')
)

const { data: latestArticles } = await useAsyncData('latestArticles', () =>
  api.get<{ list: Article[] }>('/articles?page_size=3')
)

const { data: reviews } = await useAsyncData('reviews', () =>
  api.get<{ list: Review[] }>('/reviews?featured=true&page_size=3')
)

const features = [
  { icon: CheckCircle, title: '品质保证', desc: '严格的质量控制体系' },
  { icon: Users, title: '专业团队', desc: '经验丰富的技术团队' },
  { icon: Award, title: '行业认证', desc: '多项国际认证资质' },
  { icon: Truck, title: '快速交付', desc: '高效的物流配送服务' },
]
</script>

<template>
  <div>
    <!-- Hero Section -->
    <section class="relative bg-gradient-to-br from-primary/10 via-background to-background py-20 lg:py-32">
      <div class="container mx-auto px-4">
        <div class="grid lg:grid-cols-2 gap-12 items-center">
          <div class="space-y-6 animate-fade-in">
            <h1 class="text-4xl lg:text-6xl font-bold leading-tight">
              专业的B2B<br />
              <span class="text-primary">企业服务平台</span>
            </h1>
            <p class="text-lg text-muted-foreground max-w-lg">
              我们致力于为企业提供优质的产品和专业的服务，帮助您的业务蓬勃发展。
            </p>
            <div class="flex flex-wrap gap-4">
              <NuxtLink to="/products">
                <UiButton size="lg">
                  浏览产品
                  <ArrowRight class="ml-2 h-4 w-4" />
                </UiButton>
              </NuxtLink>
              <NuxtLink to="/contact">
                <UiButton variant="outline" size="lg">
                  联系我们
                </UiButton>
              </NuxtLink>
            </div>
          </div>
          <div class="hidden lg:block">
            <div class="relative">
              <div class="absolute inset-0 bg-gradient-to-r from-primary/20 to-primary/5 rounded-3xl blur-3xl" />
              <img
                src="https://images.unsplash.com/photo-1560472354-b33ff0c44a43?w=600&h=400&fit=crop"
                alt="B2B Business"
                class="relative rounded-2xl shadow-2xl"
              />
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Features Section -->
    <section class="py-20 bg-muted/30">
      <div class="container mx-auto px-4">
        <div class="text-center mb-12">
          <h2 class="text-3xl font-bold mb-4">为什么选择我们</h2>
          <p class="text-muted-foreground max-w-2xl mx-auto">
            我们拥有完善的服务体系和专业的团队，为您提供全方位的企业服务
          </p>
        </div>
        <div class="grid md:grid-cols-2 lg:grid-cols-4 gap-6">
          <UiCard v-for="feature in features" :key="feature.title" class="p-6 text-center hover:shadow-lg transition-shadow">
            <component :is="feature.icon" class="h-12 w-12 mx-auto mb-4 text-primary" />
            <h3 class="font-semibold text-lg mb-2">{{ feature.title }}</h3>
            <p class="text-sm text-muted-foreground">{{ feature.desc }}</p>
          </UiCard>
        </div>
      </div>
    </section>

    <!-- Featured Products -->
    <section class="py-20">
      <div class="container mx-auto px-4">
        <div class="flex justify-between items-center mb-12">
          <div>
            <h2 class="text-3xl font-bold mb-2">精选产品</h2>
            <p class="text-muted-foreground">探索我们的热门产品</p>
          </div>
          <NuxtLink to="/products">
            <UiButton variant="outline">
              查看全部
              <ArrowRight class="ml-2 h-4 w-4" />
            </UiButton>
          </NuxtLink>
        </div>
        <div class="grid md:grid-cols-2 lg:grid-cols-3 gap-6">
          <NuxtLink
            v-for="product in featuredProducts?.list"
            :key="product.id"
            :to="`/products/${product.slug}`"
          >
            <UiCard class="overflow-hidden hover:shadow-lg transition-all hover:-translate-y-1">
              <div class="aspect-video bg-muted relative overflow-hidden">
                <img
                  :src="product.cover_image || 'https://via.placeholder.com/400x300'"
                  :alt="product.name"
                  class="w-full h-full object-cover"
                />
              </div>
              <div class="p-4">
                <h3 class="font-semibold text-lg mb-2 line-clamp-1">{{ product.name }}</h3>
                <p class="text-sm text-muted-foreground line-clamp-2">{{ product.short_desc }}</p>
                <div class="mt-3 flex items-center gap-2">
                  <UiBadge v-if="product.category" variant="secondary">
                    {{ product.category.name }}
                  </UiBadge>
                </div>
              </div>
            </UiCard>
          </NuxtLink>
        </div>
      </div>
    </section>

    <!-- Latest Articles -->
    <section class="py-20 bg-muted/30">
      <div class="container mx-auto px-4">
        <div class="flex justify-between items-center mb-12">
          <div>
            <h2 class="text-3xl font-bold mb-2">新闻动态</h2>
            <p class="text-muted-foreground">了解最新的行业资讯</p>
          </div>
          <NuxtLink to="/articles">
            <UiButton variant="outline">
              查看全部
              <ArrowRight class="ml-2 h-4 w-4" />
            </UiButton>
          </NuxtLink>
        </div>
        <div class="grid md:grid-cols-3 gap-6">
          <NuxtLink
            v-for="article in latestArticles?.list"
            :key="article.id"
            :to="`/articles/${article.slug}`"
          >
            <UiCard class="overflow-hidden hover:shadow-lg transition-all hover:-translate-y-1">
              <div class="aspect-video bg-muted relative overflow-hidden">
                <img
                  :src="article.cover_image || 'https://via.placeholder.com/400x300'"
                  :alt="article.title"
                  class="w-full h-full object-cover"
                />
              </div>
              <div class="p-4">
                <div class="text-sm text-muted-foreground mb-2">
                  {{ new Date(article.published_at || article.created_at).toLocaleDateString('zh-CN') }}
                </div>
                <h3 class="font-semibold text-lg mb-2 line-clamp-2">{{ article.title }}</h3>
                <p class="text-sm text-muted-foreground line-clamp-2">{{ article.excerpt }}</p>
              </div>
            </UiCard>
          </NuxtLink>
        </div>
      </div>
    </section>

    <!-- Reviews Section -->
    <section class="py-20">
      <div class="container mx-auto px-4">
        <div class="text-center mb-12">
          <h2 class="text-3xl font-bold mb-4">客户评价</h2>
          <p class="text-muted-foreground max-w-2xl mx-auto">
            听听我们的客户怎么说
          </p>
        </div>
        <div class="grid md:grid-cols-3 gap-6">
          <UiCard v-for="review in reviews?.list" :key="review.id" class="p-6">
            <div class="flex items-center gap-1 mb-4">
              <template v-for="i in 5" :key="i">
                <svg
                  class="h-5 w-5"
                  :class="i <= review.rating ? 'text-yellow-400 fill-current' : 'text-gray-300'"
                  viewBox="0 0 20 20"
                >
                  <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z" />
                </svg>
              </template>
            </div>
            <p class="text-muted-foreground mb-4 line-clamp-4">"{{ review.content }}"</p>
            <div class="flex items-center gap-3">
              <div class="h-10 w-10 rounded-full bg-muted flex items-center justify-center">
                <span class="text-sm font-medium">{{ review.name.charAt(0) }}</span>
              </div>
              <div>
                <div class="font-medium">{{ review.name }}</div>
                <div class="text-sm text-muted-foreground">{{ review.company }}</div>
              </div>
            </div>
          </UiCard>
        </div>
      </div>
    </section>

    <!-- CTA Section -->
    <section class="py-20 bg-primary text-primary-foreground">
      <div class="container mx-auto px-4 text-center">
        <h2 class="text-3xl font-bold mb-4">准备开始合作了吗？</h2>
        <p class="text-primary-foreground/80 max-w-2xl mx-auto mb-8">
          联系我们的团队，了解更多关于我们产品和服务的信息
        </p>
        <NuxtLink to="/contact">
          <UiButton size="lg" variant="secondary">
            立即咨询
            <ArrowRight class="ml-2 h-4 w-4" />
          </UiButton>
        </NuxtLink>
      </div>
    </section>
  </div>
</template>
