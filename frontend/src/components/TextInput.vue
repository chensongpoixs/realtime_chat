<template>
  <div class="text-input">
    <input
      ref="inputRef"
      v-model="text"
      type="text"
      placeholder="输入消息..."
      :disabled="disabled"
      @keydown.enter="send"
    />
    <button :disabled="disabled || !text.trim()" @click="send">
      <span class="icon">📤</span>
    </button>
  </div>
</template>

<script setup>
import { ref, nextTick } from 'vue'

const props = defineProps({
  disabled: { type: Boolean, default: false },
})
const emit = defineEmits(['send'])

const text = ref('')
const inputRef = ref(null)

function send() {
  const trimmed = text.value.trim()
  if (!trimmed || props.disabled) return
  emit('send', trimmed)
  text.value = ''
  nextTick(() => {
    inputRef.value?.focus()
  })
}

defineExpose({ focus: () => inputRef.value?.focus() })
</script>

<style scoped>
.text-input {
  display: flex;
  gap: 8px;
  padding: 12px;
  background: #fff;
  border-radius: 10px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
}

input {
  flex: 1;
  padding: 10px 14px;
  border: 1px solid #e0e0e0;
  border-radius: 8px;
  font-size: 15px;
  outline: none;
  transition: border-color 0.2s;
  min-width: 0;
}

input:focus {
  border-color: #4a6cf7;
}

input:disabled {
  background: #f5f5f5;
}

button {
  width: 44px;
  height: 44px;
  border: none;
  background: #4a6cf7;
  color: #fff;
  border-radius: 8px;
  cursor: pointer;
  font-size: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  transition: background 0.2s;
}

button:hover {
  background: #3b5de7;
}

button:disabled {
  background: #ccc;
  cursor: not-allowed;
}

.icon {
  line-height: 1;
}
</style>
