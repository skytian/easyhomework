import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { httpClient, ApiError } from '../lib/http'
import { API_ENDPOINTS } from '../lib/api'

// 用户角色类型定义
export type UserRole = 'parent' | 'grandparent' | 'child'

// 用户信息接口
export interface User {
  id: string
  name: string
  phone: string
  role: UserRole
  avatar?: string
  familyId: string
}

// 家庭信息接口
export interface Family {
  id: string
  name: string
  inviteCode: string
  members: User[]
}

export const useUserStore = defineStore('user', () => {
  // 状态定义
  const user = ref<User | null>(null)
  const family = ref<Family | null>(null)
  const token = ref<string | null>(null)
  const isAuthenticated = ref(false)

  // 计算属性
  const userRole = computed(() => user.value?.role)
  const userName = computed(() => user.value?.name)
  const canCreateHomework = computed(() => user.value?.role === 'parent')
  const canManageFamily = computed(() => user.value?.role === 'parent')

  // 登录方法
  const login = async (phone: string, password: string, role: UserRole) => {
    try {
      // 调用后端登录API
      const response = await httpClient.post(API_ENDPOINTS.AUTH.LOGIN, {
        phone,
        password,
        role
      })
      
      if (response.success && response.data) {
        const { user: userData, family: familyData, token: authToken } = response.data
        
        // 更新状态
        user.value = userData
        family.value = familyData
        token.value = authToken
        isAuthenticated.value = true
        
        // 设置HTTP客户端的认证token
        httpClient.setAuthToken(authToken)
        
        // 保存到本地存储
        localStorage.setItem('user_token', authToken)
        localStorage.setItem('user_role', userData.role)
        localStorage.setItem('user_info', JSON.stringify(userData))
        localStorage.setItem('family_info', JSON.stringify(familyData))
        
        return { success: true, user: userData, family: familyData }
      } else {
        return { success: false, error: response.message || '登录失败' }
      }
    } catch (error) {
      console.error('Login failed:', error)
      if (error instanceof ApiError) {
        return { success: false, error: error.message }
      }
      return { success: false, error: '网络错误，请稍后重试' }
    }
  }

  // 登出方法
  const logout = () => {
    user.value = null
    family.value = null
    token.value = null
    isAuthenticated.value = false
    
    // 清除HTTP客户端的认证token
    httpClient.clearAuthToken()
    
    // 清除本地存储
    localStorage.removeItem('user_token')
    localStorage.removeItem('user_role')
    localStorage.removeItem('user_info')
    localStorage.removeItem('family_info')
  }

  // 初始化用户状态（从本地存储恢复）
  const initializeAuth = async () => {
    const savedToken = localStorage.getItem('user_token')
    const savedUserInfo = localStorage.getItem('user_info')
    const savedFamilyInfo = localStorage.getItem('family_info')
    
    if (savedToken && savedUserInfo) {
      try {
        const userData = JSON.parse(savedUserInfo)
        const familyData = savedFamilyInfo ? JSON.parse(savedFamilyInfo) : null
        
        // 设置HTTP客户端的认证token
        httpClient.setAuthToken(savedToken)
        
        // 验证token是否仍然有效
        try {
          const response = await httpClient.get(API_ENDPOINTS.AUTH.ME)
          if (response.success && response.data) {
            // Token有效，恢复用户状态
            user.value = response.data.user || userData
            family.value = response.data.family || familyData
            token.value = savedToken
            isAuthenticated.value = true
          } else {
            // Token无效，清除状态
            logout()
          }
        } catch (error) {
          // Token验证失败，清除状态
          console.warn('Token validation failed:', error)
          logout()
        }
      } catch (error) {
        console.error('Failed to restore user session:', error)
        logout()
      }
    }
  }

  // 切换角色（用于演示多角色功能）
  const switchRole = (newRole: UserRole) => {
    if (user.value) {
      const newUser = {
        ...user.value,
        role: newRole,
        name: newRole === 'parent' ? '爸爸' : newRole === 'grandparent' ? '爷爷' : '小明'
      }
      
      user.value = newUser
      localStorage.setItem('user_role', newRole)
      localStorage.setItem('user_info', JSON.stringify(newUser))
    }
  }

  return {
    // 状态
    user,
    family,
    token,
    isAuthenticated,
    
    // 计算属性
    userRole,
    userName,
    canCreateHomework,
    canManageFamily,
    
    // 方法
    login,
    logout,
    initializeAuth,
    switchRole
  }
})