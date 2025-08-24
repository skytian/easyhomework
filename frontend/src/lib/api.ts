// API配置和HTTP客户端

// API基础配置
export const API_CONFIG = {
  BASE_URL: 'http://localhost:8080',
  TIMEOUT: 10000,
  HEADERS: {
    'Content-Type': 'application/json',
  },
}

// API端点定义
export const API_ENDPOINTS = {
  // 健康检查
  HEALTH: '/health',
  
  // 用户认证
  AUTH: {
    LOGIN: '/api/auth/login',
    ME: '/api/auth/me',
  },
  
  // 作业管理
  HOMEWORK: {
    LIST: '/api/homework',
    DETAIL: (id: string) => `/api/homework/${id}`,
    CREATE: '/api/homework',
    SUBMIT: (id: string) => `/api/homework/${id}/submit`,
    REVIEW: (id: string) => `/api/homework/${id}/review`,
  },
  
  // 文件上传
  FILES: {
    UPLOAD: '/api/files/upload',
  },
  
  // AI服务
  AI: {
    GENERATE_HOMEWORK: '/api/ai/generate-homework',
  },
}

// HTTP响应类型定义
export interface ApiResponse<T = any> {
  success: boolean
  data?: T
  message?: string
  error?: string
}

// HTTP错误类型
export class ApiError extends Error {
  constructor(
    message: string,
    public status?: number,
    public response?: any
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

// 获取完整的API URL
export function getApiUrl(endpoint: string): string {
  return `${API_CONFIG.BASE_URL}${endpoint}`
}