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
            <h1 class="text-xl font-bold text-gray-800">家庭管理</h1>
          </div>
          
          <el-button
            type="primary"
            @click="showInviteDialog = true"
            class="bg-gradient-to-r from-orange-400 to-orange-500 border-none"
          >
            <UserPlus class="w-4 h-4 mr-2" />
            邀请成员
          </el-button>
        </div>
      </div>
    </header>

    <!-- 主要内容区域 -->
    <main class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
      <div class="space-y-6">
        <!-- 家庭信息卡片 -->
        <div class="bg-white rounded-xl shadow-sm border p-6">
          <div class="flex items-center justify-between mb-6">
            <div class="flex items-center space-x-4">
              <div class="w-16 h-16 bg-gradient-to-r from-orange-400 to-blue-500 rounded-xl flex items-center justify-center">
                <Home class="w-8 h-8 text-white" />
              </div>
              <div>
                <h2 class="text-2xl font-bold text-gray-800 mb-1">{{ userStore.family?.name }}</h2>
                <p class="text-gray-600">家庭ID：{{ userStore.family?.id }}</p>
              </div>
            </div>
            <el-button @click="showEditFamilyDialog = true">
              <Edit class="w-4 h-4 mr-2" />
              编辑
            </el-button>
          </div>
          
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div class="text-center p-4 bg-blue-50 rounded-lg">
              <div class="text-2xl font-bold text-blue-600 mb-1">{{ familyMembers.length }}</div>
              <div class="text-sm text-gray-600">家庭成员</div>
            </div>
            <div class="text-center p-4 bg-green-50 rounded-lg">
              <div class="text-2xl font-bold text-green-600 mb-1">{{ getActiveHomeworkCount() }}</div>
              <div class="text-sm text-gray-600">进行中作业</div>
            </div>
            <div class="text-center p-4 bg-purple-50 rounded-lg">
              <div class="text-2xl font-bold text-purple-600 mb-1">{{ getDaysCreated() }}</div>
              <div class="text-sm text-gray-600">创建天数</div>
            </div>
          </div>
        </div>

        <!-- 邀请码卡片 -->
        <div class="bg-white rounded-xl shadow-sm border p-6">
          <h3 class="text-lg font-semibold text-gray-800 mb-4">邀请码</h3>
          <div class="flex items-center justify-between p-4 bg-gray-50 rounded-lg">
            <div>
              <div class="text-2xl font-mono font-bold text-gray-800 mb-1">{{ userStore.family?.inviteCode }}</div>
              <div class="text-sm text-gray-500">分享此邀请码给家庭成员加入</div>
            </div>
            <div class="flex space-x-2">
              <el-button @click="copyInviteCode">
                <Copy class="w-4 h-4 mr-2" />
                复制
              </el-button>
              <el-button @click="refreshInviteCode">
                <RefreshCw class="w-4 h-4 mr-2" />
                刷新
              </el-button>
            </div>
          </div>
        </div>

        <!-- 家庭成员列表 -->
        <div class="bg-white rounded-xl shadow-sm border">
          <div class="p-6 border-b">
            <h3 class="text-lg font-semibold text-gray-800">家庭成员 ({{ familyMembers.length }})</h3>
          </div>
          
          <div class="divide-y">
            <div
              v-for="member in familyMembers"
              :key="member.id"
              class="p-6 hover:bg-gray-50 transition-colors"
            >
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-4">
                  <!-- 成员头像 -->
                  <div :class="`w-12 h-12 rounded-full flex items-center justify-center ${getRoleColor(member.role).bg}`">
                    <component :is="getRoleIcon(member.role)" :class="`w-6 h-6 ${getRoleColor(member.role).text}`" />
                  </div>
                  
                  <!-- 成员信息 -->
                  <div>
                    <div class="flex items-center space-x-3 mb-1">
                      <h4 class="font-semibold text-gray-800">{{ member.name }}</h4>
                      <el-tag :type="getRoleTagType(member.role)" size="small">
                        {{ getRoleText(member.role) }}
                      </el-tag>
                      <el-tag v-if="member.id === userStore.user?.id" type="info" size="small">
                        我
                      </el-tag>
                    </div>
                    <div class="text-sm text-gray-500">
                      <span>{{ member.phone }}</span>
                      <span class="mx-2">•</span>
                      <span>{{ formatJoinDate(member.joinDate) }}</span>
                    </div>
                  </div>
                </div>
                
                <!-- 操作按钮 -->
                <div class="flex items-center space-x-2">
                  <el-dropdown
                    v-if="member.id !== userStore.user?.id"
                    @command="(command) => handleMemberAction(command, member)"
                    trigger="click"
                  >
                    <el-button circle size="small">
                      <MoreVertical class="w-4 h-4" />
                    </el-button>
                    <template #dropdown>
                      <el-dropdown-menu>
                        <el-dropdown-item command="edit">
                          编辑权限
                        </el-dropdown-item>
                        <el-dropdown-item command="remove" class="text-red-600">
                          移除成员
                        </el-dropdown-item>
                      </el-dropdown-menu>
                    </template>
                  </el-dropdown>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 家庭设置 -->
        <div class="bg-white rounded-xl shadow-sm border">
          <div class="p-6 border-b">
            <h3 class="text-lg font-semibold text-gray-800">家庭设置</h3>
          </div>
          
          <div class="divide-y">
            <!-- 作业权限设置 -->
            <div class="p-6">
              <div class="flex items-center justify-between mb-4">
                <div>
                  <h4 class="font-medium text-gray-800">作业权限</h4>
                  <p class="text-sm text-gray-500">设置谁可以布置和批改作业</p>
                </div>
              </div>
              
              <div class="space-y-3">
                <div class="flex items-center justify-between">
                  <span class="text-sm text-gray-700">允许祖父母布置作业</span>
                  <el-switch v-model="familySettings.allowGrandparentAssign" />
                </div>
                <div class="flex items-center justify-between">
                  <span class="text-sm text-gray-700">允许儿童自主提交作业</span>
                  <el-switch v-model="familySettings.allowChildSubmit" />
                </div>
                <div class="flex items-center justify-between">
                  <span class="text-sm text-gray-700">作业截止时间提醒</span>
                  <el-switch v-model="familySettings.homeworkReminder" />
                </div>
              </div>
            </div>
            
            <!-- 隐私设置 -->
            <div class="p-6">
              <div class="flex items-center justify-between mb-4">
                <div>
                  <h4 class="font-medium text-gray-800">隐私设置</h4>
                  <p class="text-sm text-gray-500">管理家庭信息的可见性</p>
                </div>
              </div>
              
              <div class="space-y-3">
                <div class="flex items-center justify-between">
                  <span class="text-sm text-gray-700">显示成员加入时间</span>
                  <el-switch v-model="familySettings.showJoinDate" />
                </div>
                <div class="flex items-center justify-between">
                  <span class="text-sm text-gray-700">允许成员查看所有作业</span>
                  <el-switch v-model="familySettings.showAllHomework" />
                </div>
              </div>
            </div>
          </div>
          
          <div class="p-6 border-t">
            <el-button
              type="primary"
              @click="saveFamilySettings"
              class="w-full"
            >
              保存设置
            </el-button>
          </div>
        </div>

        <!-- 危险操作 -->
        <div class="bg-white rounded-xl shadow-sm border border-red-200">
          <div class="p-6 border-b border-red-200">
            <h3 class="text-lg font-semibold text-red-600">危险操作</h3>
          </div>
          
          <div class="p-6">
            <div class="flex items-center justify-between">
              <div>
                <h4 class="font-medium text-gray-800">解散家庭</h4>
                <p class="text-sm text-gray-500">解散家庭将删除所有数据，此操作不可恢复</p>
              </div>
              <el-button
                type="danger"
                @click="handleDisbandFamily"
              >
                解散家庭
              </el-button>
            </div>
          </div>
        </div>
      </div>
    </main>

    <!-- 邀请成员对话框 -->
    <el-dialog
      v-model="showInviteDialog"
      title="邀请家庭成员"
      width="500px"
    >
      <div class="space-y-4">
        <div class="text-center p-6 bg-gray-50 rounded-lg">
          <QrCode class="w-16 h-16 mx-auto mb-4 text-gray-400" />
          <div class="text-2xl font-mono font-bold text-gray-800 mb-2">{{ userStore.family?.inviteCode }}</div>
          <p class="text-sm text-gray-600 mb-4">分享此邀请码给家庭成员</p>
          <el-button @click="copyInviteCode">
            <Copy class="w-4 h-4 mr-2" />
            复制邀请码
          </el-button>
        </div>
        
        <div class="text-center">
          <p class="text-sm text-gray-500">或者直接发送邀请链接</p>
          <el-button type="primary" @click="shareInviteLink" class="mt-2">
            <Share class="w-4 h-4 mr-2" />
            分享邀请链接
          </el-button>
        </div>
      </div>
    </el-dialog>

    <!-- 编辑家庭信息对话框 -->
    <el-dialog
      v-model="showEditFamilyDialog"
      title="编辑家庭信息"
      width="500px"
    >
      <el-form :model="editFamilyForm" label-position="top">
        <el-form-item label="家庭名称">
          <el-input v-model="editFamilyForm.name" placeholder="请输入家庭名称" />
        </el-form-item>
        <el-form-item label="家庭描述">
          <el-input
            v-model="editFamilyForm.description"
            type="textarea"
            :rows="3"
            placeholder="请输入家庭描述（可选）"
          />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <div class="flex justify-end space-x-3">
          <el-button @click="showEditFamilyDialog = false">取消</el-button>
          <el-button type="primary" @click="saveFamilyInfo">保存</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  ArrowLeft, UserPlus, Home, Edit, Copy, RefreshCw,
  MoreVertical, QrCode, Share, User, Users, Baby
} from 'lucide-vue-next'
import { useUserStore, type UserRole } from '@/stores/user'
import { useHomeworkStore } from '@/stores/homework'

const router = useRouter()
const userStore = useUserStore()
const homeworkStore = useHomeworkStore()

// 对话框显示状态
const showInviteDialog = ref(false)
const showEditFamilyDialog = ref(false)

// 家庭成员列表（模拟数据）
const familyMembers = ref([
  {
    id: 'parent-1',
    name: '爸爸',
    phone: '13800138001',
    role: 'parent' as UserRole,
    joinDate: '2024-01-01'
  },
  {
    id: 'grandparent-1',
    name: '爷爷',
    phone: '13800138002',
    role: 'grandparent' as UserRole,
    joinDate: '2024-01-02'
  },
  {
    id: 'child-1',
    name: '小明',
    phone: '13800138003',
    role: 'child' as UserRole,
    joinDate: '2024-01-03'
  }
])

// 编辑家庭信息表单
const editFamilyForm = reactive({
  name: '',
  description: ''
})

// 家庭设置
const familySettings = reactive({
  allowGrandparentAssign: false,
  allowChildSubmit: true,
  homeworkReminder: true,
  showJoinDate: true,
  showAllHomework: false
})

// 获取进行中的作业数量
const getActiveHomeworkCount = () => {
  return homeworkStore.pendingHomework.length + homeworkStore.submittedHomework.length
}

// 获取家庭创建天数
const getDaysCreated = () => {
  // 模拟计算创建天数
  return Math.floor(Math.random() * 60) + 1
}

// 获取角色图标
const getRoleIcon = (role: UserRole) => {
  const icons = {
    parent: User,
    grandparent: Users,
    child: Baby
  }
  return icons[role]
}

// 获取角色颜色
const getRoleColor = (role: UserRole) => {
  const colors = {
    parent: { bg: 'bg-blue-100', text: 'text-blue-600' },
    grandparent: { bg: 'bg-green-100', text: 'text-green-600' },
    child: { bg: 'bg-yellow-100', text: 'text-yellow-600' }
  }
  return colors[role]
}

// 获取角色标签类型
const getRoleTagType = (role: UserRole) => {
  const types = {
    parent: 'primary',
    grandparent: 'success',
    child: 'warning'
  }
  return types[role] as any
}

// 获取角色文本
const getRoleText = (role: UserRole) => {
  const texts = {
    parent: '父母',
    grandparent: '祖父母',
    child: '儿童'
  }
  return texts[role]
}

// 格式化加入日期
const formatJoinDate = (dateStr: string) => {
  const date = new Date(dateStr)
  return `加入于 ${date.toLocaleDateString('zh-CN')}`
}

// 复制邀请码
const copyInviteCode = async () => {
  try {
    await navigator.clipboard.writeText(userStore.family?.inviteCode || '')
    ElMessage.success('邀请码已复制到剪贴板')
  } catch (error) {
    ElMessage.error('复制失败，请手动复制')
  }
}

// 刷新邀请码
const refreshInviteCode = () => {
  // 这里应该调用API刷新邀请码
  ElMessage.success('邀请码已刷新')
}

// 分享邀请链接
const shareInviteLink = () => {
  const inviteLink = `https://easyhomework.app/invite/${userStore.family?.inviteCode}`
  
  if (navigator.share) {
    navigator.share({
      title: '加入我的家庭',
      text: '邀请您加入我们的家庭作业管理平台',
      url: inviteLink
    })
  } else {
    // 降级到复制链接
    navigator.clipboard.writeText(inviteLink)
    ElMessage.success('邀请链接已复制到剪贴板')
  }
}

// 处理成员操作
const handleMemberAction = async (command: string, member: any) => {
  switch (command) {
    case 'edit':
      ElMessage.info('编辑权限功能开发中')
      break
    case 'remove':
      try {
        await ElMessageBox.confirm(
          `确定要移除成员 "${member.name}" 吗？`,
          '确认移除',
          {
            type: 'warning',
            confirmButtonText: '确定',
            cancelButtonText: '取消'
          }
        )
        
        // 这里应该调用API移除成员
        const index = familyMembers.value.findIndex(m => m.id === member.id)
        if (index > -1) {
          familyMembers.value.splice(index, 1)
        }
        
        ElMessage.success('成员已移除')
      } catch {
        // 用户取消操作
      }
      break
  }
}

// 保存家庭信息
const saveFamilyInfo = () => {
  // 这里应该调用API保存家庭信息
  ElMessage.success('家庭信息保存成功')
  showEditFamilyDialog.value = false
}

// 保存家庭设置
const saveFamilySettings = () => {
  // 这里应该调用API保存家庭设置
  ElMessage.success('家庭设置保存成功')
}

// 解散家庭
const handleDisbandFamily = async () => {
  try {
    await ElMessageBox.confirm(
      '解散家庭将删除所有作业数据和成员信息，此操作不可恢复。确定要继续吗？',
      '确认解散家庭',
      {
        type: 'error',
        confirmButtonText: '确定解散',
        cancelButtonText: '取消',
        confirmButtonClass: 'el-button--danger'
      }
    )
    
    // 这里应该调用API解散家庭
    ElMessage.success('家庭已解散')
    
    // 退出登录并跳转到登录页
    userStore.logout()
    router.push('/login')
  } catch {
    // 用户取消操作
  }
}

// 组件挂载时初始化数据
onMounted(() => {
  // 初始化编辑表单
  if (userStore.family) {
    editFamilyForm.name = userStore.family.name
    editFamilyForm.description = ''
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

.el-switch {
  --el-switch-on-color: #ff6b35;
}

/* 危险操作区域样式 */
.border-red-200 {
  border-color: #fecaca;
}

/* 成员项悬停效果 */
.hover\:bg-gray-50:hover {
  background-color: #f9fafb;
}
</style>