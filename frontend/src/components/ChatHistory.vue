<template>
  <div
    class="chat-history"
    ref="containerRef"
    @touchstart.passive="$emit('touchstart', $event)"
    @touchend.passive="$emit('touchend', $event)"
  >
    <!-- 空态 -->
    <div v-if="messages.length === 0 && !isRecording && !isThinking" class="empty-state">
      <div class="empty-icon">👋</div>
      <div class="empty-title">欢迎使用 RealTime Chat</div>
      <div class="empty-hint">选择文字或语音 Tab 开始对话</div>
    </div>

    <!-- 消息列表 -->
    <div
      v-for="(msg, idx) in messages"
      :key="idx"
      class="message-row"
      :class="msg.role"
    >
      <!-- 助手头像 -->
      <div v-if="msg.role === 'assistant'" class="avatar assistant-avatar">
        <span class="avatar-text">AI</span>
      </div>

      <div class="bubble-wrapper" :class="msg.role">
        <!-- 思考过程（可折叠） -->
        <div
          v-if="msg.reasoning"
          class="reasoning-section"
          :class="{ collapsed: msg.reasoningDone && !reasoningExpanded[idx] }"
        >
          <div class="reasoning-header" @click="toggleReasoning(idx)">
            <span class="reasoning-icon">{{ msg.reasoningDone ? '🧠' : '💭' }}</span>
            <span class="reasoning-label">
              {{ msg.reasoningDone ? '思考过程' : '正在思考...' }}
            </span>
            <span class="reasoning-arrow">{{ reasoningExpanded[idx] ? '▾' : '▸' }}</span>
          </div>
          <div class="reasoning-content">{{ msg.reasoning }}</div>
        </div>

        <!-- 正文气泡 -->
        <div class="bubble" :class="msg.role">
          <div v-if="msg.content" class="content">{{ msg.content }}</div>
          <span v-if="msg.streaming && !msg.content" class="streaming-cursor">|</span>
        </div>

        <!-- 音频播放按钮（助手消息有音频时显示） -->
        <button
          v-if="msg.role === 'assistant' && !msg.streaming && msg.audioChunks && msg.audioChunks.length > 0"
          class="play-audio-btn"
          @click="$emit('play-audio', msg.audioChunks)"
          title="播放语音"
        >
          <span class="play-icon">{{ playingIdx === idx ? '🔊' : '🔈' }}</span>
        </button>
      </div>

      <!-- 用户头像 -->
      <div v-if="msg.role === 'user'" class="avatar user-avatar">
        <span class="avatar-text">我</span>
      </div>
    </div>

    <!-- ASR 实时预览 -->
    <div v-if="isRecording && currentAsr" class="message-row user">
      <div class="bubble-wrapper user">
        <div class="bubble user asr-temp">
          {{ currentAsr }}
          <span class="streaming-cursor asr-cursor">|</span>
        </div>
      </div>
      <div class="avatar user-avatar">
        <span class="avatar-text">我</span>
      </div>
    </div>

    <!-- 助手思考中 -->
    <div v-if="isThinking && messages.length === 0" class="message-row assistant">
      <div class="avatar assistant-avatar">
        <span class="avatar-text">AI</span>
      </div>
      <div class="bubble-wrapper assistant">
        <div class="bubble assistant thinking-bubble">
          <span class="dot"></span>
          <span class="dot"></span>
          <span class="dot"></span>
        </div>
      </div>
    </div>

    <!-- 录音状态提示 -->
    <div v-if="isRecording" class="recording-hint">
      <span class="recording-dot"></span>
      正在聆听...
    </div>
  </div>
</template>

<script setup>
import { ref, watch, nextTick, reactive } from 'vue'

const props = defineProps({
  messages: { type: Array, default: () => [] },
  isThinking: { type: Boolean, default: false },
  currentAsr: { type: String, default: '' },
  isRecording: { type: Boolean, default: false },
})

defineEmits(['play-audio', 'touchstart', 'touchend'])

const containerRef = ref(null)
const reasoningExpanded = reactive({})
const playingIdx = ref(-1)

function toggleReasoning(idx) {
  reasoningExpanded[idx] = !reasoningExpanded[idx]
}

// 自动滚动到底部
watch(
  () => [props.messages.length, props.currentAsr, props.isThinking],
  () => {
    nextTick(() => {
      if (containerRef.value) {
        containerRef.value.scrollTop = containerRef.value.scrollHeight
      }
    })
  },
  { deep: true }
)

// 监听消息内容变化（流式更新）
watch(
  () => props.messages.map(m => m.content + (m.reasoning || '')).join(''),
  () => {
    nextTick(() => {
      if (containerRef.value) {
        containerRef.value.scrollTop = containerRef.value.scrollHeight
      }
    })
  }
)

defineExpose({
  scrollToBottom: () => {
    if (containerRef.value) {
      containerRef.value.scrollTop = containerRef.value.scrollHeight
    }
  },
})
</script>

<style scoped>
.chat-history {
  flex: 1;
  overflow-y: auto;
  padding: 16px 12px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  -webkit-overflow-scrolling: touch;
}

/* ─── 空态 ─── */
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  flex: 1;
  gap: 12px;
  padding: 40px 20px;
}

.empty-icon {
  font-size: 56px;
  line-height: 1;
}

.empty-title {
  font-size: 18px;
  font-weight: 600;
  color: #333;
}

.empty-hint {
  font-size: 14px;
  color: #999;
}

/* ─── 消息行 ─── */
.message-row {
  display: flex;
  align-items: flex-end;
  gap: 8px;
  max-width: 100%;
}

.message-row.user {
  justify-content: flex-end;
}

.message-row.assistant {
  justify-content: flex-start;
}

/* ─── 头像 ─── */
.avatar {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  align-self: flex-end;
}

.assistant-avatar {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #fff;
}

.user-avatar {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
  color: #fff;
}

.avatar-text {
  font-size: 11px;
  font-weight: 600;
  line-height: 1;
}

/* ─── 气泡包装 ─── */
.bubble-wrapper {
  max-width: 75%;
  display: flex;
  flex-direction: column;
}

/* ─── 气泡 ─── */
.bubble {
  padding: 10px 14px;
  font-size: 14px;
  line-height: 1.55;
  word-break: break-word;
  position: relative;
}

.bubble.assistant {
  background: #fff;
  border-radius: 4px 16px 16px 16px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.06);
  color: #333;
}

.bubble.user {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #fff;
  border-radius: 16px 4px 16px 16px;
}

.bubble.user.asr-temp {
  opacity: 0.75;
  background: linear-gradient(135deg, #a0a0a0 0%, #888 100%);
}

/* ─── 音频播放按钮 ─── */
.play-audio-btn {
  align-self: flex-start;
  margin-top: 4px;
  width: 30px;
  height: 30px;
  border: none;
  background: #f0f0f0;
  border-radius: 50%;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s;
  font-size: 14px;
  line-height: 1;
}

.play-audio-btn:hover {
  background: #e0e0ff;
  transform: scale(1.1);
}

.play-icon {
  line-height: 1;
}

/* ─── 内容 ─── */
.content {
  white-space: pre-wrap;
}

/* ─── 思考过程 ─── */
.reasoning-section {
  margin-bottom: 6px;
  background: #fafafa;
  border-radius: 10px;
  overflow: hidden;
  border: 1px solid #eee;
}

.reasoning-header {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  cursor: pointer;
  user-select: none;
  font-size: 12px;
  color: #999;
  transition: background 0.15s;
}

.reasoning-header:hover { background: #f3f3f3; }

.reasoning-icon { font-size: 13px; line-height: 1; }
.reasoning-label { flex: 1; font-weight: 500; }
.reasoning-arrow { font-size: 10px; color: #ccc; }

.reasoning-content {
  padding: 0 10px 8px;
  font-size: 12px;
  color: #888;
  line-height: 1.6;
  white-space: pre-wrap;
  max-height: 260px;
  overflow-y: auto;
}

.reasoning-section.collapsed .reasoning-content { display: none; }

/* ─── 流式光标 ─── */
.streaming-cursor {
  animation: blink 1s infinite;
  color: #4a6cf7;
}

.asr-cursor {
  color: #fff;
}

@keyframes blink {
  0%, 50% { opacity: 1; }
  51%, 100% { opacity: 0; }
}

/* ─── 思考中动画 ─── */
.thinking-bubble {
  display: flex;
  gap: 5px;
  align-items: center;
  padding: 14px 16px;
}

.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #ccc;
  animation: bounce 1.4s infinite;
}

.dot:nth-child(2) { animation-delay: 0.2s; }
.dot:nth-child(3) { animation-delay: 0.4s; }

@keyframes bounce {
  0%, 80%, 100% { transform: scale(0); }
  40% { transform: scale(1); }
}

/* ─── 录音状态 ─── */
.recording-hint {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  font-size: 13px;
  color: #ff4d4f;
  padding: 4px 0;
}

.recording-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #ff4d4f;
  animation: recordingPulse 1s infinite;
}

@keyframes recordingPulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.4; transform: scale(1.5); }
}

/* ─── 手机端 ─── */
@media (max-width: 768px) {
  .chat-history { padding: 12px 10px; gap: 12px; }
  .bubble-wrapper { max-width: 82%; }
  .bubble { font-size: 13px; padding: 8px 12px; }
  .avatar { width: 30px; height: 30px; }
  .empty-icon { font-size: 44px; }
  .empty-title { font-size: 16px; }
}
</style>
