<template>
  <div v-if="userStore.userRole === 'parent'" class="parent-dashboard">
    <!-- 快捷操作工具栏 -->
    <div class="quick-actions-toolbar bg-white shadow-sm border-b p-4 mb-6">
      <div class="max-w-7xl mx-auto">
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-lg font-semibold text-gray-800">管理中心</h2>
          <div class="flex items-center space-x-2">
            <el-badge :value="pendingReviews" :hidden="pendingReviews === 0" type="warning">
              <el-button size="small" @click="showPendingReviews">
                <Clock class="w-4 h-4 mr-1" />
                待批改
              </el-button>
            </el-badge>
            <el-button size="small" type="primary" @click="showBatchActions">
              <Settings class="w-4 h-4 mr-1" />
              批量操作
            </el-button>
          </div>
        </div>
        
        <!-- 快捷操作按钮组 -->
        <div class="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-3">
          <el-button 
            v-for="action in quickActions" 
            :key="action.key"
            :type="action.type"
            size="small"
            class="h-12 flex flex-col items-center justify-center"
            @click="handleQuickAction(action.key)"
          >
            <component :is="action.icon" class="w-5 h-5 mb-1" />
            <span class="text-xs">{{ action.label }}</span>
          </el-button>
        </div>
      </div>
    </div>
    
    <!-- 数据统计面板 -->
    <div class="statistics-panel bg-white rounded-lg shadow-sm border p-6 mb-6">
      <h3 class="text-lg font-semibold text-gray-800 mb-4">数据概览</h3>
      <div class="grid grid-cols-2 md:grid-cols-4 gap-6">
        <div 
          v-for="stat in statistics" 
          :key="stat.key"
          class="text-center p-4 bg-gray-50 rounded-lg hover:bg-gray-100 transition-colors cursor-pointer"
          @click="drillDown(stat.key)"
        >
          <div :class="`text-2xl font-bold ${stat.color} mb-1`">{{ stat.value }}</div>
          <div class="text-sm text-gray-600">{{ stat.label }}</div>
          <div v-if="stat.trend" :class="`text-xs ${stat.trend > 0 ? 'text-green-600' : 'text-red-600'} mt-1`">
            {{ stat.trend > 0 ? '↗' : '↘' }} {{ Math.abs(stat.trend) }}%
          </div>
        </div>
      </div>
    </div>
    
    <!-- 批量操作面板 -->
    <el-drawer
      v-model="showBatchPanel"
      title="批量操作"
      direction="rtl"
      size="400px"
    >
      <div class="space-y-4">
        <!-- 批量批改 -->
        <div class="border rounded-lg p-4">
          <h4 class="font-medium text-gray-800 mb-3">批量批改作业</h4>
          <div class="space-y-3">
            <el-select v-model="batchReviewSubject" placeholder="选择科目" class="w-full">
              <el-option label="全部科目" value="all" />
              <el-option label="数学" value="math" />
              <el-option label="语文" value="chinese" />
              <el-option label="英语" value="english" />
              <el-option label="科学" value="science" />
            </el-select>
            <el-input 
              v-model="batchComment" 
              type="textarea" 
              placeholder="统一评语（可选）"
              :rows="3"
            />
            <el-button type="primary" class="w-full" @click="executeBatchReview">
              <CheckCircle class="w-4 h-4 mr-1" />
              批量批改 ({{ selectedHomeworkCount }} 项)
            </el-button>
          </div>
        </div>
        
        <!-- 批量通知 -->
        <div class="border rounded-lg p-4">
          <h4 class="font-medium text-gray-800 mb-3">批量发送通知</h4>
          <div class="space-y-3">
            <el-select v-model="notificationTarget" placeholder="通知对象" class="w-full">
              <el-option label="所有家庭成员" value="all" />
              <el-option label="祖父母" value="grandparent" />
              <el-option label="儿童" value="child" />
            </el-select>
            <el-input 
              v-model="notificationMessage" 
              type="textarea" 
              placeholder="通知内容"
              :rows="3"
            />
            <el-button type="success" class="w-full" @click="sendBatchNotification">
              <Send class="w-4 h-4 mr-1" />
              发送通知
            </el-button>
          </div>
        </div>
        
        <!-- 数据导出 -->
        <div class="border rounded-lg p-4">
          <h4 class="font-medium text-gray-800 mb-3">数据导出</h4>
          <div class="space-y-3">
            <el-date-picker
              v-model="exportDateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              class="w-full"
            />
            <el-select v-model="exportFormat" placeholder="导出格式" class="w-full">
              <el-option label="Excel (.xlsx)" value="xlsx" />
              <el-option label="PDF 报告" value="pdf" />
              <el-option label="CSV 数据" value="csv" />
            </el-select>
            <el-button type="info" class="w-full" @click="exportData">
              <Download class="w-4 h-4 mr-1" />
              导出数据
            </el-button>
          </div>
        </div>
      </div>
    </el-drawer>
    
    <!-- 待批改作业快速预览 -->
    <el-drawer
      v-model="showPendingPanel"
      title="待批改作业"
      direction="ltr"
      size="500px"
    >
      <div class="space-y-4">
        <div 
          v-for="homework in pendingHomeworkList" 
          :key="homework.id"
          class="border rounded-lg p-4 hover:bg-gray-50 transition-colors"
        >
          <div class="flex items-start justify-between mb-2">
            <div>
              <h4 class="font-medium text-gray-800">{{ homework.title }}</h4>
              <p class="text-sm text-gray-600">{{ homework.subject }} · {{ homework.studentName }}</p>
            </div>
            <el-tag :type="getUrgencyType(homework.dueDate)" size="small">
              {{ getUrgencyText(homework.dueDate) }}
            </el-tag>
          </div>
          
          <div class="flex items-center justify-between">
            <span class="text-xs text-gray-500">提交时间：{{ formatTime(homework.submittedAt) }}</span>
            <div class="space-x-2">
              <el-button size="small" @click="quickReview(homework.id)">
                快速批改
              </el-button>
              <el-button size="small" type="primary" @click="detailedReview(homework.id)">
                详细查看
              </el-button>
            </div>
          </div>
        </div>
        
        <div v-if="pendingHomeworkList.length === 0" class="text-center py-8 text-gray-500">
          <CheckCircle class="w-12 h-12 mx-auto mb-2 text-gray-300" />
          <p>暂无待批改作业</p>
        </div>
      </div>
    </el-drawer>
    
    <!-- 快速批改对话框 -->
    <el-dialog
      v-model="showQuickReviewDialog"
      title="快速批改"
      width="500px"
    >
      <div v-if="currentReviewHomework" class="space-y-4">
        <div>
          <h4 class="font-medium text-gray-800 mb-2">{{ currentReviewHomework.title }}</h4>
          <p class="text-sm text-gray-600">学生：{{ currentReviewHomework.studentName }}</p>
        </div>
        
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">评分</label>
          <el-rate v-model="quickReviewScore" :max="5" show-score />
        </div>
        
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">评语</label>
          <el-input 
            v-model="quickReviewComment" 
            type="textarea" 
            :rows="3" 
            placeholder="请输入评语..."
          />
        </div>
        
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">鼓励话语</label>
          <div class="grid grid-cols-2 gap-2 mb-2">
            <el-button 
              v-for="encouragement in commonEncouragements" 
              :key="encouragement"
              size="small"
              @click="addEncouragement(encouragement)"
            >
              {{ encouragement }}
            </el-button>
          </div>
          <el-input 
            v-model="quickReviewEncouragement" 
            placeholder="或输入自定义鼓励话语..."
          />
        </div>
      </div>
      
      <template #footer>
        <div class="flex justify-end space-x-2">
          <el-button @click="showQuickReviewDialog = false">取消</el-button>
          <el-button type="primary" @click="submitQuickReview">提交批改</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Plus, FileText, Users, BarChart3, Settings, Clock,
  CheckCircle, Send, Download, MessageSquare, Calendar,
  Target, TrendingUp
} from 'lucide-vue-next'
import { useUserStore } from '@/stores/user'
import { useHomeworkStore } from '@/stores/homework'
import { useMessagesStore } from '@/stores/messages'

const router = useRouter()
const userStore = useUserStore()
const homeworkStore = useHomeworkStore()
const messagesStore = useMessagesStore()

// 界面状态
const showBatchPanel = ref(false)
const showPendingPanel = ref(false)
const showQuickReviewDialog = ref(false)

// 批量操作数据
const batchReviewSubject = ref('all')
const batchComment = ref('')
const notificationTarget = ref('all')
const notificationMessage = ref('')
const exportDateRange = ref([])
const exportFormat = ref('xlsx')

// 快速批改数据
const currentReviewHomework = ref(null)
const quickReviewScore = ref(5)
const quickReviewComment = ref('')
const quickReviewEncouragement = ref('')

// 常用鼓励话语
const commonEncouragements = [
  '做得很好！', '继续努力！', '有进步！', '很棒！',
  '加油！', '不错哦！', '很认真！', '棒极了！'
]

// 快捷操作配置
const quickActions = [
  { key: 'create', label: '布置作业', icon: Plus, type: 'primary' },
  { key: 'review', label: '批改作业', icon: CheckCircle, type: 'success' },
  { key: 'analytics', label: '学习分析', icon: BarChart3, type: 'info' },
  { key: 'family', label: '家庭管理', icon: Users, type: 'warning' },
  { key: 'messages', label: '发送消息', icon: MessageSquare, type: '' },
  { key: 'schedule', label: '学习计划', icon: Calendar, type: '' }
]

// 统计数据
const statistics = computed(() => [
  {
    key: 'total_homework',
    label: '总作业数',
    value: homeworkStore.homeworkStats.total,
    color: 'text-blue-600',
    trend: 12
  },
  {
    key: 'completion_rate',
    label: '完成率',
    value: `${Math.round((homeworkStore.homeworkStats.reviewed / homeworkStore.homeworkStats.total) * 100)}%`,
    color: 'text-green-600',
    trend: 5
  },
  {
    key: 'avg_score',
    label: '平均分',
    value: '4.2',
    color: 'text-orange-600',
    trend: -2
  },
  {
    key: 'active_days',
    label: '活跃天数',
    value: '15',
    color: 'text-purple-600',
    trend: 8
  }
])

// 待批改数量
const pendingReviews = computed(() => homeworkStore.homeworkStats.submitted)

// 选中的作业数量（模拟）
const selectedHomeworkCount = computed(() => {
  if (batchReviewSubject.value === 'all') {
    return homeworkStore.homeworkStats.submitted
  }
  return Math.floor(homeworkStore.homeworkStats.submitted / 2)
})

// 待批改作业列表（模拟数据）
const pendingHomeworkList = computed(() => [
  {
    id: '1',
    title: '数学练习题',
    subject: '数学',
    studentName: '小明',
    submittedAt: '2024-01-15 14:30',
    dueDate: '2024-01-16 18:00'
  },
  {
    id: '2',
    title: '语文阅读理解',
    subject: '语文',
    studentName: '小明',
    submittedAt: '2024-01-15 16:20',
    dueDate: '2024-01-17 18:00'
  }
])

// 处理快捷操作
const handleQuickAction = (action: string) => {
  switch (action) {
    case 'create':
      router.push('/homework/create')
      break
    case 'review':
      showPendingReviews()
      break
    case 'analytics':
      showAnalytics()
      break
    case 'family':
      router.push('/family/manage')
      break
    case 'messages':
      router.push('/messages')
      break
    case 'schedule':
      showSchedulePlanner()
      break
  }
}

// 显示批量操作面板
const showBatchActions = () => {
  showBatchPanel.value = true
}

// 显示待批改面板
const showPendingReviews = () => {
  showPendingPanel.value = true
}

// 数据钻取
const drillDown = (statKey: string) => {
  ElMessage.info(`查看${statKey}详细数据`)
  // 这里可以跳转到详细的数据分析页面
}

// 执行批量批改
const executeBatchReview = async () => {
  try {
    await ElMessageBox.confirm(
      `确定要批量批改 ${selectedHomeworkCount.value} 项作业吗？`,
      '确认批量操作',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    // 模拟批量批改操作
    ElMessage.success(`已成功批改 ${selectedHomeworkCount.value} 项作业`)
    showBatchPanel.value = false
    
    // 重置表单
    batchReviewSubject.value = 'all'
    batchComment.value = ''
  } catch {
    // 用户取消操作
  }
}

// 发送批量通知
const sendBatchNotification = () => {
  if (!notificationMessage.value.trim()) {
    ElMessage.warning('请输入通知内容')
    return
  }
  
  ElMessage.success('通知已发送')
  showBatchPanel.value = false
  
  // 重置表单
  notificationTarget.value = 'all'
  notificationMessage.value = ''
}

// 导出数据
const exportData = () => {
  if (!exportDateRange.value || exportDateRange.value.length !== 2) {
    ElMessage.warning('请选择导出日期范围')
    return
  }
  
  ElMessage.success(`正在导出${exportFormat.value.toUpperCase()}格式数据...`)
  showBatchPanel.value = false
  
  // 重置表单
  exportDateRange.value = []
  exportFormat.value = 'xlsx'
}

// 快速批改
const quickReview = (homeworkId: string) => {
  const homework = pendingHomeworkList.value.find(h => h.id === homeworkId)
  if (homework) {
    currentReviewHomework.value = homework
    showQuickReviewDialog.value = true
    
    // 重置表单
    quickReviewScore.value = 5
    quickReviewComment.value = ''
    quickReviewEncouragement.value = ''
  }
}

// 详细查看
const detailedReview = (homeworkId: string) => {
  router.push(`/homework/detail/${homeworkId}`)
}

// 添加鼓励话语
const addEncouragement = (text: string) => {
  if (quickReviewEncouragement.value) {
    quickReviewEncouragement.value += ` ${text}`
  } else {
    quickReviewEncouragement.value = text
  }
}

// 提交快速批改
const submitQuickReview = () => {
  if (!quickReviewComment.value.trim()) {
    ElMessage.warning('请输入评语')
    return
  }
  
  ElMessage.success('批改已提交')
  showQuickReviewDialog.value = false
  
  // 从待批改列表中移除
  const index = pendingHomeworkList.value.findIndex(h => h.id === currentReviewHomework.value?.id)
  if (index > -1) {
    pendingHomeworkList.value.splice(index, 1)
  }
}

// 获取紧急程度类型
const getUrgencyType = (dueDate: string) => {
  const due = new Date(dueDate)
  const now = new Date()
  const diffHours = (due.getTime() - now.getTime()) / (1000 * 60 * 60)
  
  if (diffHours < 2) return 'danger'
  if (diffHours < 24) return 'warning'
  return 'success'
}

// 获取紧急程度文本
const getUrgencyText = (dueDate: string) => {
  const due = new Date(dueDate)
  const now = new Date()
  const diffHours = (due.getTime() - now.getTime()) / (1000 * 60 * 60)
  
  if (diffHours < 0) return '已逾期'
  if (diffHours < 2) return '紧急'
  if (diffHours < 24) return '今日到期'
  return '正常'
}

// 格式化时间
const formatTime = (timeStr: string) => {
  const date = new Date(timeStr)
  return date.toLocaleString('zh-CN', {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  })
}

// 显示学习分析
const showAnalytics = () => {
  ElMessage.info('学习分析功能开发中...')
}

// 显示学习计划
const showSchedulePlanner = () => {
  ElMessage.info('学习计划功能开发中...')
}

// 组件挂载时获取数据
onMounted(() => {
  // 获取最新的作业和消息数据
  homeworkStore.fetchHomeworkList()
  messagesStore.fetchMessages()
})
</script>

<style scoped>
.parent-dashboard {
  /* 父母角色专用样式 */
}

.quick-actions-toolbar {
  position: sticky;
  top: 0;
  z-index: 10;
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
}

.statistics-panel {
  background: linear-gradient(135deg, #ffffff 0%, #f8fafc 100%);
}

/* 响应式调整 */
@media (max-width: 768px) {
  .quick-actions-toolbar {
    position: static;
  }
  
  .statistics-panel {
    margin: 0 -1rem;
    border-radius: 0;
  }
}
</style>