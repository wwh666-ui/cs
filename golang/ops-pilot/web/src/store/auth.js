import { defineStore } from 'pinia'
import { ref } from 'vue'
import request from '@/api/request'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || '')
  const userInfo = ref(JSON.parse(localStorage.getItem('userInfo') || 'null'))

  const login = async (username, password) => {
    const { data } = await request.post('/auth/login', { username, password })
    token.value = data.token
    userInfo.value = data.user
    localStorage.setItem('token', data.token)
    localStorage.setItem('userInfo', JSON.stringify(data.user))
  }

  const logout = () => {
    token.value = ''
    userInfo.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('userInfo')
  }

  const getUserInfo = async () => {
    const { data } = await request.get('/auth/info')
    userInfo.value = data
    localStorage.setItem('userInfo', JSON.stringify(data))
  }

  return { token, userInfo, login, logout, getUserInfo }
})
