import client from './client'
import { Task, TaskListResponse, TaskStatus, ApiResponse } from '../types'

export const taskApi = {
  // 获取任务列表
  getTasks: (params: {
    page?: number
    page_size?: number
    status?: TaskStatus
  }): Promise<ApiResponse<TaskListResponse>> => {
    return client.get('/tasks', { params })
  },

  // 获取任务详情
  getTask: (id: number): Promise<ApiResponse<Task>> => {
    return client.get(`/tasks/${id}`)
  },

  // 删除任务
  deleteTask: (id: number): Promise<ApiResponse<void>> => {
    return client.delete(`/tasks/${id}`)
  },
}

