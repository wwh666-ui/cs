import axios from 'axios'
import { ElMessage } from 'element-plus'
import router from '@/router'

const request = axios.create({
  baseURL: '/api/v1',
  timeout: 30000
})

// 请求拦截器
request.interceptors.request.use(config => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
}, error => {
  return Promise.reject(error)
})

// 响应拦截器
request.interceptors.response.use(response => {
  const { code, message, data } = response.data

  if (code === 0) {
    return { data, message }
  }

  ElMessage.error(message || '请求失败')

  if (code === 401) {
    localStorage.removeItem('token')
    router.push('/login')
  }

  return Promise.reject(new Error(message))
}, error => {
  ElMessage.error(error.message || '网络错误')
  return Promise.reject(error)
})

export default request
