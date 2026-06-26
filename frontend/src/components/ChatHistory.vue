<template>
  <div class="chat-history" ref="containerRef" @scroll="onScroll">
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
      <div v-if="msg.role === 'assistant'" class="avatar assistant-avatar">
        <span class="avatar-text">AI</span>
      </div>

      <div class="bubble-wrapper" :class="msg.role">
        <!-- 思考过程 -->
        <div
          v-if="msg.reasoning"
          class="reasoning-section"
          :class="{ collapsed: msg.reasoningDone && !reasoningExpanded[idx] }"
        >
          <div class="reasoning-header" @click="toggleReasoning(idx)">
            <span class="reasoning-icon">{{ msg.reasoningDone ? '🧠' : '💭' }}</span>
            <span class="reasoning-label">
              <template v-if="msg.reasoningDone">
                已思考（用时 {{ formatElapsed(msg.reasoningStartTime, msg.reasoningEndTime) }}）
              </template>
              <template v-else>
                正在思考... {{ liveElapsed(msg.reasoningStartTime) }}
              </template>
            </span>
            <span class="reasoning-arrow">{{ reasoningExpanded[idx] ? '▾' : '▸' }}</span>
          </div>
          <div class="reasoning-content">{{ msg.reasoning }}</div>
        </div>

        <!-- 正文气泡 — Markdown 渲染 -->
        <div class="bubble" :class="msg.role">
          <div
            v-if="msg.content"
            class="content markdown-body"
            v-html="renderMd(msg.content)"
          ></div>
          <span v-if="msg.streaming && !msg.content" class="streaming-cursor">|</span>
        </div>

        <button
          v-if="msg.role === 'assistant' && !msg.streaming && msg.audioChunks && msg.audioChunks.length > 0"
          class="play-audio-btn"
          @click="$emit('play-audio', msg.audioChunks)"
          title="播放语音"
        >🔈</button>
      </div>

      <div v-if="msg.role === 'user'" class="avatar user-avatar">
        <span class="avatar-text">我</span>
      </div>
    </div>

    <!-- ASR 实时预览 -->
    <div v-if="isRecording && currentAsr" class="message-row user">
      <div class="bubble-wrapper user">
        <div class="bubble user asr-temp">
          {{ currentAsr }}<span class="streaming-cursor asr-cursor">|</span>
        </div>
      </div>
      <div class="avatar user-avatar"><span class="avatar-text">我</span></div>
    </div>

    <!-- 助手思考中 -->
    <div v-if="isThinking && messages.length === 0" class="message-row assistant">
      <div class="avatar assistant-avatar"><span class="avatar-text">AI</span></div>
      <div class="bubble-wrapper assistant">
        <div class="bubble assistant thinking-bubble">
          <span class="dot"></span><span class="dot"></span><span class="dot"></span>
        </div>
      </div>
    </div>

    <!-- 录音状态 -->
    <div v-if="isRecording" class="recording-hint">
      <span class="recording-dot"></span> 正在聆听...
    </div>

    <!-- 回到底部按钮 -->
    <transition name="fade-up">
      <button v-if="!isAtBottom" class="scroll-bottom-btn" @click="scrollToBottom">↓</button>
    </transition>
  </div>
</template>

<script setup>
import { ref, watch, nextTick, reactive, onUnmounted } from 'vue'
import { marked } from 'marked'

// 配置 marked
marked.setOptions({
  breaks: true,        // 换行转 <br>
  gfm: true,           // GitHub Flavored Markdown
})

const props = defineProps({
  messages: { type: Array, default: () => [] },
  isThinking: { type: Boolean, default: false },
  currentAsr: { type: String, default: '' },
  isRecording: { type: Boolean, default: false },
})

defineEmits(['play-audio'])

const containerRef = ref(null)
const reasoningExpanded = reactive({})
const isAtBottom = ref(true)
const now = ref(Date.now())

let timer = setInterval(() => { now.value = Date.now() }, 1000)
onUnmounted(() => clearInterval(timer))

function toggleReasoning(idx) { reasoningExpanded[idx] = !reasoningExpanded[idx] }

function formatElapsed(startMs, endMs) {
  if (!startMs) return '0s'
  const end = endMs || Date.now()
  const s = Math.round((end - startMs) / 1000)
  if (s < 60) return `${s}s`
  return `${Math.floor(s / 60)}m${s % 60}s`
}

function liveElapsed(startMs) {
  if (!startMs) return ''
  const s = Math.round((now.value - startMs) / 1000)
  if (s < 60) return `${s}s`
  return `${Math.floor(s / 60)}m${s % 60}s`
}

// ─── Markdown 渲染 ───
const mdCache = new Map()
function renderMd(text) {
  if (!text) return ''
  // 简单的流式优化：用长度+最后20字符做 key，避免每次都重新解析
  const key = text.length + '|' + text.slice(-20)
  if (mdCache.has(key)) return mdCache.get(key)
  const html = marked.parse(text)
  // 限制缓存大小
  if (mdCache.size > 200) mdCache.clear()
  mdCache.set(key, html)
  return html
}

// ─── 智能滚动 ───
function onScroll() {
  const el = containerRef.value
  if (!el) return
  isAtBottom.value = el.scrollHeight - el.scrollTop - el.clientHeight < 80
}

function scrollToBottom(smooth = true) {
  const el = containerRef.value
  if (!el) return
  el.scrollTo({ top: el.scrollHeight, behavior: smooth ? 'smooth' : 'instant' })
  isAtBottom.value = true
}

watch(
  () => [props.messages.length, props.currentAsr, props.isThinking],
  () => { nextTick(() => { if (isAtBottom.value) scrollToBottom(false) }) },
  { deep: true }
)

watch(
  () => props.messages.map(m => m.content + (m.reasoning || '')).join(''),
  () => {
    nextTick(() => {
      if (isAtBottom.value) scrollToBottom(false)
      scrollReasoningToBottom()
    })
  }
)

function scrollReasoningToBottom() {
  const els = containerRef.value?.querySelectorAll('.reasoning-content')
  if (!els) return
  els.forEach(el => {
    const section = el.closest('.reasoning-section')
    if (section && !section.classList.contains('collapsed')) {
      el.scrollTop = el.scrollHeight
    }
  })
}

defineExpose({ scrollToBottom })
</script>

<style scoped>
.chat-history {
  flex: 1; overflow-y: auto; padding: 16px 12px;
  display: flex; flex-direction: column; gap: 16px;
  -webkit-overflow-scrolling: touch; position: relative;
  scrollbar-width: thin; scrollbar-color: transparent transparent;
}
.chat-history::-webkit-scrollbar { width: 4px; }
.chat-history::-webkit-scrollbar-thumb { background: #ddd; border-radius: 2px; }
.chat-history::-webkit-scrollbar-track { background: transparent; }

/* ─── 空态 ─── */
.empty-state {
  display: flex; flex-direction: column; align-items: center; justify-content: center;
  flex: 1; gap: 12px; padding: 40px 20px;
}
.empty-icon { font-size: 56px; line-height: 1; }
.empty-title { font-size: 18px; font-weight: 600; color: #333; }
.empty-hint { font-size: 14px; color: #999; }

/* ─── 消息行 ─── */
.message-row { display: flex; align-items: flex-end; gap: 8px; max-width: 100%; }
.message-row.user { justify-content: flex-end; }
.message-row.assistant { justify-content: flex-start; }

.avatar {
  width: 36px; height: 36px; border-radius: 50%;
  display: flex; align-items: center; justify-content: center;
  flex-shrink: 0; align-self: flex-end;
}
.assistant-avatar { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: #fff; }
.user-avatar { background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%); color: #fff; }
.avatar-text { font-size: 11px; font-weight: 600; line-height: 1; }

.bubble-wrapper { max-width: 80%; display: flex; flex-direction: column; }
.bubble {
  padding: 12px 16px; font-size: 14px; line-height: 1.6;
  word-break: break-word; position: relative;
}
.bubble.assistant {
  background: #fff; border-radius: 4px 16px 16px 16px;
  box-shadow: 0 1px 2px rgba(0,0,0,.06); color: #333;
}
.bubble.user {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #fff; border-radius: 16px 4px 16px 16px;
}
.bubble.user.asr-temp { opacity: .75; background: linear-gradient(135deg, #a0a0a0 0%, #888 100%); }

/* ═══════════════════════════════════════ */
/*  Markdown 正文样式 (GitHub 风格)        */
/* ═══════════════════════════════════════ */
.markdown-body :deep(h1) { font-size: 1.4em; font-weight: 700; margin: 12px 0 6px; border-bottom: 1px solid #eee; padding-bottom: 4px; }
.markdown-body :deep(h2) { font-size: 1.2em; font-weight: 700; margin: 10px 0 4px; }
.markdown-body :deep(h3) { font-size: 1.05em; font-weight: 600; margin: 8px 0 4px; }
.markdown-body :deep(p) { margin: 4px 0; }
.markdown-body :deep(p:first-child) { margin-top: 0; }
.markdown-body :deep(p:last-child) { margin-bottom: 0; }

/* 代码块 */
.markdown-body :deep(pre) {
  background: #1e1e1e; color: #d4d4d4;
  border-radius: 8px; padding: 12px 14px;
  overflow-x: auto; margin: 8px 0;
  font-size: 13px; line-height: 1.5;
}
.markdown-body :deep(code) {
  font-family: 'Cascadia Code', 'Fira Code', 'JetBrains Mono', Consolas, monospace;
  font-size: 0.9em;
}
.markdown-body :deep(p code),
.markdown-body :deep(li code) {
  background: #f0f0f0; color: #e74c3c;
  padding: 1px 5px; border-radius: 4px;
}
.markdown-body :deep(pre code) {
  background: none; color: inherit; padding: 0; border-radius: 0;
}

/* 列表 */
.markdown-body :deep(ul), .markdown-body :deep(ol) { padding-left: 1.5em; margin: 4px 0; }
.markdown-body :deep(li) { margin: 2px 0; }

/* 引用 */
.markdown-body :deep(blockquote) {
  border-left: 3px solid #4a6cf7; padding: 4px 12px;
  margin: 6px 0; color: #666; background: #f8f8fc;
  border-radius: 0 6px 6px 0;
}

/* 表格 */
.markdown-body :deep(table) {
  border-collapse: collapse; width: 100%; margin: 8px 0; font-size: 13px;
}
.markdown-body :deep(th), .markdown-body :deep(td) {
  border: 1px solid #e0e0e0; padding: 6px 10px; text-align: left;
}
.markdown-body :deep(th) { background: #f5f5f5; font-weight: 600; }
.markdown-body :deep(tr:nth-child(even)) { background: #fafafa; }

/* 分割线 */
.markdown-body :deep(hr) { border: none; border-top: 1px solid #eee; margin: 10px 0; }

/* 链接 */
.markdown-body :deep(a) { color: #4a6cf7; text-decoration: none; }
.markdown-body :deep(a:hover) { text-decoration: underline; }

/* 图片 */
.markdown-body :deep(img) { max-width: 100%; border-radius: 6px; margin: 4px 0; }

/* 粗体/斜体 */
.markdown-body :deep(strong) { font-weight: 600; }
.markdown-body :deep(em) { font-style: italic; }

/* 用户气泡中的 markdown 覆盖为白色 */
.bubble.user .markdown-body :deep(pre) { background: rgba(255,255,255,.15); color: rgba(255,255,255,.9); }
.bubble.user .markdown-body :deep(p code),
.bubble.user .markdown-body :deep(li code) { background: rgba(255,255,255,.2); color: #fff; }
.bubble.user .markdown-body :deep(blockquote) { border-left-color: rgba(255,255,255,.5); background: rgba(255,255,255,.1); color: rgba(255,255,255,.85); }
.bubble.user .markdown-body :deep(a) { color: #fff; text-decoration: underline; }
.bubble.user .markdown-body :deep(table) { color: #fff; }
.bubble.user .markdown-body :deep(th) { background: rgba(255,255,255,.15); }
.bubble.user .markdown-body :deep(tr:nth-child(even)) { background: rgba(255,255,255,.06); }

/* ─── 思考过程 ─── */
.reasoning-section {
  margin-bottom: 6px; background: #fafafa; border-radius: 10px;
  overflow: hidden; border: 1px solid #eee;
}
.reasoning-header {
  display: flex; align-items: center; gap: 6px;
  padding: 7px 10px; cursor: pointer; user-select: none;
  font-size: 12px; color: #999; transition: background 0.15s;
}
.reasoning-header:hover { background: #f3f3f3; }
.reasoning-icon { font-size: 13px; line-height: 1; flex-shrink: 0; }
.reasoning-label { flex: 1; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.reasoning-arrow { font-size: 10px; color: #ccc; flex-shrink: 0; }
.reasoning-content {
  padding: 0 10px 8px; font-size: 12px; color: #888;
  line-height: 1.6; white-space: pre-wrap; max-height: 260px; overflow-y: auto;
}
.reasoning-section.collapsed .reasoning-content { display: none; }

/* ─── 回到底部 ─── */
.scroll-bottom-btn {
  position: sticky; bottom: 0; left: 50%; transform: translateX(-50%);
  width: 36px; height: 36px; border: 1px solid #e0e0e0;
  background: #fff; border-radius: 50%; cursor: pointer;
  font-size: 16px; display: flex; align-items: center; justify-content: center;
  box-shadow: 0 2px 8px rgba(0,0,0,.1); z-index: 5; transition: box-shadow 0.2s;
}
.scroll-bottom-btn:hover { box-shadow: 0 4px 12px rgba(0,0,0,.15); }
.fade-up-enter-active { transition: all 0.2s ease; }
.fade-up-leave-active { transition: all 0.15s ease; }
.fade-up-enter-from, .fade-up-leave-to { opacity: 0; transform: translateX(-50%) translateY(8px); }

.play-audio-btn {
  align-self: flex-start; margin-top: 4px;
  width: 28px; height: 28px; border: none; background: #f0f0f0;
  border-radius: 50%; cursor: pointer; display: flex;
  align-items: center; justify-content: center;
  transition: all 0.2s; font-size: 13px;
}
.play-audio-btn:hover { background: #e0e0ff; transform: scale(1.1); }

.streaming-cursor { animation: blink 1s infinite; color: #4a6cf7; }
.asr-cursor { color: #fff; }
@keyframes blink { 0%,50%{opacity:1} 51%,100%{opacity:0} }

.thinking-bubble { display: flex; gap: 5px; align-items: center; padding: 14px 16px; }
.dot { width: 7px; height: 7px; border-radius: 50%; background: #ccc; animation: bounce 1.4s infinite; }
.dot:nth-child(2) { animation-delay: 0.2s; }
.dot:nth-child(3) { animation-delay: 0.4s; }
@keyframes bounce { 0%,80%,100%{transform:scale(0)} 40%{transform:scale(1)} }

.recording-hint {
  display: flex; align-items: center; justify-content: center;
  gap: 8px; font-size: 13px; color: #ff4d4f; padding: 4px 0;
}
.recording-dot {
  width: 8px; height: 8px; border-radius: 50%; background: #ff4d4f;
  animation: recordingPulse 1s infinite;
}
@keyframes recordingPulse { 0%,100%{opacity:1;transform:scale(1)} 50%{opacity:.4;transform:scale(1.5)} }

@media (max-width: 768px) {
  .chat-history { padding: 12px 10px; gap: 12px; }
  .bubble-wrapper { max-width: 85%; }
  .bubble { font-size: 13px; padding: 10px 12px; }
  .avatar { width: 30px; height: 30px; }
  .empty-icon { font-size: 44px; }
  .empty-title { font-size: 16px; }
}
</style>
