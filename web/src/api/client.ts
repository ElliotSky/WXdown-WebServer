import axios, { AxiosInstance, InternalAxiosRequestConfig } from 'axios'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1'

// 创建axios实例
const client: AxiosInstance = axios.create({
  baseURL: API_BASE_URL,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// 请求拦截器
client.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = localStorage.getItem('token')
    if (token && config.headers) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 响应拦截器
client.interceptors.response.use(
  (response) => {
    return response.data
  },
  (error) => {
    if (error.response) {
      // 401未授权：对“登录/注册/刷新token”请求不要强制跳转，
      // 否则密码错误等场景会刷新页面，导致前端提示无法显示。
      if (error.response.status === 401) {
        const reqUrl: string = error.config?.url || ''
        const isAuthEndpoint =
          reqUrl.includes('/auth/login') ||
          reqUrl.includes('/auth/register') ||
          reqUrl.includes('/auth/refresh')

        if (!isAuthEndpoint) {
          localStorage.removeItem('token')
          localStorage.removeItem('refresh_token')
          window.location.href = '/login'
        }
      }
      return Promise.reject(error.response.data || error)
    }
    return Promise.reject(error)
  }
)

export default client

