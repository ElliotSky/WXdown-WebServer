import client from './client'
import { Article, ArticleListResponse, ApiResponse, FolderSummary } from '../types'

export const articleApi = {
  // 获取文章列表
  getArticles: (params: {
    page?: number
    page_size?: number
    folder?: string
    keyword?: string
    archived?: boolean
  }): Promise<ApiResponse<ArticleListResponse>> => {
    return client.get('/articles', { params })
  },

  // 获取文章详情
  getArticle: (id: number): Promise<ApiResponse<Article>> => {
    return client.get(`/articles/${id}`)
  },

  // 删除文章
  deleteArticle: (id: number): Promise<ApiResponse<void>> => {
    return client.delete(`/articles/${id}`)
  },

  // 获取文件夹列表
  getFolders: (params?: { archived?: boolean }): Promise<ApiResponse<{ folders: FolderSummary[] }>> => {
    return client.get('/articles/folders', { params })
  },

  // 归档文章
  archiveArticle: (id: number): Promise<ApiResponse<void>> => {
    return client.post(`/articles/${id}/archive`)
  },

  // 取消归档
  unarchiveArticle: (id: number): Promise<ApiResponse<void>> => {
    return client.post(`/articles/${id}/unarchive`)
  },

  // 下载文章
  downloadArticle: (data: { url: string; folder?: string }): Promise<ApiResponse<{ task_id: number }>> => {
    return client.post('/articles/download', data)
  },

  // 批量下载
  batchDownload: (data: { urls: string[]; folder?: string }): Promise<ApiResponse<{ task_ids: number[]; total: number; success: number }>> => {
    return client.post('/articles/batch-download', data)
  },

  // 转换文章格式
  convertArticle: (id: number, type: 'pdf' | 'word'): Promise<ApiResponse<void>> => {
    return client.post(`/articles/${id}/convert`, { type })
  },

  // 获取文章预览URL
  getPreviewUrl: (id: number): string => {
    // iframe需要从URL参数传递token，因为无法使用Authorization header
    const token = localStorage.getItem('token')
    return `${client.defaults.baseURL}/articles/${id}/preview?token=${token || ''}`
  },

  // 获取PDF预览URL（通过文章信息构建PDF路径）
  getPdfPreviewUrl: (article: Article): string => {
    // 从HTML路径构建PDF路径
    // HTML路径格式：data/username/folder/html/filename.html
    // PDF路径格式：data/username/folder/pdf/filename.pdf
    // 需要转换为：/wx/username/folder/pdf/filename.pdf
    if (!article.local_path) {
      return ''
    }
    
    // 替换 html 为 pdf，替换 .html 为 .pdf
    let pdfPath = article.local_path.replace('/html/', '/pdf/').replace('.html', '.pdf')
    
    // 移除 data/ 前缀（如果存在）
    pdfPath = pdfPath.replace(/^data\//, '')
    
    // 构建完整URL
    const token = localStorage.getItem('token')
    const baseUrl = client.defaults.baseURL || ''
    // 移除 baseURL 末尾的 /api/v1（如果有）
    const apiBaseUrl = baseUrl.replace(/\/api\/v1$/, '')
    
    // 对路径进行URL编码
    const encodedPath = pdfPath.split('/').map(part => encodeURIComponent(part)).join('/')
    
    return `${apiBaseUrl}/wx/${encodedPath}${token ? `?token=${token}` : ''}`
  },

  // 获取Word预览URL（通过文章信息构建Word路径）
  getWordPreviewUrl: (article: Article): string => {
    if (!article.local_path) {
      return ''
    }

    // HTML路径 -> Word路径：html 目录改为 word，扩展名改为 .docx
    let wordPath = article.local_path.replace('/html/', '/word/').replace('.html', '.docx')

    // 移除 data/ 前缀（如果存在）
    wordPath = wordPath.replace(/^data\//, '')

    const token = localStorage.getItem('token')
    const baseUrl = client.defaults.baseURL || ''
    const apiBaseUrl = baseUrl.replace(/\/api\/v1$/, '')

    const encodedPath = wordPath.split('/').map(part => encodeURIComponent(part)).join('/')

    return `${apiBaseUrl}/wx/${encodedPath}${token ? `?token=${token}` : ''}`
  },
}

