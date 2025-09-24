import { defineStore } from 'pinia'
import api from '@/services/api'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null,
    token: localStorage.getItem('auth_token') || null,
    isAuthenticated: !!localStorage.getItem('auth_token')
  }),
  
  actions: {
    async login(email, password) {
      try {
        const response = await api.auth.login({ email, password })
        this.token = response.data.token
        this.user = response.data.user
        this.isAuthenticated = true
        
        localStorage.setItem('auth_token', this.token)
        
        return { success: true }
      } catch (error) {
        return {
          success: false,
          error: error.response?.data?.error || 'ログインに失敗しました'
        }
      }
    },
    
    async register(email, password, name) {
      try {
        const response = await api.auth.register({ email, password, name })
        this.token = response.data.token
        this.user = response.data.user
        this.isAuthenticated = true
        
        localStorage.setItem('auth_token', this.token)
        
        return { success: true }
      } catch (error) {
        return {
          success: false,
          error: error.response?.data?.error || '登録に失敗しました'
        }
      }
    },
    
    logout() {
      this.user = null
      this.token = null
      this.isAuthenticated = false
      localStorage.removeItem('auth_token')
    }
  }
})
