<script setup lang="ts">
import { ArrowLeft, Calendar, Eye, User, Share2 } from 'lucide-vue-next'
import type { Article } from '~/types'

const route = useRoute()
const api = useApi()

const { data: article, error } = await useAsyncData(
  `article-${route.params.slug}`,
  () => api.get<Article>(`/articles/${route.params.slug}`)
)

if (error.value || !article.value) {
  throw createError({
    statusCode: 404,
    statusMessage: '文章不存在',
  })
}

// SEO
useSeoMeta({
  title: `${article.value.meta_title || article.value.title} - B2B企业官网`,
  description: article.value.meta_description || article.value.excerpt,
  keywords: article.value.meta_keywords,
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
      <!-- 返回 -->
      <NuxtLink to="/articles" class="inline-flex items-center text-muted-foreground hover:text-primary mb-6">
        <ArrowLeft class="h-4 w-4 mr-2" />
        返回文章列表
      </NuxtLink>

      <article class="max-w-4xl mx-auto">
        <!-- 文章头部 -->
        <header class="mb-8">
          <div class="flex items-center gap-2 mb-4">
            <UiBadge v-if="article?.category" variant="secondary">
              {{ article.category.name }}
            </UiBadge>
          </div>
          <h1 class="text-3xl lg:text-4xl font-bold mb-4">{{ article?.title }}</h1>
          <div class="flex flex-wrap items-center gap-4 text-sm text-muted-foreground">
            <span class="flex items-center gap-1">
              <Calendar class="h-4 w-4" />
              {{ formatDate(article?.published_at || article?.created_at || '') }}
            </span>
            <span v-if="article?.author" class="flex items-center gap-1">
              <User class="h-4 w-4" />
              {{ article.author.name }}
            </span>
            <span class="flex items-center gap-1">
              <Eye class="h-4 w-4" />
              {{ article?.view_count }} 阅读
            </span>
          </div>
        </header>

        <!-- 封面图 -->
        <div v-if="article?.cover_image" class="mb-8 rounded-lg overflow-hidden">
          <img
            :src="article.cover_image"
            :alt="article.title"
            class="w-full aspect-video object-cover"
          />
        </div>

        <!-- 摘要 -->
        <div v-if="article?.excerpt" class="mb-8 p-4 bg-muted/50 rounded-lg border-l-4 border-primary">
          <p class="text-muted-foreground italic">{{ article.excerpt }}</p>
        </div>

        <!-- 正文 -->
        <div class="prose prose-lg max-w-none mb-8" v-html="article?.content" />

        <!-- 标签 -->
        <div v-if="article?.tags?.length" class="mb-8">
          <h4 class="text-sm font-medium text-muted-foreground mb-2">标签:</h4>
          <div class="flex flex-wrap gap-2">
            <UiBadge v-for="tag in article.tags" :key="tag.id" variant="outline">
              {{ tag.name }}
            </UiBadge>
          </div>
        </div>

        <!-- 分享 -->
        <div class="flex items-center justify-between pt-8 border-t">
          <span class="text-muted-foreground">分享这篇文章</span>
          <div class="flex gap-2">
            <UiButton variant="outline" size="sm">
              <Share2 class="h-4 w-4 mr-2" />
              分享
            </UiButton>
          </div>
        </div>
      </article>
    </div>
  </div>
</template>

<style>
.prose {
  @apply text-foreground;
}
.prose h2, .prose h3, .prose h4 {
  @apply text-foreground font-semibold;
}
.prose p {
  @apply text-muted-foreground leading-relaxed;
}
.prose a {
  @apply text-primary hover:underline;
}
.prose img {
  @apply rounded-lg;
}
.prose ul, .prose ol {
  @apply text-muted-foreground;
}
</style>
