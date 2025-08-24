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
            <h1 class="text-xl font-bold text-gray-800">作业列表</h1>
          </div>
          
          <!-- 新建作业按钮 -->
          <el-button
            v-if="userStore.canCreateHomework"
            type="primary"
            @click="$router.push('/homework/create')"
            class="bg-gradient-to-r from-orange-400 to-orange-500 border-none"
          >
            <Plus class="w-4 h-4 mr-2" />
            布置作业
          </el-button>
        </div>
      </div>
    </header>

    <!-- 主要内容区域 -->
    <main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
      <!-- 儿童角色专用：今日作业标题 -->
      <div v-if="userStore.userRole === 'child'" class="mb-6">
        <div class="text-center">
          <h2 class="text-3xl font-bold text-pink-600 mb-2">📚 今日作业</h2>
          <p class="text-gray-600">今天一共有 {{ todayHomeworkCount }} 项作业</p>
        </div>
      </div>
      
      <!-- 筛选和搜索栏（仅父母角色显示） -->
      <div v-if="userStore.userRole === 'parent'" class="bg-white rounded-xl shadow-sm border p-6 mb-6">
        <div class="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
          <!-- 状态筛选 -->
          <div class="flex items-center space-x-4">
            <span class="text-sm font-medium text-gray-700">状态筛选：</span>
            <el-radio-group v-model="statusFilter" @change="handleFilterChange">
              <el-radio-button label="all">全部</el-radio-button>
              <el-radio-button label="pending">待完成</el-radio-button>
              <el-radio-button label="submitted">已提交</el-radio-button>
              <el-radio-button label="reviewed">已批阅</el-radio-button>
            </el-radio-group>
          </div>
          
          <!-- 科目筛选 -->
          <div class="flex items-center space-x-4">
            <span class="text-sm font-medium text-gray-700">科目筛选：</span>
            <el-select v-model="subjectFilter" placeholder="选择科目" clearable @change="handleFilterChange">
              <el-option label="全部" value="" />
              <el-option label="数学" value="math" />
              <el-option label="语文" value="chinese" />
              <el-option label="英语" value="english" />
              <el-option label="科学" value="science" />
              <el-option label="其他" value="other" />
            </el-select>
          </div>
          
          <!-- 搜索框 -->
          <div class="flex-1 max-w-md">
            <el-input
              v-model="searchQuery"
              placeholder="搜索作业标题或描述"
              prefix-icon="Search"
              clearable
              @input="handleSearch"
            />
          </div>
        </div>
      </div>
      
      <!-- 儿童和祖父母角色的简化标题 -->
      <div v-else class="mb-6">
        <h2 
          :class="[
            'font-bold',
            userStore.userRole === 'grandparent' ? 'text-3xl text-gray-800' : 'text-2xl text-pink-600'
          ]"
        >
          {{ userStore.userRole === 'child' ? '今日作业' : '今日协助作业' }}
        </h2>
        <p 
          :class="[
            'mt-2',
            userStore.userRole === 'grandparent' ? 'text-lg text-gray-600' : 'text-gray-600'
          ]"
        >
          {{ userStore.userRole === 'child' ? '完成今天的学习任务吧！' : '帮助孩子完成今天的作业' }}
        </p>
      </div>

      <!-- 作业统计概览 -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
        <div
          v-for="stat in homeworkStats"
          :key="stat.key"
          class="bg-white rounded-lg shadow-sm border p-4 text-center"
        >
          <div :class="`text-2xl font-bold ${stat.color} mb-1`">{{ stat.count }}</div>
          <div class="text-sm text-gray-600">{{ stat.label }}</div>
        </div>
      </div>

      <!-- 作业列表 -->
      <div class="bg-white rounded-xl shadow-sm border">
        <!-- 列表头部 -->
        <div class="p-6 border-b">
          <div class="flex items-center justify-between">
            <h3 class="text-lg font-semibold text-gray-800">
              作业列表 ({{ filteredHomework.length }})
            </h3>
            <div class="flex items-center space-x-2">
              <el-button
                :type="viewMode === 'list' ? 'primary' : 'default'"
                size="small"
                @click="viewMode = 'list'"
              >
                <List class="w-4 h-4" />
              </el-button>
              <el-button
                :type="viewMode === 'timeline' ? 'primary' : 'default'"
                size="small"
                @click="viewMode = 'timeline'"
              >
                <Calendar class="w-4 h-4" />
              </el-button>
            </div>
          </div>
        </div>

        <!-- 儿童角色专用列表视图 -->
        <div v-if="viewMode === 'list' && userStore.userRole === 'child'" class="space-y-4 p-6">
          <div
            v-for="homework in filteredHomework"
            :key="homework.id"
            class="bg-gradient-to-r from-pink-50 to-purple-50 rounded-xl border-2 border-pink-200 hover:border-pink-300 cursor-pointer transition-all hover:scale-105 p-6"
            @click="$router.push(`/homework/detail/${homework.id}`)"
          >
            <div class="flex items-center justify-between mb-4">
              <div class="flex items-center space-x-4">
                <div class="w-16 h-16 rounded-xl bg-gradient-to-r from-pink-400 to-purple-500 flex items-center justify-center">
                  <component :is="getSubjectIcon(homework.subject)" class="w-8 h-8 text-white" />
                </div>
                <div>
                  <h4 class="text-xl font-bold text-gray-800 mb-1">{{ homework.title }}</h4>
                  <p class="text-gray-600">{{ homework.description.slice(0, 50) }}...</p>
                </div>
              </div>
              <el-tag :type="getStatusType(homework.status)" size="large" class="text-lg px-4 py-2">
                {{ getStatusText(homework.status) }}
              </el-tag>
            </div>
            
            <!-- 批阅结果突出显示 -->
            <div v-if="homework.review" class="bg-green-50 rounded-lg border border-green-200 p-4">
              <div class="flex items-center mb-3">
                <div class="w-8 h-8 bg-green-500 rounded-full flex items-center justify-center mr-3">
                  <span class="text-white font-bold text-lg">✓</span>
                </div>
                <div>
                  <h5 class="font-bold text-green-700 text-lg">老师已批阅</h5>
                  <span v-if="homework.review.score" class="inline-block mt-1 px-3 py-1 bg-green-600 text-white rounded-full text-sm font-bold">
                    得分：{{ homework.review.score }}分
                  </span>
                </div>
              </div>
              <div v-if="homework.review.comment" class="mb-3">
                <p class="text-gray-700 text-lg">💬 {{ homework.review.comment }}</p>
              </div>
              <div v-if="homework.review.encouragement">
                <p class="text-green-600 font-medium text-lg">🌟 {{ homework.review.encouragement }}</p>
              </div>
            </div>
            
            <!-- 待完成提示 -->
            <div v-else-if="homework.status === 'pending'" class="bg-orange-50 rounded-lg border border-orange-200 p-4">
              <div class="flex items-center">
                <Clock class="w-6 h-6 text-orange-600 mr-3" />
                <span class="font-medium text-orange-700 text-lg">还没有完成哦，快来做作业吧！</span>
              </div>
            </div>
            
            <!-- 等待批阅提示 -->
            <div v-else-if="homework.status === 'submitted'" class="bg-blue-50 rounded-lg border border-blue-200 p-4">
              <div class="flex items-center">
                <FileText class="w-6 h-6 text-blue-600 mr-3" />
                <span class="font-medium text-blue-700 text-lg">已提交，等待老师批阅</span>
              </div>
            </div>
          </div>
        </div>
        
        <!-- 非儿童角色列表视图 -->
        <div v-else-if="viewMode === 'list'" class="divide-y">
          <div
            v-for="homework in filteredHomework"
            :key="homework.id"
            class="p-6 hover:bg-gray-50 cursor-pointer transition-colors"
            @click="$router.push(`/homework/detail/${homework.id}`)"
          >
            <div class="flex items-start justify-between">
              <div class="flex items-start space-x-4 flex-1">
                <!-- 科目图标 -->
                <div :class="`w-12 h-12 rounded-lg flex items-center justify-center ${getSubjectColor(homework.subject).bg}`">
                  <component :is="getSubjectIcon(homework.subject)" :class="`w-6 h-6 ${getSubjectColor(homework.subject).text}`" />
                </div>
                
                <!-- 作业信息 -->
                <div class="flex-1 min-w-0">
                  <div class="flex items-center space-x-3 mb-2">
                    <h4 class="text-lg font-semibold text-gray-800 truncate">{{ homework.title }}</h4>
                    <el-tag :type="getStatusType(homework.status)" size="small">
                      {{ getStatusText(homework.status) }}
                    </el-tag>
                    <el-tag size="small" :color="getSubjectColor(homework.subject).bg">
                      {{ getSubjectText(homework.subject) }}
                    </el-tag>
                  </div>
                  
                  <p class="text-gray-600 mb-3 line-clamp-2">{{ homework.description }}</p>
                  
                  <div class="flex items-center space-x-6 text-sm text-gray-500">
                    <div class="flex items-center space-x-1">
                      <Calendar class="w-4 h-4" />
                      <span>截止：{{ formatDate(homework.dueDate) }}</span>
                    </div>
                    <div class="flex items-center space-x-1">
                      <Clock class="w-4 h-4" />
                      <span>创建：{{ formatDate(homework.createdAt) }}</span>
                    </div>
                    <div v-if="homework.submissions?.length" class="flex items-center space-x-1">
                      <FileText class="w-4 h-4" />
                      <span>{{ homework.submissions.length }} 份提交</span>
                    </div>
                  </div>
                </div>
              </div>
              
              <!-- 操作按钮 -->
              <div class="flex items-center space-x-2 ml-4">
                <el-button
                  v-if="homework.status === 'pending' && (userStore.userRole === 'grandparent' || userStore.userRole === 'child')"
                  type="primary"
                  size="small"
                  @click.stop="$router.push(`/homework/detail/${homework.id}`)"
                >
                  开始作业
                </el-button>
                <el-button
                  v-if="homework.status === 'submitted' && userStore.userRole === 'parent'"
                  type="warning"
                  size="small"
                  @click.stop="$router.push(`/homework/detail/${homework.id}`)"
                >
                  批改作业
                </el-button>
                <el-button
                  v-if="homework.status === 'reviewed'"
                  type="success"
                  size="small"
                  @click.stop="$router.push(`/homework/detail/${homework.id}`)"
                >
                  查看详情
                </el-button>
                <el-button
                  circle
                  size="small"
                  @click.stop="$router.push(`/homework/detail/${homework.id}`)"
                >
                  <ChevronRight class="w-4 h-4" />
                </el-button>
              </div>
            </div>
          </div>
          
          <!-- 空状态 -->
          <div v-if="filteredHomework.length === 0" class="text-center py-12">
            <FileText class="w-16 h-16 mx-auto mb-4 text-gray-300" />
            <h3 class="text-lg font-medium text-gray-600 mb-2">暂无作业</h3>
            <p class="text-gray-500 mb-4">{{ getEmptyStateText() }}</p>
            <el-button
              v-if="userStore.canCreateHomework"
              type="primary"
              @click="$router.push('/homework/create')"
            >
              <Plus class="w-4 h-4 mr-2" />
              布置第一个作业
            </el-button>
          </div>
        </div>

        <!-- 时间轴视图 -->
        <div v-if="viewMode === 'timeline'" class="p-6">
          <div class="space-y-8">
            <div
              v-for="(group, date) in groupedHomework"
              :key="date"
              class="relative"
            >
              <!-- 日期标题 -->
              <div class="flex items-center mb-4">
                <div class="bg-orange-100 text-orange-700 px-3 py-1 rounded-full text-sm font-medium">
                  {{ formatDateGroup(date) }}
                </div>
                <div class="flex-1 h-px bg-gray-200 ml-4"></div>
              </div>
              
              <!-- 该日期的作业 -->
              <div class="space-y-4 ml-4">
                <div
                  v-for="homework in group"
                  :key="homework.id"
                  class="relative pl-8 pb-4"
                >
                  <!-- 时间轴点 -->
                  <div class="absolute left-0 top-2 w-3 h-3 rounded-full border-2 border-white shadow-md"
                       :class="getTimelineColor(homework.status)"></div>
                  
                  <!-- 作业卡片 -->
                  <div class="bg-gray-50 rounded-lg p-4 hover:bg-gray-100 cursor-pointer transition-colors"
                       @click="$router.push(`/homework/detail/${homework.id}`)">
                    <div class="flex items-start justify-between">
                      <div class="flex items-start space-x-3 flex-1">
                        <div :class="`w-10 h-10 rounded-lg flex items-center justify-center ${getSubjectColor(homework.subject).bg}`">
                          <component :is="getSubjectIcon(homework.subject)" :class="`w-5 h-5 ${getSubjectColor(homework.subject).text}`" />
                        </div>
                        <div class="flex-1">
                          <div class="flex items-center space-x-2 mb-1">
                            <h5 class="font-semibold text-gray-800">{{ homework.title }}</h5>
                            <el-tag :type="getStatusType(homework.status)" size="small">
                              {{ getStatusText(homework.status) }}
                            </el-tag>
                          </div>
                          <p class="text-sm text-gray-600 mb-2">{{ homework.description }}</p>
                          <div class="text-xs text-gray-500">
                            截止时间：{{ formatDateTime(homework.dueDate) }}
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
          
          <!-- 时间轴空状态 -->
          <div v-if="Object.keys(groupedHomework).length === 0" class="text-center py-12">
            <Calendar class="w-16 h-16 mx-auto mb-4 text-gray-300" />
            <h3 class="text-lg font-medium text-gray-600 mb-2">暂无作业安排</h3>
            <p class="text-gray-500">{{ getEmptyStateText() }}</p>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowLeft, Plus, Search, List, Calendar, Clock, FileText,
  ChevronRight, Calculator, BookA, Globe, Microscope, Folder
} from 'lucide-vue-next'
import { useUserStore } from '@/stores/user'
import { useHomeworkStore, type HomeworkStatus, type Subject } from '@/stores/homework'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const homeworkStore = useHomeworkStore()

// 筛选和搜索状态
const searchQuery = ref('')
const searchKeyword = ref('')
const statusFilter = ref('all')
const selectedStatus = ref('')
const subjectFilter = ref('')
const selectedSubject = ref('')
const activeQuickFilter = ref('')
const viewMode = ref<'list' | 'timeline'>('list')

// 快速筛选选项
const quickFilters = computed(() => [
  { key: 'all', label: '全部', count: homeworkStore.homeworkList.length },
  { key: 'pending', label: '待完成', count: homeworkStore.pendingHomework.length },
  { key: 'submitted', label: '已提交', count: homeworkStore.submittedHomework.length },
  { key: 'reviewed', label: '已批阅', count: homeworkStore.reviewedHomework.length },
  { key: 'overdue', label: '已逾期', count: getOverdueCount() }
])

// 作业统计
const homeworkStats = computed(() => [
  { key: 'total', label: '总作业', count: homeworkStore.homeworkStats.total, color: 'text-blue-600' },
  { key: 'pending', label: '待完成', count: homeworkStore.homeworkStats.pending, color: 'text-orange-600' },
  { key: 'submitted', label: '已提交', count: homeworkStore.homeworkStats.submitted, color: 'text-blue-600' },
  { key: 'reviewed', label: '已批阅', count: homeworkStore.homeworkStats.reviewed, color: 'text-green-600' }
])

// 儿童角色当天作业数量
const todayHomeworkCount = computed(() => {
  if (userStore.userRole === 'child') {
    return homeworkStore.todayHomework.length
  }
  return 0
})

// 筛选后的作业列表
const filteredHomework = computed(() => {
  let result = [...homeworkStore.homeworkList]
  
  // 儿童和祖父母角色只显示当天作业
  if (userStore.userRole === 'child' || userStore.userRole === 'grandparent') {
    result = [...homeworkStore.todayHomework]
  } else {
    // 搜索筛选
    if (searchKeyword.value) {
      const keyword = searchKeyword.value.toLowerCase()
      result = result.filter(hw => 
        hw.title.toLowerCase().includes(keyword) || 
        hw.description.toLowerCase().includes(keyword)
      )
    }
    
    // 状态筛选
    if (selectedStatus.value) {
      result = result.filter(hw => hw.status === selectedStatus.value)
    }
    
    // 科目筛选
    if (selectedSubject.value) {
      result = result.filter(hw => hw.subject === selectedSubject.value)
    }
    
    // 快速筛选
    if (activeQuickFilter.value) {
      switch (activeQuickFilter.value) {
        case 'pending':
          result = result.filter(hw => hw.status === 'pending')
          break
        case 'submitted':
          result = result.filter(hw => hw.status === 'submitted')
          break
        case 'reviewed':
          result = result.filter(hw => hw.status === 'reviewed')
          break
        case 'overdue':
          result = result.filter(hw => isOverdue(hw.dueDate) && hw.status === 'pending')
          break
      }
    }
  }
  
  // 按创建时间倒序排列
  return result.sort((a, b) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime())
})

// 按日期分组的作业（用于时间轴视图）
const groupedHomework = computed(() => {
  const groups: Record<string, any[]> = {}
  
  filteredHomework.value.forEach(homework => {
    const date = homework.dueDate
    if (!groups[date]) {
      groups[date] = []
    }
    groups[date].push(homework)
  })
  
  // 按日期排序
  const sortedGroups: Record<string, any[]> = {}
  Object.keys(groups)
    .sort((a, b) => new Date(a).getTime() - new Date(b).getTime())
    .forEach(date => {
      sortedGroups[date] = groups[date].sort((a, b) => 
        new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime()
      )
    })
  
  return sortedGroups
})

// 获取逾期作业数量
function getOverdueCount() {
  return homeworkStore.homeworkList.filter(hw => 
    isOverdue(hw.dueDate) && hw.status === 'pending'
  ).length
}

// 判断是否逾期
function isOverdue(dueDate: string) {
  return new Date(dueDate) < new Date()
}

// 处理搜索
function handleSearch() {
  // 搜索时清除其他筛选
  if (searchQuery.value) {
    activeQuickFilter.value = ''
  }
}

// 处理筛选变化
function handleFilterChange() {
  activeQuickFilter.value = ''
}

// 处理快速筛选
function handleQuickFilter(key: string) {
  if (activeQuickFilter.value === key) {
    activeQuickFilter.value = ''
  } else {
    activeQuickFilter.value = key
    selectedStatus.value = ''
    selectedSubject.value = ''
    searchKeyword.value = ''
  }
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

// 获取状态类型
function getStatusType(status: HomeworkStatus) {
  const types = {
    pending: 'warning',
    submitted: 'info',
    reviewed: 'success'
  }
  return types[status] as any
}

// 获取状态文本
function getStatusText(status: HomeworkStatus) {
  const texts = {
    pending: '待完成',
    submitted: '已提交',
    reviewed: '已批阅'
  }
  return texts[status]
}

// 获取时间轴颜色
function getTimelineColor(status: HomeworkStatus) {
  const colors = {
    pending: 'bg-orange-400',
    submitted: 'bg-blue-400',
    reviewed: 'bg-green-400'
  }
  return colors[status]
}

// 获取空状态文本
function getEmptyStateText() {
  if (searchKeyword.value || selectedStatus.value || selectedSubject.value || activeQuickFilter.value) {
    return '没有找到符合条件的作业，请尝试调整筛选条件'
  }
  
  switch (userStore.userRole) {
    case 'parent':
      return '还没有布置任何作业，点击上方按钮开始布置第一个作业'
    case 'grandparent':
    case 'child':
      return '还没有收到任何作业，请等待家长布置作业'
    default:
      return '暂无作业数据'
  }
}

// 格式化日期
function formatDate(dateStr: string) {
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

// 格式化日期时间
function formatDateTime(dateStr: string) {
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN', {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  })
}

// 格式化日期分组
function formatDateGroup(dateStr: string) {
  const date = new Date(dateStr)
  const today = new Date()
  const diffTime = date.getTime() - today.getTime()
  const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24))
  
  if (diffDays === 0) return '今天'
  if (diffDays === 1) return '明天'
  if (diffDays === -1) return '昨天'
  
  return date.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: 'long',
    day: 'numeric'
  })
}

// 监听路由参数变化
watch(() => route.query, (newQuery) => {
  if (newQuery.status) {
    selectedStatus.value = newQuery.status as HomeworkStatus
  }
  if (newQuery.subject) {
    selectedSubject.value = newQuery.subject as Subject
  }
}, { immediate: true })

// 组件挂载时获取数据
onMounted(async () => {
  await homeworkStore.fetchHomeworkList()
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

.el-select {
  --el-select-border-radius: 8px;
}

/* 时间轴线条 */
.timeline-line {
  position: absolute;
  left: 6px;
  top: 20px;
  bottom: -20px;
  width: 2px;
  background: linear-gradient(to bottom, #e5e7eb, transparent);
}
</style>