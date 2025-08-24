import { computed } from 'vue'
import { useUserStore, type UserRole } from '@/stores/user'

// 角色主题配置接口
export interface RoleTheme {
  // 基础颜色配置
  primary: string
  secondary: string
  background: string
  surface: string
  text: {
    primary: string
    secondary: string
    disabled: string
  }
  
  // 字体大小配置
  fontSize: {
    xs: string
    sm: string
    base: string
    lg: string
    xl: string
    '2xl': string
    '3xl': string
  }
  
  // 间距配置
  spacing: {
    xs: string
    sm: string
    md: string
    lg: string
    xl: string
  }
  
  // 圆角配置
  borderRadius: {
    sm: string
    md: string
    lg: string
    xl: string
  }
  
  // 阴影配置
  shadow: {
    sm: string
    md: string
    lg: string
  }
  
  // 动画配置
  animation: {
    duration: string
    easing: string
  }
  
  // 特殊配置
  special: {
    iconSize: string
    buttonHeight: string
    cardPadding: string
    maxWidth: string
  }
}

// 父母角色主题 - 专业简洁
const parentTheme: RoleTheme = {
  primary: '#FF6B35', // 温暖橙色
  secondary: '#2C3E50', // 深蓝色
  background: '#F8F9FA',
  surface: '#FFFFFF',
  text: {
    primary: '#1F2937',
    secondary: '#6B7280',
    disabled: '#9CA3AF'
  },
  fontSize: {
    xs: '0.75rem',
    sm: '0.875rem',
    base: '1rem',
    lg: '1.125rem',
    xl: '1.25rem',
    '2xl': '1.5rem',
    '3xl': '1.875rem'
  },
  spacing: {
    xs: '0.5rem',
    sm: '0.75rem',
    md: '1rem',
    lg: '1.5rem',
    xl: '2rem'
  },
  borderRadius: {
    sm: '0.375rem',
    md: '0.5rem',
    lg: '0.75rem',
    xl: '1rem'
  },
  shadow: {
    sm: '0 1px 2px 0 rgba(0, 0, 0, 0.05)',
    md: '0 4px 6px -1px rgba(0, 0, 0, 0.1)',
    lg: '0 10px 15px -3px rgba(0, 0, 0, 0.1)'
  },
  animation: {
    duration: '200ms',
    easing: 'ease-in-out'
  },
  special: {
    iconSize: '1.5rem',
    buttonHeight: '2.5rem',
    cardPadding: '1.5rem',
    maxWidth: '1200px'
  }
}

// 祖父母角色主题 - 适老化设计
const grandparentTheme: RoleTheme = {
  primary: '#27AE60', // 温和绿色
  secondary: '#34495E', // 深灰蓝
  background: '#FAFAFA',
  surface: '#FFFFFF',
  text: {
    primary: '#2C3E50', // 更深的文字颜色，提高对比度
    secondary: '#5D6D7E',
    disabled: '#85929E'
  },
  fontSize: {
    xs: '1rem', // 最小字体也要大一些
    sm: '1.125rem',
    base: '1.25rem', // 基础字体更大
    lg: '1.5rem',
    xl: '1.75rem',
    '2xl': '2rem',
    '3xl': '2.5rem'
  },
  spacing: {
    xs: '0.75rem', // 更大的间距
    sm: '1rem',
    md: '1.5rem',
    lg: '2rem',
    xl: '3rem'
  },
  borderRadius: {
    sm: '0.5rem',
    md: '0.75rem',
    lg: '1rem',
    xl: '1.5rem'
  },
  shadow: {
    sm: '0 2px 4px 0 rgba(0, 0, 0, 0.1)',
    md: '0 6px 12px -2px rgba(0, 0, 0, 0.15)',
    lg: '0 12px 24px -4px rgba(0, 0, 0, 0.15)'
  },
  animation: {
    duration: '300ms', // 稍慢的动画
    easing: 'ease-out'
  },
  special: {
    iconSize: '2rem', // 更大的图标
    buttonHeight: '3.5rem', // 更高的按钮
    cardPadding: '2rem',
    maxWidth: '800px' // 较窄的最大宽度，便于阅读
  }
}

// 儿童角色主题 - 活泼可爱
const childTheme: RoleTheme = {
  primary: '#FF6B9D', // 粉红色
  secondary: '#4ECDC4', // 青绿色
  background: '#FFF9E6', // 温暖的米黄色背景
  surface: '#FFFFFF',
  text: {
    primary: '#2C3E50',
    secondary: '#5D6D7E',
    disabled: '#95A5A6'
  },
  fontSize: {
    xs: '0.875rem',
    sm: '1rem',
    base: '1.125rem', // 稍大的基础字体
    lg: '1.375rem',
    xl: '1.625rem',
    '2xl': '2rem',
    '3xl': '2.5rem'
  },
  spacing: {
    xs: '0.5rem',
    sm: '0.75rem',
    md: '1rem',
    lg: '1.5rem',
    xl: '2rem'
  },
  borderRadius: {
    sm: '0.75rem', // 更圆润的边角
    md: '1rem',
    lg: '1.25rem',
    xl: '1.5rem'
  },
  shadow: {
    sm: '0 2px 8px 0 rgba(255, 107, 157, 0.15)',
    md: '0 8px 16px -4px rgba(255, 107, 157, 0.2)',
    lg: '0 16px 32px -8px rgba(255, 107, 157, 0.25)'
  },
  animation: {
    duration: '400ms', // 更有趣的动画时长
    easing: 'cubic-bezier(0.68, -0.55, 0.265, 1.55)' // 弹性动画
  },
  special: {
    iconSize: '2.5rem', // 大图标
    buttonHeight: '3rem', // 大按钮
    cardPadding: '1.5rem',
    maxWidth: '600px' // 适合儿童的宽度
  }
}

// 角色主题映射
const roleThemes: Record<UserRole, RoleTheme> = {
  parent: parentTheme,
  grandparent: grandparentTheme,
  child: childTheme
}

// 角色权限配置
export interface RolePermissions {
  // 页面访问权限
  pages: {
    homeworkCreate: boolean // 创建作业
    homeworkReview: boolean // 批改作业
    familyManage: boolean // 家庭管理
    advancedSettings: boolean // 高级设置
  }
  
  // 功能权限
  features: {
    createHomework: boolean // 布置作业
    reviewHomework: boolean // 批改作业
    submitHomework: boolean // 提交作业
    viewAllHomework: boolean // 查看所有作业
    manageFamily: boolean // 管理家庭成员
    sendMessages: boolean // 发送消息
    uploadFiles: boolean // 上传文件
    exportData: boolean // 导出数据
  }
  
  // 操作权限
  actions: {
    deleteHomework: boolean // 删除作业
    editHomework: boolean // 编辑作业
    inviteMembers: boolean // 邀请成员
    removeMembers: boolean // 移除成员
    changeSettings: boolean // 修改设置
  }
}

// 角色权限映射
const rolePermissions: Record<UserRole, RolePermissions> = {
  parent: {
    pages: {
      homeworkCreate: true,
      homeworkReview: true,
      familyManage: true,
      advancedSettings: true
    },
    features: {
      createHomework: true,
      reviewHomework: true,
      submitHomework: false,
      viewAllHomework: true,
      manageFamily: true,
      sendMessages: true,
      uploadFiles: true,
      exportData: true
    },
    actions: {
      deleteHomework: true,
      editHomework: true,
      inviteMembers: true,
      removeMembers: true,
      changeSettings: true
    }
  },
  grandparent: {
    pages: {
      homeworkCreate: false,
      homeworkReview: false,
      familyManage: false,
      advancedSettings: false
    },
    features: {
      createHomework: false,
      reviewHomework: false,
      submitHomework: true,
      viewAllHomework: false,
      manageFamily: false,
      sendMessages: true,
      uploadFiles: true,
      exportData: false
    },
    actions: {
      deleteHomework: false,
      editHomework: false,
      inviteMembers: false,
      removeMembers: false,
      changeSettings: false
    }
  },
  child: {
    pages: {
      homeworkCreate: false,
      homeworkReview: false,
      familyManage: false,
      advancedSettings: false
    },
    features: {
      createHomework: false,
      reviewHomework: false,
      submitHomework: true,
      viewAllHomework: false,
      manageFamily: false,
      sendMessages: true,
      uploadFiles: true,
      exportData: false
    },
    actions: {
      deleteHomework: false,
      editHomework: false,
      inviteMembers: false,
      removeMembers: false,
      changeSettings: false
    }
  }
}

// 使用角色主题的组合式函数
export function useRoleTheme() {
  const userStore = useUserStore()
  
  // 当前角色主题
  const currentTheme = computed(() => {
    const role = userStore.userRole || 'parent'
    return roleThemes[role]
  })
  
  // 当前角色权限
  const currentPermissions = computed(() => {
    const role = userStore.userRole || 'parent'
    return rolePermissions[role]
  })
  
  // 获取主题CSS变量
  const getThemeVars = computed(() => {
    const theme = currentTheme.value
    return {
      '--theme-primary': theme.primary,
      '--theme-secondary': theme.secondary,
      '--theme-background': theme.background,
      '--theme-surface': theme.surface,
      '--theme-text-primary': theme.text.primary,
      '--theme-text-secondary': theme.text.secondary,
      '--theme-text-disabled': theme.text.disabled,
      '--theme-font-base': theme.fontSize.base,
      '--theme-font-lg': theme.fontSize.lg,
      '--theme-font-xl': theme.fontSize.xl,
      '--theme-spacing-md': theme.spacing.md,
      '--theme-spacing-lg': theme.spacing.lg,
      '--theme-border-radius': theme.borderRadius.md,
      '--theme-shadow': theme.shadow.md,
      '--theme-icon-size': theme.special.iconSize,
      '--theme-button-height': theme.special.buttonHeight,
      '--theme-card-padding': theme.special.cardPadding,
      '--theme-max-width': theme.special.maxWidth
    }
  })
  
  // 检查权限的辅助函数
  const hasPermission = (type: 'pages' | 'features' | 'actions', key: string): boolean => {
    const permissions = currentPermissions.value
    return (permissions[type] as any)[key] || false
  }
  
  // 获取角色特定的样式类
  const getRoleClasses = computed(() => {
    const role = userStore.userRole || 'parent'
    return {
      container: `role-${role}`,
      text: `role-${role}-text`,
      button: `role-${role}-button`,
      card: `role-${role}-card`
    }
  })
  
  return {
    currentTheme,
    currentPermissions,
    getThemeVars,
    hasPermission,
    getRoleClasses
  }
}