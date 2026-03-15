// 用户相关类型
export interface User {
  id: number
  username: string
  email?: string
  role: 'user' | 'admin'
  created_at?: string
  updated_at?: string
}

export interface LoginRequest {
  username: string
  password: string
}

export interface RegisterRequest {
  username: string
  password: string
}

export interface LoginResponse {
  token: string
  refresh_token: string
  expires_in: number
  user: User
}

// 文章相关类型
export interface Article {
  id: number
  title: string
  author?: string
  publish_time?: string
  original_url: string
  local_path: string
  folder?: string
  file_size: number
  has_pdf: boolean
  has_word: boolean
  is_archived: boolean
  archived_at?: string
  created_at: string
}

export interface ArticleListResponse {
  list: Article[]
  total: number
  page: number
  page_size: number
}

export interface FolderSummary {
  folder: string
  count: number
}

// 任务相关类型
export type TaskStatus = 'pending' | 'running' | 'completed' | 'failed' | 'cancelled'
export type TaskType = 'download' | 'convert'
export type ConvertType = 'pdf' | 'word'

export interface Task {
  id: number
  task_type: TaskType
  status: TaskStatus
  article_id?: number
  url?: string
  convert_type?: ConvertType // 转换类型：pdf 或 word（仅用于转换任务）
  progress: number
  error_message?: string // 实际为进度信息，包含错误和成功信息
  created_at: string
  updated_at: string
  completed_at?: string
  article?: Article // 关联的文章信息
}

// 忘记密码留言
export interface PasswordResetRequest {
  id: number
  user_id: number
  username: string
  message: string
  created_at: string
}

export interface PasswordResetRequestListResponse {
  list: PasswordResetRequest[]
  total: number
  page: number
  page_size: number
}

export interface TaskListResponse {
  list: Task[]
  total: number
  page: number
  page_size: number
}

// WebSocket消息类型
export interface WSMessage {
  type: 'task_progress' | 'task_completed' | 'task_failed' | 'error'
  data: any
}

// API响应类型
export interface ApiResponse<T = any> {
  code: number
  message?: string
  data: T
}

