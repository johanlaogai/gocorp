<script setup lang="ts">
import { Phone, Mail, MapPin, Clock, Send } from 'lucide-vue-next'

useSeoMeta({
  title: '联系我们 - B2B企业官网',
  description: '与我们取得联系，获取产品咨询和技术支持',
})

const api = useApi()

// 表单数据
const form = reactive({
  name: '',
  email: '',
  phone: '',
  company: '',
  subject: '',
  message: '',
})

const isSubmitting = ref(false)
const submitSuccess = ref(false)
const submitError = ref('')

// 提交表单
const handleSubmit = async () => {
  if (!form.name || !form.email || !form.message) {
    submitError.value = '请填写必填字段'
    return
  }

  isSubmitting.value = true
  submitError.value = ''

  try {
    await api.post('/inquiries', {
      ...form,
      source: 'contact',
    })
    submitSuccess.value = true
    // 重置表单
    Object.assign(form, {
      name: '',
      email: '',
      phone: '',
      company: '',
      subject: '',
      message: '',
    })
  } catch (error: any) {
    submitError.value = error.message || '提交失败，请稍后重试'
  } finally {
    isSubmitting.value = false
  }
}

const contactInfo = [
  { icon: Phone, label: '电话', value: '+86 123 4567 8900', href: 'tel:+86-123-4567-8900' },
  { icon: Mail, label: '邮箱', value: 'contact@example.com', href: 'mailto:contact@example.com' },
  { icon: MapPin, label: '地址', value: '中国上海市浦东新区XX路XX号' },
  { icon: Clock, label: '工作时间', value: '周一至周五 9:00-18:00' },
]
</script>

<template>
  <div class="py-8">
    <div class="container mx-auto px-4">
      <!-- 页面标题 -->
      <div class="text-center mb-12">
        <h1 class="text-4xl font-bold mb-4">联系我们</h1>
        <p class="text-lg text-muted-foreground max-w-2xl mx-auto">
          如有任何问题或需求，请随时与我们联系，我们将尽快回复您
        </p>
      </div>

      <div class="grid lg:grid-cols-3 gap-12">
        <!-- 联系信息 -->
        <div class="space-y-6">
          <h2 class="text-2xl font-bold mb-6">联系方式</h2>
          
          <div v-for="info in contactInfo" :key="info.label" class="flex gap-4">
            <div class="h-12 w-12 rounded-lg bg-primary/10 flex items-center justify-center flex-shrink-0">
              <component :is="info.icon" class="h-6 w-6 text-primary" />
            </div>
            <div>
              <div class="text-sm text-muted-foreground">{{ info.label }}</div>
              <a
                v-if="info.href"
                :href="info.href"
                class="font-medium hover:text-primary transition-colors"
              >
                {{ info.value }}
              </a>
              <div v-else class="font-medium">{{ info.value }}</div>
            </div>
          </div>

          <!-- 地图占位 -->
          <UiCard class="p-4 mt-8">
            <div class="aspect-video bg-muted rounded-lg flex items-center justify-center">
              <MapPin class="h-12 w-12 text-muted-foreground" />
              <span class="ml-2 text-muted-foreground">地图加载中...</span>
            </div>
          </UiCard>
        </div>

        <!-- 咨询表单 -->
        <div class="lg:col-span-2">
          <UiCard class="p-8">
            <h2 class="text-2xl font-bold mb-6">在线咨询</h2>
            
            <!-- 成功提示 -->
            <div v-if="submitSuccess" class="mb-6 p-4 bg-green-50 dark:bg-green-900/20 border border-green-200 dark:border-green-800 rounded-lg">
              <p class="text-green-600 dark:text-green-400">
                感谢您的咨询！我们已收到您的信息，将尽快与您联系。
              </p>
            </div>

            <!-- 错误提示 -->
            <div v-if="submitError" class="mb-6 p-4 bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 rounded-lg">
              <p class="text-red-600 dark:text-red-400">{{ submitError }}</p>
            </div>

            <form @submit.prevent="handleSubmit" class="space-y-6">
              <div class="grid md:grid-cols-2 gap-6">
                <div>
                  <label class="block text-sm font-medium mb-2">
                    姓名 <span class="text-red-500">*</span>
                  </label>
                  <UiInput v-model="form.name" placeholder="请输入您的姓名" />
                </div>
                <div>
                  <label class="block text-sm font-medium mb-2">
                    邮箱 <span class="text-red-500">*</span>
                  </label>
                  <UiInput v-model="form.email" type="email" placeholder="请输入您的邮箱" />
                </div>
              </div>

              <div class="grid md:grid-cols-2 gap-6">
                <div>
                  <label class="block text-sm font-medium mb-2">电话</label>
                  <UiInput v-model="form.phone" placeholder="请输入您的电话" />
                </div>
                <div>
                  <label class="block text-sm font-medium mb-2">公司</label>
                  <UiInput v-model="form.company" placeholder="请输入公司名称" />
                </div>
              </div>

              <div>
                <label class="block text-sm font-medium mb-2">主题</label>
                <UiInput v-model="form.subject" placeholder="请输入咨询主题" />
              </div>

              <div>
                <label class="block text-sm font-medium mb-2">
                  留言内容 <span class="text-red-500">*</span>
                </label>
                <UiTextarea
                  v-model="form.message"
                  placeholder="请输入您的留言内容"
                  :rows="5"
                />
              </div>

              <UiButton type="submit" size="lg" :loading="isSubmitting" :disabled="isSubmitting">
                <Send class="h-4 w-4 mr-2" />
                {{ isSubmitting ? '提交中...' : '提交咨询' }}
              </UiButton>
            </form>
          </UiCard>
        </div>
      </div>
    </div>
  </div>
</template>
