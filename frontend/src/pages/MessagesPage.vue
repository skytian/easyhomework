<template>
  <div class="min-h-screen bg-gray-50">
    <!-- 顶部导航栏 -->
    <header class="bg-white shadow-sm border-b">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex items-center justify-between h-16">
          <div class="flex items-center space-x-4">
            <el-button
              circle
              @click="$router.back()"
              class="text-gray-600"
            >
              <ArrowLeft class="w-5 h-5" />
            </el-button>
            <h1 class="text-xl font-bold text-gray-800">消息中心</h1>
          </div>
          
          <div class="flex items-center space-x-2">
            <el-button
              size="small"
              @click="markAllAsRead"
              :disabled="messagesStore.unreadCount === 0"
            >
              全部已读
            </el-button>
          </div>
        </div>
      </div>
    </header>

    <!-- 主要内容区域 -->
    <main class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
      <!-- 消息统计 -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
        <div class="bg-white rounded-lg shadow-sm border p-4 text-center">
          <div class="text-2xl font-bold text-blue-600 mb-1">{{ messagesStore.messages.length }}</div>
          <div class="text-sm text-gray-600">总消息</div>
        </div>
        <div class="bg-white rounded-lg shadow-sm border p-4 text-center">
          <div class="text-2xl font-bold text-orange-600 mb-1">{{ messagesStore.unreadCount }}</div>
          <div class="text-sm text-gray-600">未读消息</div>
        </div>
        <div class="bg-white rounded-lg shadow-sm border p-4 text-center">
          <div class="text-2xl font-bold text-green-600 mb-1">{{ messagesStore.familyChatMessages.length }}</div>
          <div class="text-sm text-gray-600">家庭消息</div>
        </div>
        <div class="bg-white rounded-lg shadow-sm border p-4 text-center">
          <div class="text-2xl font-bold text-purple-600 mb-1">{{ messagesStore.notifications.length }}</div>
          <div class="text-sm text-gray-600">系统通知</div>
        </div>
      </div>

      <!-- 消息筛选标签 -->
      <div class="bg-white rounded-xl shadow-sm border p-4 mb-6">
        <div class="flex flex-wrap gap-2">
          <el-tag
            v-for="filter in messageFilters"
            :key="filter.key"
            :type="activeFilter === filter.key ? 'primary' : 'info'"
            :effect="activeFilter === filter.key ? 'dark' : 'plain'"
            class="cursor-pointer"
            @click="setActiveFilter(filter.key)"
          >
            {{ filter.label }} ({{ filter.count }})
          </el-tag>
        </div>
      </div>

      <!-- 消息列表 -->
      <div class="bg-white rounded-xl shadow-sm border">
        <!-- 列表头部 -->
        <div class="p-6 border-b">
          <h3 class="text-lg font-semibold text-gray-800">
            {{ getFilterTitle() }} ({{ filteredMessages.length }})
          </h3>
        </div>

        <!-- 消息内容 -->
        <div class="divide-y">
          <div
            v-for="message in filteredMessages"
            :key="message.id"
            :class="[
              'p-6 hover:bg-gray-50 cursor-pointer transition-colors',
              !message.isRead ? 'bg-blue-50' : ''
            ]"
            @click="handleMessageClick(message)"
          >
            <div class="flex items-start space-x-4">
              <!-- 消息类型图标 -->
              <div :class="`w-12 h-12 rounded-full flex items-center justify-center ${getMessageTypeColor(message.type).bg}`">
                <component :is="getMessageTypeIcon(message.type)" :class="`w-6 h-6 ${getMessageTypeColor(message.type).text}`" />
              </div>
              
              <!-- 消息内容 -->
              <div class="flex-1 min-w-0">
                <div class="flex items-start justify-between">
                  <div class="flex-1">
                    <div class="flex items-center space-x-2 mb-1">
                      <h4 :class="[
                        'font-semibold truncate',
                        !message.isRead ? 'text-gray-900' : 'text-gray-700'
                      ]">{{ message.title }}</h4>
                      <span v-if="!message.isRead" class="w-2 h-2 bg-blue-500 rounded-full flex-shrink-0"></span>
                    </div>
                    
                    <p :class="[
                      'text-sm mb-2 line-clamp-2',
                      !message.isRead ? 'text-gray-700' : 'text-gray-500'
                    ]">{{ message.content }}</p>
                    
                    <div class="flex items-center space-x-4 text-xs text-gray-500">
                      <span v-if="message.senderName" class="flex items-center space-x-1">
                        <User class="w-3 h-3" />
                        <span>{{ message.senderName }}</span>
                      </span>
                      <span class="flex items-center space-x-1">
                        <Clock class="w-3 h-3" />
                        <span>{{ formatTime(message.createdAt) }}</span>
                      </span>
                      <el-tag :type="getMessageTypeTagType(message.type)" size="small">
                        {{ getMessageTypeText(message.type) }}
                      </el-tag>
                    </div>
                  </div>
                  
                  <!-- 操作按钮 -->
                  <div class="flex items-center space-x-2 ml-4">
                    <el-button
                      v-if="message.homeworkId"
                      size="small"
                      type="primary"
                      @click.stop="$router.push(`/homework/detail/${message.homeworkId}`)"
                    >
                      查看作业
                    </el-button>
                    <el-dropdown @command="(command) => handleMessageAction(command, message)" trigger="click">
                      <el-button circle size="small">
                        <MoreVertical class="w-4 h-4" />
                      </el-button>
                      <template #dropdown>
                        <el-dropdown-menu>
                          <el-dropdown-item :command="message.isRead ? 'unread' : 'read'">
                            {{ message.isRead ? '标为未读' : '标为已读' }}
                          </el-dropdown-item>
                          <el-dropdown-item command="delete" class="text-red-600">
                            删除消息
                          </el-dropdown-item>
                        </el-dropdown-menu>
                      </template>
                    </el-dropdown>
                  </div>
                </div>
              </div>
            </div>
          </div>
          
          <!-- 空状态 -->
          <div v-if="filteredMessages.length === 0" class="text-center py-12">
            <MessageCircle class="w-16 h-16 mx-auto mb-4 text-gray-300" />
            <h3 class="text-lg font-medium text-gray-600 mb-2">暂无消息</h3>
            <p class="text-gray-500">{{ getEmptyStateText() }}</p>
          </div>
        </div>
      </div>

      <!-- 家庭聊天区域 -->
      <div v-if="activeFilter === 'family_chat'" class="mt-6 bg-white rounded-xl shadow-sm border">
        <div class="p-6 border-b">
          <h3 class="text-lg font-semibold text-gray-800">发送家庭消息</h3>
        </div>
        
        <div class="p-6">
          <div class="flex space-x-3">
            <el-input
              v-model="newMessage"
              placeholder="给家人发送消息..."
              @keyup.enter="sendFamilyMessage"
              class="flex-1"
            />
            <el-button
              type="primary"
              @click="sendFamilyMessage"
              :disabled="!newMessage.trim()"
              class="bg-gradient-to-r from-purple-400 to-purple-500 border-none"
            >
              <Send class="w-4 h-4 mr-2" />
              发送
            </el-button>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  ArrowLeft, MessageCircle, User, Clock, Send, MoreVertical,
  FileText, CheckCircle, AlertCircle, Heart
} from 'lucide-vue-next'
import { useUserStore } from '@/stores/user'
import { useMessagesStore, type MessageType } from '@/stores/messages'

const router = useRouter()
const userStore = useUserStore()
const messagesStore = useMessagesStore()

// 当前筛选器
const activeFilter = ref('all')

// 新消息输入
const newMessage = ref('')

// 消息筛选器
const messageFilters = computed(() => [
  { key: 'all', label: '全部消息', count: messagesStore.messages.length },
  { key: 'unread', label: '未读消息', count: messagesStore.unreadMessages.length },
  { key: 'homework_assigned', label: '作业通知', count: messagesStore.getMessagesByType('homework_assigned').length },
  { key: 'homework_submitted', label: '提交通知', count: messagesStore.getMessagesByType('homework_submitted').length },
  { key: 'homework_reviewed', label: '批改通知', count: messagesStore.getMessagesByType('homework_reviewed').length },
  { key: 'family_chat', label: '家庭消息', count: messagesStore.familyChatMessages.length },
  { key: 'system', label: '系统消息', count: messagesStore.systemMessages.length }
])

// 筛选后的消息
const filteredMessages = computed(() => {
  switch (activeFilter.value) {
    case 'unread':
      return messagesStore.unreadMessages
    case 'family_chat':
      return messagesStore.familyChatMessages
    case 'system':
      return messagesStore.systemMessages
    case 'homework_assigned':
    case 'homework_submitted':
    case 'homework_reviewed':
      return messagesStore.getMessagesByType(activeFilter.value as MessageType)
    default:
      return messagesStore.messages
  }
})

// 设置活动筛选器
const setActiveFilter = (filter: string) => {
  activeFilter.value = filter
}

// 获取筛选器标题
const getFilterTitle = () => {
  const filter = messageFilters.value.find(f => f.key === activeFilter.value)
  return filter?.label || '消息列表'
}

// 获取空状态文本
const getEmptyStateText = () => {
  switch (activeFilter.value) {
    case 'unread':
      return '所有消息都已阅读'
    case 'family_chat':
      return '还没有家庭消息，开始和家人聊天吧'
    case 'system':
      return '暂无系统消息'
    case 'homework_assigned':
      return '暂无作业通知'
    case 'homework_submitted':
      return '暂无提交通知'
    case 'homework_reviewed':
      return '暂无批改通知'
    default:
      return '暂无消息'
  }
}

// 获取消息类型图标
const getMessageTypeIcon = (type: MessageType) => {
  const icons = {
    homework_assigned: FileText,
    homework_submitted: Send,
    homework_reviewed: CheckCircle,
    family_chat: Heart,
    system: AlertCircle
  }
  return icons[type] || MessageCircle
}

// 获取消息类型颜色
const getMessageTypeColor = (type: MessageType) => {
  const colors = {
    homework_assigned: { bg: 'bg-orange-100', text: 'text-orange-600' },
    homework_submitted: { bg: 'bg-blue-100', text: 'text-blue-600' },
    homework_reviewed: { bg: 'bg-green-100', text: 'text-green-600' },
    family_chat: { bg: 'bg-purple-100', text: 'text-purple-600' },
    system: { bg: 'bg-gray-100', text: 'text-gray-600' }
  }
  return colors[type] || colors.system
}

// 获取消息类型标签类型
const getMessageTypeTagType = (type: MessageType) => {
  const types = {
    homework_assigned: 'warning',
    homework_submitted: 'info',
    homework_reviewed: 'success',
    family_chat: '',
    system: 'info'
  }
  return types[type] as any
}

// 获取消息类型文本
const getMessageTypeText = (type: MessageType) => {
  const texts = {
    homework_assigned: '作业通知',
    homework_submitted: '提交通知',
    homework_reviewed: '批改通知',
    family_chat: '家庭消息',
    system: '系统消息'
  }
  return texts[type]
}

// 处理消息点击
const handleMessageClick = (message: any) => {
  // 标记为已读
  if (!message.isRead) {
    messagesStore.markMessageAsRead(message.id)
  }
  
  // 根据消息类型跳转
  if (message.homeworkId) {
    router.push(`/homework/detail/${message.homeworkId}`)
  }
}

// 处理消息操作
const handleMessageAction = async (command: string, message: any) => {
  switch (command) {
    case 'read':
      messagesStore.markMessageAsRead(message.id)
      ElMessage.success('已标记为已读')
      break
    case 'unread':
      message.isRead = false
      ElMessage.success('已标记为未读')
      break
    case 'delete':
      try {
        await ElMessageBox.confirm('确定要删除这条消息吗？', '确认删除', {
          type: 'warning'
        })
        messagesStore.deleteMessage(message.id)
        ElMessage.success('消息已删除')
      } catch {
        // 用户取消删除
      }
      break
  }
}

// 全部标记为已读
const markAllAsRead = () => {
  messagesStore.markAllMessagesAsRead()
  ElMessage.success('所有消息已标记为已读')
}

// 发送家庭消息
const sendFamilyMessage = async () => {
  if (!newMessage.value.trim()) return
  
  try {
    const result = await messagesStore.sendFamilyMessage(
      newMessage.value.trim(),
      userStore.user?.id || '',
      userStore.user?.name || ''
    )
    
    if (result.success) {
      ElMessage.success('消息发送成功')
      newMessage.value = ''
    } else {
      ElMessage.error(result.error || '发送失败')
    }
  } catch (error) {
    console.error('Send message error:', error)
    ElMessage.error('发送过程中发生错误')
  }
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
    messagesStore.fetchMessages(),
    messagesStore.fetchNotifications()
  ])
})
</script>

<style scoped>
/* 自定义样式 */
.line-clamp-2 {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.el-button {
  border-radius: 8px;
}

.el-tag {
  border-radius: 6px;
}

.el-input {
  --el-input-border-radius: 8px;
}

/* 未读消息高亮 */
.bg-blue-50 {
  border-left: 4px solid #3b82f6;
}

/* 消息项悬停效果 */
.hover\:bg-gray-50:hover {
  background-color: #f9fafb;
}
</style>