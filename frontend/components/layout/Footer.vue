<script setup lang="ts">
import { Phone, Mail, MapPin } from 'lucide-vue-next'
</script>

<template>
  <footer class="border-t bg-muted/30">
    <div class="container mx-auto px-4 py-12">
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-8">
        <!-- 公司信息 -->
        <div class="space-y-4">
          <div class="flex items-center space-x-2">
            <div class="h-8 w-8 rounded-lg bg-primary flex items-center justify-center">
              <span class="text-primary-foreground font-bold text-lg">B</span>
            </div>
            <span class="text-xl font-bold">B2B企业官网</span>
          </div>
          <p class="text-sm text-muted-foreground">
            专业的B2B企业服务平台，为您提供优质的产品和服务。
          </p>
        </div>

        <!-- 快速链接 -->
        <div>
          <h3 class="font-semibold mb-4">快速链接</h3>
          <ul class="space-y-2 text-sm">
            <li><NuxtLink to="/products" class="text-muted-foreground hover:text-primary">产品中心</NuxtLink></li>
            <li><NuxtLink to="/articles" class="text-muted-foreground hover:text-primary">新闻动态</NuxtLink></li>
            <li><NuxtLink to="/about" class="text-muted-foreground hover:text-primary">关于我们</NuxtLink></li>
            <li><NuxtLink to="/faq" class="text-muted-foreground hover:text-primary">常见问题</NuxtLink></li>
          </ul>
        </div>

        <!-- 客户服务 -->
        <div>
          <h3 class="font-semibold mb-4">客户服务</h3>
          <ul class="space-y-2 text-sm">
            <li><NuxtLink to="/contact" class="text-muted-foreground hover:text-primary">联系我们</NuxtLink></li>
            <li><NuxtLink to="/reviews" class="text-muted-foreground hover:text-primary">客户评价</NuxtLink></li>
            <li><a href="#" class="text-muted-foreground hover:text-primary">售后服务</a></li>
            <li><a href="#" class="text-muted-foreground hover:text-primary">技术支持</a></li>
          </ul>
        </div>

        <!-- 联系方式 -->
        <div>
          <h3 class="font-semibold mb-4">联系我们</h3>
          <ul class="space-y-3 text-sm">
            <li class="flex items-start gap-2">
              <Phone class="h-4 w-4 mt-0.5 text-muted-foreground" />
              <span class="text-muted-foreground">+86 123 4567 8900</span>
            </li>
            <li class="flex items-start gap-2">
              <Mail class="h-4 w-4 mt-0.5 text-muted-foreground" />
              <span class="text-muted-foreground">contact@example.com</span>
            </li>
            <li class="flex items-start gap-2">
              <MapPin class="h-4 w-4 mt-0.5 text-muted-foreground" />
              <span class="text-muted-foreground">中国上海市浦东新区</span>
            </li>
          </ul>
        </div>
      </div>

      <!-- 版权信息 -->
      <div class="mt-12 pt-8 border-t text-center text-sm text-muted-foreground">
        <p>© {{ new Date().getFullYear() }} B2B企业官网. All rights reserved.</p>
      </div>
    </div>
  </footer>
</template>
