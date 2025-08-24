<template>
  <div 
    id="app" 
    class="min-h-screen transition-all duration-300"
    :class="[roleClasses.container]"
    :style="themeVars"
  >
    <!-- 主要内容区域 -->
    <div class="pb-16 md:pb-0">
      <router-view />
    </div>
    
    <!-- 底部导航栏（仅在移动端显示） -->
    <BottomNavigation v-if="showBottomNav" />
    
    <!-- 适老化增强组件 -->
    <AccessibilityEnhancer />
    
    <!-- 全局错误提示 -->
    <ErrorToast />
    
    <!-- 全局加载状态 -->
    <GlobalLoading />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import BottomNavigation from '@/components/BottomNavigation.vue'
import AccessibilityEnhancer from '@/components/AccessibilityEnhancer.vue'
import ErrorToast from '@/components/ErrorToast.vue'
import GlobalLoading from '@/components/GlobalLoading.vue'
import { useRoleTheme } from '@/composables/useRoleTheme'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const userStore = useUserStore()
const { getThemeVars, getRoleClasses } = useRoleTheme()

// 控制底部导航显示的页面
const showBottomNav = computed(() => {
  // 在登录页面不显示底部导航
  return route.path !== '/login'
})

// 获取主题变量
const themeVars = computed(() => getThemeVars.value)

// 获取角色样式类
const roleClasses = computed(() => getRoleClasses.value)

// 初始化用户状态
onMounted(async () => {
  await userStore.initializeAuth()
})
</script>

<style>
/* 全局样式 */
* {
  box-sizing: border-box;
}

body {
  margin: 0;
  padding: 0;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'Roboto', 'Oxygen',
    'Ubuntu', 'Cantarell', 'Fira Sans', 'Droid Sans', 'Helvetica Neue',
    sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}

/* 移动端优先的响应式设计 */
@media (max-width: 768px) {
  /* 移动端样式 */
  .container {
    padding-left: 1rem;
    padding-right: 1rem;
  }
  
  /* 隐藏桌面端的导航元素 */
  .desktop-nav {
    display: none;
  }
  
  /* 调整移动端的字体大小 */
  h1 {
    font-size: 1.5rem;
  }
  
  h2 {
    font-size: 1.25rem;
  }
  
  /* 移动端按钮样式 */
  .el-button {
    min-height: 44px; /* 确保触摸友好的最小高度 */
  }
  
  /* 移动端输入框样式 */
  .el-input__inner {
    min-height: 44px;
  }
}

@media (min-width: 769px) {
  /* 桌面端样式 */
  .mobile-only {
    display: none;
  }
  
  /* 桌面端容器最大宽度 */
  .max-w-7xl {
    max-width: 80rem;
  }
}

/* Element Plus 主题定制 */
:root {
  --el-color-primary: #ff6b35;
  --el-color-primary-light-3: #ff8c5a;
  --el-color-primary-light-5: #ffad7f;
  --el-color-primary-light-7: #ffcea4;
  --el-color-primary-light-8: #ffdeb7;
  --el-color-primary-light-9: #ffefdb;
  --el-color-primary-dark-2: #e55a2a;
}

/* 自定义滚动条 */
::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}

::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 3px;
}

::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}

/* 动画效果 */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.slide-up-enter-active,
.slide-up-leave-active {
  transition: transform 0.3s ease;
}

.slide-up-enter-from {
  transform: translateY(100%);
}

.slide-up-leave-to {
  transform: translateY(100%);
}

/* 触摸友好的交互 */
@media (hover: none) and (pointer: coarse) {
  /* 移动设备上的触摸优化 */
  .hover\:bg-gray-50:hover {
    background-color: transparent;
  }
  
  .hover\:bg-gray-50:active {
    background-color: #f9fafb;
  }
  
  .hover\:shadow-md:hover {
    box-shadow: none;
  }
  
  .hover\:shadow-md:active {
    box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06);
  }
}

/* 安全区域适配（iPhone X 等设备） */
@supports (padding: max(0px)) {
  .safe-area-bottom {
    padding-bottom: max(1rem, env(safe-area-inset-bottom));
  }
  
  .safe-area-top {
    padding-top: max(1rem, env(safe-area-inset-top));
  }
}
</style>