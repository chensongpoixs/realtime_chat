# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

RealTime Chat 是一个实时语音对话系统：Go 后端作为业务编排层，将 ASR（语音转文字）→ LLM（大语言模型）→ TTS（文字转语音）串联为完整的语音对话管道。前端使用 Vue 3 支持手机和 PC。

**与其他项目的关系**: `realtime_chat` 不直接做 AI 推理，它通过 WebSocket/HTTP 调用 `realtime_asr`、`realtime_tts` 和 LLM API 来组合功能。

## Commands

```bash
# ===== Go 后端 =====
cd realtime_chat/backend
go build -o realtime_chat.exe .           # 编译
./realtime_chat.exe                       # 启动服务 → :9766
./realtime_chat.exe --config config.yaml   # 指定配置文件

# 安装 Go 依赖（国内网络）
GOPROXY=https://goproxy.cn,direct go mod tidy

# ===== Vue 前端 =====
cd realtime_chat/frontend
npm install                                # 安装依赖
npm run dev                                # Vite 开发服务器 → :5173
npm run build                              # 生产构建 → frontend/dist/
npm run preview                            # 预览生产构建
```

**启动顺序**: realtime_asr → realtime_tts → realtime_chat → 前端 dev server

**前置依赖**: Go 1.22+，Node.js 18+。

## Architecture

### Data Flow

```
[浏览器] ──WebSocket `/ws/chat`──▶ [Go 后端 :9766]
    │                                    │
    │  Binary: Int16 PCM 16kHz           ├──▶ ASR 服务 (ws://:9765/ws/transcribe)
    │  JSON: {type:"text"},              │     Binary PCM → 转写文本
    │        {type:"config"},            │
    │        {type:"end"}                ├──▶ LLM API (HTTP POST /chat/completions)
    │                                    │     对话历史 → 流式回复 (SSE)
    │                                    │
    │                                    └──▶ TTS 服务 (ws://:20017/ws)
    │  ◀── JSON: asr_result, llm_delta,       回复文本 → Binary PCM 24kHz
    │          llm_text, tts_end
    │  ◀── Binary: TTS PCM 24kHz
```

### Go Backend (`backend/`)

- **`main.go`** — 入口：加载 config.yaml → 初始化日志 → 启动 HTTP Server → 优雅关闭
- **`config/config.go`** — YAML 配置加载与类型定义，支持 `${ENV_VAR}` 环境变量替换（如 `api_key: "${LLM_API_KEY}"`）
- **`types/protocol.go`** — 所有 WebSocket 消息类型常量和结构体（ClientMessage, ServerMessage, LLMChatRequest 等）
- **`server/server.go`** — HTTP Server + 路由: `/ws/chat` (WebSocket), `/api/health` (健康检查), `/api/voices` (音色列表)
- **`server/middleware.go`** — CORS（全开）+ HTTP 请求日志
- **`handler/websocket.go`** — 前端 WebSocket 连接处理：upgrade → 创建 session → 创建 pipeline → 消息分发循环。`connSession` 结构捆绑 session + pipeline + sendMu。
- **`session/manager.go`** — 全局 SessionManager（基于 sync.Map），会话 CRUD + 超时清理 goroutine。Session 存储 VoiceMode、Voice、Speed、ChatHistory、LastActive。
- **`pipeline/pipeline.go`** — 核心编排器，绑定 session + frontConn：
  - `HandleAudio(pcm)` → 按需创建 ASR Client → 转发音频
  - `HandleText(text)` → 追加 user 到 ChatHistory → LLM ChatStream → 推送 llm_delta → 推送 llm_text → 追加 assistant → (VoiceMode? TTS)
  - `HandleEnd()` → ASR Client.SendEnd()
  - `UpdateVoice(v)` → session.Voice + TTS Client.SetVoice()
  - 内置 TTS 串行队列 (ttsCh channel + ttsWorker goroutine)
- **`asr/client.go`** — ASR WebSocket 客户端：Connect → readLoop (解析 ASRMessage) → SendAudio → SendEnd → Close。转写结果通过 OnResult 回调传递。
- **`llm/client.go`** — LLM HTTP 客户端 (OpenAI-compatible API)：ChatStream(history) → POST /chat/completions with stream=true → parseSSEStream → delta channel。Message 类型供 session 引用。
- **`tts/client.go`** — TTS WebSocket 客户端：Connect → readLoop (解析 Binary audio + JSON control) → SetVoice → Synthesize → Close。音频通过 OnAudio 回调，结束通过 OnEnd 回调。

### Frontend (`frontend/`)

- **`App.vue`** — 根组件：全局布局 + 状态管理（wsStatus, inputMode, voiceMode, voice, speed, messages, isRecording, isLLMThinking, currentASRText）
  - 创建 VoiceChatWebSocket 实例，绑定所有回调
  - 创建 AudioCapture 实例（按需）
  - 协调子组件数据流：MicRecorder → ws.sendAudio → onASRResult → messages → onLLMDelta/onLLMText → ChatHistory；VoiceModeToggle → ws.setMode；TTS audio → AudioPlayer
- **`config.js`** — 前端配置：wsUrl (自动根据 location 构造), 音色列表, 默认参数, 音频采样率
- **`utils/websocket.js`** — VoiceChatWebSocket 类：connect/disconnect/sendJson/sendAudio + 高层 API (setVoice, setMode, setSpeed, sendText, sendEnd) + 自动重连。消息通过回调属性分派。
- **`utils/audio-capture.js`** — AudioCapture 类：麦克风采集 pipeline (getUserMedia→AudioContext→ScriptProcessor→重采样→Int16 PCM→onChunk 回调)
- **`utils/audio-playback.js`** — AudioPlayback 类：PCM 播放 (Int16→Float32→AudioBuffer→scheduled play)
- **`components/`**:
  - `StatusBar.vue` — 连接状态指示（绿点/黄脉冲/灰点）
  - `InputModeSelector.vue` — 文字/语音输入切换（两个按钮）
  - `VoiceModeToggle.vue` — 实时语音模式开关（toggle switch）
  - `VoiceSelector.vue` — 男/女声选择按钮
  - `MicRecorder.vue` — 录音按钮 + 录音指示 + ASR 实时预览 + 发送按钮
  - `TextInput.vue` — 文本输入框 + 发送按钮 (Enter 发送)
  - `ChatHistory.vue` — 对话气泡列表（用户靠右/助手靠左，ASR 临时灰色斜体，LLM 打字机效果，思考中三点动画）
  - `AudioPlayer.vue` — 无 UI 的逻辑组件，自动播放 TTS 音频

### WebSocket Protocol

| 方向 | 格式 | type | 字段 | 说明 |
|------|------|------|------|------|
| FE→BE | Binary | — | Int16 PCM, 16kHz mono | 麦克风音频 |
| FE→BE | JSON | `config` | `mode: "voice"\|"text"` | 语音模式开关 |
| FE→BE | JSON | `config` | `voice: "female"\|"male"` | TTS 声音切换 |
| FE→BE | JSON | `config` | `speed: 1.0` | TTS 语速 |
| FE→BE | JSON | `text` | `text: "..."` | 文本输入 |
| FE→BE | JSON | `end` | — | 语音输入结束 |
| FE→BE | JSON | `ping` | — | 心跳 |
| BE→FE | JSON | `status` | `message` | 连接/阶段状态 |
| BE→FE | JSON | `error` | `message` | 错误通知 |
| BE→FE | JSON | `asr_result` | `text, partial` | ASR 转写结果 |
| BE→FE | JSON | `llm_delta` | `text` | LLM 流式增量 |
| BE→FE | JSON | `llm_text` | `text` | LLM 完整回复 |
| BE→FE | Binary | — | Int16 PCM, 24000Hz | TTS 音频 |
| BE→FE | JSON | `tts_end` | — | TTS 合成结束 |
| BE→FE | JSON | `pong` | — | 心跳响应 |

## Config File

```yaml
server:   { host, port: 9766, use_tls: false, cert_file, key_file }
asr:      { url: "ws://127.0.0.1:9765/ws/transcribe", use_tls: false, sample_rate: 16000 }
tts:      { url: "ws://127.0.0.1:20017/ws", use_tls: false, voices: [{value,label}], default_voice, default_speed, sample_rate: 24000 }
llm:      { base_url, api_key: "${LLM_API_KEY}", model, system_prompt, max_tokens, temperature, use_tls: false }
session:  { idle_timeout: 1800, max_history: 10, cleanup_interval: 300 }
frontend: { serve_static: true, static_dir: "../frontend/dist" }
logging:  { level, format }
```

API Key 通过 `${LLM_API_KEY}` 从环境变量读取，避免写入配置文件。

**TLS/HTTPS 支持**: 每个服务配置都有 `use_tls` 开关：
- `server.use_tls: true` → HTTP 服务升级为 HTTPS（需配置 `cert_file`/`key_file`）
- `asr.use_tls: true` → 自动将 `ws://` 升级为 `wss://`
- `tts.use_tls: true` → 自动将 `ws://` 升级为 `wss://`
- `llm.use_tls: true` → 自动将 `http://` 升级为 `https://`

## Key Behaviors

- **按需连接**: ASR/TTS WebSocket 连接在首次使用时建立，非启动时。ASR 在收到第一帧音频时创建，TTS 在需要合成时创建。
- **TTS 串行化**: CosyVoice2 不支持并发合成。Pipeline 内部使用 channel 队列（容量 10）串行处理 TTS 请求。
- **写锁保护**: gorilla/websocket 不支持并发写。所有向前端 WebSocket 的写操作（JSON + Binary）共享一个 sync.Mutex，该锁同时用于 handler 和 pipeline。
- **降级策略**: ASR 不可用 → 前端提示切文字输入；LLM 不可用 → 返回错误不崩溃；TTS 不可用 → 仅返回文本，前端不播放音频。
- **音频重采样**: 前端采集 16kHz → ASR；TTS 输出 24kHz → 前端播放。Go 后端仅做字节透传。
- **会话超时清理**: 独立 goroutine 每隔 5 分钟扫描超过 30 分钟无活动的会话并清理。
