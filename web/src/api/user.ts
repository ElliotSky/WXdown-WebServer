import client from './client'
import { User, ApiResponse, PasswordResetRequestListResponse } from '../types'

export interface UserListResponse {
  list: User[]
  total: number
  page: number
  page_size: number
}

export interface CreateUserRequest {
  username: string
  password: string
  email?: string
  role?: 'user' | 'admin'
}

export interface UpdateUserRequest {
  email?: string
  role?: 'user' | 'admin'
}

export interface ResetPasswordRequest {
  password: string
}

export const userApi = {
  // 获取用户列表
  getUsers: (params: {
    page?: number
    page_size?: number
  }): Promise<ApiResponse<UserListResponse>> => {
    return client.get('/users', { params })
  },

  // 创建用户
  createUser: (data: CreateUserRequest): Promise<ApiResponse<User>> => {
    return client.post('/users', data)
  },

  // 更新用户
  updateUser: (id: number, data: UpdateUserRequest): Promise<ApiResponse<User>> => {
    return client.put(`/users/${id}`, data)
  },

  // 重置密码
  resetPassword: (id: number, data: ResetPasswordRequest): Promise<ApiResponse<void>> => {
    return client.post(`/users/${id}/reset-password`, data)
  },

  // 删除用户
  deleteUser: (id: number): Promise<ApiResponse<void>> => {
    return client.delete(`/users/${id}`)
  },

  // 获取忘记密码留言列表
  getPasswordResetRequests: (params: {
    page?: number
    page_size?: number
  }): Promise<ApiResponse<PasswordResetRequestListResponse>> => {
    return client.get('/users/password-reset-requests', { params })
  },
}

