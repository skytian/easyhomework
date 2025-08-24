<template>
  <Transition name="loading">
    <div
      v-if="loading"
      class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50"
    >
      <div class="bg-white rounded-lg p-6 flex flex-col items-center space-y-4 shadow-xl">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-500"></div>
        <p class="text-gray-700 font-medium">{{ message }}</p>
      </div>
    </div>
  </Transition>
</template>

<script setup lang="ts">
import { useGlobalLoading } from '../composables/useApi'

interface Props {
  message?: string
}

withDefaults(defineProps<Props>(), {
  message: '加载中...'
})

const { loading } = useGlobalLoading()
</script>

<style scoped>
.loading-enter-active,
.loading-leave-active {
  transition: opacity 0.3s ease;
}

.loading-enter-from,
.loading-leave-to {
  opacity: 0;
}
</style>