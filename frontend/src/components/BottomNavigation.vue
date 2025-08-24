<template>
  <div class="fixed bottom-0 left-0 right-0 bg-white border-t border-gray-200 z-50 md:hidden">
    <div :class="getGridClass()" class="h-16">
      <router-link
        v-for="item in navigationItems"
        :key="item.name"
        :to="item.path"
        class="flex flex-col items-center justify-center space-y-1 text-xs transition-colors"
        :class="{
          'text-orange-500': $route.path === item.path || ($route.path.startsWith(item.path) && item.path !== '/'),
          'text-gray-500': !($route.path === item.path || ($route.path.startsWith(item.path) && item.path !== '/'))
        }"
      >
        <div class="relative">
          <component
            :is="item.icon"
            class="w-6 h-6"
          />
          <!-- 未读消息徽章 -->
          <div
            v-if="item.name === 'messages' && messagesStore.unreadCount > 0"
            class="absolute -top-1 -right-1 w-4 h-4 bg-red-500 text-white text-xs rounded-full flex items-center justify-center"
          >
            {{ messagesStore.unreadCount > 9 ? '9+' : messagesStore.unreadCount }}
          </div>
        </div>
        <span 
          :class="[
            'font-medium',
            userStore.userRole === 'grandparent' ? 'text-sm' : 'text-xs'
          ]"
        >
          {{ item.label }}
        </span>
      </router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import {
  Home, FileText, MessageCircle, User, Plus
} from 'lucide-vue-next'
import { useUserStore } from '@/stores/user'
import { useMessagesStore } from '@/stores/messages'

const route = useRoute()
const userStore = useUserStore()
const messagesStore = useMessagesStore()

// 根据角色动态生成导航项
const navigationItems = computed(() => {
  if (userStore.userRole === 'parent') {
    return [
      { name: 'home', label: '首页', icon: Home, path: '/' },
      { name: 'homework-create', label: '布置作业', icon: Plus, path: '/homework/create' },
      { name: 'homework-list', label: '作业列表', icon: FileText, path: '/homework/list' },
      { name: 'messages', label: '消息', icon: MessageCircle, path: '/messages' },
      { name: 'profile', label: '我的', icon: User, path: '/profile' }
    ]
  } else if (userStore.userRole === 'grandparent') {
    return [
      { name: 'home', label: '首页', icon: Home, path: '/' },
      { name: 'homework-list', label: '今日作业', icon: FileText, path: '/homework/list' },
      { name: 'profile', label: '设置', icon: User, path: '/profile' }
    ]
  } else if (userStore.userRole === 'child') {
    return [
      { name: 'home', label: '首页', icon: Home, path: '/' },
      { name: 'homework-list', label: '今日作业', icon: FileText, path: '/homework/list' }
    ]
  }
  
  return [{ name: 'home', label: '首页', icon: Home, path: '/' }]
})

 // 根据导航项数量动态设置网格类
 const getGridClass = () => {
   const itemCount = navigationItems.value.length
   switch (itemCount) {
     case 2:
       return 'grid grid-cols-2'
     case 3:
       return 'grid grid-cols-3'
     case 4:
     default:
       return 'grid grid-cols-4'
   }
 }
</script>

<style scoped>
/* 确保底部导航在移动端显示 */
@media (max-width: 768px) {
  body {
    padding-bottom: 4rem; /* 为底部导航留出空间 */
  }
}

/* 活动状态的导航项 */
.router-link-active {
  color: #ff6b35;
}

/* 导航项点击效果 */
.flex:active {
  transform: scale(0.95);
  transition: transform 0.1s ease;
}
</style>