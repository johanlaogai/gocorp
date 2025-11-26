export default defineNuxtRouteMiddleware((to, from) => {
  const authStore = useAuthStore()
  
  // 在客户端加载token
  if (process.client) {
    authStore.loadFromStorage()
  }

  // 排除登录页
  if (to.path === '/login') {
    if (authStore.isAuthenticated) {
      return navigateTo('/')
    }
    return
  }

  // 检查是否已登录
  if (!authStore.isAuthenticated) {
    return navigateTo('/login')
  }
})
