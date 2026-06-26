<template>
  <div class="input-mode-selector">
    <button
      :class="{ active: modelValue === 'text' }"
      :disabled="disabled"
      @click="$emit('update:modelValue', 'text')"
    >
      ✏️ 文字
    </button>
    <button
      :class="{ active: modelValue === 'voice' }"
      :disabled="disabled"
      @click="$emit('update:modelValue', 'voice')"
    >
      🎤 语音
    </button>
  </div>
</template>

<script setup>
defineProps({
  modelValue: { type: String, default: 'text' },
  disabled: { type: Boolean, default: false },
})
defineEmits(['update:modelValue'])
</script>

<style scoped>
.input-mode-selector {
  display: flex;
  gap: 4px;
  background: #f5f5f5;
  border-radius: 8px;
  padding: 3px;
}

button {
  padding: 6px 14px;
  border: none;
  background: transparent;
  border-radius: 6px;
  font-size: 13px;
  cursor: pointer;
  color: #666;
  transition: all 0.2s;
}

button.active {
  background: #fff;
  color: #4a6cf7;
  font-weight: 500;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}

button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
