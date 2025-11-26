<script setup lang="ts">
import {
  LayoutDashboard,
  Package,
  FileText,
  FolderTree,
  Tags,
  MessageSquare,
  Star,
  HelpCircle,
  Image,
  Settings,
  LogOut,
  Menu,
  X,
  User,
  Moon,
  Sun,
} from 'lucide-vue-next'

const authStore = useAuthStore()
const colorMode = useColorMode()

const isSidebarOpen = ref(true)
const isMobileMenuOpen = ref(false)

const navigation = [
  { name: '仪表盘', href: '/', icon: LayoutDashboard },
  { name: '产品管理', href: '/products', icon: Package },
  { name: '文章管理', href: '/articles', icon: FileText },
  { name: '分类管理', href: '/categories', icon: FolderTree },
  { name: '标签管理', href: '/tags', icon: Tags },
  { name: '咨询管理', href: '/inquiries', icon: MessageSquare },
  { name: '评价管理', href: '/reviews', icon: Star },
  { name: 'FAQ管理', href: '/faq', icon: HelpCircle },
  { name: 'Banner管理', href: '/banners', icon: Image },
  { name: '系统设置', href: '/settings', icon: Settings },
  { name: '个人设置', href: '/profile', icon: User },
]

const toggleDarkMode = () => {
  colorMode.preference = colorMode.value === 'dark' ? 'light' : 'dark'
}

const handleLogout = () => {
  authStore.logout()
  navigateTo('/login')
}
</script>

<template>
  <div class="min-h-screen flex">
    <!-- Sidebar -->
    <aside
      class="fixed inset-y-0 left-0 z-50 w-64 bg-card border-r transform transition-transform duration-200 lg:translate-x-0"
      :class="isMobileMenuOpen ? 'translate-x-0' : '-translate-x-full'"
    >
      <div class="flex flex-col h-full">
        <!-- Logo -->
        <div class="h-16 flex items-center justify-between px-4 border-b">
          <NuxtLink to="/" class="flex items-center gap-2">
            <div class="h-8 w-8 rounded-lg bg-primary flex items-center justify-center">
              <span class="text-primary-foreground font-bold">B</span>
            </div>
            <span class="font-bold">管理后台</span>
          </NuxtLink>
          <button class="lg:hidden" @click="isMobileMenuOpen = false">
            <X class="h-5 w-5" />
          </button>
        </div>

        <!-- Navigation -->
        <nav class="flex-1 overflow-y-auto py-4">
          <ul class="space-y-1 px-2">
            <li v-for="item in navigation" :key="item.name">
              <NuxtLink
                :to="item.href"
                class="flex items-center gap-3 px-3 py-2 rounded-md text-sm font-medium transition-colors hover:bg-muted"
                active-class="bg-primary text-primary-foreground hover:bg-primary"
                @click="isMobileMenuOpen = false"
              >
                <component :is="item.icon" class="h-5 w-5" />
                {{ item.name }}
              </NuxtLink>
            </li>
          </ul>
        </nav>

        <!-- User -->
        <div class="border-t p-4">
          <NuxtLink to="/profile" class="flex items-center gap-3 mb-4 hover:bg-muted rounded-lg p-2 -m-2 transition-colors">
            <div class="h-10 w-10 rounded-full bg-muted flex items-center justify-center overflow-hidden">
              <img v-if="authStore.user?.avatar" :src="authStore.user.avatar" class="w-full h-full object-cover" />
              <User v-else class="h-5 w-5" />
            </div>
            <div class="flex-1 min-w-0">
              <div class="font-medium truncate">{{ authStore.user?.name || 'Admin' }}</div>
              <div class="text-sm text-muted-foreground truncate">{{ authStore.user?.email }}</div>
            </div>
          </NuxtLink>
          <button
            class="w-full flex items-center gap-2 px-3 py-2 rounded-md text-sm text-destructive hover:bg-destructive/10 transition-colors"
            @click="handleLogout"
          >
            <LogOut class="h-4 w-4" />
            退出登录
          </button>
        </div>
      </div>
    </aside>

    <!-- Overlay -->
    <div
      v-if="isMobileMenuOpen"
      class="fixed inset-0 bg-black/50 z-40 lg:hidden"
      @click="isMobileMenuOpen = false"
    />

    <!-- Main content -->
    <div class="flex-1 lg:pl-64">
      <!-- Header -->
      <header class="sticky top-0 z-30 h-16 bg-background/95 backdrop-blur border-b flex items-center px-4 gap-4">
        <button class="lg:hidden" @click="isMobileMenuOpen = true">
          <Menu class="h-5 w-5" />
        </button>
        <div class="flex-1" />
        <button
          class="h-9 w-9 rounded-md border flex items-center justify-center hover:bg-muted"
          @click="toggleDarkMode"
        >
          <Sun v-if="colorMode.value === 'dark'" class="h-4 w-4" />
          <Moon v-else class="h-4 w-4" />
        </button>
      </header>

      <!-- Page content -->
      <main class="p-6">
        <slot />
      </main>
    </div>
  </div>
</template>
