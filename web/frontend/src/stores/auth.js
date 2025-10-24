import { defineStore } from 'pinia'
import { ref } from 'vue'
import api from '@/api'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || '')
  const isAuthenticated = ref(!!token.value)

  async function login(username, password) {
    try {
      const response = await api.post('/api/login', { username, password })
      token.value = response.data.token
      isAuthenticated.value = true
      localStorage.setItem('token', token.value)
      return true
    } catch (error) {
      console.error('登录失败:', error)
      return false
    }
  }

  function logout() {
    token.value = ''
    isAuthenticated.value = false
    localStorage.removeItem('token')
  }

  return {
    token,
    isAuthenticated,
    login,
    logout
  }
})

