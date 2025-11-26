<script setup lang="ts">
import { ChevronDown, Search } from 'lucide-vue-next'
import type { FAQ } from '~/types'

useSeoMeta({
  title: '常见问题 - B2B企业官网',
  description: '查找常见问题的答案，快速解决您的疑问',
})

const api = useApi()

const { data: faqs } = await useAsyncData('faqs', () =>
  api.get<FAQ[]>('/faq')
)

const searchQuery = ref('')
const expandedItems = ref<number[]>([])

// 过滤FAQ
const filteredFaqs = computed(() => {
  if (!faqs.value) return []
  if (!searchQuery.value) return faqs.value
  
  const query = searchQuery.value.toLowerCase()
  return faqs.value.filter(
    faq =>
      faq.question.toLowerCase().includes(query) ||
      faq.answer.toLowerCase().includes(query)
  )
})

// 切换展开状态
const toggleItem = (id: number) => {
  const index = expandedItems.value.indexOf(id)
  if (index === -1) {
    expandedItems.value.push(id)
  } else {
    expandedItems.value.splice(index, 1)
  }
}

const isExpanded = (id: number) => expandedItems.value.includes(id)
</script>

<template>
  <div class="py-8">
    <div class="container mx-auto px-4">
      <!-- 页面标题 -->
      <div class="text-center mb-12">
        <h1 class="text-4xl font-bold mb-4">常见问题</h1>
        <p class="text-lg text-muted-foreground max-w-2xl mx-auto">
          在这里您可以找到常见问题的答案
        </p>
      </div>

      <!-- 搜索 -->
      <div class="max-w-xl mx-auto mb-12">
        <div class="relative">
          <Search class="absolute left-4 top-1/2 -translate-y-1/2 h-5 w-5 text-muted-foreground" />
          <UiInput
            v-model="searchQuery"
            placeholder="搜索问题..."
            class="pl-12 h-12 text-lg"
          />
        </div>
      </div>

      <!-- FAQ列表 -->
      <div class="max-w-3xl mx-auto space-y-4">
        <template v-if="filteredFaqs.length">
          <UiCard
            v-for="faq in filteredFaqs"
            :key="faq.id"
            class="overflow-hidden"
          >
            <button
              class="w-full p-6 flex items-center justify-between text-left hover:bg-muted/50 transition-colors"
              @click="toggleItem(faq.id)"
            >
              <span class="font-medium pr-4">{{ faq.question }}</span>
              <ChevronDown
                class="h-5 w-5 flex-shrink-0 text-muted-foreground transition-transform"
                :class="{ 'rotate-180': isExpanded(faq.id) }"
              />
            </button>
            <div
              v-if="isExpanded(faq.id)"
              class="px-6 pb-6 pt-0"
            >
              <div class="prose prose-sm max-w-none text-muted-foreground" v-html="faq.answer" />
            </div>
          </UiCard>
        </template>

        <!-- 无结果 -->
        <div v-else class="text-center py-12">
          <p class="text-muted-foreground">
            {{ searchQuery ? '未找到相关问题' : '暂无常见问题' }}
          </p>
        </div>
      </div>

      <!-- 没找到答案 -->
      <div class="text-center mt-12 py-8 border-t">
        <h3 class="text-xl font-semibold mb-4">没有找到您要的答案？</h3>
        <p class="text-muted-foreground mb-6">
          如果您有其他问题，请随时联系我们的客服团队
        </p>
        <NuxtLink to="/contact">
          <UiButton>联系我们</UiButton>
        </NuxtLink>
      </div>
    </div>
  </div>
</template>
