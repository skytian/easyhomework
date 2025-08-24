<template>
  <div class="task-manager">
    <!-- 任务概览卡片 -->
    <div class="task-overview bg-white rounded-lg shadow-sm border p-6 mb-6">
      <div class="flex items-center justify-between mb-4">
        <h3 class="text-lg font-semibold text-gray-800">任务管理</h3>
        <el-button 
          size="small" 
          type="primary" 
          @click="showTaskCreator = true"
          v-if="userStore.userRole === 'parent'"
        >
          <Plus class="w-4 h-4 mr-1" />
          新建任务
        </el-button>
      </div>
      
      <!-- 任务统计 -->
      <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
        <div 
          v-for="stat in taskStats" 
          :key="stat.key"
          class="text-center p-4 bg-gray-50 rounded-lg hover:bg-gray-100 transition-colors cursor-pointer"
          @click="filterTasks(stat.key)"
        >
          <div :class="`text-2xl font-bold ${stat.color} mb-1`">{{ stat.count }}</div>
          <div class="text-sm text-gray-600">{{ stat.label }}</div>
          <div class="w-full bg-gray-200 rounded-full h-1 mt-2">
            <div 
              :class="`h-1 rounded-full ${stat.progressColor}`"
              :style="{ width: `${stat.percentage}%` }"
            ></div>
          </div>
        </div>
      </div>
      
      <!-- 进度环形图 -->
      <div class="flex items-center justify-center">
        <div class="relative w-32 h-32">
          <svg class="w-32 h-32 transform -rotate-90" viewBox="0 0 128 128">
            <!-- 背景圆环 -->
            <circle 
              cx="64" cy="64" r="56" 
              stroke="#E5E7EB" 
              stroke-width="8" 
              fill="none" 
            />
            <!-- 进度圆环 -->
            <circle 
              cx="64" cy="64" r="56" 
              :stroke="getProgressColor()"
              stroke-width="8" 
              fill="none"
              stroke-linecap="round"
              :stroke-dasharray="`${overallProgress * 3.52} 352`"
              class="transition-all duration-1000 ease-out"
            />
          </svg>
          <div class="absolute inset-0 flex flex-col items-center justify-center">
            <span class="text-2xl font-bold text-gray-800">{{ Math.round(overallProgress) }}%</span>
            <span class="text-xs text-gray-500">总进度</span>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 任务列表 -->
    <div class="task-list bg-white rounded-lg shadow-sm border">
      <div class="p-4 border-b">
        <div class="flex items-center justify-between">
          <h4 class="font-medium text-gray-800">任务列表</h4>
          <div class="flex items-center space-x-2">
            <!-- 筛选器 -->
            <el-select v-model="currentFilter" size="small" style="width: 120px">
              <el-option label="全部" value="all" />
              <el-option label="进行中" value="in_progress" />
              <el-option label="已完成" value="completed" />
              <el-option label="已逾期" value="overdue" />
            </el-select>
            
            <!-- 排序 -->
            <el-select v-model="sortBy" size="small" style="width: 120px">
              <el-option label="截止时间" value="dueDate" />
              <el-option label="优先级" value="priority" />
              <el-option label="创建时间" value="createdAt" />
            </el-select>
          </div>
        </div>
      </div>
      
      <div class="divide-y">
        <div 
          v-for="task in filteredTasks" 
          :key="task.id"
          class="p-4 hover:bg-gray-50 transition-colors"
        >
          <div class="flex items-start justify-between">
            <div class="flex items-start space-x-3 flex-1">
              <!-- 任务状态图标 -->
              <div 
                class="w-6 h-6 rounded-full flex items-center justify-center flex-shrink-0 mt-1"
                :class="getTaskStatusColor(task.status)"
              >
                <component :is="getTaskStatusIcon(task.status)" class="w-3 h-3 text-white" />
              </div>
              
              <div class="flex-1 min-w-0">
                <!-- 任务标题和描述 -->
                <div class="flex items-center space-x-2 mb-1">
                  <h5 
                    class="font-medium text-gray-800 truncate"
                    :class="{ 'line-through text-gray-500': task.status === 'completed' }"
                  >
                    {{ task.title }}
                  </h5>
                  <el-tag 
                    :type="getPriorityType(task.priority)" 
                    size="small"
                  >
                    {{ getPriorityText(task.priority) }}
                  </el-tag>
                </div>
                
                <p class="text-sm text-gray-600 mb-2">{{ task.description }}</p>
                
                <!-- 任务进度条 -->
                <div class="flex items-center space-x-2 mb-2">
                  <div class="flex-1 bg-gray-200 rounded-full h-2">
                    <div 
                      class="h-2 rounded-full transition-all duration-300"
                      :class="getProgressBarColor(task.progress)"
                      :style="{ width: `${task.progress}%` }"
                    ></div>
                  </div>
                  <span class="text-xs text-gray-500 w-12">{{ task.progress }}%</span>
                </div>
                
                <!-- 任务元信息 -->
                <div class="flex items-center space-x-4 text-xs text-gray-500">
                  <div class="flex items-center space-x-1">
                    <Calendar class="w-3 h-3" />
                    <span>{{ formatDate(task.dueDate) }}</span>
                  </div>
                  <div class="flex items-center space-x-1">
                    <User class="w-3 h-3" />
                    <span>{{ task.assignee }}</span>
                  </div>
                  <div v-if="task.tags.length > 0" class="flex items-center space-x-1">
                    <Tag class="w-3 h-3" />
                    <span>{{ task.tags.join(', ') }}</span>
                  </div>
                </div>
              </div>
            </div>
            
            <!-- 操作按钮 -->
            <div class="flex items-center space-x-2 ml-4">
              <el-button 
                v-if="task.status !== 'completed'"
                size="small" 
                @click="updateTaskProgress(task.id)"
              >
                更新进度
              </el-button>
              <el-button 
                v-if="task.status !== 'completed'"
                size="small" 
                type="success" 
                @click="completeTask(task.id)"
              >
                完成
              </el-button>
              <el-dropdown trigger="click">
                <el-button size="small" circle>
                  <MoreHorizontal class="w-4 h-4" />
                </el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item @click="editTask(task.id)">
                      <Edit class="w-4 h-4 mr-2" />编辑
                    </el-dropdown-item>
                    <el-dropdown-item @click="duplicateTask(task.id)">
                      <Copy class="w-4 h-4 mr-2" />复制
                    </el-dropdown-item>
                    <el-dropdown-item @click="deleteTask(task.id)" class="text-red-600">
                      <Trash2 class="w-4 h-4 mr-2" />删除
                    </el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
          </div>
        </div>
        
        <div v-if="filteredTasks.length === 0" class="p-8 text-center text-gray-500">
          <CheckCircle class="w-12 h-12 mx-auto mb-2 text-gray-300" />
          <p>{{ getEmptyMessage() }}</p>
        </div>
      </div>
    </div>
    
    <!-- 任务创建对话框 -->
    <el-dialog
      v-model="showTaskCreator"
      title="创建新任务"
      width="500px"
    >
      <el-form :model="newTask" label-width="80px">
        <el-form-item label="任务标题">
          <el-input v-model="newTask.title" placeholder="请输入任务标题" />
        </el-form-item>
        
        <el-form-item label="任务描述">
          <el-input 
            v-model="newTask.description" 
            type="textarea" 
            :rows="3" 
            placeholder="请输入任务描述"
          />
        </el-form-item>
        
        <el-form-item label="分配给">
          <el-select v-model="newTask.assignee" placeholder="选择负责人" class="w-full">
            <el-option label="爷爷" value="爷爷" />
            <el-option label="奶奶" value="奶奶" />
            <el-option label="小明" value="小明" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="优先级">
          <el-select v-model="newTask.priority" placeholder="选择优先级" class="w-full">
            <el-option label="高" value="high" />
            <el-option label="中" value="medium" />
            <el-option label="低" value="low" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="截止时间">
          <el-date-picker
            v-model="newTask.dueDate"
            type="datetime"
            placeholder="选择截止时间"
            class="w-full"
          />
        </el-form-item>
        
        <el-form-item label="标签">
          <el-input 
            v-model="newTaskTags" 
            placeholder="输入标签，用逗号分隔"
          />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <div class="flex justify-end space-x-2">
          <el-button @click="showTaskCreator = false">取消</el-button>
          <el-button type="primary" @click="createTask">创建任务</el-button>
        </div>
      </template>
    </el-dialog>
    
    <!-- 进度更新对话框 -->
    <el-dialog
      v-model="showProgressUpdater"
      title="更新任务进度"
      width="400px"
    >
      <div v-if="currentEditTask">
        <h4 class="font-medium text-gray-800 mb-4">{{ currentEditTask.title }}</h4>
        
        <div class="mb-4">
          <label class="block text-sm font-medium text-gray-700 mb-2">进度</label>
          <el-slider 
            v-model="editProgress" 
            :max="100" 
            :step="10"
            show-stops
            show-input
          />
        </div>
        
        <div class="mb-4">
          <label class="block text-sm font-medium text-gray-700 mb-2">进度说明</label>
          <el-input 
            v-model="progressNote" 
            type="textarea" 
            :rows="3" 
            placeholder="描述当前进度或遇到的问题..."
          />
        </div>
      </div>
      
      <template #footer>
        <div class="flex justify-end space-x-2">
          <el-button @click="showProgressUpdater = false">取消</el-button>
          <el-button type="primary" @click="saveProgress">保存</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Plus, Calendar, User, Tag, CheckCircle, Clock, AlertTriangle,
  MoreHorizontal, Edit, Copy, Trash2, Target
} from 'lucide-vue-next'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()

// 界面状态
const showTaskCreator = ref(false)
const showProgressUpdater = ref(false)
const currentFilter = ref('all')
const sortBy = ref('dueDate')

// 编辑状态
const currentEditTask = ref(null)
const editProgress = ref(0)
const progressNote = ref('')

// 新任务表单
const newTask = ref({
  title: '',
  description: '',
  assignee: '',
  priority: 'medium',
  dueDate: null,
})
const newTaskTags = ref('')

// 模拟任务数据
const tasks = ref([
  {
    id: '1',
    title: '完成数学作业第3章',
    description: '完成教材第3章的所有练习题，包括应用题部分',
    status: 'in_progress',
    priority: 'high',
    progress: 60,
    assignee: '小明',
    dueDate: '2024-01-16 18:00',
    createdAt: '2024-01-15 09:00',
    tags: ['数学', '作业']
  },
  {
    id: '2',
    title: '准备英语口语练习',
    description: '练习课文朗读，准备明天的口语测试',
    status: 'completed',
    priority: 'medium',
    progress: 100,
    assignee: '小明',
    dueDate: '2024-01-15 20:00',
    createdAt: '2024-01-14 16:00',
    tags: ['英语', '口语']
  },
  {
    id: '3',
    title: '整理学习笔记',
    description: '整理本周的所有学习笔记，制作思维导图',
    status: 'in_progress',
    priority: 'low',
    progress: 30,
    assignee: '爷爷',
    dueDate: '2024-01-17 12:00',
    createdAt: '2024-01-15 10:00',
    tags: ['整理', '笔记']
  },
  {
    id: '4',
    title: '科学实验报告',
    description: '完成上周科学实验的观察报告',
    status: 'overdue',
    priority: 'high',
    progress: 20,
    assignee: '小明',
    dueDate: '2024-01-14 18:00',
    createdAt: '2024-01-13 14:00',
    tags: ['科学', '实验']
  }
])

// 任务统计
const taskStats = computed(() => {
  const total = tasks.value.length
  const completed = tasks.value.filter(t => t.status === 'completed').length
  const inProgress = tasks.value.filter(t => t.status === 'in_progress').length
  const overdue = tasks.value.filter(t => t.status === 'overdue').length
  
  return [
    {
      key: 'total',
      label: '总任务',
      count: total,
      color: 'text-blue-600',
      progressColor: 'bg-blue-500',
      percentage: 100
    },
    {
      key: 'in_progress',
      label: '进行中',
      count: inProgress,
      color: 'text-orange-600',
      progressColor: 'bg-orange-500',
      percentage: total > 0 ? (inProgress / total) * 100 : 0
    },
    {
      key: 'completed',
      label: '已完成',
      count: completed,
      color: 'text-green-600',
      progressColor: 'bg-green-500',
      percentage: total > 0 ? (completed / total) * 100 : 0
    },
    {
      key: 'overdue',
      label: '已逾期',
      count: overdue,
      color: 'text-red-600',
      progressColor: 'bg-red-500',
      percentage: total > 0 ? (overdue / total) * 100 : 0
    }
  ]
})

// 总体进度
const overallProgress = computed(() => {
  if (tasks.value.length === 0) return 0
  const totalProgress = tasks.value.reduce((sum, task) => sum + task.progress, 0)
  return totalProgress / tasks.value.length
})

// 过滤后的任务
const filteredTasks = computed(() => {
  let filtered = tasks.value
  
  // 按状态过滤
  if (currentFilter.value !== 'all') {
    filtered = filtered.filter(task => task.status === currentFilter.value)
  }
  
  // 排序
  filtered.sort((a, b) => {
    switch (sortBy.value) {
      case 'dueDate':
        return new Date(a.dueDate).getTime() - new Date(b.dueDate).getTime()
      case 'priority':
        const priorityOrder = { high: 3, medium: 2, low: 1 }
        return priorityOrder[b.priority] - priorityOrder[a.priority]
      case 'createdAt':
        return new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime()
      default:
        return 0
    }
  })
  
  return filtered
})

// 获取进度颜色
const getProgressColor = () => {
  if (overallProgress.value >= 80) return '#10B981'
  if (overallProgress.value >= 60) return '#F59E0B'
  if (overallProgress.value >= 40) return '#EF4444'
  return '#6B7280'
}

// 获取任务状态图标
const getTaskStatusIcon = (status: string) => {
  switch (status) {
    case 'completed': return CheckCircle
    case 'in_progress': return Clock
    case 'overdue': return AlertTriangle
    default: return Target
  }
}

// 获取任务状态颜色
const getTaskStatusColor = (status: string) => {
  switch (status) {
    case 'completed': return 'bg-green-500'
    case 'in_progress': return 'bg-blue-500'
    case 'overdue': return 'bg-red-500'
    default: return 'bg-gray-500'
  }
}

// 获取优先级类型
const getPriorityType = (priority: string) => {
  switch (priority) {
    case 'high': return 'danger'
    case 'medium': return 'warning'
    case 'low': return 'info'
    default: return ''
  }
}

// 获取优先级文本
const getPriorityText = (priority: string) => {
  switch (priority) {
    case 'high': return '高'
    case 'medium': return '中'
    case 'low': return '低'
    default: return ''
  }
}

// 获取进度条颜色
const getProgressBarColor = (progress: number) => {
  if (progress >= 80) return 'bg-green-500'
  if (progress >= 60) return 'bg-blue-500'
  if (progress >= 40) return 'bg-yellow-500'
  return 'bg-red-500'
}

// 格式化日期
const formatDate = (dateStr: string) => {
  const date = new Date(dateStr)
  const now = new Date()
  const diffTime = date.getTime() - now.getTime()
  const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24))
  
  if (diffDays === 0) return '今天'
  if (diffDays === 1) return '明天'
  if (diffDays === -1) return '昨天'
  if (diffDays > 0) return `${diffDays}天后`
  return `${Math.abs(diffDays)}天前`
}

// 获取空状态消息
const getEmptyMessage = () => {
  switch (currentFilter.value) {
    case 'completed': return '暂无已完成的任务'
    case 'in_progress': return '暂无进行中的任务'
    case 'overdue': return '暂无逾期的任务'
    default: return '暂无任务'
  }
}

// 筛选任务
const filterTasks = (status: string) => {
  currentFilter.value = status
}

// 创建任务
const createTask = () => {
  if (!newTask.value.title.trim()) {
    ElMessage.warning('请输入任务标题')
    return
  }
  
  const task = {
    id: Date.now().toString(),
    title: newTask.value.title,
    description: newTask.value.description,
    status: 'in_progress',
    priority: newTask.value.priority,
    progress: 0,
    assignee: newTask.value.assignee,
    dueDate: newTask.value.dueDate ? newTask.value.dueDate.toISOString() : new Date().toISOString(),
    createdAt: new Date().toISOString(),
    tags: newTaskTags.value ? newTaskTags.value.split(',').map(tag => tag.trim()) : []
  }
  
  tasks.value.unshift(task)
  showTaskCreator.value = false
  
  // 重置表单
  newTask.value = {
    title: '',
    description: '',
    assignee: '',
    priority: 'medium',
    dueDate: null,
  }
  newTaskTags.value = ''
  
  ElMessage.success('任务创建成功')
}

// 更新任务进度
const updateTaskProgress = (taskId: string) => {
  const task = tasks.value.find(t => t.id === taskId)
  if (task) {
    currentEditTask.value = task
    editProgress.value = task.progress
    progressNote.value = ''
    showProgressUpdater.value = true
  }
}

// 保存进度
const saveProgress = () => {
  if (currentEditTask.value) {
    const task = tasks.value.find(t => t.id === currentEditTask.value.id)
    if (task) {
      task.progress = editProgress.value
      if (editProgress.value === 100) {
        task.status = 'completed'
      }
    }
    
    showProgressUpdater.value = false
    ElMessage.success('进度更新成功')
  }
}

// 完成任务
const completeTask = (taskId: string) => {
  const task = tasks.value.find(t => t.id === taskId)
  if (task) {
    task.status = 'completed'
    task.progress = 100
    ElMessage.success('任务已完成')
  }
}

// 编辑任务
const editTask = (taskId: string) => {
  ElMessage.info('编辑功能开发中...')
}

// 复制任务
const duplicateTask = (taskId: string) => {
  const task = tasks.value.find(t => t.id === taskId)
  if (task) {
    const newTask = {
      ...task,
      id: Date.now().toString(),
      title: `${task.title} (副本)`,
      status: 'in_progress',
      progress: 0,
      createdAt: new Date().toISOString()
    }
    tasks.value.unshift(newTask)
    ElMessage.success('任务已复制')
  }
}

// 删除任务
const deleteTask = async (taskId: string) => {
  try {
    await ElMessageBox.confirm(
      '确定要删除这个任务吗？',
      '确认删除',
      {
        confirmButtonText: '删除',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    const index = tasks.value.findIndex(t => t.id === taskId)
    if (index > -1) {
      tasks.value.splice(index, 1)
      ElMessage.success('任务已删除')
    }
  } catch {
    // 用户取消删除
  }
}

// 组件挂载时检查逾期任务
onMounted(() => {
  const now = new Date()
  tasks.value.forEach(task => {
    if (task.status === 'in_progress' && new Date(task.dueDate) < now) {
      task.status = 'overdue'
    }
  })
})
</script>

<style scoped>
.task-manager {
  /* 任务管理器样式 */
}

.task-overview {
  background: linear-gradient(135deg, #ffffff 0%, #f8fafc 100%);
}

/* 进度条动画 */
.transition-all {
  transition: all 0.3s ease;
}

/* 任务卡片悬停效果 */
.task-list .hover\:bg-gray-50:hover {
  background-color: #f9fafb;
}

/* 响应式调整 */
@media (max-width: 768px) {
  .task-overview {
    margin: 0 -1rem;
    border-radius: 0;
  }
  
  .task-list {
    margin: 0 -1rem;
    border-radius: 0;
  }
}
</style>