export const useApi = () => {
  const config = useRuntimeConfig()
  const apiBase = config.public.apiBase

  const request = async <T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> => {
    const url = `${apiBase}${endpoint}`
    
    const defaultOptions: RequestInit = {
      headers: {
        'Content-Type': 'application/json',
      },
    }

    const response = await fetch(url, {
      ...defaultOptions,
      ...options,
      headers: {
        ...defaultOptions.headers,
        ...options.headers,
      },
    })

    const data = await response.json()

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

  return {
    get,
    post,
    put,
    del,
    request,
  }
}
