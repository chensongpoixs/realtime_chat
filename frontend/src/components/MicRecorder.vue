<template>
  <div class="mic-recorder">
    <button
      class="record-btn"
      :class="{ recording }"
      :disabled="wsStatus !== 'connected'"
      @click="$emit('toggle-recording')"
    >
      <span class="icon">{{ recording ? '⏹' : '🎤' }}</span>
      <span class="label">{{ recording ? '停止录音' : '开始录音' }}</span>
    </button>

    <div v-if="recording" class="recording-indicator">
      <span class="pulse"></span>
      <span>录音中...</span>
    </div>

    <div v-if="recording && currentAsrText" class="asr-preview">
      {{ currentAsrText }}
      <span class="cursor">|</span>
    </div>

    <button
      v-if="recording"
      class="end-btn"
      @click="$emit('send-end')"
    >
      发送
    </button>
  </div>
</template>

<script setup>
defineProps({
  wsStatus: { type: String, default: 'disconnected' },
  recording: { type: Boolean, default: false },
  currentAsrText: { type: String, default: '' },
})
defineEmits(['toggle-recording', 'send-end'])
</script>

<style scoped>
.mic-recorder {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  background: #fff;
  border-radius: 10px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
}

.record-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 10px 20px;
  border: 2px solid #e0e0e0;
  background: #fff;
  border-radius: 24px;
  cursor: pointer;
  font-size: 15px;
  transition: all 0.2s;
  white-space: nowrap;
}

.record-btn:hover {
  border-color: #4a6cf7;
}

.record-btn.recording {
  background: #ff4d4f;
  border-color: #ff4d4f;
  color: #fff;
}

.record-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.icon {
  font-size: 18px;
}

.recording-indicator {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: #ff4d4f;
}

.pulse {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #ff4d4f;
  animation: pulse 1s infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.5; transform: scale(1.5); }
}

.asr-preview {
  flex: 1;
  font-size: 14px;
  color: #666;
  font-style: italic;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cursor {
  animation: blink 1s infinite;
  color: #4a6cf7;
}

@keyframes blink {
  0%, 50% { opacity: 1; }
  51%, 100% { opacity: 0; }
}

.end-btn {
  padding: 8px 18px;
  background: #52c41a;
  color: #fff;
  border: none;
  border-radius: 6px;
  font-size: 14px;
  cursor: pointer;
}

@media (max-width: 768px) {
  .mic-recorder {
    flex-wrap: wrap;
    gap: 8px;
  }
}
</style>
