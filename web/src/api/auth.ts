import client from './client'
import { LoginRequest, RegisterRequest, LoginResponse, User, ApiResponse } from '../types'

export const authApi = {
  // 登录
  login: (data: LoginRequest): Promise<ApiResponse<LoginResponse>> => {
    return client.post('/auth/login', data)
  },

  // 注册（成功后返回与登录相同的结构）
  register: (data: RegisterRequest): Promise<ApiResponse<LoginResponse>> => {
    return client.post('/auth/register', data)
  },

  // 刷新token
  refreshToken: (refreshToken: string): Promise<ApiResponse<{ token: string; refresh_token: string; expires_in: number }>> => {
    return client.post('/auth/refresh', { refresh_token: refreshToken })
  },

  // 获取用户信息
  getUserInfo: (): Promise<ApiResponse<User>> => {
    return client.get('/auth/userinfo')
  },

  // 找回密码留言
  forgotPassword: (message: string): Promise<ApiResponse<void>> => {
    return client.post('/auth/forgot-password', { message })
  },
}

