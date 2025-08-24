import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

// 消息类型
export type MessageType = 'homework_assigned' | 'homework_submitted' | 'homework_reviewed' | 'family_chat' | 'system'

// 消息接口
export interface Message {
  id: string
  type: MessageType
  title: string
  content: string
  senderId?: string
  senderName?: string
  receiverId?: string
  homeworkId?: string
  isRead: boolean
  createdAt: string
}

// 通知接口
export interface Notification {
  id: string
  type: MessageType
  title: string
  content: string
  isRead: boolean
  createdAt: string
  actionUrl?: string
}

export const useMessagesStore = defineStore('messages', () => {
  // 状态定义
  const messages = ref<Message[]>([])
  const notifications = ref<Notification[]>([])
  const loading = ref(false)

  // 计算属性
  const unreadMessages = computed(() => 
    messages.value.filter(msg => !msg.isRead)
  )
  
  const unreadNotifications = computed(() => 
    notifications.value.filter(notif => !notif.isRead)
  )
  
  const unreadCount = computed(() => 
    unreadMessages.value.length + unreadNotifications.value.length
  )
  
  const familyChatMessages = computed(() => 
    messages.value.filter(msg => msg.type === 'family_chat')
  )
  
  const systemMessages = computed(() => 
    messages.value.filter(msg => msg.type === 'system')
  )

  // 获取消息列表
  const fetchMessages = async () => {
    loading.value = true
    try {
      // 模拟API调用
      const mockMessages: Message[] = [
        {
          id: '1',
          type: 'homework_assigned',
          title: '新作业通知',
          content: '爸爸给你布置了新的数学作业',
          senderId: 'parent-1',
          senderName: '爸爸',
          receiverId: 'child-1',
          homeworkId: '1',
          isRead: false,
          createdAt: '2024-01-15T10:30:00Z'
        },
        {
          id: '2',
          type: 'homework_submitted',
          title: '作业提交通知',
          content: '小明提交了语文作文作业',
          senderId: 'child-1',
          senderName: '小明',
          receiverId: 'parent-1',
          homeworkId: '2',
          isRead: true,
          createdAt: '2024-01-17T14:20:00Z'
        },
        {
          id: '3',
          type: 'homework_reviewed',
          title: '作业批改完成',
          content: '爸爸已经批改了你的英语作业，快来查看吧！',
          senderId: 'parent-1',
          senderName: '爸爸',
          receiverId: 'child-1',
          homeworkId: '3',
          isRead: false,
          createdAt: '2024-01-16T16:45:00Z'
        },
        {
          id: '4',
          type: 'family_chat',
          title: '家庭消息',
          content: '小明今天表现很好，继续加油！',
          senderId: 'grandparent-1',
          senderName: '爷爷',
          isRead: true,
          createdAt: '2024-01-16T18:00:00Z'
        },
        {
          id: '5',
          type: 'system',
          title: '系统通知',
          content: '欢迎使用家庭作业管理平台！',
          isRead: false,
          createdAt: '2024-01-15T09:00:00Z'
        }
      ]
      
      messages.value = mockMessages
    } catch (error) {
      console.error('Failed to fetch messages:', error)
    } finally {
      loading.value = false
    }
  }

  // 获取通知列表
  const fetchNotifications = async () => {
    try {
      // 模拟API调用
      const mockNotifications: Notification[] = [
        {
          id: 'notif-1',
          type: 'homework_assigned',
          title: '作业提醒',
          content: '数学练习题明天截止，请及时完成',
          isRead: false,
          createdAt: '2024-01-19T09:00:00Z',
          actionUrl: '/homework/detail/1'
        },
        {
          id: 'notif-2',
          type: 'system',
          title: '版本更新',
          content: '平台已更新到最新版本，新增了语音批改功能',
          isRead: true,
          createdAt: '2024-01-18T12:00:00Z'
        }
      ]
      
      notifications.value = mockNotifications
    } catch (error) {
      console.error('Failed to fetch notifications:', error)
    }
  }

  // 发送家庭消息
  const sendFamilyMessage = async (content: string, senderId: string, senderName: string) => {
    try {
      const newMessage: Message = {
        id: `msg-${Date.now()}`,
        type: 'family_chat',
        title: '家庭消息',
        content,
        senderId,
        senderName,
        isRead: false,
        createdAt: new Date().toISOString()
      }
      
      messages.value.unshift(newMessage)
      return { success: true, message: newMessage }
    } catch (error) {
      console.error('Failed to send family message:', error)
      return { success: false, error: '发送消息失败' }
    }
  }

  // 创建作业相关通知
  const createHomeworkNotification = async (
    type: 'homework_assigned' | 'homework_submitted' | 'homework_reviewed',
    homeworkId: string,
    senderId: string,
    senderName: string,
    receiverId: string
  ) => {
    try {
      let title = ''
      let content = ''
      
      switch (type) {
        case 'homework_assigned':
          title = '新作业通知'
          content = `${senderName}给你布置了新作业`
          break
        case 'homework_submitted':
          title = '作业提交通知'
          content = `${senderName}提交了作业`
          break
        case 'homework_reviewed':
          title = '作业批改完成'
          content = `${senderName}已经批改了你的作业`
          break
      }
      
      const newMessage: Message = {
        id: `msg-${Date.now()}`,
        type,
        title,
        content,
        senderId,
        senderName,
        receiverId,
        homeworkId,
        isRead: false,
        createdAt: new Date().toISOString()
      }
      
      messages.value.unshift(newMessage)
      return { success: true, message: newMessage }
    } catch (error) {
      console.error('Failed to create homework notification:', error)
      return { success: false, error: '创建通知失败' }
    }
  }

  // 标记消息为已读
  const markMessageAsRead = (messageId: string) => {
    const message = messages.value.find(msg => msg.id === messageId)
    if (message) {
      message.isRead = true
    }
  }

  // 标记通知为已读
  const markNotificationAsRead = (notificationId: string) => {
    const notification = notifications.value.find(notif => notif.id === notificationId)
    if (notification) {
      notification.isRead = true
    }
  }

  // 标记所有消息为已读
  const markAllMessagesAsRead = () => {
    messages.value.forEach(msg => {
      msg.isRead = true
    })
    notifications.value.forEach(notif => {
      notif.isRead = true
    })
  }

  // 删除消息
  const deleteMessage = (messageId: string) => {
    const index = messages.value.findIndex(msg => msg.id === messageId)
    if (index > -1) {
      messages.value.splice(index, 1)
    }
  }

  // 删除通知
  const deleteNotification = (notificationId: string) => {
    const index = notifications.value.findIndex(notif => notif.id === notificationId)
    if (index > -1) {
      notifications.value.splice(index, 1)
    }
  }

  // 根据类型获取消息
  const getMessagesByType = (type: MessageType) => {
    return messages.value.filter(msg => msg.type === type)
  }

  // 获取与特定作业相关的消息
  const getHomeworkMessages = (homeworkId: string) => {
    return messages.value.filter(msg => msg.homeworkId === homeworkId)
  }

  return {
    // 状态
    messages,
    notifications,
    loading,
    
    // 计算属性
    unreadMessages,
    unreadNotifications,
    unreadCount,
    familyChatMessages,
    systemMessages,
    
    // 方法
    fetchMessages,
    fetchNotifications,
    sendFamilyMessage,
    createHomeworkNotification,
    markMessageAsRead,
    markNotificationAsRead,
    markAllMessagesAsRead,
    deleteMessage,
    deleteNotification,
    getMessagesByType,
    getHomeworkMessages
  }
})