<script setup lang="ts">
import { Menu, X, Search, Phone, Mail } from 'lucide-vue-next'

const isMenuOpen = ref(false)

const navigation = [
  { name: '首页', href: '/' },
  { name: '产品中心', href: '/products' },
  { name: '新闻动态', href: '/articles' },
  { name: '关于我们', href: '/about' },
  { name: '常见问题', href: '/faq' },
  { name: '联系我们', href: '/contact' },
]
</script>

<template>
  <header class="sticky top-0 z-50 w-full border-b bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/60">
    <!-- 顶部信息栏 -->
    <div class="hidden md:block border-b bg-muted/50">
      <div class="container mx-auto px-4 py-2 flex justify-between items-center text-sm text-muted-foreground">
        <div class="flex items-center gap-6">
          <a href="tel:+86-123-4567-8900" class="flex items-center gap-1 hover:text-primary">
            <Phone class="h-4 w-4" />
            <span>+86 123 4567 8900</span>
          </a>
          <a href="mailto:contact@example.com" class="flex items-center gap-1 hover:text-primary">
            <Mail class="h-4 w-4" />
            <span>contact@example.com</span>
          </a>
        </div>
        <div class="flex items-center gap-4">
          <span>专业B2B企业服务</span>
        </div>
      </div>
    </div>

    <!-- 主导航 -->
    <div class="container mx-auto px-4">
      <div class="flex h-16 items-center justify-between">
        <!-- Logo -->
        <NuxtLink to="/" class="flex items-center space-x-2">
          <div class="h-8 w-8 rounded-lg bg-primary flex items-center justify-center">
            <span class="text-primary-foreground font-bold text-lg">B</span>
          </div>
          <span class="text-xl font-bold">B2B企业官网</span>
        </NuxtLink>

        <!-- 桌面端导航 -->
        <nav class="hidden md:flex items-center space-x-6">
          <NuxtLink
            v-for="item in navigation"
            :key="item.name"
            :to="item.href"
            class="text-sm font-medium transition-colors hover:text-primary"
            active-class="text-primary"
          >
            {{ item.name }}
          </NuxtLink>
        </nav>

        <!-- 搜索和操作 -->
        <div class="flex items-center gap-4">
          <button class="hidden md:flex items-center justify-center h-9 w-9 rounded-md border hover:bg-accent">
            <Search class="h-4 w-4" />
          </button>
          
          <!-- 移动端菜单按钮 -->
          <button
            class="md:hidden flex items-center justify-center h-9 w-9 rounded-md border"
            @click="isMenuOpen = !isMenuOpen"
          >
            <Menu v-if="!isMenuOpen" class="h-5 w-5" />
            <X v-else class="h-5 w-5" />
          </button>
        </div>
      </div>
    </div>

    <!-- 移动端菜单 -->
    <div
      v-if="isMenuOpen"
      class="md:hidden border-t bg-background"
    >
      <nav class="container mx-auto px-4 py-4 flex flex-col space-y-4">
        <NuxtLink
          v-for="item in navigation"
          :key="item.name"
          :to="item.href"
          class="text-sm font-medium py-2 transition-colors hover:text-primary"
          active-class="text-primary"
          @click="isMenuOpen = false"
        >
          {{ item.name }}
        </NuxtLink>
      </nav>
    </div>
  </header>
</template>
