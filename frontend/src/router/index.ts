import { createRouter, createWebHistory } from 'vue-router'
import { ElMessage } from 'element-plus'
import HomePage from '@/pages/HomePage.vue'
import LoginPage from '@/pages/LoginPage.vue'
import HomeworkListPage from '@/pages/HomeworkListPage.vue'
import HomeworkDetailPage from '@/pages/HomeworkDetailPage.vue'
import HomeworkCreatePage from '@/pages/HomeworkCreatePage.vue'
import MessagesPage from '@/pages/MessagesPage.vue'
import ProfilePage from '@/pages/ProfilePage.vue'
import FamilyManagePage from '@/pages/FamilyManagePage.vue'
import type { UserRole } from '@/stores/user'

// 定义路由配置
const routes = [
  {
    path: '/',
    name: 'home',
    component: HomePage,
    meta: { 
      requiresAuth: true,
      title: '首页',
      roles: ['parent', 'grandparent', 'child']
    }
  },
  {
    path: '/login',
    name: 'login',
    component: LoginPage,
    meta: { 
      requiresAuth: false,
      title: '登录'
    }
  },
  {
    path: '/homework/list',
    name: 'homework-list',
    component: HomeworkListPage,
    meta: { 
      requiresAuth: true,
      title: '作业列表',
      roles: ['parent', 'grandparent', 'child']
    }
  },
  {
    path: '/homework/detail/:id',
    name: 'homework-detail',
    component: HomeworkDetailPage,
    meta: { 
      requiresAuth: true,
      title: '作业详情',
      roles: ['parent', 'grandparent', 'child']
    }
  },
  {
    path: '/homework/create',
    name: 'homework-create',
    component: HomeworkCreatePage,
    meta: { 
      requiresAuth: true,
      title: '布置作业',
      roles: ['parent'],
      permission: 'createHomework'
    }
  },
  {
    path: '/messages',
    name: 'messages',
    component: MessagesPage,
    meta: { 
      requiresAuth: true,
      title: '消息中心',
      roles: ['parent', 'grandparent', 'child']
    }
  },
  {
    path: '/profile',
    name: 'profile',
    component: ProfilePage,
    meta: { 
      requiresAuth: true,
      title: '个人中心',
      roles: ['parent', 'grandparent', 'child']
    }
  },
  {
    path: '/family/manage',
    name: 'family-manage',
    component: FamilyManagePage,
    meta: { 
      requiresAuth: true,
      title: '家庭管理',
      roles: ['parent'],
      permission: 'manageFamily'
    }
  }
]

// 创建路由实例
const router = createRouter({
  history: createWebHistory(),
  routes,
})

// 获取角色友好名称
const getRoleName = (role: UserRole): string => {
  const roleNames = {
    parent: '父母',
    grandparent: '祖父母',
    child: '儿童'
  }
  return roleNames[role] || '用户'
}

// 路由守卫 - 认证和权限检查
router.beforeEach((to, from, next) => {
  // 检查是否需要认证
  if (to.meta.requiresAuth) {
    const isAuthenticated = localStorage.getItem('user_token')
    
    if (!isAuthenticated) {
      // 未认证，跳转到登录页
      ElMessage.warning('请先登录')
      next({ name: 'login' })
      return
    }
    
    // 检查角色权限
    if (to.meta.roles && Array.isArray(to.meta.roles)) {
      const userRole = localStorage.getItem('user_role') as UserRole
      
      if (userRole && !to.meta.roles.includes(userRole)) {
        // 权限不足，显示友好提示
        const currentRoleName = getRoleName(userRole)
        const pageTitle = to.meta.title || '此页面'
        
        let message = ''
        if (userRole === 'child') {
          message = `小朋友暂时不能访问${pageTitle}哦，请让爸爸妈妈来操作`
        } else if (userRole === 'grandparent') {
          message = `${pageTitle}需要父母角色才能访问，请联系孩子的父母`
        } else {
          message = `${currentRoleName}角色无法访问${pageTitle}`
        }
        
        ElMessage.warning(message)
        
        // 跳转到首页
        next({ name: 'home' })
        return
      }
    }
  }
  
  // 设置页面标题
  if (to.meta.title) {
    document.title = `${to.meta.title} - 家庭作业管理平台`
  }
  
  next()
})

export default router
