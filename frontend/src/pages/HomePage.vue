<template>
  <div class="min-h-screen" :class="getRoleClasses.container">
    <!-- 顶部导航栏 -->
    <header class="bg-white shadow-sm border-b">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between items-center" :class="userStore.userRole === 'grandparent' ? 'h-20' : 'h-16'">
          <!-- Logo和标题 -->
          <div class="flex items-center space-x-3">
            <div 
              class="rounded-lg flex items-center justify-center"
              :class="[
                userStore.userRole === 'child' ? 'w-12 h-12 rainbow-border' : 'w-10 h-10',
                getRoleGradient()
              ]"
            >
              <BookOpen :class="userStore.userRole === 'child' ? 'w-7 h-7' : 'w-6 h-6'" class="text-white" />
            </div>
            <h1 
              :class="[
                'font-bold',
                userStore.userRole === 'grandparent' ? 'text-2xl' : userStore.userRole === 'child' ? 'text-xl' : 'text-xl',
                getRoleTextColor()
              ]"
            >
              {{ getRoleTitle() }}
            </h1>
          </div>

          <!-- 角色切换和通知 -->
          <div class="flex items-center" :class="userStore.userRole === 'grandparent' ? 'space-x-6' : 'space-x-4'">
            <!-- 消息通知 - 只对父母角色显示 -->
            <el-badge 
              v-if="userStore.userRole === 'parent'"
              :value="messagesStore.unreadCount" 
              :hidden="messagesStore.unreadCount === 0"
            >
              <el-button
                circle
                @click="$router.push('/messages')"
                class="relative"
              >
                <Bell class="w-5 h-5" />
              </el-button>
            </el-badge>

            <!-- 角色切换 -->
            <el-dropdown @command="handleRoleSwitch">
              <div 
                class="flex items-center cursor-pointer hover:bg-gray-50 rounded-lg transition-colors"
                :class="[
                  userStore.userRole === 'grandparent' ? 'space-x-3 px-4 py-3' : 'space-x-2 px-3 py-2'
                ]"
              >
                <div 
                  class="rounded-full flex items-center justify-center"
                  :class="[
                    userStore.userRole === 'grandparent' ? 'w-10 h-10' : 'w-8 h-8',
                    getRoleGradient()
                  ]"
                >
                  <component :is="currentRoleIcon" :class="userStore.userRole === 'grandparent' ? 'w-5 h-5' : 'w-4 h-4'" class="text-white" />
                </div>
                <span 
                  :class="[
                    'font-medium',
                    userStore.userRole === 'grandparent' ? 'text-lg' : 'text-sm',
                    getRoleTextColor()
                  ]"
                >
                  {{ currentRoleName }}
                </span>
                <ChevronDown :class="userStore.userRole === 'grandparent' ? 'w-5 h-5' : 'w-4 h-4'" class="text-gray-400" />
              </div>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item
                    v-for="role in availableRoles"
                    :key="role.value"
                    :command="role.value"
                    :class="{ 'bg-orange-50': userStore.userRole === role.value }"
                  >
                    <div class="flex items-center space-x-2">
                      <component :is="role.icon" class="w-4 h-4" />
                      <span>{{ role.label }}</span>
                    </div>
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </div>
      </div>
    </header>

    <!-- 父母角色专用管理面板已移除 -->
    
    <!-- 主要内容区域 -->
    <main class="mx-auto px-4 sm:px-6 lg:px-8 py-6" :style="{ maxWidth: currentTheme.special.maxWidth }">
      <!-- 欢迎信息 -->
      <div class="mb-6">
        <h2 
          :class="[
            'font-bold mb-2',
            userStore.userRole === 'grandparent' ? 'text-3xl' : userStore.userRole === 'child' ? 'text-2xl' : 'text-2xl',
            getRoleTextColor()
          ]"
        >
          {{ getGreeting() }}，{{ userStore.userName }}！
        </h2>
        <p 
          :class="[
            userStore.userRole === 'grandparent' ? 'text-lg' : 'text-base',
            'text-gray-600'
          ]"
        >
          {{ getRoleDescription() }}
        </p>
      </div>

      <!-- 父母角色的布置作业按钮 - 置顶显示 -->
      <div v-if="userStore.userRole === 'parent'" class="mb-8">
        <PermissionGuard type="features" permission="createHomework" :show-fallback="false">
          <el-button
            size="large"
            type="primary"
            class="w-full h-18 text-lg bg-gradient-to-r from-blue-500 to-purple-600 hover:from-blue-600 hover:to-purple-700 border-none rounded-2xl shadow-lg hover:shadow-xl transition-all duration-300 transform hover:scale-[1.02]"
            @click="$router.push('/homework/create')"
          >
            <div class="flex items-center justify-center space-x-3 py-2">
              <div class="bg-white/20 rounded-full p-2">
                <Plus class="w-6 h-6 text-white" />
              </div>
              <span class="font-semibold text-white">布置作业</span>
            </div>
          </el-button>
        </PermissionGuard>
      </div>

      <!-- 作业概览统计 -->
      <div 
        class="gap-6 mb-8"
        :class="[
          'grid grid-cols-1 md:grid-cols-2',
          userStore.userRole === 'grandparent' ? 'simple-mode' : ''
        ]"
      >
        <div
          v-for="stat in homeworkStats"
          :key="stat.key"
          :class="[
            'bg-white rounded-xl shadow-sm border hover:shadow-md transition-all cursor-pointer',
            userStore.userRole === 'child' ? 'p-8 rainbow-border' : userStore.userRole === 'grandparent' ? 'p-8' : 'p-6',
            userStore.userRole === 'child' ? 'hover:scale-105' : ''
          ]"
          @click="navigateToHomework(stat.key)"
        >
          <div class="flex items-center justify-between">
            <div>
              <p 
                :class="[
                  'font-medium mb-1',
                  userStore.userRole === 'grandparent' ? 'text-lg text-gray-700' : 'text-sm text-gray-600'
                ]"
              >
                {{ stat.label }}
              </p>
              <p 
                :class="[
                  'font-bold',
                  userStore.userRole === 'grandparent' ? 'text-4xl' : userStore.userRole === 'child' ? 'text-4xl' : 'text-3xl',
                  stat.color
                ]"
              >
                {{ stat.count }}
              </p>
            </div>
            <div 
              :class="[
                'rounded-lg flex items-center justify-center',
                userStore.userRole === 'child' ? 'w-16 h-16' : userStore.userRole === 'grandparent' ? 'w-14 h-14' : 'w-12 h-12',
                stat.bgColor
              ]"
            >
              <component 
                :is="stat.icon" 
                :class="[
                  userStore.userRole === 'child' ? 'w-8 h-8' : userStore.userRole === 'grandparent' ? 'w-7 h-7' : 'w-6 h-6',
                  stat.iconColor
                ]"
              />
            </div>
          </div>
          <div v-if="userStore.userRole !== 'child'" class="mt-4">
            <div :class="`h-2 rounded-full ${stat.bgColor}`">
              <div
                :class="`h-2 rounded-full ${stat.progressColor}`"
                :style="{ width: `${stat.progress}%` }"
              ></div>
            </div>
          </div>
          <!-- 儿童角色专用进度显示 -->
          <div v-if="userStore.userRole === 'child'" class="mt-4">
            <div class="flex items-center justify-center">
              <div class="w-16 h-16 relative">
                <svg class="w-16 h-16 transform -rotate-90" viewBox="0 0 64 64">
                  <circle cx="32" cy="32" r="28" stroke="#E5E7EB" stroke-width="4" fill="none" />
                  <circle 
                    cx="32" cy="32" r="28" 
                    :stroke="stat.progressColor.replace('bg-', '#')"
                    stroke-width="4" 
                    fill="none"
                    stroke-linecap="round"
                    :stroke-dasharray="`${stat.progress * 1.76} 176`"
                    class="transition-all duration-1000 ease-out"
                  />
                </svg>
                <div class="absolute inset-0 flex items-center justify-center">
                  <span class="text-xs font-bold text-gray-600">{{ stat.progress }}%</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 快速操作 -->
      <div v-if="userStore.userRole === 'parent'" class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
        <!-- 最近作业 -->
        <div class="bg-white rounded-xl shadow-sm border p-6">
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-lg font-semibold text-gray-800">今日作业</h3>
          </div>
          
          <div v-if="recentHomework.length > 0" class="space-y-3">
            <div
              v-for="homework in recentHomework"
              :key="homework.id"
              class="flex items-center justify-between p-3 bg-gray-50 rounded-lg hover:bg-gray-100 cursor-pointer transition-colors"
              @click="$router.push(`/homework/detail/${homework.id}`)"
            >
              <div class="flex items-center space-x-3">
                <div :class="`w-10 h-10 rounded-lg flex items-center justify-center ${getSubjectColor(homework.subject).bg}`">
                  <component :is="getSubjectIcon(homework.subject)" :class="`w-5 h-5 ${getSubjectColor(homework.subject).text}`" />
                </div>
                <div>
                  <p class="font-medium text-gray-800">{{ homework.title }}</p>
                  <p class="text-sm text-gray-500">{{ formatDate(homework.dueDate) }}</p>
                </div>
              </div>
              <el-tag :type="getStatusType(homework.status)" size="small">
                {{ getStatusText(homework.status) }}
              </el-tag>
            </div>
          </div>
          
          <div v-else class="text-center py-8 text-gray-500">
            <FileText class="w-12 h-12 mx-auto mb-2 text-gray-300" />
            <p>暂无作业</p>
          </div>
        </div>

        <!-- 最新消息 -->
        <div class="bg-white rounded-xl shadow-sm border p-6">
          <div class="flex items-center justify-between mb-4">
            <h3 class="text-lg font-semibold text-gray-800">最新消息</h3>
            <el-button
              text
              type="primary"
              @click="$router.push('/messages')"
            >
              查看全部
            </el-button>
          </div>
          
          <div v-if="recentMessages.length > 0" class="space-y-3">
            <div
              v-for="message in recentMessages"
              :key="message.id"
              class="flex items-start space-x-3 p-3 bg-gray-50 rounded-lg hover:bg-gray-100 cursor-pointer transition-colors"
              @click="handleMessageClick(message)"
            >
              <div :class="`w-8 h-8 rounded-full flex items-center justify-center ${getMessageTypeColor(message.type).bg}`">
                <component :is="getMessageTypeIcon(message.type)" :class="`w-4 h-4 ${getMessageTypeColor(message.type).text}`" />
              </div>
              <div class="flex-1 min-w-0">
                <div class="flex items-center justify-between">
                  <p class="font-medium text-gray-800 truncate">{{ message.title }}</p>
                  <span v-if="!message.isRead" class="w-2 h-2 bg-red-500 rounded-full"></span>
                </div>
                <p class="text-sm text-gray-500 truncate">{{ message.content }}</p>
                <p class="text-xs text-gray-400 mt-1">{{ formatTime(message.createdAt) }}</p>
              </div>
            </div>
          </div>
          
          <div v-else class="text-center py-8 text-gray-500">
            <MessageCircle class="w-12 h-12 mx-auto mb-2 text-gray-300" />
            <p>暂无消息</p>
          </div>
        </div>
      </div>
      
      <!-- 儿童和祖父母的极简信息展示 -->
      <div v-else-if="userStore.userRole === 'child' || userStore.userRole === 'grandparent'" class="mb-8">
        <div class="bg-white rounded-xl shadow-sm border" :class="userStore.userRole === 'grandparent' ? 'p-8' : 'p-6'">
          <div class="flex items-center justify-between mb-4">
            <h3 
              :class="[
                'font-semibold',
                userStore.userRole === 'grandparent' ? 'text-2xl text-gray-800' : 'text-xl font-bold text-pink-600'
              ]"
            >
              <FileText v-if="userStore.userRole === 'child'" class="w-6 h-6 mr-2" />
              {{ userStore.userRole === 'child' ? '今日作业' : '今日协助作业' }}
            </h3>

          </div>
          
          <div v-if="todayHomework.length > 0" class="space-y-4">
            <div
              v-for="homework in todayHomework"
              :key="homework.id"
              :class="[
                'flex items-center justify-between rounded-lg hover:bg-gray-100 cursor-pointer transition-colors',
                userStore.userRole === 'grandparent' ? 'p-4 bg-gray-50' : 'p-4 bg-gradient-to-r from-pink-50 to-purple-50 border-2 border-pink-200 hover:border-pink-300 hover:scale-105',
                userStore.userRole === 'child' ? 'rainbow-border' : ''
              ]"
              @click="$router.push(`/homework/detail/${homework.id}`)"
            >
              <div class="flex items-center space-x-3">
                <div 
                  :class="[
                    'rounded-lg flex items-center justify-center',
                    userStore.userRole === 'grandparent' ? 'w-12 h-12' : 'w-14 h-14 rounded-xl bg-gradient-to-r from-pink-400 to-purple-500',
                    userStore.userRole === 'grandparent' ? getSubjectColor(homework.subject).bg : ''
                  ]"
                >
                  <component 
                    :is="getSubjectIcon(homework.subject)" 
                    :class="[
                      userStore.userRole === 'grandparent' ? 'w-6 h-6' : 'w-7 h-7 text-white',
                      userStore.userRole === 'grandparent' ? getSubjectColor(homework.subject).text : ''
                    ]" 
                  />
                </div>
                <div>
                  <p 
                    :class="[
                      'font-medium',
                      userStore.userRole === 'grandparent' ? 'text-lg text-gray-800' : 'text-lg font-bold text-gray-800'
                    ]"
                  >
                    {{ homework.title }}
                  </p>
                  <!-- 儿童角色显示批阅结果 -->
                  <div v-if="userStore.userRole === 'child' && homework.status === 'reviewed'" class="flex items-center space-x-2 mt-1">
                    <div class="flex items-center">
                      <Star v-for="n in homework.review?.score || 0" :key="n" class="w-4 h-4 text-yellow-400 fill-current" />
                    </div>
                    <span class="text-sm text-green-600 font-medium">已批阅</span>
                  </div>
                  <p v-else-if="userStore.userRole === 'child'"
                    class="text-sm text-gray-600"
                  >
                    {{ homework.description.slice(0, 30) }}...
                  </p>
                  <p v-else
                    class="text-base text-gray-500"
                  >
                    {{ getStatusText(homework.status) }}
                  </p>
                </div>
              </div>
              <el-tag 
                :type="getStatusType(homework.status)" 
                :size="userStore.userRole === 'grandparent' ? 'default' : 'large'"
              >
                {{ getStatusText(homework.status) }}
              </el-tag>
              
              <!-- 批阅结果突出显示 -->
              <div v-if="homework.review" class="mt-4 p-3 bg-green-50 rounded-lg border border-green-200">
                <div class="flex items-center mb-2">
                  <CheckCircle class="w-5 h-5 text-green-600 mr-2" />
                  <span class="font-bold text-green-700">老师已批阅</span>
                  <span v-if="homework.review.score" class="ml-2 px-2 py-1 bg-green-600 text-white rounded-full text-sm font-bold">
                    {{ homework.review.score }}分
                  </span>
                </div>
                <p v-if="homework.review.comment" class="text-gray-700 mb-2">
                  💬 {{ homework.review.comment }}
                </p>
                <p v-if="homework.review.encouragement" class="text-green-600 font-medium">
                  🌟 {{ homework.review.encouragement }}
                </p>
              </div>
              
              <!-- 待完成提示 -->
              <div v-else-if="homework.status === 'pending'" class="mt-4 p-3 bg-orange-50 rounded-lg border border-orange-200">
                <div class="flex items-center">
                  <Clock class="w-5 h-5 text-orange-600 mr-2" />
                  <span class="font-medium text-orange-700">还没有完成哦，加油！</span>
                </div>
              </div>
              
              <!-- 等待批阅提示 -->
              <div v-else-if="homework.status === 'submitted'" class="mt-4 p-3 bg-blue-50 rounded-lg border border-blue-200">
                <div class="flex items-center">
                  <Send class="w-5 h-5 text-blue-600 mr-2" />
                  <span class="font-medium text-blue-700">已提交，等待老师批阅</span>
                </div>
              </div>
            </div>
          </div>
          
          <div v-else class="text-center py-8 text-gray-500">
            <div v-if="userStore.userRole === 'child'" class="w-20 h-20 mx-auto mb-4 bg-gradient-to-r from-pink-400 to-purple-500 rounded-full flex items-center justify-center">
              <FileText class="w-10 h-10 text-white" />
            </div>
            <FileText v-else :class="userStore.userRole === 'grandparent' ? 'w-16 h-16' : 'w-12 h-12'" class="mx-auto mb-2 text-gray-300" />
            <p :class="userStore.userRole === 'grandparent' ? 'text-lg' : userStore.userRole === 'child' ? 'text-lg font-medium text-gray-600 mb-2' : ''">
              {{ userStore.userRole === 'child' ? '今天没有作业' : '今天没有需要协助的作业' }}
            </p>
            <p v-if="userStore.userRole === 'child'" class="text-sm text-gray-500">可以好好休息一下！🎉</p>
          </div>
        </div>
      </div>

      
      <!-- 任务管理组件已移除 -->
      
      <!-- 儿童角色不显示快速操作按钮 -->
      
      <!-- 祖父母角色不显示快速操作按钮 -->
      
      <!-- 布置作业按钮已移至页面顶部 -->
      
      <!-- 儿童角色不显示极简操作按钮 -->
      
      <!-- 祖父母角色不显示极简操作按钮 -->
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  BookOpen, Bell, ChevronDown, User, Users, Baby,
  FileText, MessageCircle, Settings, Plus,
  Calculator, BookA, Globe, Microscope, Folder,
  CheckCircle, Clock, AlertCircle, Send, Star
} from 'lucide-vue-next'
import { useUserStore, type UserRole } from '@/stores/user'
import { useHomeworkStore, type HomeworkStatus, type Subject } from '@/stores/homework'
import { useMessagesStore, type MessageType } from '@/stores/messages'
import { useRoleTheme } from '@/composables/useRoleTheme'
import PermissionGuard from '@/components/PermissionGuard.vue'
// import ParentDashboard from '@/components/ParentDashboard.vue' - 已移除
// import TaskManager from '@/components/TaskManager.vue' - 已移除

const router = useRouter()
const userStore = useUserStore()
const homeworkStore = useHomeworkStore()
const messagesStore = useMessagesStore()
const { currentTheme, getRoleClasses } = useRoleTheme()

// 可用角色列表
const availableRoles = [
  { value: 'parent' as UserRole, label: '父母', icon: User },
  { value: 'grandparent' as UserRole, label: '祖父母', icon: Users },
  { value: 'child' as UserRole, label: '儿童', icon: Baby }
]

// 当前角色图标和名称
const currentRoleIcon = computed(() => {
  const role = availableRoles.find(r => r.value === userStore.userRole)
  return role?.icon || User
})

const currentRoleName = computed(() => {
  const role = availableRoles.find(r => r.value === userStore.userRole)
  return role?.label || '用户'
})

// 作业统计数据
const homeworkStats = computed(() => {
  // 儿童角色只显示当天作业统计
  if (userStore.userRole === 'child') {
    return [
      {
        key: 'todayTotal',
        label: '今日作业',
        count: homeworkStore.childHomeworkStats.todayTotal,
        color: 'text-pink-600',
        bgColor: 'bg-pink-50',
        iconColor: 'text-pink-600',
        progressColor: 'bg-pink-500',
        progress: 100,
        icon: FileText
      },
      {
        key: 'todayCompleted',
        label: '已完成',
        count: homeworkStore.childHomeworkStats.todayCompleted,
        color: 'text-green-600',
        bgColor: 'bg-green-50',
        iconColor: 'text-green-600',
        progressColor: 'bg-green-500',
        progress: homeworkStore.childHomeworkStats.todayTotal > 0 ? (homeworkStore.childHomeworkStats.todayCompleted / homeworkStore.childHomeworkStats.todayTotal) * 100 : 0,
        icon: CheckCircle
      }
    ]
  }
  
  // 祖父母角色不显示统计
  if (userStore.userRole === 'grandparent') {
    return []
  }
  
  // 父母角色简化统计（只显示今日相关）
  return [
    {
      key: 'todayTotal',
      label: '今日作业',
      count: homeworkStore.todayHomework.length,
      color: 'text-blue-600',
      bgColor: 'bg-blue-50',
      iconColor: 'text-blue-600',
      progressColor: 'bg-blue-500',
      progress: 100,
      icon: FileText
    },
    {
      key: 'todayCompleted',
      label: '已完成',
      count: homeworkStore.todayHomework.filter(hw => hw.status === 'reviewed').length,
      color: 'text-green-600',
      bgColor: 'bg-green-50',
      iconColor: 'text-green-600',
      progressColor: 'bg-green-500',
      progress: homeworkStore.todayHomework.length > 0 ? (homeworkStore.todayHomework.filter(hw => hw.status === 'reviewed').length / homeworkStore.todayHomework.length) * 100 : 0,
      icon: CheckCircle
    }
  ]
})

// 今日作业（父母角色也只显示当天作业）
const recentHomework = computed(() => {
  // 所有角色都只显示今日作业
  return homeworkStore.todayHomework.slice(0, 5)
})

// 今日作业（儿童和祖父母角色专用）
const todayHomework = computed(() => {
  if (userStore.userRole === 'child') {
    return homeworkStore.todayHomework
  }
  if (userStore.userRole === 'grandparent') {
    // 祖父母只看到待完成的作业，专注于需要协助的任务
    return homeworkStore.todayHomework.filter(hw => hw.status === 'pending')
  }
  return []
})

// 最新消息（取前5条）
const recentMessages = computed(() => 
  messagesStore.messages.slice(0, 5)
)

// 获取问候语
const getGreeting = () => {
  const hour = new Date().getHours()
  if (hour < 12) return '早上好'
  if (hour < 18) return '下午好'
  return '晚上好'
}

// 获取角色描述
const getRoleDescription = () => {
  switch (userStore.userRole) {
    case 'parent':
      return '今天要为孩子布置什么作业呢？'
    case 'grandparent':
      return '今天要帮助孩子完成哪些作业呢？'
    case 'child':
      return '今天要完成哪些作业呢？'
    default:
      return '欢迎使用家庭作业管理平台'
  }
}

// 获取角色标题
const getRoleTitle = () => {
  switch (userStore.userRole) {
    case 'parent':
      return '家庭作业管理'
    case 'grandparent':
      return '作业辅导助手'
    case 'child':
      return '我的作业本'
    default:
      return '家庭作业'
  }
}

// 获取角色渐变色
const getRoleGradient = () => {
  switch (userStore.userRole) {
    case 'parent':
      return 'bg-gradient-to-r from-orange-400 to-orange-500'
    case 'grandparent':
      return 'bg-gradient-to-r from-green-400 to-green-500'
    case 'child':
      return 'bg-gradient-to-r from-pink-400 to-cyan-400'
    default:
      return 'bg-gradient-to-r from-orange-400 to-blue-500'
  }
}

// 获取角色文字颜色
const getRoleTextColor = () => {
  switch (userStore.userRole) {
    case 'parent':
      return 'text-gray-800'
    case 'grandparent':
      return 'text-gray-800'
    case 'child':
      return 'text-pink-600'
    default:
      return 'text-gray-800'
  }
}

// 获取简化的统计数据
const getSimplifiedStats = () => {
  const stats = homeworkStats.value
  
  switch (userStore.userRole) {
    case 'child':
      // 儿童只显示待完成和已完成，并修改标签
      return stats.filter(stat => stat.key === 'pending' || stat.key === 'reviewed').map(stat => ({
        ...stat,
        label: stat.key === 'pending' ? '待完成' : '已完成'
      }))
    case 'grandparent':
      // 祖父母只显示待协助和已提交，并修改标签
      return stats.filter(stat => stat.key === 'pending' || stat.key === 'submitted').map(stat => ({
        ...stat,
        label: stat.key === 'pending' ? '待协助' : '已提交'
      }))
    default:
      // 父母显示全部
      return stats
  }
}

// 获取快速操作按钮网格类
const getQuickActionGridClass = () => {
  switch (userStore.userRole) {
    case 'child':
    case 'grandparent':
      return 'grid grid-cols-1 md:grid-cols-2 gap-6'
    default:
      return 'grid grid-cols-2 md:grid-cols-4 gap-4'
  }
}

// 处理角色切换
const handleRoleSwitch = (role: UserRole) => {
  userStore.switchRole(role)
  ElMessage.success(`已切换到${availableRoles.find(r => r.value === role)?.label}角色`)
}

// 导航到作业页面
const navigateToHomework = (type: string) => {
  if (type === 'total') {
    router.push('/homework/list')
  } else {
    router.push(`/homework/list?status=${type}`)
  }
}

// 获取科目图标
const getSubjectIcon = (subject: Subject) => {
  const icons = {
    math: Calculator,
    chinese: BookA,
    english: Globe,
    science: Microscope,
    other: Folder
  }
  return icons[subject] || Folder
}

// 获取科目颜色
const getSubjectColor = (subject: Subject) => {
  const colors = {
    math: { bg: 'bg-blue-50', text: 'text-blue-600' },
    chinese: { bg: 'bg-red-50', text: 'text-red-600' },
    english: { bg: 'bg-green-50', text: 'text-green-600' },
    science: { bg: 'bg-purple-50', text: 'text-purple-600' },
    other: { bg: 'bg-gray-50', text: 'text-gray-600' }
  }
  return colors[subject] || colors.other
}

// 获取状态类型
const getStatusType = (status: HomeworkStatus) => {
  const types = {
    pending: 'warning',
    submitted: 'info',
    reviewed: 'success'
  }
  return types[status] as any
}

// 获取状态文本
const getStatusText = (status: HomeworkStatus) => {
  const texts = {
    pending: '待完成',
    submitted: '已提交',
    reviewed: '已批阅'
  }
  return texts[status]
}

// 获取消息类型图标
const getMessageTypeIcon = (type: MessageType) => {
  const icons = {
    homework_assigned: FileText,
    homework_submitted: Send,
    homework_reviewed: CheckCircle,
    family_chat: MessageCircle,
    system: AlertCircle
  }
  return icons[type] || MessageCircle
}

// 获取消息类型颜色
const getMessageTypeColor = (type: MessageType) => {
  const colors = {
    homework_assigned: { bg: 'bg-orange-50', text: 'text-orange-600' },
    homework_submitted: { bg: 'bg-blue-50', text: 'text-blue-600' },
    homework_reviewed: { bg: 'bg-green-50', text: 'text-green-600' },
    family_chat: { bg: 'bg-purple-50', text: 'text-purple-600' },
    system: { bg: 'bg-gray-50', text: 'text-gray-600' }
  }
  return colors[type] || colors.system
}

// 处理消息点击
const handleMessageClick = (message: any) => {
  // 标记消息为已读
  messagesStore.markMessageAsRead(message.id)
  
  // 根据消息类型跳转
  if (message.homeworkId) {
    router.push(`/homework/detail/${message.homeworkId}`)
  } else {
    router.push('/messages')
  }
}

// 格式化日期
const formatDate = (dateStr: string) => {
  const date = new Date(dateStr)
  const today = new Date()
  const diffTime = date.getTime() - today.getTime()
  const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24))
  
  if (diffDays === 0) return '今天'
  if (diffDays === 1) return '明天'
  if (diffDays === -1) return '昨天'
  if (diffDays > 0) return `${diffDays}天后`
  return `${Math.abs(diffDays)}天前`
}

// 格式化时间
const formatTime = (dateStr: string) => {
  const date = new Date(dateStr)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffMins = Math.floor(diffMs / (1000 * 60))
  const diffHours = Math.floor(diffMs / (1000 * 60 * 60))
  const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24))
  
  if (diffMins < 1) return '刚刚'
  if (diffMins < 60) return `${diffMins}分钟前`
  if (diffHours < 24) return `${diffHours}小时前`
  if (diffDays < 7) return `${diffDays}天前`
  return date.toLocaleDateString()
}

// 组件挂载时获取数据
onMounted(async () => {
  await Promise.all([
    homeworkStore.fetchHomeworkList(),
    messagesStore.fetchMessages(),
    messagesStore.fetchNotifications()
  ])
})
</script>

<style scoped>
/* 自定义样式 */
.el-button {
  border-radius: 8px;
}

.el-tag {
  border-radius: 6px;
}

/* 统计卡片悬停效果 */
.hover\:shadow-md:hover {
  box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06);
}

/* 进度条动画 */
.progress-bar {
  transition: width 0.3s ease-in-out;
}
</style>
