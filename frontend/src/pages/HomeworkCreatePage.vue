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
            <h1 class="text-xl font-bold text-gray-800">布置作业</h1>
          </div>
        </div>
      </div>
    </header>

    <!-- 主要内容区域 -->
    <main class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- 对话式创建区域 -->
        <div class="lg:col-span-2">
          <div class="bg-white rounded-xl shadow-sm border">
            <!-- 聊天头部 -->
            <div class="p-6 border-b">
              <div class="flex items-center space-x-3">
                <div class="w-10 h-10 bg-gradient-to-r from-orange-400 to-blue-500 rounded-full flex items-center justify-center">
                  <Bot class="w-6 h-6 text-white" />
                </div>
                <div>
                  <h3 class="font-semibold text-gray-800">AI 作业助手</h3>
                  <p class="text-sm text-gray-500">我来帮您快速创建作业</p>
                </div>
              </div>
            </div>

            <!-- 聊天消息区域 -->
            <div class="h-96 overflow-y-auto p-6 space-y-4" ref="chatContainer">
              <div
                v-for="message in chatMessages"
                :key="message.id"
                :class="[
                  'flex',
                  message.sender === 'user' ? 'justify-end' : 'justify-start'
                ]"
              >
                <div
                  :class="[
                    'max-w-xs lg:max-w-md px-4 py-2 rounded-lg',
                    message.sender === 'user'
                      ? 'bg-orange-500 text-white'
                      : 'bg-gray-100 text-gray-800'
                  ]"
                >
                  <p class="text-sm">{{ message.content }}</p>
                  <div v-if="message.suggestions" class="mt-2 space-y-1">
                    <el-button
                      v-for="suggestion in message.suggestions"
                      :key="suggestion"
                      size="small"
                      text
                      @click="handleSuggestionClick(suggestion)"
                      class="block w-full text-left"
                    >
                      {{ suggestion }}
                    </el-button>
                  </div>
                </div>
              </div>
              
              <!-- AI 正在输入 -->
              <div v-if="aiTyping" class="flex justify-start">
                <div class="bg-gray-100 text-gray-800 px-4 py-2 rounded-lg">
                  <div class="flex items-center space-x-1">
                    <div class="w-2 h-2 bg-gray-400 rounded-full animate-bounce"></div>
                    <div class="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style="animation-delay: 0.1s"></div>
                    <div class="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style="animation-delay: 0.2s"></div>
                  </div>
                </div>
              </div>
            </div>

            <!-- 输入区域 -->
            <div class="p-6 border-t">
              <div class="flex space-x-3">
                <el-input
                  v-model="userInput"
                  placeholder="描述您要布置的作业，例如：数学练习题第15页"
                  @keyup.enter="sendMessage"
                  :disabled="aiTyping"
                  class="flex-1"
                />
                <el-button
                  type="primary"
                  @click="sendMessage"
                  :disabled="!userInput.trim() || aiTyping"
                  class="bg-gradient-to-r from-orange-400 to-orange-500 border-none"
                >
                  <Send class="w-4 h-4" />
                </el-button>
              </div>
              
              <!-- 快速建议 -->
              <div class="mt-3 flex flex-wrap gap-2">
                <el-tag
                  v-for="suggestion in quickSuggestions"
                  :key="suggestion"
                  size="small"
                  class="cursor-pointer"
                  @click="handleSuggestionClick(suggestion)"
                >
                  {{ suggestion }}
                </el-tag>
              </div>
            </div>
          </div>
        </div>

        <!-- 作业预览区域 -->
        <div class="lg:col-span-1">
          <div class="bg-white rounded-xl shadow-sm border p-6 sticky top-6">
            <h3 class="text-lg font-semibold text-gray-800 mb-4">作业预览</h3>
            
            <div v-if="homeworkPreview.title" class="space-y-4">
              <!-- 科目图标 -->
              <div class="flex items-center space-x-3">
                <div :class="`w-12 h-12 rounded-lg flex items-center justify-center ${getSubjectColor(homeworkPreview.subject).bg}`">
                  <component :is="getSubjectIcon(homeworkPreview.subject)" :class="`w-6 h-6 ${getSubjectColor(homeworkPreview.subject).text}`" />
                </div>
                <div>
                  <h4 class="font-semibold text-gray-800">{{ homeworkPreview.title }}</h4>
                  <p class="text-sm text-gray-500">{{ getSubjectText(homeworkPreview.subject) }}</p>
                </div>
              </div>
              
              <!-- 作业描述 -->
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">作业要求</label>
                <p class="text-gray-600 bg-gray-50 p-3 rounded-lg">{{ homeworkPreview.description }}</p>
              </div>
              
              <!-- 截止时间 -->
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">截止时间</label>
                <el-date-picker
                  v-model="homeworkPreview.dueDate"
                  type="datetime"
                  placeholder="选择截止时间"
                  format="YYYY-MM-DD HH:mm"
                  value-format="YYYY-MM-DD HH:mm:ss"
                  class="w-full"
                />
              </div>
              
              <!-- 分配对象 -->
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">分配给</label>
                <el-select
                  disabled
                  multiple
                  placeholder="选择家庭成员"
                  class="w-full"
                >
                  <el-option
                    v-for="member in familyMembers"
                    :key="member.id"
                    :label="member.name"
                    :value="member.id"
                  />
                </el-select>
              </div>
              
              <!-- 操作按钮 -->
              <div class="space-y-2">
                <el-button
                  type="primary"
                  size="large"
                  :loading="creating"
                  @click="createHomework"
                  :disabled="!canCreate"
                  class="w-full bg-gradient-to-r from-orange-400 to-orange-500 border-none"
                >
                  {{ creating ? '创建中...' : '创建作业' }}
                </el-button>
                <el-button
                  size="large"
                  @click="resetPreview"
                  class="w-full"
                >
                  重新开始
                </el-button>
              </div>
            </div>
            
            <!-- 空状态 -->
            <div v-else class="text-center py-8">
              <MessageSquare class="w-12 h-12 mx-auto mb-3 text-gray-300" />
              <p class="text-gray-500 text-sm">与AI助手对话来创建作业</p>
            </div>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, nextTick, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  ArrowLeft, Bot, Send, MessageSquare,
  Calculator, BookA, Globe, Microscope, Folder
} from 'lucide-vue-next'
import { useUserStore } from '@/stores/user'
import { useHomeworkStore, type Subject } from '@/stores/homework'
import { useMessagesStore } from '@/stores/messages'

const router = useRouter()
const userStore = useUserStore()
const homeworkStore = useHomeworkStore()
const messagesStore = useMessagesStore()

// 聊天相关状态
const chatContainer = ref()
const userInput = ref('')
const aiTyping = ref(false)
const creating = ref(false)

// 聊天消息
const chatMessages = ref([
  {
    id: 1,
    sender: 'ai',
    content: '您好！我是AI作业助手，我可以帮您快速创建作业。请告诉我您想布置什么作业？',
    suggestions: ['数学练习题', '语文作文', '英语单词背诵', '科学实验报告']
  }
])

// 快速建议
const quickSuggestions = ref([
  '数学计算题',
  '语文阅读理解',
  '英语单词',
  '科学观察',
  '手工制作'
])

// 作业预览
const homeworkPreview = reactive({
  title: '',
  description: '',
  subject: 'other' as Subject,
  dueDate: '',
  // assignedTo字段已简化移除
})

// 家庭成员列表（模拟数据）
const familyMembers = ref([
  { id: 'child-1', name: '小明' },
  { id: 'grandparent-1', name: '爷爷' },
  { id: 'grandparent-2', name: '奶奶' }
])

// 计算属性
const canCreate = computed(() => {
  return homeworkPreview.title && 
         homeworkPreview.description && 
         homeworkPreview.dueDate && 
         true // 简化条件判断
})

// 发送消息
const sendMessage = async () => {
  if (!userInput.value.trim()) return
  
  const message = userInput.value.trim()
  
  // 添加用户消息
  chatMessages.value.push({
    id: Date.now(),
    sender: 'user',
    content: message,
    suggestions: undefined
  })
  
  userInput.value = ''
  await scrollToBottom()
  
  // 模拟AI处理
  aiTyping.value = true
  
  setTimeout(async () => {
    const aiResponse = await processUserMessage(message)
    chatMessages.value.push(aiResponse)
    aiTyping.value = false
    await scrollToBottom()
  }, 1500)
}

// 处理用户消息（模拟AI处理）
const processUserMessage = async (message: string): Promise<any> => {
  const lowerMessage = message.toLowerCase()
  
  // 简单的关键词匹配来模拟AI理解
  let subject: Subject = 'other'
  let title = ''
  let description = message
  
  if (lowerMessage.includes('数学') || lowerMessage.includes('计算') || lowerMessage.includes('算术')) {
    subject = 'math'
    title = title || '数学练习'
  } else if (lowerMessage.includes('语文') || lowerMessage.includes('作文') || lowerMessage.includes('阅读')) {
    subject = 'chinese'
    title = title || '语文作业'
  } else if (lowerMessage.includes('英语') || lowerMessage.includes('单词') || lowerMessage.includes('english')) {
    subject = 'english'
    title = title || '英语练习'
  } else if (lowerMessage.includes('科学') || lowerMessage.includes('实验') || lowerMessage.includes('观察')) {
    subject = 'science'
    title = title || '科学作业'
  }
  
  // 提取标题
  if (lowerMessage.includes('第') && lowerMessage.includes('页')) {
    const match = message.match(/(第\d+页)/)
    if (match) {
      title = `${getSubjectText(subject)}${match[1]}练习`
    }
  }
  
  if (!title) {
    title = `${getSubjectText(subject)}作业`
  }
  
  // 更新预览
  homeworkPreview.title = title
  homeworkPreview.description = description
  homeworkPreview.subject = subject
  
  // 设置默认截止时间（明天晚上8点）
  if (!homeworkPreview.dueDate) {
    const tomorrow = new Date()
    tomorrow.setDate(tomorrow.getDate() + 1)
    tomorrow.setHours(20, 0, 0, 0)
    homeworkPreview.dueDate = tomorrow.toISOString().slice(0, 19)
  }
  
  // assignedTo逻辑已简化
  
  return {
    id: Date.now(),
    sender: 'ai',
    content: `我理解了！您要布置一个${getSubjectText(subject)}作业："${title}"。我已经为您生成了作业预览，请在右侧查看并确认信息。您还可以继续补充作业要求。`,
    suggestions: [
      '调整截止时间',
      '修改作业要求',
      '添加更多说明',
      '直接创建作业'
    ]
  }
}

// 处理建议点击
const handleSuggestionClick = (suggestion: string) => {
  userInput.value = suggestion
  sendMessage()
}

// 滚动到底部
const scrollToBottom = async () => {
  await nextTick()
  if (chatContainer.value) {
    chatContainer.value.scrollTop = chatContainer.value.scrollHeight
  }
}

// 创建作业
const createHomework = async () => {
  if (!canCreate.value) {
    ElMessage.warning('请完善作业信息')
    return
  }
  
  creating.value = true
  
  try {
    const result = await homeworkStore.createHomework({
      title: homeworkPreview.title,
      description: homeworkPreview.description,
      subject: homeworkPreview.subject,
      dueDate: homeworkPreview.dueDate.split(' ')[0], // 只取日期部分
      // createdBy和assignedTo字段已简化移除
    })
    
    if (result.success) {
      ElMessage.success('作业创建成功！')
      
      // 消息发送逻辑已简化
      
      // 跳转到作业详情页
      router.push(`/homework/detail/${result.homework.id}`)
    } else {
      ElMessage.error(result.error || '创建失败')
    }
  } catch (error) {
    console.error('Create homework error:', error)
    ElMessage.error('创建过程中发生错误')
  } finally {
    creating.value = false
  }
}

// 重置预览
const resetPreview = () => {
  homeworkPreview.title = ''
  homeworkPreview.description = ''
  homeworkPreview.subject = 'other'
  homeworkPreview.dueDate = ''
  // assignedTo重置已简化
  
  // 重置聊天
  chatMessages.value = [
    {
      id: 1,
      sender: 'ai',
      content: '您好！我是AI作业助手，我可以帮您快速创建作业。请告诉我您想布置什么作业？',
      suggestions: ['数学练习题', '语文作文', '英语单词背诵', '科学实验报告']
    }
  ]
}

// 获取科目图标
function getSubjectIcon(subject: Subject) {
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
function getSubjectColor(subject: Subject) {
  const colors = {
    math: { bg: 'bg-blue-50', text: 'text-blue-600' },
    chinese: { bg: 'bg-red-50', text: 'text-red-600' },
    english: { bg: 'bg-green-50', text: 'text-green-600' },
    science: { bg: 'bg-purple-50', text: 'text-purple-600' },
    other: { bg: 'bg-gray-50', text: 'text-gray-600' }
  }
  return colors[subject] || colors.other
}

// 获取科目文本
function getSubjectText(subject: Subject) {
  const texts = {
    math: '数学',
    chinese: '语文',
    english: '英语',
    science: '科学',
    other: '其他'
  }
  return texts[subject]
}

// 组件挂载时初始化
onMounted(() => {
  // 可以在这里加载家庭成员数据
})
</script>

<style scoped>
.el-button {
  border-radius: 8px;
}

.el-tag {
  border-radius: 6px;
}

.el-input {
  --el-input-border-radius: 8px;
}

.el-select {
  --el-select-border-radius: 8px;
}

.el-date-picker {
  --el-date-editor-border-radius: 8px;
}

/* 聊天气泡动画 */
.chat-message {
  animation: slideIn 0.3s ease-out;
}

@keyframes slideIn {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

/* 滚动条样式 */
.overflow-y-auto::-webkit-scrollbar {
  width: 4px;
}

.overflow-y-auto::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 2px;
}

.overflow-y-auto::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 2px;
}

.overflow-y-auto::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}
</style>