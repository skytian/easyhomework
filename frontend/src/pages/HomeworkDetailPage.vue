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
            <h1 class="text-xl font-bold text-gray-800">作业详情</h1>
          </div>
        </div>
      </div>
    </header>

    <!-- 主要内容区域 -->
    <main class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
      <div v-if="homework" class="space-y-6">
        <!-- 作业基本信息 -->
        <div class="bg-white rounded-xl shadow-sm border p-6">
          <div class="flex items-start justify-between mb-4">
            <div class="flex items-start space-x-4">
              <div :class="`w-16 h-16 rounded-xl flex items-center justify-center ${getSubjectColor(homework.subject).bg}`">
                <component :is="getSubjectIcon(homework.subject)" :class="`w-8 h-8 ${getSubjectColor(homework.subject).text}`" />
              </div>
              <div>
                <h2 class="text-2xl font-bold text-gray-800 mb-2">{{ homework.title }}</h2>
                <div class="flex items-center space-x-3">
                  <el-tag :type="getStatusType(homework.status)" size="large">
                    {{ getStatusText(homework.status) }}
                  </el-tag>
                  <el-tag size="large" :color="getSubjectColor(homework.subject).bg">
                    {{ getSubjectText(homework.subject) }}
                  </el-tag>
                </div>
              </div>
            </div>
          </div>
          
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
            <div class="flex items-center space-x-2 text-gray-600">
              <Calendar class="w-5 h-5" />
              <span>截止时间：{{ formatDateTime(homework.dueDate) }}</span>
            </div>
            <div class="flex items-center space-x-2 text-gray-600">
              <Clock class="w-5 h-5" />
              <span>创建时间：{{ formatDateTime(homework.createdAt) }}</span>
            </div>

          </div>
          
          <div class="prose max-w-none">
            <h3 class="text-lg font-semibold text-gray-800 mb-3">作业要求</h3>
            <p class="text-gray-700 leading-relaxed">{{ homework.description }}</p>
          </div>
        </div>

        <!-- 提交区域 -->
        <div v-if="canSubmit" class="bg-white rounded-xl shadow-sm border p-6">
          <h3 class="text-lg font-semibold text-gray-800 mb-4">提交作业</h3>
          
          <!-- 提交表单 -->
          <el-form :model="submissionForm" label-position="top">
            <el-form-item label="附件上传" required>
              <el-upload
                class="w-full"
                drag
                multiple
                :auto-upload="false"
                :on-change="handleFileChange"
                :file-list="fileList"
              >
                <div class="text-center py-8">
                  <Upload class="w-12 h-12 mx-auto mb-4 text-gray-400" />
                  <div class="text-lg text-gray-600 mb-2">点击或拖拽文件到此处上传</div>
                  <div class="text-sm text-gray-500">支持图片、音频、视频等多种格式</div>
                </div>
              </el-upload>
            </el-form-item>
            
            <el-form-item label="完成状态">
              <el-radio-group v-model="submissionForm.remark" class="w-full">
                <div class="space-y-3">
                  <el-radio value="已完全完成" class="w-full">
                    <span class="text-green-600 font-medium">已完全完成</span>
                  </el-radio>
                  <el-radio value="基本完成" class="w-full">
                    <span class="text-blue-600 font-medium">基本完成</span>
                  </el-radio>
                  <el-radio value="部分完成" class="w-full">
                    <span class="text-yellow-600 font-medium">部分完成</span>
                  </el-radio>
                  <el-radio value="需要帮助" class="w-full">
                    <span class="text-orange-600 font-medium">需要帮助</span>
                  </el-radio>
                  <el-radio value="遇到困难" class="w-full">
                    <span class="text-red-600 font-medium">遇到困难</span>
                  </el-radio>
                </div>
              </el-radio-group>
            </el-form-item>
            
            <el-button
              type="primary"
              size="large"
              :loading="submitting"
              @click="handleSubmit"
              class="w-full bg-gradient-to-r from-orange-400 to-orange-500 border-none"
            >
              {{ submitting ? '提交中...' : '提交作业' }}
            </el-button>
          </el-form>
        </div>

        <!-- 提交记录 -->
        <div v-if="homework.submissions?.length" class="bg-white rounded-xl shadow-sm border p-6">
          <h3 class="text-lg font-semibold text-gray-800 mb-4">提交记录</h3>
          
          <div class="space-y-4">
            <div
              v-for="submission in homework.submissions"
              :key="submission.id"
              class="border rounded-lg p-4"
            >
              <div class="flex items-start justify-between mb-3">
                <div class="flex items-center space-x-3">
                  <div class="w-10 h-10 bg-blue-100 rounded-full flex items-center justify-center">
                    <User class="w-5 h-5 text-blue-600" />
                  </div>
                  <div>
                    <div class="font-medium text-gray-800">{{ submission.userName }}</div>
                    <div class="text-sm text-gray-500">{{ formatDateTime(submission.submittedAt) }}</div>
                  </div>
                </div>
                <el-tag type="info" size="small">
                  已提交
                </el-tag>
              </div>
              
              <div v-if="submission.remark" class="mb-3">
                <p class="text-gray-700">完成状态：{{ submission.remark }}</p>
              </div>
              
              <div v-if="submission.files?.length" class="space-y-2">
                <div
                  v-for="file in submission.files"
                  :key="file.id"
                  class="flex items-center space-x-3 p-3 bg-gray-50 rounded-lg"
                >
                  <component :is="getFileIcon(file.type)" class="w-6 h-6 text-gray-600" />
                  <div class="flex-1">
                    <div class="font-medium text-gray-800">{{ file.name }}</div>
                    <div class="text-sm text-gray-500">{{ formatFileSize(file.size) }}</div>
                  </div>
                  <el-button size="small" @click="previewFile(file)">
                    预览
                  </el-button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 批改区域 -->
        <div v-if="canReview" class="bg-white rounded-xl shadow-sm border p-6">
          <h3 class="text-lg font-semibold text-gray-800 mb-4">批改作业</h3>
          
          <el-form :model="reviewForm" label-position="top">
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <el-form-item label="评分">
                <el-rate
                  v-model="reviewForm.score"
                  :max="5"
                  show-score
                  score-template="{value} 分"
                  size="large"
                />
              </el-form-item>
            </div>
            
            <el-form-item label="评语">
              <el-input
                v-model="reviewForm.comment"
                type="textarea"
                :rows="3"
                placeholder="请输入评语"
              />
            </el-form-item>
            
            <el-form-item label="鼓励话语">
              <el-input
                v-model="reviewForm.encouragement"
                placeholder="给孩子一些鼓励吧"
              />
            </el-form-item>
            
            <el-button
              type="primary"
              size="large"
              :loading="reviewing"
              @click="handleReview"
              class="w-full bg-gradient-to-r from-green-400 to-green-500 border-none"
            >
              {{ reviewing ? '批改中...' : '完成批改' }}
            </el-button>
          </el-form>
        </div>

        <!-- 批改结果 -->
        <div v-if="homework.review" class="bg-white rounded-xl shadow-sm border p-6">
          <h3 class="text-lg font-semibold text-gray-800 mb-4">批改结果</h3>
          
          <div class="bg-green-50 border border-green-200 rounded-lg p-4">
            <div class="flex items-start space-x-4">
              <div class="w-12 h-12 bg-green-100 rounded-full flex items-center justify-center">
                <CheckCircle class="w-6 h-6 text-green-600" />
              </div>
              <div class="flex-1">
                <div class="flex items-center space-x-3 mb-2">
                  <span class="font-medium text-gray-800">老师</span>
                  <span class="text-sm text-gray-500">{{ formatDateTime(homework.review.reviewedAt) }}</span>
                </div>
                
                <div v-if="homework.review.score" class="mb-3">
                  <span class="text-sm text-gray-600 mr-2">评分：</span>
                  <el-rate
                    :model-value="homework.review.score"
                    disabled
                    show-score
                    score-template="{value} 分"
                  />
                </div>
                
                <div v-if="homework.review.comment" class="mb-3">
                  <div class="text-sm text-gray-600 mb-1">评语：</div>
                  <p class="text-gray-800">{{ homework.review.comment }}</p>
                </div>
                
                <div v-if="homework.review.encouragement" class="mb-3">
                  <div class="text-sm text-gray-600 mb-1">鼓励：</div>
                  <p class="text-orange-600 font-medium">{{ homework.review.encouragement }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
      
      <!-- 加载状态 -->
      <div v-else class="text-center py-12">
        <div class="animate-spin w-8 h-8 border-4 border-orange-500 border-t-transparent rounded-full mx-auto mb-4"></div>
        <p class="text-gray-500">加载中...</p>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  ArrowLeft, Calendar, Clock, User, Upload, CheckCircle,
  Calculator, BookA, Globe, Microscope, Folder,
  FileText, Image, Music, Video
} from 'lucide-vue-next'
import { useUserStore } from '@/stores/user'
import { useHomeworkStore, type Subject, type HomeworkStatus } from '@/stores/homework'
import { useMessagesStore } from '@/stores/messages'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const homeworkStore = useHomeworkStore()
const messagesStore = useMessagesStore()

// 当前作业
const homework = ref(null as any)

// 提交表单
const submissionForm = reactive({
  remark: '已完全完成',
  files: [] as any[]
})

// 批改表单
const reviewForm = reactive({
  score: 0,
  comment: '',
  encouragement: ''
})

// 文件列表
const fileList = ref([])

// 加载状态
const submitting = ref(false)
const reviewing = ref(false)

// 计算属性
const canSubmit = computed(() => {
  return homework.value?.status === 'pending' && 
         (userStore.userRole === 'grandparent' || userStore.userRole === 'child')
})

const canReview = computed(() => {
  return homework.value?.status === 'submitted' && userStore.userRole === 'parent'
})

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

// 获取文件图标
function getFileIcon(type: string) {
  const icons = {
    image: Image,
    audio: Music,
    video: Video
  }
  return icons[type as keyof typeof icons] || FileText
}

// 格式化日期时间
function formatDateTime(dateStr: string) {
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN')
}

// 格式化文件大小
function formatFileSize(bytes: number) {
  if (bytes === 0) return '0 Bytes'
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// 处理文件变化
function handleFileChange(file: any) {
  submissionForm.files.push({
    id: Date.now().toString(),
    name: file.name,
    url: URL.createObjectURL(file.raw),
    type: file.raw.type.startsWith('image/') ? 'image' : 
          file.raw.type.startsWith('audio/') ? 'audio' : 
          file.raw.type.startsWith('video/') ? 'video' : 'other',
    size: file.size
  })
}

// 预览文件
function previewFile(file: any) {
  // 这里可以实现文件预览功能
  ElMessage.info('文件预览功能开发中')
}

// 提交作业
async function handleSubmit() {
  if (submissionForm.files.length === 0) {
    ElMessage.warning('请上传作业文件')
    return
  }
  
  submitting.value = true
  
  try {
    const result = await homeworkStore.submitHomework(homework.value.id, {
      homeworkId: homework.value.id,
      userId: userStore.user?.id || '',
      userName: userStore.user?.name || '',
      remark: submissionForm.remark,
      files: submissionForm.files
    })
    
    if (result.success) {
      ElMessage.success('作业提交成功！')
      
      // 创建提交通知
      await messagesStore.createHomeworkNotification(
        'homework_submitted',
        homework.value.id,
        userStore.user?.id || '',
        userStore.user?.name || '',
        homework.value.createdBy
      )
      
      // 重新获取作业详情
      await loadHomework()
      
      // 清空表单
      submissionForm.remark = '已完全完成'
      submissionForm.files = []
      fileList.value = []
    } else {
      ElMessage.error(result.error || '提交失败')
    }
  } catch (error) {
    console.error('Submit error:', error)
    ElMessage.error('提交过程中发生错误')
  } finally {
    submitting.value = false
  }
}

// 批改作业
async function handleReview() {
  if (!reviewForm.score && !reviewForm.comment) {
    ElMessage.warning('请至少填写评分或评语')
    return
  }
  
  reviewing.value = true
  
  try {
    const result = await homeworkStore.reviewHomework(homework.value.id, {
      homeworkId: homework.value.id,
      // reviewerId和reviewerName字段已简化移除
      score: reviewForm.score || undefined,
      comment: reviewForm.comment || undefined,
      encouragement: reviewForm.encouragement || undefined
    })
    
    if (result.success) {
      ElMessage.success('批改完成！')
      
      // 创建批改通知
      await messagesStore.createHomeworkNotification(
        'homework_reviewed',
        homework.value.id,
        userStore.user?.id || '',
        userStore.user?.name || '',
        'student1' // 简化为默认用户
      )
      
      // 重新获取作业详情
      await loadHomework()
      
      // 清空表单
      reviewForm.score = 0
      reviewForm.comment = ''
      reviewForm.encouragement = ''
    } else {
      ElMessage.error(result.error || '批改失败')
    }
  } catch (error) {
    console.error('Review error:', error)
    ElMessage.error('批改过程中发生错误')
  } finally {
    reviewing.value = false
  }
}

// 加载作业详情
async function loadHomework() {
  const homeworkId = route.params.id as string
  homework.value = await homeworkStore.fetchHomeworkDetail(homeworkId)
  
  if (!homework.value) {
    ElMessage.error('作业不存在')
    router.back()
  }
}

// 组件挂载时加载数据
onMounted(async () => {
  await loadHomework()
})
</script>

<style scoped>
.prose {
  max-width: none;
}

.el-button {
  border-radius: 8px;
}

.el-tag {
  border-radius: 6px;
}

.el-upload {
  width: 100%;
}

.el-upload-dragger {
  width: 100%;
}
</style>