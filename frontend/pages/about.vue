<script setup lang="ts">
import { CheckCircle, Users, Award, Globe } from 'lucide-vue-next'
import type { Page } from '~/types'

useSeoMeta({
  title: '关于我们 - B2B企业官网',
  description: '了解我们的企业文化、发展历程和核心价值',
})

const api = useApi()

const { data: pageData } = await useAsyncData('aboutPage', () =>
  api.get<Page>('/pages/about').catch(() => null)
)

const stats = [
  { label: '成立年份', value: '2010' },
  { label: '服务客户', value: '1000+' },
  { label: '团队成员', value: '200+' },
  { label: '覆盖地区', value: '50+' },
]

const values = [
  { icon: CheckCircle, title: '品质至上', desc: '我们始终坚持最高的质量标准，确保每一个产品都经过严格检验。' },
  { icon: Users, title: '客户第一', desc: '以客户需求为中心，提供专业、高效、贴心的服务体验。' },
  { icon: Award, title: '持续创新', desc: '不断投入研发，引领行业技术发展，为客户创造更大价值。' },
  { icon: Globe, title: '合作共赢', desc: '与合作伙伴建立长期稳定的合作关系，共同成长发展。' },
]
</script>

<template>
  <div class="py-8">
    <!-- Hero -->
    <section class="bg-gradient-to-br from-primary/10 via-background to-background py-20">
      <div class="container mx-auto px-4 text-center">
        <h1 class="text-4xl lg:text-5xl font-bold mb-4">关于我们</h1>
        <p class="text-lg text-muted-foreground max-w-2xl mx-auto">
          我们是一家专注于B2B企业服务的专业公司，致力于为客户提供优质的产品和服务
        </p>
      </div>
    </section>

    <!-- Stats -->
    <section class="py-16 border-b">
      <div class="container mx-auto px-4">
        <div class="grid grid-cols-2 md:grid-cols-4 gap-8">
          <div v-for="stat in stats" :key="stat.label" class="text-center">
            <div class="text-4xl font-bold text-primary mb-2">{{ stat.value }}</div>
            <div class="text-muted-foreground">{{ stat.label }}</div>
          </div>
        </div>
      </div>
    </section>

    <!-- Company Intro -->
    <section class="py-16">
      <div class="container mx-auto px-4">
        <div class="grid lg:grid-cols-2 gap-12 items-center">
          <div>
            <h2 class="text-3xl font-bold mb-6">公司简介</h2>
            <div v-if="pageData?.content" class="prose max-w-none" v-html="pageData.content" />
            <div v-else class="space-y-4 text-muted-foreground">
              <p>
                我们成立于2010年，是一家专业的B2B企业服务公司。多年来，我们始终秉承"品质至上、客户第一"的经营理念，为众多企业客户提供优质的产品和专业的服务。
              </p>
              <p>
                公司拥有一支经验丰富的专业团队，具备完善的质量管理体系和售后服务体系。我们的产品已经服务于全球50多个国家和地区的客户，赢得了广泛的认可和好评。
              </p>
              <p>
                展望未来，我们将继续坚持创新驱动发展战略，不断提升产品品质和服务水平，为客户创造更大的价值。
              </p>
            </div>
          </div>
          <div class="relative">
            <div class="absolute inset-0 bg-gradient-to-r from-primary/20 to-primary/5 rounded-3xl blur-3xl" />
            <img
              src="https://images.unsplash.com/photo-1497366216548-37526070297c?w=600&h=400&fit=crop"
              alt="Company"
              class="relative rounded-2xl shadow-xl"
            />
          </div>
        </div>
      </div>
    </section>

    <!-- Values -->
    <section class="py-16 bg-muted/30">
      <div class="container mx-auto px-4">
        <div class="text-center mb-12">
          <h2 class="text-3xl font-bold mb-4">核心价值观</h2>
          <p class="text-muted-foreground max-w-2xl mx-auto">
            我们的价值观指引着我们的每一个决策和行动
          </p>
        </div>
        <div class="grid md:grid-cols-2 lg:grid-cols-4 gap-6">
          <UiCard v-for="value in values" :key="value.title" class="p-6 text-center">
            <component :is="value.icon" class="h-12 w-12 mx-auto mb-4 text-primary" />
            <h3 class="font-semibold text-lg mb-2">{{ value.title }}</h3>
            <p class="text-sm text-muted-foreground">{{ value.desc }}</p>
          </UiCard>
        </div>
      </div>
    </section>

    <!-- CTA -->
    <section class="py-16">
      <div class="container mx-auto px-4 text-center">
        <h2 class="text-3xl font-bold mb-4">想了解更多？</h2>
        <p class="text-muted-foreground mb-8 max-w-2xl mx-auto">
          如果您想了解更多关于我们公司和产品的信息，欢迎与我们联系
        </p>
        <NuxtLink to="/contact">
          <UiButton size="lg">联系我们</UiButton>
        </NuxtLink>
      </div>
    </section>
  </div>
</template>
