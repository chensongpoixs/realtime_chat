<template>
  <div class="status-bar">
    <span class="dot" :class="statusClass"></span>
    <span class="text">{{ statusText }}</span>
    <button v-if="status === 'disconnected' || status === 'error'" class="btn-reconnect" @click="$emit('reconnect')">
      重连
    </button>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  status: { type: String, default: 'disconnected' },
})

defineEmits(['reconnect'])

const statusText = computed(() => {
  const map = {
    connecting: '连接中...',
    connected: '已连接',
    disconnected: '未连接',
    error: '连接错误',
  }
  return map[props.status] || props.status
})

const statusClass = computed(() => {
  return props.status === 'connected' ? 'connected'
    : props.status === 'connecting' ? 'connecting'
    : 'disconnected'
})
</script>

<style scoped>
.status-bar {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  background: #fff;
  border-radius: 8px;
  font-size: 12px;
  color: #666;
}

.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.dot.connected {
  background: #52c41a;
}
.dot.connecting {
  background: #faad14;
  animation: pulse 1s infinite;
}
.dot.disconnected {
  background: #d9d9d9;
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.3; }
}

.text {
  flex: 1;
}

.btn-reconnect {
  background: #4a6cf7;
  color: #fff;
  border: none;
  padding: 4px 12px;
  border-radius: 4px;
  font-size: 12px;
  cursor: pointer;
}
</style>
