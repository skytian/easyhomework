// API调用状态管理composable
import { ref, reactive } from 'vue'
import { ApiError } from '../lib/http'

// 错误信息接口
export interface ErrorInfo {
  message: string
  code?: number
  timestamp: number
}

// 全局错误状态
const globalErrors = ref<ErrorInfo[]>([])
const globalLoading = ref(false)

// 单个API调用状态管理
export function useApiCall() {
  const loading = ref(false)
  const error = ref<ErrorInfo | null>(null)
  const data = ref<any>(null)

  // 执行API调用
  const execute = async <T = any>(
    apiCall: () => Promise<T>,
    options: {
      showGlobalLoading?: boolean
      showGlobalError?: boolean
      onSuccess?: (data: T) => void
      onError?: (error: ErrorInfo) => void
    } = {}
  ): Promise<T | null> => {
    const {
      showGlobalLoading = false,
      showGlobalError = true,
      onSuccess,
      onError
    } = options

    // 重置状态
    error.value = null
    loading.value = true
    if (showGlobalLoading) {
      globalLoading.value = true
    }

    try {
      const result = await apiCall()
      data.value = result
      
      if (onSuccess) {
        onSuccess(result)
      }
      
      return result
    } catch (err) {
      const errorInfo: ErrorInfo = {
        message: err instanceof ApiError ? err.message : '未知错误',
        code: err instanceof ApiError ? err.status : undefined,
        timestamp: Date.now()
      }
      
      error.value = errorInfo
      
      if (showGlobalError) {
        addGlobalError(errorInfo)
      }
      
      if (onError) {
        onError(errorInfo)
      }
      
      return null
    } finally {
      loading.value = false
      if (showGlobalLoading) {
        globalLoading.value = false
      }
    }
  }

  return {
    loading,
    error,
    data,
    execute
  }
}

// 全局错误管理
export function useGlobalError() {
  // 添加全局错误
  const addGlobalError = (error: ErrorInfo) => {
    globalErrors.value.push(error)
    
    // 自动清除错误（5秒后）
    setTimeout(() => {
      removeGlobalError(error.timestamp)
    }, 5000)
  }

  // 移除全局错误
  const removeGlobalError = (timestamp: number) => {
    const index = globalErrors.value.findIndex(err => err.timestamp === timestamp)
    if (index > -1) {
      globalErrors.value.splice(index, 1)
    }
  }

  // 清除所有错误
  const clearAllErrors = () => {
    globalErrors.value = []
  }

  return {
    errors: globalErrors,
    addError: addGlobalError,
    removeError: removeGlobalError,
    clearAllErrors
  }
}

// 全局loading状态管理
export function useGlobalLoading() {
  const setGlobalLoading = (loading: boolean) => {
    globalLoading.value = loading
  }

  return {
    loading: globalLoading,
    setLoading: setGlobalLoading
  }
}

// 批量API调用管理
export function useBatchApiCall() {
  const loading = ref(false)
  const errors = ref<ErrorInfo[]>([])
  const results = ref<any[]>([])

  const executeBatch = async <T = any>(
    apiCalls: (() => Promise<T>)[],
    options: {
      concurrent?: boolean
      stopOnError?: boolean
      showGlobalLoading?: boolean
    } = {}
  ): Promise<(T | null)[]> => {
    const {
      concurrent = true,
      stopOnError = false,
      showGlobalLoading = true
    } = options

    loading.value = true
    if (showGlobalLoading) {
      globalLoading.value = true
    }
    errors.value = []
    results.value = []

    try {
      if (concurrent) {
        // 并发执行
        const promises = apiCalls.map(async (apiCall, index) => {
          try {
            const result = await apiCall()
            return { index, result, error: null }
          } catch (err) {
            const errorInfo: ErrorInfo = {
              message: err instanceof ApiError ? err.message : '未知错误',
              code: err instanceof ApiError ? err.status : undefined,
              timestamp: Date.now()
            }
            return { index, result: null, error: errorInfo }
          }
        })

        const responses = await Promise.all(promises)
        
        responses.forEach(({ index, result, error }) => {
          results.value[index] = result
          if (error) {
            errors.value.push(error)
          }
        })
      } else {
        // 顺序执行
        for (let i = 0; i < apiCalls.length; i++) {
          try {
            const result = await apiCalls[i]()
            results.value[i] = result
          } catch (err) {
            const errorInfo: ErrorInfo = {
              message: err instanceof ApiError ? err.message : '未知错误',
              code: err instanceof ApiError ? err.status : undefined,
              timestamp: Date.now()
            }
            errors.value.push(errorInfo)
            results.value[i] = null
            
            if (stopOnError) {
              break
            }
          }
        }
      }

      return results.value
    } finally {
      loading.value = false
      if (showGlobalLoading) {
        globalLoading.value = false
      }
    }
  }

  return {
    loading,
    errors,
    results,
    executeBatch
  }
}

// 导出全局错误添加函数
export const addGlobalError = (error: ErrorInfo) => {
  globalErrors.value.push(error)
  
  // 自动清除错误（5秒后）
  setTimeout(() => {
    const index = globalErrors.value.findIndex(err => err.timestamp === error.timestamp)
    if (index > -1) {
      globalErrors.value.splice(index, 1)
    }
  }, 5000)
}