<template>
  <div class="min-h-screen bg-gradient-to-br from-orange-50 to-blue-50 flex items-center justify-center p-4">
    <div class="w-full max-w-md">
      <!-- Logo和标题 -->
      <div class="text-center mb-8">
        <div class="w-20 h-20 bg-gradient-to-r from-orange-400 to-blue-500 rounded-full mx-auto mb-4 flex items-center justify-center">
          <BookOpen class="w-10 h-10 text-white" />
        </div>
        <h1 class="text-2xl font-bold text-gray-800 mb-2">家庭作业管理平台</h1>
        <p class="text-gray-600">连接家庭，共同成长</p>
      </div>

      <!-- 登录表单 -->
      <div class="bg-white rounded-2xl shadow-xl p-6">
        <el-form
          ref="loginFormRef"
          :model="loginForm"
          :rules="loginRules"
          label-position="top"
          class="space-y-4"
        >
          <!-- 角色选择 -->
          <div class="mb-6">
            <label class="block text-sm font-medium text-gray-700 mb-3">选择角色</label>
            <div class="grid grid-cols-3 gap-3">
              <div
                v-for="role in roles"
                :key="role.value"
                @click="selectRole(role.value)"
                :class="[
                  'p-4 rounded-xl border-2 cursor-pointer transition-all duration-200 text-center',
                  selectedRole === role.value
                    ? 'border-orange-400 bg-orange-50 shadow-md'
                    : 'border-gray-200 hover:border-gray-300 hover:shadow-sm'
                ]"
              >
                <component :is="role.icon" :class="[
                  'w-8 h-8 mx-auto mb-2',
                  selectedRole === role.value ? 'text-orange-500' : 'text-gray-400'
                ]" />
                <div :class="[
                  'text-sm font-medium',
                  selectedRole === role.value ? 'text-orange-700' : 'text-gray-600'
                ]">{{ role.label }}</div>
              </div>
            </div>
          </div>

          <!-- 手机号输入 -->
          <el-form-item label="手机号" prop="phone">
            <el-input
              v-model="loginForm.phone"
              placeholder="请输入手机号"
              size="large"
              :prefix-icon="Phone"
              maxlength="11"
              show-word-limit
            />
          </el-form-item>

          <!-- 密码输入 -->
          <el-form-item label="密码" prop="password">
            <el-input
              v-model="loginForm.password"
              type="password"
              placeholder="请输入密码"
              size="large"
              :prefix-icon="Lock"
              show-password
            />
          </el-form-item>

          <!-- 登录按钮 -->
          <el-button
            type="primary"
            size="large"
            :loading="loading"
            @click="handleLogin"
            class="w-full mt-6 bg-gradient-to-r from-orange-400 to-blue-500 border-none"
            style="height: 48px; font-size: 16px;"
          >
            {{ loading ? '登录中...' : '登录' }}
          </el-button>
        </el-form>

        <!-- 快速登录提示 -->
        <div class="mt-6 p-4 bg-gray-50 rounded-lg">
          <h3 class="text-sm font-medium text-gray-700 mb-2">快速体验</h3>
          <div class="space-y-1 text-xs text-gray-600">
            <div>父母账号：13800138001 / 123456</div>
            <div>祖父母账号：13800138002 / 123456</div>
            <div>儿童账号：13800138003 / 123456</div>
          </div>
        </div>
      </div>

      <!-- 底部链接 -->
      <div class="text-center mt-6 space-y-2">
        <div class="text-sm text-gray-500">
          还没有账号？
          <a href="#" class="text-orange-500 hover:text-orange-600">立即注册</a>
        </div>
        <div class="text-xs text-gray-400">
          使用即表示同意
          <a href="#" class="text-orange-500 hover:text-orange-600">用户协议</a>
          和
          <a href="#" class="text-orange-500 hover:text-orange-600">隐私政策</a>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { BookOpen, Phone, Lock, User, Users, Baby } from 'lucide-vue-next'
import { useUserStore, type UserRole } from '@/stores/user'

const router = useRouter()
const userStore = useUserStore()

// 表单引用
const loginFormRef = ref<FormInstance>()

// 加载状态
const loading = ref(false)

// 选中的角色
const selectedRole = ref<UserRole>('parent')

// 角色配置
const roles = [
  { value: 'parent' as UserRole, label: '父母', icon: User },
  { value: 'grandparent' as UserRole, label: '祖父母', icon: Users },
  { value: 'child' as UserRole, label: '儿童', icon: Baby }
]

// 登录表单数据
const loginForm = reactive({
  phone: '',
  password: ''
})

// 表单验证规则
const loginRules: FormRules = {
  phone: [
    { required: true, message: '请输入手机号', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码长度不能少于6位', trigger: 'blur' }
  ]
}

// 选择角色
const selectRole = (role: UserRole) => {
  selectedRole.value = role
  
  // 根据角色自动填充演示账号
  switch (role) {
    case 'parent':
      loginForm.phone = '13800138001'
      break
    case 'grandparent':
      loginForm.phone = '13800138002'
      break
    case 'child':
      loginForm.phone = '13800138003'
      break
  }
  loginForm.password = '123456'
}

// 处理登录
const handleLogin = async () => {
  if (!loginFormRef.value) return
  
  try {
    // 表单验证
    await loginFormRef.value.validate()
    
    loading.value = true
    
    // 调用登录接口
    const result = await userStore.login(
      loginForm.phone,
      loginForm.password,
      selectedRole.value
    )
    
    if (result.success) {
      ElMessage.success('登录成功！')
      
      // 跳转到首页
      await router.push('/')
    } else {
      ElMessage.error(result.error || '登录失败')
    }
  } catch (error) {
    console.error('Login error:', error)
    ElMessage.error('登录过程中发生错误')
  } finally {
    loading.value = false
  }
}

// 初始化默认选择父母角色
selectRole('parent')
</script>

<style scoped>
/* 自定义样式 */
.el-form-item {
  margin-bottom: 20px;
}

.el-input {
  --el-input-border-radius: 8px;
}

.el-button {
  border-radius: 8px;
}

/* 角色选择卡片动画 */
.role-card {
  transition: all 0.2s ease-in-out;
}

.role-card:hover {
  transform: translateY(-2px);
}
</style>