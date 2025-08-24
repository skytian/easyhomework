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
            <h1 class="text-xl font-bold text-gray-800">个人中心</h1>
          </div>
        </div>
      </div>
    </header>

    <!-- 主要内容区域 -->
    <main class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
      <div class="space-y-6">
        <!-- 用户信息卡片 -->
        <div class="bg-white rounded-xl shadow-sm border p-6">
          <div class="flex items-center space-x-6">
            <!-- 头像 -->
            <div class="relative">
              <div class="w-20 h-20 bg-gradient-to-r from-orange-400 to-blue-500 rounded-full flex items-center justify-center">
                <component :is="getRoleIcon(userStore.userRole)" class="w-10 h-10 text-white" />
              </div>
              <el-button
                circle
                size="small"
                class="absolute -bottom-1 -right-1 bg-white shadow-md"
                @click="showAvatarDialog = true"
              >
                <Camera class="w-3 h-3" />
              </el-button>
            </div>
            
            <!-- 用户信息 -->
            <div class="flex-1">
              <h2 class="text-2xl font-bold text-gray-800 mb-1">{{ userStore.userName }}</h2>
              <div class="flex items-center space-x-3 mb-3">
                <el-tag :type="getRoleTagType(userStore.userRole)" size="large">
                  {{ getRoleText(userStore.userRole) }}
                </el-tag>
                <span class="text-gray-500">{{ userStore.user?.phone }}</span>
              </div>
              <div class="text-sm text-gray-600">
                <p>家庭：{{ userStore.family?.name }}</p>
                <p>加入时间：{{ formatDate(new Date().toISOString()) }}</p>
              </div>
            </div>
            
            <!-- 编辑按钮 -->
            <el-button
              type="primary"
              @click="showEditDialog = true"
            >
              <Edit class="w-4 h-4 mr-2" />
              编辑资料
            </el-button>
          </div>
        </div>

        <!-- 统计数据 -->
        <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
          <div class="bg-white rounded-lg shadow-sm border p-6 text-center">
            <div class="text-3xl font-bold text-blue-600 mb-2">{{ homeworkStore.homeworkStats.total }}</div>
            <div class="text-sm text-gray-600">参与作业</div>
          </div>
          <div class="bg-white rounded-lg shadow-sm border p-6 text-center">
            <div class="text-3xl font-bold text-green-600 mb-2">{{ homeworkStore.homeworkStats.reviewed }}</div>
            <div class="text-sm text-gray-600">完成作业</div>
          </div>
          <div class="bg-white rounded-lg shadow-sm border p-6 text-center">
            <div class="text-3xl font-bold text-orange-600 mb-2">{{ messagesStore.messages.length }}</div>
            <div class="text-sm text-gray-600">收到消息</div>
          </div>
          <div class="bg-white rounded-lg shadow-sm border p-6 text-center">
            <div class="text-3xl font-bold text-purple-600 mb-2">{{ getDaysJoined() }}</div>
            <div class="text-sm text-gray-600">使用天数</div>
          </div>
        </div>

        <!-- 功能菜单 -->
        <div class="bg-white rounded-xl shadow-sm border">
          <div class="p-6 border-b">
            <h3 class="text-lg font-semibold text-gray-800">功能设置</h3>
          </div>
          
          <div class="divide-y">
            <!-- 家庭管理 -->
            <div
              v-if="userStore.canManageFamily"
              class="p-6 hover:bg-gray-50 cursor-pointer transition-colors"
              @click="$router.push('/family/manage')"
            >
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-4">
                  <div class="w-10 h-10 bg-blue-100 rounded-lg flex items-center justify-center">
                    <Users class="w-5 h-5 text-blue-600" />
                  </div>
                  <div>
                    <h4 class="font-medium text-gray-800">家庭管理</h4>
                    <p class="text-sm text-gray-500">管理家庭成员和权限设置</p>
                  </div>
                </div>
                <ChevronRight class="w-5 h-5 text-gray-400" />
              </div>
            </div>
            
            <!-- 通知设置 -->
            <div class="p-6 hover:bg-gray-50 cursor-pointer transition-colors" @click="showNotificationDialog = true">
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-4">
                  <div class="w-10 h-10 bg-green-100 rounded-lg flex items-center justify-center">
                    <Bell class="w-5 h-5 text-green-600" />
                  </div>
                  <div>
                    <h4 class="font-medium text-gray-800">通知设置</h4>
                    <p class="text-sm text-gray-500">管理消息通知偏好</p>
                  </div>
                </div>
                <ChevronRight class="w-5 h-5 text-gray-400" />
              </div>
            </div>
            
            <!-- 隐私设置 -->
            <div class="p-6 hover:bg-gray-50 cursor-pointer transition-colors" @click="showPrivacyDialog = true">
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-4">
                  <div class="w-10 h-10 bg-purple-100 rounded-lg flex items-center justify-center">
                    <Shield class="w-5 h-5 text-purple-600" />
                  </div>
                  <div>
                    <h4 class="font-medium text-gray-800">隐私设置</h4>
                    <p class="text-sm text-gray-500">管理个人隐私和安全</p>
                  </div>
                </div>
                <ChevronRight class="w-5 h-5 text-gray-400" />
              </div>
            </div>
            
            <!-- 帮助中心 -->
            <div class="p-6 hover:bg-gray-50 cursor-pointer transition-colors" @click="showHelpDialog = true">
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-4">
                  <div class="w-10 h-10 bg-yellow-100 rounded-lg flex items-center justify-center">
                    <HelpCircle class="w-5 h-5 text-yellow-600" />
                  </div>
                  <div>
                    <h4 class="font-medium text-gray-800">帮助中心</h4>
                    <p class="text-sm text-gray-500">使用指南和常见问题</p>
                  </div>
                </div>
                <ChevronRight class="w-5 h-5 text-gray-400" />
              </div>
            </div>
            
            <!-- 关于我们 -->
            <div class="p-6 hover:bg-gray-50 cursor-pointer transition-colors" @click="showAboutDialog = true">
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-4">
                  <div class="w-10 h-10 bg-gray-100 rounded-lg flex items-center justify-center">
                    <Info class="w-5 h-5 text-gray-600" />
                  </div>
                  <div>
                    <h4 class="font-medium text-gray-800">关于我们</h4>
                    <p class="text-sm text-gray-500">应用版本和开发团队</p>
                  </div>
                </div>
                <ChevronRight class="w-5 h-5 text-gray-400" />
              </div>
            </div>
          </div>
        </div>

        <!-- 退出登录 -->
        <div class="bg-white rounded-xl shadow-sm border p-6">
          <el-button
            type="danger"
            size="large"
            @click="handleLogout"
            class="w-full"
          >
            <LogOut class="w-4 h-4 mr-2" />
            退出登录
          </el-button>
        </div>
      </div>
    </main>

    <!-- 编辑资料对话框 -->
    <el-dialog
      v-model="showEditDialog"
      title="编辑个人资料"
      width="500px"
    >
      <el-form :model="editForm" label-position="top">
        <el-form-item label="姓名">
          <el-input v-model="editForm.name" placeholder="请输入姓名" />
        </el-form-item>
        <el-form-item label="手机号">
          <el-input v-model="editForm.phone" placeholder="请输入手机号" disabled />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <div class="flex justify-end space-x-3">
          <el-button @click="showEditDialog = false">取消</el-button>
          <el-button type="primary" @click="saveProfile">保存</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 通知设置对话框 -->
    <el-dialog
      v-model="showNotificationDialog"
      title="通知设置"
      width="500px"
    >
      <div class="space-y-4">
        <div class="flex items-center justify-between">
          <div>
            <h4 class="font-medium text-gray-800">作业通知</h4>
            <p class="text-sm text-gray-500">新作业布置时通知</p>
          </div>
          <el-switch v-model="notificationSettings.homework" />
        </div>
        <div class="flex items-center justify-between">
          <div>
            <h4 class="font-medium text-gray-800">批改通知</h4>
            <p class="text-sm text-gray-500">作业批改完成时通知</p>
          </div>
          <el-switch v-model="notificationSettings.review" />
        </div>
        <div class="flex items-center justify-between">
          <div>
            <h4 class="font-medium text-gray-800">家庭消息</h4>
            <p class="text-sm text-gray-500">收到家庭消息时通知</p>
          </div>
          <el-switch v-model="notificationSettings.family" />
        </div>
      </div>
      
      <template #footer>
        <div class="flex justify-end space-x-3">
          <el-button @click="showNotificationDialog = false">取消</el-button>
          <el-button type="primary" @click="saveNotificationSettings">保存</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 其他对话框 -->
    <el-dialog v-model="showAvatarDialog" title="更换头像" width="400px">
      <div class="text-center py-8">
        <Camera class="w-16 h-16 mx-auto mb-4 text-gray-300" />
        <p class="text-gray-500">头像更换功能开发中</p>
      </div>
    </el-dialog>

    <el-dialog v-model="showPrivacyDialog" title="隐私设置" width="500px">
      <div class="text-center py-8">
        <Shield class="w-16 h-16 mx-auto mb-4 text-gray-300" />
        <p class="text-gray-500">隐私设置功能开发中</p>
      </div>
    </el-dialog>

    <el-dialog v-model="showHelpDialog" title="帮助中心" width="600px">
      <div class="space-y-4">
        <div class="border rounded-lg p-4">
          <h4 class="font-medium text-gray-800 mb-2">如何布置作业？</h4>
          <p class="text-sm text-gray-600">点击首页的"布置作业"按钮，与AI助手对话描述作业要求即可。</p>
        </div>
        <div class="border rounded-lg p-4">
          <h4 class="font-medium text-gray-800 mb-2">如何提交作业？</h4>
          <p class="text-sm text-gray-600">进入作业详情页，在提交区域输入内容或上传文件即可。</p>
        </div>
        <div class="border rounded-lg p-4">
          <h4 class="font-medium text-gray-800 mb-2">如何切换角色？</h4>
          <p class="text-sm text-gray-600">点击首页右上角的角色头像，选择要切换的角色。</p>
        </div>
      </div>
    </el-dialog>

    <el-dialog v-model="showAboutDialog" title="关于我们" width="500px">
      <div class="text-center space-y-4">
        <div class="w-20 h-20 bg-gradient-to-r from-orange-400 to-blue-500 rounded-full mx-auto flex items-center justify-center">
          <BookOpen class="w-10 h-10 text-white" />
        </div>
        <div>
          <h3 class="text-xl font-bold text-gray-800 mb-2">家庭作业管理平台</h3>
          <p class="text-gray-600 mb-4">连接家庭，共同成长</p>
          <div class="text-sm text-gray-500 space-y-1">
            <p>版本：v1.0.0</p>
            <p>开发团队：Trae AI</p>
            <p>技术栈：Vue.js + Golang + Supabase</p>
          </div>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  ArrowLeft, Edit, Camera, Users, Bell, Shield, HelpCircle,
  Info, LogOut, ChevronRight, User, Baby, BookOpen
} from 'lucide-vue-next'
import { useUserStore, type UserRole } from '@/stores/user'
import { useHomeworkStore } from '@/stores/homework'
import { useMessagesStore } from '@/stores/messages'

const router = useRouter()
const userStore = useUserStore()
const homeworkStore = useHomeworkStore()
const messagesStore = useMessagesStore()

// 对话框显示状态
const showEditDialog = ref(false)
const showAvatarDialog = ref(false)
const showNotificationDialog = ref(false)
const showPrivacyDialog = ref(false)
const showHelpDialog = ref(false)
const showAboutDialog = ref(false)

// 编辑表单
const editForm = reactive({
  name: '',
  phone: ''
})

// 通知设置
const notificationSettings = reactive({
  homework: true,
  review: true,
  family: true
})

// 获取角色图标
const getRoleIcon = (role: UserRole | undefined) => {
  const icons = {
    parent: User,
    grandparent: Users,
    child: Baby
  }
  return icons[role || 'parent']
}

// 获取角色标签类型
const getRoleTagType = (role: UserRole | undefined) => {
  const types = {
    parent: 'primary',
    grandparent: 'success',
    child: 'warning'
  }
  return types[role || 'parent'] as any
}

// 获取角色文本
const getRoleText = (role: UserRole | undefined) => {
  const texts = {
    parent: '父母',
    grandparent: '祖父母',
    child: '儿童'
  }
  return texts[role || 'parent']
}

// 获取使用天数
const getDaysJoined = () => {
  // 模拟计算使用天数
  return Math.floor(Math.random() * 30) + 1
}

// 格式化日期
const formatDate = (dateStr: string) => {
  const date = new Date(dateStr)
  return date.toLocaleDateString('zh-CN')
}

// 保存个人资料
const saveProfile = () => {
  // 这里应该调用API保存用户信息
  ElMessage.success('个人资料保存成功')
  showEditDialog.value = false
}

// 保存通知设置
const saveNotificationSettings = () => {
  // 这里应该调用API保存通知设置
  ElMessage.success('通知设置保存成功')
  showNotificationDialog.value = false
}

// 处理退出登录
const handleLogout = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要退出登录吗？',
      '确认退出',
      {
        type: 'warning',
        confirmButtonText: '确定',
        cancelButtonText: '取消'
      }
    )
    
    // 执行退出登录
    userStore.logout()
    ElMessage.success('已退出登录')
    
    // 跳转到登录页
    router.push('/login')
  } catch {
    // 用户取消退出
  }
}

// 组件挂载时初始化数据
onMounted(() => {
  // 初始化编辑表单
  if (userStore.user) {
    editForm.name = userStore.user.name
    editForm.phone = userStore.user.phone
  }
})
</script>

<style scoped>
.el-button {
  border-radius: 8px;
}

.el-tag {
  border-radius: 6px;
}

.el-dialog {
  border-radius: 12px;
}

/* 菜单项悬停效果 */
.hover\:bg-gray-50:hover {
  background-color: #f9fafb;
}
</style>