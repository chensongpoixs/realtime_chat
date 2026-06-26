<template>
  <div class="voice-selector">
    <button
      v-for="v in voices"
      :key="v.value"
      :class="{ active: modelValue === v.value }"
      :disabled="disabled"
      @click="select(v.value)"
    >
      {{ v.label }}
    </button>
  </div>
</template>

<script setup>
import config from '../config.js'

const props = defineProps({
  modelValue: { type: String, default: config.defaultVoice },
  disabled: { type: Boolean, default: false },
})

const emit = defineEmits(['update:modelValue', 'change'])

const voices = config.voices

function select(voice) {
  emit('update:modelValue', voice)
  emit('change', voice)
}
</script>

<style scoped>
.voice-selector {
  display: flex;
  gap: 4px;
}

button {
  padding: 5px 12px;
  border: 1px solid #e0e0e0;
  background: #fff;
  border-radius: 6px;
  font-size: 12px;
  cursor: pointer;
  color: #666;
  transition: all 0.2s;
}

button.active {
  background: #4a6cf7;
  color: #fff;
  border-color: #4a6cf7;
}

button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
