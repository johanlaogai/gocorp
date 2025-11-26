export const useAdminApi = () => {
  const config = useRuntimeConfig()
  const apiBase = config.public.apiBase
  const authStore = useAuthStore()

  const request = async <T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> => {
    const url = `${apiBase}${endpoint}`
    
    const headers: HeadersInit = {
      'Content-Type': 'application/json',
    }

    if (authStore.token) {
      headers['Authorization'] = `Bearer ${authStore.token}`
    }

    const response = await fetch(url, {
      ...options,
      headers: {
        ...headers,
        ...options.headers,
      },
    })

    const data = await response.json()

    if (response.status === 401) {
      authStore.logout()
      navigateTo('/login')
      throw new Error('请重新登录')
    }

    if (data.code !== 0) {
      throw new Error(data.message || '请求失败')
    }

    return data.data
  }

  const get = <T>(endpoint: string) => request<T>(endpoint)

  const post = <T>(endpoint: string, body: any) =>
    request<T>(endpoint, {
      method: 'POST',
      body: JSON.stringify(body),
    })

  const put = <T>(endpoint: string, body: any) =>
    request<T>(endpoint, {
      method: 'PUT',
      body: JSON.stringify(body),
    })

  const del = <T>(endpoint: string) =>
    request<T>(endpoint, {
      method: 'DELETE',
    })

  // 上传文件
  const upload = async (file: File, folder: string = 'uploads') => {
    const formData = new FormData()
    formData.append('file', file)
    formData.append('folder', folder)

    const response = await fetch(`${apiBase}/admin/upload`, {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${authStore.token}`,
      },
      body: formData,
    })

    const data = await response.json()
    if (data.code !== 0) {
      throw new Error(data.message || '上传失败')
    }
    return data.data
  }

  return {
    get,
    post,
    put,
    del,
    upload,
    request,
  }
}
