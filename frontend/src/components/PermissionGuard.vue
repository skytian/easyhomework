<template>
  <div v-if="hasAccess">
    <slot />
  </div>
  <div v-else-if="showFallback" class="permission-denied">
    <div class="text-center py-8">
      <div class="w-16 h-16 mx-auto mb-4 bg-gray-100 rounded-full flex items-center justify-center">
        <Lock class="w-8 h-8 text-gray-400" />
      </div>
      <h3 class="text-lg font-medium text-gray-900 mb-2">{{ fallbackTitle }}</h3>
      <p class="text-gray-500">{{ fallbackMessage }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Lock } from 'lucide-vue-next'
import { useRoleTheme } from '@/composables/useRoleTheme'
import { useUserStore } from '@/stores/user'

interface Props {
  // 权限类型
  type: 'pages' | 'features' | 'actions'
  // 权限键名
  permission: string
  // 是否显示无权限提示
  showFallback?: boolean
  // 自定义无权限标题
  fallbackTitle?: string
  // 自定义无权限消息
  fallbackMessage?: string
}

const props = withDefaults(defineProps<Props>(), {
  showFallback: true,
  fallbackTitle: '权限不足',
  fallbackMessage: '您当前的角色无法访问此功能'
})

const { hasPermission } = useRoleTheme()
const userStore = useUserStore()

// 检查是否有访问权限
const hasAccess = computed(() => {
  return hasPermission(props.type, props.permission)
})

// 根据角色生成更友好的提示信息
const fallbackTitle = computed(() => {
  if (props.fallbackTitle !== '权限不足') {
    return props.fallbackTitle
  }
  
  const role = userStore.userRole
  switch (role) {
    case 'child':
      return '小朋友暂时不能使用这个功能哦'
    case 'grandparent':
      return '此功能需要父母操作'
    default:
      return '权限不足'
  }
})

const fallbackMessage = computed(() => {
  if (props.fallbackMessage !== '您当前的角色无法访问此功能') {
    return props.fallbackMessage
  }
  
  const role = userStore.userRole
  switch (role) {
    case 'child':
      return '请让爸爸妈妈来帮助你操作这个功能'
    case 'grandparent':
      return '这个功能需要父母角色才能使用，请联系孩子的父母'
    default:
      return '您当前的角色无法访问此功能'
  }
})
</script>

<style scoped>
.permission-denied {
  @apply min-h-[200px] flex items-center justify-center;
}
</style>