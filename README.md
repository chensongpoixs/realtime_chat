# RealTime Chat - 实时语音对话系统

## 概述

RealTime Chat 是一个实时语音对话系统，支持语音和文字两种输入方式。系统将 ASR（语音转文字）→ LLM（大语言模型）→ TTS（文字转语音）串联为完整的语音对话管道。

## 架构

```
前端 (Vue 3) ──WebSocket──▶ Go 业务后端 (:9766)
                                ├──▶ ASR 服务 (realtime_asr :9765)
                                ├──▶ LLM API (OpenAI-compatible)
                                └──▶ TTS 服务 (realtime_tts :20017)
```

## 快速开始

### 1. 启动依赖服务

```bash
# 启动 ASR 服务
cd realtime_asr/backend
python main.py                         # → :9765

# 启动 TTS 服务
conda activate cosyvoice
cd realtime_tts/backend
python server.py                       # → :20017
```

### 2. 配置 LLM API Key

```bash
export LLM_API_KEY="your-api-key"
```

或修改 `backend/config.yaml` 中的 `llm.api_key` 字段。

### 3. 构建前端

```bash
cd realtime_chat/frontend
npm install
npm run build                          # → frontend/dist/
```

### 4. 启动业务后端（已内置前端托管）

```bash
cd realtime_chat/backend
go build -o realtime_chat.exe .
./realtime_chat.exe                    # → :9766
```

### 5. 访问

浏览器直接打开 `http://localhost:9766`

> **说明**: 生产模式下 Go 后端直接托管前端静态文件（`frontend/dist/`），无需额外启动 `npm run dev`。
> 开发时如需热更新，可单独 `cd frontend && npm run dev` 访问 `http://localhost:5173`（Vite 自动代理 API 到后端）。

## 使用方式

### 文字模式（默认）
1. 输入文字 → 回车发送
2. LLM 生成回复 → 实时显示（打字机效果）

### 语音模式
1. 切换到语音输入（🎤 语音按钮）
2. 点击"开始录音" → 说话
3. ASR 实时转写显示
4. 点击"发送"完成输入
5. LLM 生成回复

### 实时语音模式（🔊 实时语音开关）
- 开启后，LLM 回复会自动通过 TTS 合成为语音播放
- 可切换男/女声

## 配置文件

`backend/config.yaml`:

```yaml
server:
  host: "0.0.0.0"
  port: 9766
  use_tls: false             # 设为 true 启用 HTTPS/WSS
  #cert_file: "/path/to/cert.pem"
  #key_file: "/path/to/key.pem"

asr:
  url: "ws://127.0.0.1:9765/ws/transcribe"
  use_tls: false             # true → ws:// 自动升级为 wss://
  sample_rate: 16000

tts:
  url: "ws://127.0.0.1:20017/ws"
  use_tls: false             # true → ws:// 自动升级为 wss://
  voices:
    - value: "female"
      label: "女声"
    - value: "male"
      label: "男声"
  default_voice: "female"
  default_speed: 1.0
  sample_rate: 24000

llm:
  base_url: "https://api.openai.com/v1"
  api_key: "${LLM_API_KEY}"    # 从环境变量读取
  model: "gpt-4o-mini"
  system_prompt: "你是一个友好的语音助手..."
  max_tokens: 512
  temperature: 0.7
  timeout: 30
  use_tls: false             # true → http:// 自动升级为 https://

session:
  idle_timeout: 1800    # 30分钟超时
  max_history: 10       # 保留10轮对话
  cleanup_interval: 300  # 5分钟清理一次

frontend:
  serve_static: true    # 启用后端托管前端静态文件
  static_dir: "../frontend/dist"  # 前端构建产物目录
```

## LLM API 兼容性

支持所有 OpenAI-compatible API，包括：
- OpenAI (api.openai.com)
- vLLM 部署
- Ollama (http://localhost:11434/v1)
- DeepSeek
- 通义千问 (通过兼容网关)

修改 `base_url` 和 `model` 即可切换。

## 技术栈

| 层级 | 技术 |
|------|------|
| 业务后端 | Go 1.22+ |
| WebSocket | gorilla/websocket |
| 配置 | gopkg.in/yaml.v3 |
| 前端 | Vue 3 + Vite 5 |
| 音频采集 | Web Audio API (getUserMedia) |
| 音频播放 | Web Audio API (AudioContext) |
