<template>
  <div class="app-container">
    <!-- 顶栏 -->
    <header class="app-header">
      <div class="header-left">
        <button class="menu-btn" @click="showDrawer = true">
          <span class="menu-icon">☰</span>
        </button>
        <h1 class="header-title">RealTime Chat</h1>
      </div>
      <div class="header-right">
        <span class="status-dot" :class="wsStatus" :title="statusLabel"></span>
      </div>
    </header>

    <!-- 聊天区 -->
    <ChatHistory
      ref="chatHistoryRef"
      class="app-chat"
      :messages="messages"
      :is-thinking="isLLMThinking"
      :current-asr="currentASRText"
      :is-recording="isRecording"
      @touchstart="onTouchStart"
      @touchend="onTouchEnd"
      @play-audio="onPlayAudio"
    />

    <!-- 底部输入栏 -->
    <BottomBar
      :current-tab="currentTab"
      v-model:voice-mode="voiceMode"
      v-model:voice="voice"
      :voices="config.voices"
      :disabled="isLLMThinking"
      :ws-connected="wsStatus === 'connected'"
      :is-recording="isRecording"
      :current-asr-text="currentASRText"
      @send-text="sendText"
      @toggle-recording="toggleRecording"
      @send-end="sendEnd"
    />

    <!-- 左侧设置抽屉 -->
    <SettingsDrawer
      :visible="showDrawer"
      :current-tab="currentTab"
      @close="showDrawer = false"
      @switch-tab="switchTab"
    />

    <!-- 隐藏的音频播放器 -->
    <AudioPlayer ref="audioPlayerRef" />
  </div>
</template>

<script setup>
import { ref, watch, onMounted, onUnmounted, computed } from 'vue'
import config from './config.js'
import { VoiceChatWebSocket } from './utils/websocket.js'
import { AudioCapture } from './utils/audio-capture.js'

import ChatHistory from './components/ChatHistory.vue'
import BottomBar from './components/BottomBar.vue'
import SettingsDrawer from './components/SettingsDrawer.vue'
import AudioPlayer from './components/AudioPlayer.vue'

// ─── 状态 ───
const wsStatus = ref('disconnected')
const showDrawer = ref(false)
const currentTab = ref('text')
const voiceMode = ref(config.defaultVoiceMode)
const voice = ref(config.defaultVoice)
const speed = ref(config.defaultSpeed)

const isRecording = ref(false)
const isLLMThinking = ref(false)
const currentASRText = ref('')
const messages = ref([])
const audioPlayerRef = ref(null)
const chatHistoryRef = ref(null)

const currentAudioChunks = ref([])

const statusLabel = computed(() => {
  const map = {
    connecting: '连接中...',
    connected: '已连接',
    disconnected: '未连接',
    error: '连接错误',
  }
  return map[wsStatus.value] || wsStatus.value
})

// ─── 滑动切换 tab ───
let touchStartX = 0
let touchStartY = 0

function onTouchStart(e) {
  touchStartX = e.touches[0].clientX
  touchStartY = e.touches[0].clientY
}

function onTouchEnd(e) {
  const dx = e.changedTouches[0].clientX - touchStartX
  const dy = e.changedTouches[0].clientY - touchStartY
  if (Math.abs(dx) > 50 && Math.abs(dx) > Math.abs(dy)) {
    if (dx < 0 && currentTab.value === 'text') {
      switchTab('voice')
    } else if (dx > 0 && currentTab.value === 'voice') {
      switchTab('text')
    }
  }
}

function switchTab(tab) {
  currentTab.value = tab
}

// ─── WebSocket ───
const ws = new VoiceChatWebSocket({
  url: config.wsUrl,
  reconnectInterval: config.reconnectInterval,
})

ws.onStatusChange = (status) => {
  wsStatus.value = status
  if (status === 'connected') {
    if (voiceMode.value) ws.setMode('voice')
    ws.setVoice(voice.value)
    ws.setSpeed(speed.value)
  }
}

ws.onError = (msg) => {
  console.error('WS Error:', msg)
  wsStatus.value = 'error'
}

ws.onASRResult = (text, partial) => {
  currentASRText.value = text
  if (!partial && text) {
    messages.value.push({ role: 'user', content: text, type: 'user' })
    currentASRText.value = ''
    isLLMThinking.value = true
    currentAudioChunks.value = []
    messages.value.push({
      role: 'assistant', content: '', type: 'assistant',
      streaming: true, reasoning: '', reasoningDone: false,
    })
  }
}

ws.onLLMReasoningDelta = (text) => {
  const last = messages.value[messages.value.length - 1]
  if (last && last.type === 'assistant') {
    if (!last.reasoning) last.reasoning = ''
    last.reasoning += text
    last.reasoningDone = false
  }
}

ws.onLLMDelta = (text) => {
  const last = messages.value[messages.value.length - 1]
  if (last && last.type === 'assistant') {
    if (last.reasoning && !last.reasoningDone) {
      last.reasoningDone = true
    }
    last.content += text
  }
}

ws.onLLMText = (text) => {
  isLLMThinking.value = false
  const last = messages.value[messages.value.length - 1]
  if (last && last.type === 'assistant') {
    last.content = text
    last.streaming = false
    if (last.reasoning) last.reasoningDone = true
    if (currentAudioChunks.value.length > 0) {
      last.audioChunks = [...currentAudioChunks.value]
      currentAudioChunks.value = []
    }
  }
}

ws.onTTSAudio = (pcmData) => {
  currentAudioChunks.value.push(pcmData)
  if (audioPlayerRef.value) {
    audioPlayerRef.value.addChunk(pcmData)
  }
}

ws.onTTSEnd = () => {}

function onPlayAudio(audioChunks) {
  if (!audioPlayerRef.value || !audioChunks || audioChunks.length === 0) return
  audioPlayerRef.value.stop()
  for (const chunk of audioChunks) {
    audioPlayerRef.value.addChunk(chunk)
  }
}

// ─── 语音模式同步 ───
watch(voiceMode, (val) => {
  ws.setMode(val ? 'voice' : 'text')
})

watch(voice, (val) => {
  ws.setVoice(val)
})

// ─── 音频采集 ───
let audioCapture = null

function toggleRecording() {
  if (isRecording.value) {
    stopRecording()
  } else {
    startRecording()
  }
}

function startRecording() {
  audioCapture = new AudioCapture({
    sampleRate: config.audio.micSampleRate,
    chunkMs: config.audio.micChunkMs,
    onChunk: (int16Buffer) => {
      ws.sendAudio(int16Buffer)
    },
    onError: (err) => {
      console.error('Mic error:', err)
      if (err.name === 'NotAllowedError') {
        alert('请允许麦克风权限以使用语音输入')
      }
    },
    onStateChange: (recording) => {
      isRecording.value = recording
    },
  })
  audioCapture.start()
}

function stopRecording() {
  if (audioCapture) {
    audioCapture.stop()
    audioCapture = null
  }
}

function sendEnd() {
  ws.sendEnd()
}

function sendText(text) {
  if (!ws.connected) {
    wsStatus.value = 'connecting'
    ws.connect()
    return
  }
  messages.value.push({ role: 'user', content: text, type: 'user' })
  isLLMThinking.value = true
  currentAudioChunks.value = []
  messages.value.push({
    role: 'assistant', content: '', type: 'assistant',
    streaming: true, reasoning: '', reasoningDone: false,
  })
  ws.sendText(text)
}

// ─── 生命周期 ───
onMounted(() => {
  ws.connect()
})

onUnmounted(() => {
  if (audioCapture) audioCapture.stop()
  ws.disconnect()
})
</script>

<style>
/* ─── Reset & Global ─── */
*,
*::before,
*::after {
  box-sizing: border-box;
  margin: 0;
  padding: 0;
}

html, body {
  height: 100%;
  overflow: hidden;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC',
    'Hiragino Sans GB', 'Microsoft YaHei', 'Helvetica Neue', Helvetica, Arial, sans-serif;
  background: #f0f0f0;
  color: #333;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}

#app { height: 100%; }

.app-container {
  display: flex;
  flex-direction: column;
  height: 100%;
  max-width: 768px;
  margin: 0 auto;
  background: #f5f5f5;
  position: relative;
  overflow: hidden;
  box-shadow: 0 0 40px rgba(0, 0, 0, 0.06);
}

/* ─── 顶栏 ─── */
.app-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 48px;
  padding: 0 12px;
  background: #fff;
  border-bottom: 1px solid #eee;
  flex-shrink: 0;
  z-index: 10;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.menu-btn {
  width: 34px;
  height: 34px;
  border: none;
  background: transparent;
  border-radius: 50%;
  cursor: pointer;
  font-size: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: background 0.2s;
  color: #555;
  line-height: 1;
}

.menu-btn:hover { background: #f0f0f0; }

.menu-icon { line-height: 1; }

.header-title {
  font-size: 17px;
  font-weight: 600;
  color: #333;
  letter-spacing: 0.5px;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 6px;
}

.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.status-dot.connected     { background: #52c41a; }
.status-dot.connecting    { background: #faad14; animation: dotPulse 1s infinite; }
.status-dot.disconnected  { background: #d9d9d9; }
.status-dot.error         { background: #ff4d4f; }

@keyframes dotPulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.3; }
}

/* ─── 聊天区 ─── */
.app-chat {
  flex: 1;
  overflow-y: auto;
  min-height: 0;
}

/* ─── 手机端 ─── */
@media (max-width: 768px) {
  .app-container {
    max-width: 100%;
    box-shadow: none;
  }

  .app-header {
    height: 44px;
    padding: 0 8px;
  }

  .header-title {
    font-size: 16px;
  }
}
</style>
