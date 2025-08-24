<template>
  <div class="accessibility-enhancer">
    <!-- 适老化工具栏 -->
    <div 
      v-if="userStore.userRole === 'grandparent'" 
      class="accessibility-toolbar fixed bottom-6 right-6 z-50 bg-white rounded-lg shadow-lg p-3 border-2 border-green-200"
    >
      <div class="flex flex-col space-y-2">
        <!-- 字体大小调节 -->
        <div class="flex items-center space-x-2">
          <Type class="w-5 h-5 text-green-600" />
          <span class="text-sm font-medium">字体</span>
          <div class="flex space-x-1">
            <button 
              @click="decreaseFontSize"
              class="w-8 h-8 bg-green-100 hover:bg-green-200 rounded text-green-700 font-bold transition-colors"
              :disabled="fontSize <= 1"
            >
              A-
            </button>
            <button 
              @click="increaseFontSize"
              class="w-8 h-8 bg-green-100 hover:bg-green-200 rounded text-green-700 font-bold transition-colors"
              :disabled="fontSize >= 1.5"
            >
              A+
            </button>
          </div>
        </div>
        
        <!-- 高对比度切换 -->
        <div class="flex items-center space-x-2">
          <Contrast class="w-5 h-5 text-green-600" />
          <span class="text-sm font-medium">对比度</span>
          <button 
            @click="toggleHighContrast"
            :class="[
              'w-12 h-6 rounded-full transition-colors relative',
              highContrast ? 'bg-green-500' : 'bg-gray-300'
            ]"
          >
            <div 
              :class="[
                'w-5 h-5 bg-white rounded-full absolute top-0.5 transition-transform',
                highContrast ? 'translate-x-6' : 'translate-x-0.5'
              ]"
            ></div>
          </button>
        </div>
        
        <!-- 语音播报 -->
        <div class="flex items-center space-x-2">
          <Volume2 class="w-5 h-5 text-green-600" />
          <span class="text-sm font-medium">语音</span>
          <button 
            @click="toggleVoiceAssistant"
            :class="[
              'w-12 h-6 rounded-full transition-colors relative',
              voiceEnabled ? 'bg-green-500' : 'bg-gray-300'
            ]"
          >
            <div 
              :class="[
                'w-5 h-5 bg-white rounded-full absolute top-0.5 transition-transform',
                voiceEnabled ? 'translate-x-6' : 'translate-x-0.5'
              ]"
            ></div>
          </button>
        </div>
        
        <!-- 简化模式 -->
        <div class="flex items-center space-x-2">
          <Minimize2 class="w-5 h-5 text-green-600" />
          <span class="text-sm font-medium">简化</span>
          <button 
            @click="toggleSimpleMode"
            :class="[
              'w-12 h-6 rounded-full transition-colors relative',
              simpleMode ? 'bg-green-500' : 'bg-gray-300'
            ]"
          >
            <div 
              :class="[
                'w-5 h-5 bg-white rounded-full absolute top-0.5 transition-transform',
                simpleMode ? 'translate-x-6' : 'translate-x-0.5'
              ]"
            ></div>
          </button>
        </div>
      </div>
    </div>
    
    <!-- 语音助手提示 -->
    <div 
      v-if="voiceEnabled && showVoiceTip"
      class="voice-tip fixed bottom-20 left-4 right-4 bg-green-50 border-2 border-green-200 rounded-lg p-4 z-40"
    >
      <div class="flex items-center space-x-3">
        <div class="w-3 h-3 bg-green-500 rounded-full animate-pulse"></div>
        <span class="text-green-800 font-medium">{{ voiceTipText }}</span>
        <button 
          @click="hideVoiceTip"
          class="ml-auto text-green-600 hover:text-green-800"
        >
          <X class="w-5 h-5" />
        </button>
      </div>
    </div>
    
    <!-- 操作指引 -->
    <div 
      v-if="userStore.userRole === 'grandparent' && showGuide"
      class="operation-guide fixed inset-0 bg-black bg-opacity-50 z-50 flex items-center justify-center p-4"
      @click="hideGuide"
    >
      <div 
        class="bg-white rounded-xl p-6 max-w-md w-full"
        @click.stop
      >
        <div class="text-center mb-4">
          <HelpCircle class="w-12 h-12 text-green-500 mx-auto mb-2" />
          <h3 class="text-xl font-bold text-gray-800">操作指引</h3>
        </div>
        
        <div class="space-y-3 text-left">
          <div class="flex items-start space-x-3">
            <div class="w-6 h-6 bg-green-100 rounded-full flex items-center justify-center flex-shrink-0 mt-0.5">
              <span class="text-green-600 text-sm font-bold">1</span>
            </div>
            <p class="text-gray-700">点击右上角工具栏可以调整字体大小和对比度</p>
          </div>
          
          <div class="flex items-start space-x-3">
            <div class="w-6 h-6 bg-green-100 rounded-full flex items-center justify-center flex-shrink-0 mt-0.5">
              <span class="text-green-600 text-sm font-bold">2</span>
            </div>
            <p class="text-gray-700">开启语音功能后，系统会朗读重要信息</p>
          </div>
          
          <div class="flex items-start space-x-3">
            <div class="w-6 h-6 bg-green-100 rounded-full flex items-center justify-center flex-shrink-0 mt-0.5">
              <span class="text-green-600 text-sm font-bold">3</span>
            </div>
            <p class="text-gray-700">简化模式会隐藏不常用的功能，让界面更清爽</p>
          </div>
          
          <div class="flex items-start space-x-3">
            <div class="w-6 h-6 bg-green-100 rounded-full flex items-center justify-center flex-shrink-0 mt-0.5">
              <span class="text-green-600 text-sm font-bold">4</span>
            </div>
            <p class="text-gray-700">遇到问题时，可以联系孩子的父母寻求帮助</p>
          </div>
        </div>
        
        <div class="mt-6 flex space-x-3">
          <button 
            @click="hideGuide"
            class="flex-1 bg-green-500 text-white py-3 px-4 rounded-lg font-medium hover:bg-green-600 transition-colors"
          >
            我知道了
          </button>
          <button 
            @click="dontShowAgain"
            class="flex-1 bg-gray-200 text-gray-700 py-3 px-4 rounded-lg font-medium hover:bg-gray-300 transition-colors"
          >
            不再显示
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { 
  Type, Contrast, Volume2, Minimize2, 
  HelpCircle, X 
} from 'lucide-vue-next'
import { useUserStore } from '@/stores/user'
import { ElMessage } from 'element-plus'

const userStore = useUserStore()

// 适老化设置状态
const fontSize = ref(1) // 字体大小倍数
const highContrast = ref(false) // 高对比度模式
const voiceEnabled = ref(false) // 语音助手
const simpleMode = ref(false) // 简化模式
const showGuide = ref(false) // 显示操作指引
const showVoiceTip = ref(false) // 显示语音提示
const voiceTipText = ref('')

// 语音合成实例
let speechSynthesis: SpeechSynthesis | null = null
let currentUtterance: SpeechSynthesisUtterance | null = null

// 初始化语音功能
const initSpeech = () => {
  if ('speechSynthesis' in window) {
    speechSynthesis = window.speechSynthesis
  }
}

// 语音播报函数
const speak = (text: string) => {
  if (!voiceEnabled.value || !speechSynthesis) return
  
  // 停止当前播报
  speechSynthesis.cancel()
  
  currentUtterance = new SpeechSynthesisUtterance(text)
  currentUtterance.lang = 'zh-CN'
  currentUtterance.rate = 0.8 // 稍慢的语速
  currentUtterance.pitch = 1
  currentUtterance.volume = 0.8
  
  speechSynthesis.speak(currentUtterance)
}

// 字体大小调节
const increaseFontSize = () => {
  if (fontSize.value < 1.5) {
    fontSize.value += 0.1
    updateFontSize()
    speak('字体已放大')
  }
}

const decreaseFontSize = () => {
  if (fontSize.value > 1) {
    fontSize.value -= 0.1
    updateFontSize()
    speak('字体已缩小')
  }
}

const updateFontSize = () => {
  document.documentElement.style.setProperty('--accessibility-font-scale', fontSize.value.toString())
  saveSettings()
}

// 高对比度切换
const toggleHighContrast = () => {
  highContrast.value = !highContrast.value
  
  if (highContrast.value) {
    document.body.classList.add('high-contrast')
    speak('已开启高对比度模式')
  } else {
    document.body.classList.remove('high-contrast')
    speak('已关闭高对比度模式')
  }
  
  saveSettings()
}

// 语音助手切换
const toggleVoiceAssistant = () => {
  voiceEnabled.value = !voiceEnabled.value
  
  if (voiceEnabled.value) {
    speak('语音助手已开启，我会为您朗读重要信息')
    showVoiceTip.value = true
    voiceTipText.value = '语音助手已开启，点击任意按钮都会有语音提示'
  } else {
    showVoiceTip.value = false
    if (speechSynthesis) {
      speechSynthesis.cancel()
    }
  }
  
  saveSettings()
}

// 简化模式切换
const toggleSimpleMode = () => {
  simpleMode.value = !simpleMode.value
  
  if (simpleMode.value) {
    document.body.classList.add('simple-mode')
    speak('已开启简化模式，界面更加清爽')
  } else {
    document.body.classList.remove('simple-mode')
    speak('已关闭简化模式')
  }
  
  saveSettings()
}

// 隐藏语音提示
const hideVoiceTip = () => {
  showVoiceTip.value = false
}

// 显示操作指引
const showOperationGuide = () => {
  showGuide.value = true
  speak('正在显示操作指引')
}

// 隐藏操作指引
const hideGuide = () => {
  showGuide.value = false
}

// 不再显示指引
const dontShowAgain = () => {
  localStorage.setItem('accessibility_guide_shown', 'true')
  hideGuide()
}

// 保存设置到本地存储
const saveSettings = () => {
  const settings = {
    fontSize: fontSize.value,
    highContrast: highContrast.value,
    voiceEnabled: voiceEnabled.value,
    simpleMode: simpleMode.value
  }
  localStorage.setItem('accessibility_settings', JSON.stringify(settings))
}

// 加载设置
const loadSettings = () => {
  const saved = localStorage.getItem('accessibility_settings')
  if (saved) {
    try {
      const settings = JSON.parse(saved)
      fontSize.value = settings.fontSize || 1
      highContrast.value = settings.highContrast || false
      voiceEnabled.value = settings.voiceEnabled || false
      simpleMode.value = settings.simpleMode || false
      
      // 应用设置
      updateFontSize()
      if (highContrast.value) {
        document.body.classList.add('high-contrast')
      }
      if (simpleMode.value) {
        document.body.classList.add('simple-mode')
      }
    } catch (error) {
      console.error('Failed to load accessibility settings:', error)
    }
  }
}

// 监听角色变化
watch(() => userStore.userRole, (newRole) => {
  if (newRole === 'grandparent') {
    // 检查是否需要显示操作指引
    const guideShown = localStorage.getItem('accessibility_guide_shown')
    if (!guideShown) {
      setTimeout(() => {
        showOperationGuide()
      }, 1000)
    }
  }
})

// 组件挂载时初始化
onMounted(() => {
  initSpeech()
  loadSettings()
  
  // 如果是祖父母角色，检查是否需要显示指引
  if (userStore.userRole === 'grandparent') {
    const guideShown = localStorage.getItem('accessibility_guide_shown')
    if (!guideShown) {
      setTimeout(() => {
        showOperationGuide()
      }, 1000)
    }
  }
})

// 暴露给父组件的方法
defineExpose({
  speak,
  showOperationGuide
})
</script>

<style scoped>
/* 适老化工具栏样式 */
.accessibility-toolbar {
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
}

.accessibility-toolbar button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/* 语音提示动画 */
.voice-tip {
  animation: slideInUp 0.3s ease-out;
}

@keyframes slideInUp {
  from {
    transform: translateY(100%);
    opacity: 0;
  }
  to {
    transform: translateY(0);
    opacity: 1;
  }
}

/* 操作指引遮罩 */
.operation-guide {
  backdrop-filter: blur(4px);
  -webkit-backdrop-filter: blur(4px);
}
</style>

<style>
/* 全局适老化样式 */
:root {
  --accessibility-font-scale: 1;
}

/* 字体缩放 */
.role-grandparent * {
  font-size: calc(var(--theme-font-base) * var(--accessibility-font-scale, 1)) !important;
}

/* 高对比度模式 */
body.high-contrast {
  background-color: #000000 !important;
  color: #FFFFFF !important;
}

body.high-contrast .el-card {
  background-color: #1a1a1a !important;
  border-color: #333333 !important;
  color: #FFFFFF !important;
}

body.high-contrast .el-button--primary {
  background-color: #FFFF00 !important;
  color: #000000 !important;
  border-color: #FFFF00 !important;
}

body.high-contrast .el-button {
  background-color: #333333 !important;
  color: #FFFFFF !important;
  border-color: #666666 !important;
}

body.high-contrast .bg-white {
  background-color: #1a1a1a !important;
}

body.high-contrast .text-gray-800,
body.high-contrast .text-gray-700,
body.high-contrast .text-gray-600 {
  color: #FFFFFF !important;
}

/* 简化模式 */
body.simple-mode .advanced-feature {
  display: none !important;
}

body.simple-mode .secondary-action {
  display: none !important;
}

body.simple-mode .complex-layout {
  grid-template-columns: 1fr !important;
}
</style>