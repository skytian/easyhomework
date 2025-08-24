import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { useUserStore } from './user'
import { httpClient, ApiError } from '../lib/http'
import { API_ENDPOINTS } from '../lib/api'

// 作业状态类型
export type HomeworkStatus = 'pending' | 'submitted' | 'reviewed'

// 科目类型
export type Subject = 'math' | 'chinese' | 'english' | 'science' | 'other'

// 提交类型已简化，不再需要单独定义

// 作业接口 - 简化版
export interface Homework {
  id: string
  title: string
  description: string
  subject: Subject
  status: HomeworkStatus
  dueDate: string
  createdAt: string
  submissions?: Submission[]
  review?: Review
}

// 提交记录接口 - 简化版
export interface Submission {
  id: string
  homeworkId: string
  userId: string
  userName: string
  remark: string // 完成状态备注
  files?: FileAttachment[]
  submittedAt: string
}

// 文件附件接口
export interface FileAttachment {
  id: string
  name: string
  url: string
  type: 'image' | 'audio' | 'video'
  size: number
}

// 批改记录接口 - 简化版
export interface Review {
  id: string
  homeworkId: string
  score?: number
  comment?: string
  encouragement?: string
  reviewedAt: string
}

export const useHomeworkStore = defineStore('homework', () => {
  // 状态定义
  const homeworkList = ref<Homework[]>([])
  const currentHomework = ref<Homework | null>(null)
  const loading = ref(false)

  // 计算属性
  const pendingHomework = computed(() => 
    homeworkList.value.filter(hw => hw.status === 'pending')
  )
  
  const submittedHomework = computed(() => 
    homeworkList.value.filter(hw => hw.status === 'submitted')
  )
  
  const reviewedHomework = computed(() => 
    homeworkList.value.filter(hw => hw.status === 'reviewed')
  )
  
  // 当天作业过滤（儿童角色专用）
  const todayHomework = computed(() => {
    const today = new Date().toISOString().split('T')[0]
    return homeworkList.value.filter(hw => hw.createdAt === today)
  })
  
  // 儿童角色专用统计
  const childHomeworkStats = computed(() => {
    const todayHw = todayHomework.value
    return {
      todayTotal: todayHw.length,
      todayCompleted: todayHw.filter(hw => hw.status === 'reviewed').length,
      todayPending: todayHw.filter(hw => hw.status === 'pending').length,
      todaySubmitted: todayHw.filter(hw => hw.status === 'submitted').length
    }
  })
  
  const homeworkStats = computed(() => ({
    total: homeworkList.value.length,
    pending: pendingHomework.value.length,
    submitted: submittedHomework.value.length,
    reviewed: reviewedHomework.value.length
  }))

  // 今日作业（儿童和祖父母角色专用）
  const todayHomeworkEnhanced = computed(() => {
    const today = new Date().toISOString().split('T')[0]
    return homeworkList.value.filter(hw => {
      const hwDate = new Date(hw.createdAt).toISOString().split('T')[0]
      return hwDate === today
    })
  })

  // 获取作业列表
  const fetchHomeworkList = async () => {
    loading.value = true
    try {
      // 调用后端API获取作业列表
      const response = await httpClient.get(API_ENDPOINTS.HOMEWORK.LIST)
      
      if (response.success && response.data) {
        homeworkList.value = response.data
      } else {
        console.error('Failed to fetch homework list:', response.message)
        // 如果API失败，使用模拟数据作为后备
        const today = new Date().toISOString().split('T')[0]
        const mockHomework: Homework[] = [
        // 今天的作业（儿童角色重点关注）
        {
          id: '1',
          title: '数学练习册第一章',
          description: '完成数学练习册第一章的所有习题，包括基础运算和应用题。',
          subject: 'math',
          status: 'reviewed',
          dueDate: today,
          createdAt: today,
          submissions: [
            {
              id: 'sub1',
              homeworkId: '1',
              userId: 'student1',
              userName: '学生1',
              remark: '已完全完成',
              submittedAt: today
            }
          ],
          review: {
            id: 'rev1',
            homeworkId: '1',
            score: 95,
            comment: '做得很好！计算准确，步骤清晰。',
            encouragement: '继续保持这种认真的态度，你一定会越来越棒的！',
            reviewedAt: today
          }
        },
        {
          id: '2',
          title: '语文作文练习',
          description: '写一篇关于春天的作文，不少于300字。',
          subject: 'chinese',
          status: 'reviewed',
          dueDate: today,
          createdAt: today,
          submissions: [
            {
              id: 'sub2',
              homeworkId: '2',
              userId: 'student1',
              userName: '学生1',
              remark: '已完全完成',
              submittedAt: today
            }
          ],
          review: {
            id: 'rev2',
            homeworkId: '2',
            score: 88,
            comment: '文章结构清晰，语言生动，描写很棒！',
            encouragement: '你的想象力很丰富，继续努力写作！',
            reviewedAt: today
          }
        },
        {
          id: '3',
          title: '英语单词背诵',
          description: '背诵Unit 1的20个新单词，准备明天听写。',
          subject: 'english',
          status: 'submitted',
          dueDate: today,
          createdAt: today,
          submissions: [
            {
              id: 'sub3',
              homeworkId: '3',
              userId: 'student1',
              userName: '学生1',
              remark: '基本完成',
              submittedAt: today
            }
          ]
        },
        // 需要协助的作业（祖父母角色重点关注）
        {
          id: '4',
          title: '古诗词背诵',
          description: '背诵《静夜思》和《春晓》，理解诗词含义',
          subject: 'chinese',
          status: 'pending',
          dueDate: today,
          createdAt: today
        },
        {
          id: '5',
          title: '手工制作小房子',
          description: '用纸板制作一个小房子，锻炼动手能力',
          subject: 'other',
          status: 'pending',
          dueDate: today,
          createdAt: today
        },
        {
          id: '6',
          title: '讲故事练习',
          description: '准备一个小故事，明天在班上分享',
          subject: 'chinese',
          status: 'pending',
          dueDate: today,
          createdAt: today
        },
        // 历史作业（非儿童角色可见）
        {
          id: '7',
          title: '科学实验报告',
          description: '观察植物生长，记录一周的变化',
          subject: 'science',
          status: 'reviewed',
          dueDate: '2024-01-16',
          createdAt: '2024-01-10',
          review: {
            id: 'review-2',
            homeworkId: '7',
            score: 92,
            comment: '观察很仔细，记录很详细！',
            encouragement: '小科学家，加油！',
            reviewedAt: '2024-01-17'
          }
        }
        ]
        
        homeworkList.value = mockHomework
      }
    } catch (error) {
      console.error('Failed to fetch homework list:', error)
      // API调用失败时的错误处理
      if (error instanceof ApiError) {
        console.error('API Error:', error.message)
      }
    } finally {
      loading.value = false
    }
  }

  // 获取作业详情
  const fetchHomeworkDetail = async (id: string) => {
    try {
      // 先尝试从本地缓存获取
      const cachedHomework = homeworkList.value.find(hw => hw.id === id)
      if (cachedHomework) {
        currentHomework.value = cachedHomework
        return cachedHomework
      }
      
      // 调用后端API获取作业详情
      const response = await httpClient.get(API_ENDPOINTS.HOMEWORK.DETAIL(id))
      
      if (response.success && response.data) {
        currentHomework.value = response.data
        return response.data
      } else {
        console.error('Failed to fetch homework detail:', response.message)
        return null
      }
    } catch (error) {
      console.error('Failed to fetch homework detail:', error)
      if (error instanceof ApiError) {
        console.error('API Error:', error.message)
      }
      return null
    }
  }

  // 创建作业
  const createHomework = async (homeworkData: Omit<Homework, 'id' | 'createdAt' | 'status'>) => {
    try {
      // 调用后端API创建作业
      const response = await httpClient.post(API_ENDPOINTS.HOMEWORK.CREATE, homeworkData)
      
      if (response.success && response.data) {
        const newHomework = response.data
        homeworkList.value.unshift(newHomework)
        return { success: true, homework: newHomework }
      } else {
        return { success: false, error: response.message || '创建作业失败' }
      }
    } catch (error) {
      console.error('Failed to create homework:', error)
      if (error instanceof ApiError) {
        return { success: false, error: error.message }
      }
      return { success: false, error: '网络错误，请稍后重试' }
    }
  }

  // 提交作业
  const submitHomework = async (homeworkId: string, submission: Omit<Submission, 'id' | 'submittedAt'>) => {
    try {
      // 调用后端API提交作业
      const response = await httpClient.post(API_ENDPOINTS.HOMEWORK.SUBMIT(homeworkId), submission)
      
      if (response.success && response.data) {
        const newSubmission = response.data
        
        // 更新本地状态
        const homework = homeworkList.value.find(hw => hw.id === homeworkId)
        if (homework) {
          if (!homework.submissions) {
            homework.submissions = []
          }
          homework.submissions.push(newSubmission)
          homework.status = 'submitted'
        }
        
        return { success: true, submission: newSubmission }
      } else {
        return { success: false, error: response.message || '提交作业失败' }
      }
    } catch (error) {
      console.error('Failed to submit homework:', error)
      if (error instanceof ApiError) {
        return { success: false, error: error.message }
      }
      return { success: false, error: '网络错误，请稍后重试' }
    }
  }

  // 批改作业
  const reviewHomework = async (homeworkId: string, review: Omit<Review, 'id' | 'reviewedAt'>) => {
    try {
      // 调用后端API批改作业
      const response = await httpClient.post(API_ENDPOINTS.HOMEWORK.REVIEW(homeworkId), review)
      
      if (response.success && response.data) {
        const newReview = response.data
        
        // 更新本地状态
        const homework = homeworkList.value.find(hw => hw.id === homeworkId)
        if (homework) {
          homework.review = newReview
          homework.status = 'reviewed'
        }
        
        return { success: true, review: newReview }
      } else {
        return { success: false, error: response.message || '批改作业失败' }
      }
    } catch (error) {
      console.error('Failed to review homework:', error)
      if (error instanceof ApiError) {
        return { success: false, error: error.message }
      }
      return { success: false, error: '网络错误，请稍后重试' }
    }
  }

  // 根据科目筛选作业
  const getHomeworkBySubject = (subject: Subject) => {
    return homeworkList.value.filter(hw => hw.subject === subject)
  }

  // 根据状态筛选作业
  const getHomeworkByStatus = (status: HomeworkStatus) => {
    return homeworkList.value.filter(hw => hw.status === status)
  }
  
  // 获取当天作业（儿童角色专用）
  const getTodayHomework = () => {
    return todayHomework.value
  }
  
  // 获取当天已批阅作业（儿童角色专用）
  const getTodayReviewedHomework = () => {
    return todayHomework.value.filter(hw => hw.status === 'reviewed')
  }

  return {
    // 状态
    homeworkList,
    currentHomework,
    loading,
    
    // 计算属性
    pendingHomework,
    submittedHomework,
    reviewedHomework,
    homeworkStats,
    todayHomework: todayHomeworkEnhanced,
    childHomeworkStats,
    
    // 方法
    fetchHomeworkList,
    fetchHomeworkDetail,
    createHomework,
    submitHomework,
    reviewHomework,
    getHomeworkBySubject,
    getHomeworkByStatus,
    getTodayHomework,
    getTodayReviewedHomework
  }
})