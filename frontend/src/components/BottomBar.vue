<template>
  <div class="bottom-bar">
    <!-- ═══ 文字 Tab ═══ -->
    <div v-if="currentTab === 'text'" class="bar-inner">
      <input
        ref="inputRef"
        v-model="text"
        type="text"
        class="text-input"
        placeholder="输入消息..."
        :disabled="disabled"
        maxlength="2000"
        @keydown.enter="handleSend"
      />
      <button
        class="send-btn"
        :disabled="disabled || !text.trim()"
        @click="handleSend"
      >
        <span class="send-icon">▲</span>
      </button>
    </div>

    <!-- ═══ 语音 Tab ═══ -->
    <div v-else class="voice-tab-content">
      <div v-if="currentAsrText" class="voice-asr-text">
        {{ currentAsrText }}<span class="cursor">|</span>
      </div>

      <div class="voice-controls">
        <button
          class="mic-main-btn"
          :class="{ recording: isRecording }"
          :disabled="!wsConnected"
          @click="$emit('toggle-recording')"
        >
          <span class="mic-main-icon">{{ isRecording ? '⏹' : '🎤' }}</span>
        </button>

        <button
          v-if="isRecording"
          class="send-end-btn"
          @click="$emit('send-end')"
        >发送</button>
      </div>

      <div v-if="isRecording" class="voice-wave-bar">
        <span class="wave-dot" v-for="i in 5" :key="i" :style="{ animationDelay: `${i * 0.15}s` }"></span>
      </div>
    </div>

    <!-- ═══ 全局设置栏（两个 Tab 共享） ═══ -->
    <div class="global-settings">
      <button
        class="setting-chip"
        :class="{ active: voiceMode }"
        @click="$emit('update:voiceMode', !voiceMode)"
      >
        <span class="chip-icon">{{ voiceMode ? '🔊' : '🔇' }}</span>
        <span>{{ voiceMode ? '实时播报' : '手动播报' }}</span>
      </button>
      <span class="divider"></span>
      <button
        v-for="v in voices"
        :key="v.value"
        class="setting-chip"
        :class="{ active: voice === v.value }"
        @click="$emit('update:voice', v.value)"
      >{{ v.label }}</button>
    </div>
  </div>
</template>

<script setup>
import { ref, nextTick } from 'vue'

const props = defineProps({
  currentTab: { type: String, default: 'text' },
  voiceMode: { type: Boolean, default: false },
  voice: { type: String, default: 'female' },
  voices: { type: Array, default: () => [] },
  disabled: { type: Boolean, default: false },
  wsConnected: { type: Boolean, default: false },
  isRecording: { type: Boolean, default: false },
  currentAsrText: { type: String, default: '' },
})

const emit = defineEmits([
  'update:voiceMode',
  'update:voice',
  'send-text',
  'toggle-recording',
  'send-end',
])

const text = ref('')
const inputRef = ref(null)

function handleSend() {
  const trimmed = text.value.trim()
  if (!trimmed || props.disabled) return
  emit('send-text', trimmed)
  text.value = ''
  nextTick(() => inputRef.value?.focus())
}

defineExpose({ focusInput: () => inputRef.value?.focus() })
</script>

<style scoped>
.bottom-bar {
  flex-shrink: 0;
  padding: 6px 12px;
  padding-bottom: max(6px, env(safe-area-inset-bottom));
  background: #fff;
  border-top: 1px solid #e8e8e8;
}

/* ═══ 文字 ═══ */
.bar-inner {
  display: flex;
  align-items: center;
  gap: 8px;
  max-width: 768px;
  margin: 0 auto;
}

.text-input {
  flex: 1;
  height: 36px;
  padding: 0 14px;
  border: none;
  background: #f5f5f5;
  border-radius: 18px;
  font-size: 14px;
  outline: none;
  color: #333;
  transition: background 0.2s;
  min-width: 0;
}
.text-input:focus { background: #eee; }
.text-input::placeholder { color: #bbb; }
.text-input:disabled { opacity: 0.5; }

.send-btn {
  width: 36px;
  height: 36px;
  border: none;
  background: #4a6cf7;
  color: #fff;
  border-radius: 50%;
  cursor: pointer;
  font-size: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  transition: background 0.2s, transform 0.1s;
  line-height: 1;
}
.send-btn:hover { background: #3b5de7; }
.send-btn:active { transform: scale(0.95); }
.send-btn:disabled { background: #ccc; cursor: not-allowed; }
.send-icon { line-height: 1; font-size: 12px; }

/* ═══ 语音 ═══ */
.voice-tab-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}
.voice-asr-text {
  font-size: 14px;
  color: #666;
  min-height: 20px;
  text-align: center;
  word-break: break-word;
}
.cursor { animation: blink 1s infinite; color: #4a6cf7; }
@keyframes blink { 0%,50%{opacity:1} 51%,100%{opacity:0} }

.voice-controls {
  display: flex;
  align-items: center;
  gap: 14px;
}
.mic-main-btn {
  width: 52px; height: 52px;
  border: 3px solid #4a6cf7;
  background: #fff;
  border-radius: 50%;
  cursor: pointer;
  font-size: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s;
  -webkit-tap-highlight-color: transparent;
}
.mic-main-btn:hover { background: #f0f2ff; transform: scale(1.05); }
.mic-main-btn.recording {
  background: #ff4d4f;
  border-color: #ff4d4f;
  animation: micPulse 1.5s ease-in-out infinite;
}
@keyframes micPulse { 0%,100%{transform:scale(1)} 50%{transform:scale(1.1)} }
.mic-main-btn:disabled { opacity: 0.4; cursor: not-allowed; }
.mic-main-icon { line-height: 1; }

.send-end-btn {
  padding: 8px 18px;
  background: #52c41a;
  color: #fff;
  border: none;
  border-radius: 16px;
  font-size: 14px;
  cursor: pointer;
  transition: background 0.2s;
}
.send-end-btn:hover { background: #45b016; }

.voice-wave-bar {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 3px;
  height: 14px;
}
.wave-dot {
  width: 3px; height: 10px;
  background: #ff4d4f;
  border-radius: 2px;
  animation: waveAnim 0.8s ease-in-out infinite;
}
@keyframes waveAnim { 0%,100%{height:5px;opacity:.4} 50%{height:14px;opacity:1} }

/* ═══ 全局设置 ═══ */
.global-settings {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  margin-top: 6px;
  padding-top: 6px;
  border-top: 1px solid #f0f0f0;
}
.setting-chip {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 4px 12px;
  border: 1px solid #e8e8e8;
  background: #fff;
  border-radius: 14px;
  font-size: 12px;
  cursor: pointer;
  color: #888;
  transition: all 0.2s;
  white-space: nowrap;
  -webkit-tap-highlight-color: transparent;
}
.setting-chip:hover { border-color: #ccc; color: #555; }
.setting-chip.active {
  background: #eef0ff;
  border-color: #4a6cf7;
  color: #4a6cf7;
  font-weight: 500;
}
.chip-icon { font-size: 13px; line-height: 1; }
.divider {
  width: 1px; height: 14px;
  background: #e8e8e8;
  margin: 0 2px;
}

@media (max-width: 768px) {
  .bottom-bar { padding: 6px 8px; padding-bottom: max(6px, env(safe-area-inset-bottom)); }
  .text-input { height: 32px; font-size: 13px; }
  .send-btn { width: 32px; height: 32px; }
  .mic-main-btn { width: 46px; height: 46px; font-size: 18px; }
  .global-settings { gap: 4px; margin-top: 4px; padding-top: 4px; }
  .setting-chip { padding: 3px 10px; font-size: 11px; }
}
</style>
