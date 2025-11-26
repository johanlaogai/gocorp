import { defineStore } from 'pinia'

interface User {
  id: number
  username: string
  name: string
  email: string
  role: string
  avatar: string
}

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: '' as string,
    user: null as User | null,
  }),

  getters: {
    isAuthenticated: (state) => !!state.token,
    isAdmin: (state) => state.user?.role === 'admin',
  },

  actions: {
    setToken(token: string) {
      this.token = token
      if (process.client) {
        localStorage.setItem('admin_token', token)
      }
    },

    setUser(user: User) {
      this.user = user
    },

    loadFromStorage() {
      if (process.client) {
        const token = localStorage.getItem('admin_token')
        if (token) {
          this.token = token
        }
      }
    },

    logout() {
      this.token = ''
      this.user = null
      if (process.client) {
        localStorage.removeItem('admin_token')
      }
    },
  },
})
