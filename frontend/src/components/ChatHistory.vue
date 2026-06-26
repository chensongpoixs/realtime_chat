<template>
  <div class="chat-history" ref="containerRef">
    <div v-if="messages.length === 0 && !isRecording && !isThinking" class="empty">
      <p>👋 欢迎使用 RealTime Chat</p>
      <p class="hint">可以选择文字输入或语音输入开始对话</p>
    </div>

    <!-- 实时 ASR 预览 -->
    <div v-if="isRecording && currentAsr" class="message asr-temp">
      <div class="bubble user">
        {{ currentAsr }}
        <span class="cursor">|</span>
      </div>
    </div>

    <!-- 消息列表 -->
    <div
      v-for="(msg, idx) in messages"
      :key="idx"
      class="message"
      :class="msg.role"
    >
      <div class="bubble" :class="msg.role">
        <div class="role-label">{{ msg.role === 'user' ? '你' : '助手' }}</div>
        <div class="content">{{ msg.content }}</div>
        <span v-if="msg.streaming" class="streaming-cursor">|</span>
      </div>
    </div>

    <!-- LLM 思考中 -->
    <div v-if="isThinking && !currentAsr" class="message assistant">
      <div class="bubble assistant thinking">
        <span class="dot"></span>
        <span class="dot"></span>
        <span class="dot"></span>
      </div>
    </div>

    <div v-if="isRecording" class="recording-hint">
      🎤 正在聆听...
    </div>
  </div>
</template>

<script setup>
import { ref, watch, nextTick } from 'vue'

const props = defineProps({
  messages: { type: Array, default: () => [] },
  isThinking: { type: Boolean, default: false },
  currentAsr: { type: String, default: '' },
  isRecording: { type: Boolean, default: false },
  llmDelta: { type: String, default: '' },
})

const containerRef = ref(null)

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
</script>

<style scoped>
.chat-history {
  flex: 1;
  overflow-y: auto;
  padding: 12px;
  background: #fff;
  border-radius: 10px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-height: 200px;
}

.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  flex: 1;
  color: #999;
  font-size: 15px;
  gap: 8px;
}

.empty .hint {
  font-size: 13px;
  color: #ccc;
}

.message {
  display: flex;
}

.message.user {
  justify-content: flex-end;
}

.message.assistant {
  justify-content: flex-start;
}

.message.asr-temp {
  justify-content: flex-end;
  opacity: 0.7;
}

.bubble {
  max-width: 80%;
  padding: 10px 14px;
  border-radius: 14px;
  font-size: 14px;
  line-height: 1.5;
  word-break: break-word;
}

.bubble.user {
  background: #4a6cf7;
  color: #fff;
  border-bottom-right-radius: 4px;
}

.bubble.assistant {
  background: #f0f2f5;
  color: #333;
  border-bottom-left-radius: 4px;
}

.bubble.asr-temp {
  background: #e8eaf6;
  color: #666;
  font-style: italic;
}

.role-label {
  font-size: 11px;
  margin-bottom: 4px;
  opacity: 0.6;
  font-weight: 500;
}

.cursor, .streaming-cursor {
  animation: blink 1s infinite;
  color: #4a6cf7;
}

@keyframes blink {
  0%, 50% { opacity: 1; }
  51%, 100% { opacity: 0; }
}

.thinking {
  display: flex;
  gap: 6px;
  align-items: center;
  padding: 14px 18px;
}

.dot {
  width: 8px;
  height: 8px;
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

.recording-hint {
  text-align: center;
  font-size: 12px;
  color: #ff4d4f;
  padding: 4px;
}

/* 手机端 */
@media (max-width: 768px) {
  .chat-history {
    min-height: 150px;
    padding: 8px;
  }
  .bubble {
    max-width: 90%;
    font-size: 13px;
  }
}
</style>
