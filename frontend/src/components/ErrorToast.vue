<template>
  <div class="fixed top-4 right-4 z-50 space-y-2">
    <TransitionGroup
      name="toast"
      tag="div"
      class="space-y-2"
    >
      <div
        v-for="error in errors"
        :key="error.timestamp"
        class="bg-red-500 text-white px-4 py-3 rounded-lg shadow-lg max-w-sm flex items-center justify-between"
      >
        <div class="flex items-center space-x-2">
          <AlertCircle class="w-5 h-5 flex-shrink-0" />
          <div>
            <p class="font-medium text-sm">{{ error.message }}</p>
            <p v-if="error.code" class="text-xs opacity-75">错误代码: {{ error.code }}</p>
          </div>
        </div>
        <button
          @click="removeError(error.timestamp)"
          class="ml-2 text-white hover:text-gray-200 transition-colors"
        >
          <X class="w-4 h-4" />
        </button>
      </div>
    </TransitionGroup>
  </div>
</template>

<script setup lang="ts">
import { AlertCircle, X } from 'lucide-vue-next'
import { useGlobalError } from '../composables/useApi'

const { errors, removeError } = useGlobalError()
</script>

<style scoped>
.toast-enter-active,
.toast-leave-active {
  transition: all 0.3s ease;
}

.toast-enter-from {
  opacity: 0;
  transform: translateX(100%);
}

.toast-leave-to {
  opacity: 0;
  transform: translateX(100%);
}

.toast-move {
  transition: transform 0.3s ease;
}
</style>