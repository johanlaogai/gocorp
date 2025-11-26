<script setup lang="ts">
definePageMeta({ middleware: 'auth' })

const { $api } = useNuxtApp()
const authStore = useAuthStore()

const loading = ref(true)
const saving = ref(false)
const changingPassword = ref(false)

const toast = ref({ show: false, message: '', type: 'info' as 'success' | 'error' | 'warning' | 'info' })
const showToast = (message: string, type: 'success' | 'error' | 'warning' | 'info' = 'info') => {
  toast.value = { show: true, message, type }
}

const profile = ref({
  username: '',
  name: '',
  email: '',
  avatar: ''
})

const passwordForm = ref({
  old_password: '',
  new_password: '',
  confirm_password: ''
})

const fetchProfile = async () => {
  loading.value = true
  try {
    const { data } = await $api('/admin/profile')
    profile.value = {
      username: data.username || '',
      name: data.name || '',
      email: data.email || '',
      avatar: data.avatar || ''
    }
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

const handleAvatarUpload = async (event: Event) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return

  try {
    const formData = new FormData()
    formData.append('file', file)
    formData.append('folder', 'avatars')

    const config = useRuntimeConfig()
    const response = await fetch(`${config.public.apiBase}/admin/upload`, {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${authStore.token}`,
      },
      body: formData,
    })

    const result = await response.json()
    if (result.code === 0) {
      profile.value.avatar = result.data.url
      showToast('头像上传成功', 'success')
    } else {
      showToast(result.message || '上传失败', 'error')
    }
  } catch (e: any) {
    showToast(e.message || '上传失败', 'error')
  }
  input.value = ''
}

const saveProfile = async () => {
  saving.value = true
  try {
    await $api('/admin/profile', {
      method: 'PUT',
      body: {
        name: profile.value.name,
        email: profile.value.email,
        avatar: profile.value.avatar
      }
    })
    // 更新本地存储的用户信息
    authStore.setUser({
      ...authStore.user,
      name: profile.value.name,
      email: profile.value.email,
      avatar: profile.value.avatar
    })
    showToast('个人信息更新成功', 'success')
  } catch (e: any) {
    showToast(e.message || '更新失败', 'error')
  } finally {
    saving.value = false
  }
}

const changePassword = async () => {
  if (!passwordForm.value.old_password || !passwordForm.value.new_password) {
    showToast('请填写完整的密码信息', 'warning')
    return
  }
  if (passwordForm.value.new_password.length < 6) {
    showToast('新密码长度不能少于6位', 'warning')
    return
  }
  if (passwordForm.value.new_password !== passwordForm.value.confirm_password) {
    showToast('两次输入的新密码不一致', 'warning')
    return
  }

  changingPassword.value = true
  try {
    await $api('/admin/password', {
      method: 'PUT',
      body: {
        old_password: passwordForm.value.old_password,
        new_password: passwordForm.value.new_password
      }
    })
    showToast('密码修改成功', 'success')
    passwordForm.value = { old_password: '', new_password: '', confirm_password: '' }
  } catch (e: any) {
    showToast(e.message || '密码修改失败', 'error')
  } finally {
    changingPassword.value = false
  }
}

onMounted(fetchProfile)
</script>

<template>
  <div>
    <Toast :show="toast.show" :message="toast.message" :type="toast.type" @close="toast.show = false" />
    
    <h1 class="text-2xl font-bold mb-6">个人设置</h1>

    <div v-if="loading" class="text-center py-12 text-gray-500">加载中...</div>

    <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- 基本信息 -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-semibold mb-4">基本信息</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium mb-1">用户名</label>
            <input v-model="profile.username" type="text" disabled
              class="w-full px-3 py-2 border rounded-lg bg-gray-100 cursor-not-allowed" />
            <p class="text-xs text-gray-500 mt-1">用户名不可修改</p>
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">姓名</label>
            <input v-model="profile.name" type="text" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">邮箱</label>
            <input v-model="profile.email" type="email" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">头像</label>
            <div class="flex items-center gap-4">
              <div class="w-20 h-20 rounded-full bg-gray-200 overflow-hidden flex items-center justify-center">
                <img v-if="profile.avatar" :src="profile.avatar" class="w-full h-full object-cover" />
                <span v-else class="text-gray-400 text-2xl">{{ profile.name?.[0] || profile.username?.[0] || '?' }}</span>
              </div>
              <label class="px-4 py-2 bg-gray-100 hover:bg-gray-200 rounded-lg cursor-pointer">
                <span>上传头像</span>
                <input type="file" accept="image/*" class="hidden" @change="handleAvatarUpload" />
              </label>
            </div>
          </div>
          <button @click="saveProfile" :disabled="saving"
            class="w-full py-2 bg-primary text-white rounded-lg hover:bg-primary/90 disabled:opacity-50">
            {{ saving ? '保存中...' : '保存信息' }}
          </button>
        </div>
      </div>

      <!-- 修改密码 -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-lg font-semibold mb-4">修改密码</h2>
        <div class="space-y-4">
          <div>
            <label class="block text-sm font-medium mb-1">当前密码</label>
            <input v-model="passwordForm.old_password" type="password" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">新密码</label>
            <input v-model="passwordForm.new_password" type="password" class="w-full px-3 py-2 border rounded-lg" />
            <p class="text-xs text-gray-500 mt-1">密码长度至少6位</p>
          </div>
          <div>
            <label class="block text-sm font-medium mb-1">确认新密码</label>
            <input v-model="passwordForm.confirm_password" type="password" class="w-full px-3 py-2 border rounded-lg" />
          </div>
          <button @click="changePassword" :disabled="changingPassword"
            class="w-full py-2 bg-primary text-white rounded-lg hover:bg-primary/90 disabled:opacity-50">
            {{ changingPassword ? '修改中...' : '修改密码' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
