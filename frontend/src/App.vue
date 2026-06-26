<template>
  <div class="app">
    <header>
      <h1>RealTime Chat</h1>
      <span class="subtitle">实时语音对话</span>
    </header>

    <StatusBar :status="wsStatus" @reconnect="reconnect" />

    <main>
      <!-- 控制栏 -->
      <div class="control-bar">
        <InputModeSelector v-model="inputMode" />
        <VoiceModeToggle v-model="voiceMode" />
        <VoiceSelector
          v-if="voiceMode"
          v-model="voice"
          @change="onVoiceChange"
        />
      </div>

      <!-- 输入区 -->
      <section class="input-area">
        <MicRecorder
          v-if="inputMode === 'voice'"
          :ws-status="wsStatus"
          :recording="isRecording"
          :current-asr-text="currentASRText"
          @toggle-recording="toggleRecording"
          @send-end="sendEnd"
        />
        <TextInput
          v-else
          :disabled="isLLMThinking"
          @send="sendText"
        />
      </section>

      <!-- 对话历史 -->
      <ChatHistory
        ref="chatHistoryRef"
        :messages="messages"
        :llm-delta="llmDeltaText"
        :is-thinking="isLLMThinking"
        :current-asr="currentASRText"
        :is-recording="isRecording"
      />

      <!-- 隐藏的音频播放器（自动播放 TTS） -->
      <AudioPlayer ref="audioPlayerRef" />
    </main>
  </div>
</template>

<script setup>
import { ref, reactive, watch, computed, onMounted, onUnmounted } from 'vue'
import config from './config.js'
import { VoiceChatWebSocket } from './utils/websocket.js'
import { AudioCapture } from './utils/audio-capture.js'
import { AudioPlayback } from './utils/audio-playback.js'

import StatusBar from './components/StatusBar.vue'
import InputModeSelector from './components/InputModeSelector.vue'
import VoiceModeToggle from './components/VoiceModeToggle.vue'
import VoiceSelector from './components/VoiceSelector.vue'
import MicRecorder from './components/MicRecorder.vue'
import TextInput from './components/TextInput.vue'
import ChatHistory from './components/ChatHistory.vue'
import AudioPlayer from './components/AudioPlayer.vue'

// ─── 状态 ───
const wsStatus = ref('disconnected') // 'connecting'|'connected'|'disconnected'|'error'
const inputMode = ref(config.defaultInputMode)
const voiceMode = ref(config.defaultVoiceMode)
const voice = ref(config.defaultVoice)
const speed = ref(config.defaultSpeed)

const isRecording = ref(false)
const isLLMThinking = ref(false)
const currentASRText = ref('')
const llmDeltaText = ref('')
const messages = ref([]) // { role, content, type, reasoning, streaming, reasoningDone }
const audioPlayerRef = ref(null)
const chatHistoryRef = ref(null)

// ─── WebSocket ───
const ws = new VoiceChatWebSocket({
  url: config.wsUrl,
  reconnectInterval: config.reconnectInterval,
})

ws.onStatusChange = (status) => {
  wsStatus.value = status
  if (status === 'connected') {
    // 恢复之前的设置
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
    // ASR 最终结果 → 作为用户消息
    messages.value.push({ role: 'user', content: text, type: 'user' })
    currentASRText.value = ''
    isLLMThinking.value = true
    llmDeltaText.value = ''
    // 创建助手消息占位
    messages.value.push({ role: 'assistant', content: '', type: 'assistant', streaming: true, reasoning: '' })
  }
}

ws.onLLMReasoningDelta = (text) => {
  // 更新最后一条 assistant 消息的思考过程
  const last = messages.value[messages.value.length - 1]
  if (last && last.type === 'assistant') {
    if (!last.reasoning) last.reasoning = ''
    last.reasoning += text
    last.reasoningDone = false
  }
}

ws.onLLMDelta = (text) => {
  llmDeltaText.value += text
  // 更新最后一条 assistant 消息
  const last = messages.value[messages.value.length - 1]
  if (last && last.type === 'assistant') {
    // 第一条 content 到来时，标记思考完成
    if (last.reasoning && !last.reasoningDone) {
      last.reasoningDone = true
    }
    last.content += text
  }
}

ws.onLLMText = (text) => {
  isLLMThinking.value = false
  // 固定化最后一条 assistant 消息
  const last = messages.value[messages.value.length - 1]
  if (last && last.type === 'assistant') {
    last.content = text
    last.streaming = false
    if (last.reasoning) {
      last.reasoningDone = true
    }
  }
  llmDeltaText.value = ''
}

ws.onTTSAudio = (pcmData) => {
  if (audioPlayerRef.value) {
    audioPlayerRef.value.addChunk(pcmData)
  }
}

ws.onTTSEnd = () => {
  // TTS 播放完毕
}

// ─── 监听语音模式变化，同步到后端 ───
watch(voiceMode, (val) => {
  ws.setMode(val ? 'voice' : 'text')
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
    // 未连接时尝试自动重连
    wsStatus.value = 'connecting'
    ws.connect()
    alert('正在连接服务器，请稍后再发送')
    return
  }
  // 添加用户消息
  messages.value.push({ role: 'user', content: text, type: 'user' })
  // 创建助手消息占位
  isLLMThinking.value = true
  llmDeltaText.value = ''
  messages.value.push({ role: 'assistant', content: '', type: 'assistant', streaming: true, reasoning: '' })
  // 发送
  ws.sendText(text)
}

function onVoiceChange(newVoice) {
  ws.setVoice(newVoice)
}

function reconnect() {
  ws.connect()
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
/* ─── 全局样式 ─── */
*,
*::before,
*::after {
  box-sizing: border-box;
  margin: 0;
  padding: 0;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC',
    'Hiragino Sans GB', 'Microsoft YaHei', 'Helvetica Neue', Helvetica, Arial, sans-serif;
  background: #f0f2f5;
  color: #333;
  min-height: 100vh;
  min-height: 100dvh;
  -webkit-font-smoothing: antialiased;
}

/* ─── App 布局 ─── */
.app {
  max-width: 720px;
  margin: 0 auto;
  padding: 16px;
  display: flex;
  flex-direction: column;
  min-height: 100vh;
  min-height: 100dvh;
}

header {
  text-align: center;
  margin-bottom: 8px;
}

header h1 {
  font-size: 22px;
  color: #4a6cf7;
  letter-spacing: 1px;
}

header .subtitle {
  font-size: 12px;
  color: #999;
}

main {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-height: 0;
}

/* ─── 控制栏 ─── */
.control-bar {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
  padding: 8px;
  background: #fff;
  border-radius: 10px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
}

.input-area {
  flex-shrink: 0;
}

/* ─── 手机端 ─── */
@media (max-width: 768px) {
  .app {
    padding: 8px;
  }

  header h1 {
    font-size: 18px;
  }

  .control-bar {
    padding: 6px;
    gap: 6px;
  }
}
</style>
