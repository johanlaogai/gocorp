<script setup lang="ts">
definePageMeta({ middleware: 'auth' })

const { $api } = useNuxtApp()
const loading = ref(true)
const saving = ref(false)
const activeTab = ref('basic')

const settings = ref({
  site_name: '',
  site_description: '',
  site_keywords: '',
  site_logo: '',
  site_favicon: '',
  contact_email: '',
  contact_phone: '',
  contact_address: '',
  social_wechat: '',
  social_weibo: '',
  social_linkedin: '',
  footer_copyright: '',
  footer_icp: ''
})

const fetchSettings = async () => {
  loading.value = true
  try {
    const { data } = await $api('/admin/settings/basic')
    if (data) {
      Object.keys(settings.value).forEach(key => {
        const found = data.find((s: any) => s.key === key)
        if (found) settings.value[key as keyof typeof settings.value] = found.value
      })
    }
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

const saveSettings = async () => {
  saving.value = true
  try {
    const items = Object.entries(settings.value).map(([key, value]) => ({
      key,
      value,
      group: 'basic'
    }))
    for (const item of items) {
      await $api('/admin/settings', { method: 'POST', body: item })
    }
    alert('保存成功')
  } catch (e) {
    console.error(e)
    alert('保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(fetchSettings)
</script>

<template>
  <div>
    <div class="flex justify-between items-center mb-6">
      <h1 class="text-2xl font-bold">系统设置</h1>
      <button @click="saveSettings" :disabled="saving" 
        class="px-4 py-2 bg-primary text-white rounded-lg hover:bg-primary/90 disabled:opacity-50">
        {{ saving ? '保存中...' : '保存设置' }}
      </button>
    </div>

    <div v-if="loading" class="text-center py-8 text-gray-500">加载中...</div>
    <div v-else class="bg-white rounded-lg shadow">
      <!-- Tabs -->
      <div class="border-b">
        <nav class="flex -mb-px">
          <button @click="activeTab = 'basic'" 
            :class="activeTab === 'basic' ? 'border-primary text-primary' : 'border-transparent text-gray-500'"
            class="px-6 py-3 border-b-2 font-medium">
            基本设置
          </button>
          <button @click="activeTab = 'contact'" 
            :class="activeTab === 'contact' ? 'border-primary text-primary' : 'border-transparent text-gray-500'"
            class="px-6 py-3 border-b-2 font-medium">
            联系信息
          </button>
          <button @click="activeTab = 'social'" 
            :class="activeTab === 'social' ? 'border-primary text-primary' : 'border-transparent text-gray-500'"
            class="px-6 py-3 border-b-2 font-medium">
            社交媒体
          </button>
          <button @click="activeTab = 'footer'" 
            :class="activeTab === 'footer' ? 'border-primary text-primary' : 'border-transparent text-gray-500'"
            class="px-6 py-3 border-b-2 font-medium">
            页脚设置
          </button>
        </nav>
      </div>

      <div class="p-6">
        <!-- Basic Settings -->
        <div v-show="activeTab === 'basic'" class="space-y-4">
          <div>
            <label class="block text-sm font-medium mb-1">网站名称</label>
            <input v-model="settings.site_name" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">网站描述</label>
            <textarea v-model="settings.site_description" rows="3" class="w-full px-3 py-2 border rounded-lg"></textarea>
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">SEO关键词</label>
            <input v-model="settings.site_keywords" type="text" class="w-full px-3 py-2 border rounded-lg" 
              placeholder="关键词1, 关键词2, 关键词3" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">Logo URL</label>
            <input v-model="settings.site_logo" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">Favicon URL</label>
            <input v-model="settings.site_favicon" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
        </div>

        <!-- Contact Settings -->
        <div v-show="activeTab === 'contact'" class="space-y-4">
          <div>
            <label class="block text-sm font-medium mb-1">联系邮箱</label>
            <input v-model="settings.contact_email" type="email" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">联系电话</label>
            <input v-model="settings.contact_phone" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">公司地址</label>
            <textarea v-model="settings.contact_address" rows="2" class="w-full px-3 py-2 border rounded-lg"></textarea>
          </div>
        </div>

        <!-- Social Settings -->
        <div v-show="activeTab === 'social'" class="space-y-4">
          <div>
            <label class="block text-sm font-medium mb-1">微信公众号</label>
            <input v-model="settings.social_wechat" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">微博</label>
            <input v-model="settings.social_weibo" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">LinkedIn</label>
            <input v-model="settings.social_linkedin" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
        </div>

        <!-- Footer Settings -->
        <div v-show="activeTab === 'footer'" class="space-y-4">
          <div>
            <label class="block text-sm font-medium mb-1">版权信息</label>
            <input v-model="settings.footer_copyright" type="text" class="w-full px-3 py-2 border rounded-lg" 
              placeholder="© 2024 公司名称. All rights reserved." />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">ICP备案号</label>
            <input v-model="settings.footer_icp" type="text" class="w-full px-3 py-2 border rounded-lg" 
              placeholder="京ICP备XXXXXXXX号" />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
