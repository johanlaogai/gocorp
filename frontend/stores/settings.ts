import { defineStore } from 'pinia'
import type { Settings } from '~/types'

export const useSettingsStore = defineStore('settings', {
  state: () => ({
    settings: {} as Settings,
    loaded: false,
  }),

  getters: {
    siteName: (state) => state.settings.site_name || 'B2B企业官网',
    siteDescription: (state) => state.settings.site_description || '',
    contactEmail: (state) => state.settings.contact_email || '',
    contactPhone: (state) => state.settings.contact_phone || '',
    contactAddress: (state) => state.settings.contact_address || '',
  },

  actions: {
    async fetchSettings() {
      if (this.loaded) return

      try {
        const api = useApi()
        this.settings = await api.get<Settings>('/settings')
        this.loaded = true
      } catch (error) {
        console.error('Failed to fetch settings:', error)
      }
    },
  },
})
