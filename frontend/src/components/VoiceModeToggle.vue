<template>
  <div class="voice-mode-toggle">
    <label class="toggle-label">
      <span class="icon">🔊</span>
      <span class="text">实时语音</span>
    </label>
    <button
      :class="{ on: modelValue }"
      :disabled="disabled"
      @click="$emit('update:modelValue', !modelValue)"
      class="toggle-btn"
    >
      <span class="knob"></span>
    </button>
  </div>
</template>

<script setup>
defineProps({
  modelValue: { type: Boolean, default: false },
  disabled: { type: Boolean, default: false },
})
defineEmits(['update:modelValue'])
</script>

<style scoped>
.voice-mode-toggle {
  display: flex;
  align-items: center;
  gap: 8px;
}

.toggle-label {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: #666;
  cursor: pointer;
}

.icon {
  font-size: 16px;
}

.toggle-btn {
  width: 44px;
  height: 24px;
  border-radius: 12px;
  border: none;
  background: #d9d9d9;
  cursor: pointer;
  position: relative;
  transition: background 0.2s;
  padding: 0;
}

.toggle-btn.on {
  background: #4a6cf7;
}

.toggle-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.knob {
  position: absolute;
  top: 2px;
  left: 2px;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: #fff;
  transition: transform 0.2s;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.2);
}

.toggle-btn.on .knob {
  transform: translateX(20px);
}
</style>
