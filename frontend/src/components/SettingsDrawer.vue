<template>
  <teleport to="body">
    <!-- 遮罩 -->
    <transition name="mask-fade">
      <div v-if="visible" class="drawer-mask" @click="close"></div>
    </transition>

    <!-- 抽屉面板 -->
    <div class="drawer-panel" :class="{ open: visible }">
      <div class="drawer-inner">
        <div class="drawer-title">输入模式</div>
        <div class="chip-row">
          <button
            class="chip"
            :class="{ active: currentTab === 'text' }"
            @click="onSwitch('text')"
          >⌨️ 文字</button>
          <button
            class="chip"
            :class="{ active: currentTab === 'voice' }"
            @click="onSwitch('voice')"
          >🎤 语音</button>
        </div>
      </div>
    </div>
  </teleport>
</template>

<script setup>
const props = defineProps({
  visible: { type: Boolean, default: false },
  currentTab: { type: String, default: 'text' },
})

const emit = defineEmits(['close', 'switch-tab'])

function close() {
  emit('close')
}

function onSwitch(tab) {
  emit('switch-tab', tab)
  emit('close')
}
</script>

<style scoped>
.drawer-mask {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.3);
  z-index: 200;
}

.mask-fade-enter-active,
.mask-fade-leave-active {
  transition: opacity 0.25s ease;
}

.mask-fade-enter-from,
.mask-fade-leave-to {
  opacity: 0;
}

.drawer-panel {
  position: fixed;
  top: 0;
  left: 0;
  bottom: 0;
  width: 220px;
  max-width: 75vw;
  background: #fff;
  z-index: 201;
  transform: translateX(-100%);
  transition: transform 0.28s cubic-bezier(0.4, 0, 0.2, 1);
  box-shadow: 2px 0 20px rgba(0, 0, 0, 0.1);
}

.drawer-panel.open {
  transform: translateX(0);
}

.drawer-inner {
  padding: 20px 16px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.drawer-title {
  font-size: 15px;
  font-weight: 600;
  color: #333;
  padding-bottom: 8px;
  border-bottom: 1px solid #f0f0f0;
}

.chip-row {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.chip {
  padding: 12px 14px;
  border: 1.5px solid #e8e8e8;
  background: #fff;
  border-radius: 12px;
  font-size: 15px;
  cursor: pointer;
  color: #555;
  transition: all 0.2s;
  text-align: left;
  -webkit-tap-highlight-color: transparent;
}

.chip:hover { border-color: #ccc; }

.chip.active {
  background: #eef0ff;
  border-color: #4a6cf7;
  color: #4a6cf7;
  font-weight: 600;
}
</style>
