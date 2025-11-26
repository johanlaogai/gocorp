<script setup lang="ts">
import type { Review, PageData } from '~/types'

useSeoMeta({
  title: '客户评价 - B2B企业官网',
  description: '查看客户对我们产品和服务的真实评价',
})

const api = useApi()

const page = ref(1)
const pageSize = ref(12)

const { data: reviewsData } = await useAsyncData(
  'allReviews',
  () => api.get<PageData<Review>>(`/reviews?page=${page.value}&page_size=${pageSize.value}`),
  { watch: [page] }
)

const totalPages = computed(() => {
  if (!reviewsData.value) return 0
  return Math.ceil(reviewsData.value.total / pageSize.value)
})

// 计算平均评分
const averageRating = computed(() => {
  if (!reviewsData.value?.list?.length) return 0
  const sum = reviewsData.value.list.reduce((acc, r) => acc + r.rating, 0)
  return (sum / reviewsData.value.list.length).toFixed(1)
})
</script>

<template>
  <div class="py-8">
    <div class="container mx-auto px-4">
      <!-- 页面标题 -->
      <div class="text-center mb-12">
        <h1 class="text-4xl font-bold mb-4">客户评价</h1>
        <p class="text-lg text-muted-foreground max-w-2xl mx-auto">
          来自客户的真实反馈和评价
        </p>
      </div>

      <!-- 评价统计 -->
      <UiCard class="p-8 mb-12 max-w-xl mx-auto text-center">
        <div class="text-5xl font-bold text-primary mb-2">{{ averageRating }}</div>
        <div class="flex items-center justify-center gap-1 mb-2">
          <template v-for="i in 5" :key="i">
            <svg
              class="h-6 w-6"
              :class="i <= Math.round(Number(averageRating)) ? 'text-yellow-400 fill-current' : 'text-gray-300'"
              viewBox="0 0 20 20"
            >
              <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z" />
            </svg>
          </template>
        </div>
        <div class="text-muted-foreground">基于 {{ reviewsData?.total || 0 }} 条评价</div>
      </UiCard>

      <!-- 评价列表 -->
      <div class="grid md:grid-cols-2 lg:grid-cols-3 gap-6">
        <UiCard v-for="review in reviewsData?.list" :key="review.id" class="p-6">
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
          <p class="text-muted-foreground mb-4">"{{ review.content }}"</p>
          <div class="flex items-center gap-3 pt-4 border-t">
            <div class="h-10 w-10 rounded-full bg-muted flex items-center justify-center">
              <img
                v-if="review.avatar"
                :src="review.avatar"
                :alt="review.name"
                class="h-10 w-10 rounded-full object-cover"
              />
              <span v-else class="text-sm font-medium">{{ review.name.charAt(0) }}</span>
            </div>
            <div>
              <div class="font-medium">{{ review.name }}</div>
              <div class="text-sm text-muted-foreground">
                {{ review.position ? `${review.position}，` : '' }}{{ review.company }}
              </div>
            </div>
          </div>
        </UiCard>
      </div>

      <!-- 无数据 -->
      <div v-if="!reviewsData?.list?.length" class="text-center py-12">
        <p class="text-muted-foreground">暂无评价</p>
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
