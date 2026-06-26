/**
 * VoiceChatWebSocket — 前端 WebSocket 客户端封装
 * 支持自动重连、JSON + Binary 混合通信
 */
export class VoiceChatWebSocket {
  constructor({ url, reconnectInterval = 3000 }) {
    this.url = url
    this.reconnectInterval = reconnectInterval
    this.ws = null
    this.shouldReconnect = true
    this.reconnectTimer = null
    this._connected = false

    // 回调函数
    this.onStatusChange = null        // (status: string)
    this.onError = null               // (message: string)
    this.onASRResult = null           // (text: string, partial: boolean)
    this.onLLMReasoningDelta = null   // (text: string) 思考过程增量
    this.onLLMDelta = null            // (text: string)
    this.onLLMText = null             // (text: string)
    this.onTTSAudio = null            // (pcmData: ArrayBuffer)
    this.onTTSEnd = null              // ()
  }

  get connected() {
    return this._connected
  }

  connect() {
    if (this.ws && (this.ws.readyState === WebSocket.CONNECTING || this.ws.readyState === WebSocket.OPEN)) {
      return
    }

    this._setStatus('connecting')
    this.ws = new WebSocket(this.url)
    this.ws.binaryType = 'arraybuffer'

    this.ws.onopen = () => {
      this._connected = true
      this._setStatus('connected')
    }

    this.ws.onmessage = (event) => {
      if (event.data instanceof ArrayBuffer) {
        // 二进制: TTS 音频数据
        if (this.onTTSAudio) {
          this.onTTSAudio(event.data)
        }
      } else {
        // JSON 消息
        try {
          const msg = JSON.parse(event.data)
          this._handleMessage(msg)
        } catch (e) {
          console.warn('消息解析失败:', e)
        }
      }
    }

    this.ws.onerror = (e) => {
      console.error('WebSocket 错误:', e)
      this._setStatus('error')
      if (this.onError) this.onError('连接错误')
    }

    this.ws.onclose = () => {
      this._connected = false
      this._setStatus('disconnected')
      this._tryReconnect()
    }
  }

  disconnect() {
    this.shouldReconnect = false
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer)
      this.reconnectTimer = null
    }
    if (this.ws) {
      this.ws.close()
      this.ws = null
    }
    this._connected = false
    this._setStatus('disconnected')
  }

  // 发送 JSON 消息
  sendJson(obj) {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(obj))
    }
  }

  // 发送 PCM 音频（base64 编码为 JSON）
  sendAudio(int16Buffer) {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      const bytes = new Uint8Array(int16Buffer)
      let binary = ''
      for (let i = 0; i < bytes.byteLength; i++) {
        binary += String.fromCharCode(bytes[i])
      }
      const base64 = btoa(binary)
      this.sendJson({ type: 'audio', data: base64 })
    }
  }

  // 高层 API
  setVoice(voice) {
    this.sendJson({ type: 'config', voice })
  }

  setMode(mode) {
    this.sendJson({ type: 'config', mode })
  }

  setSpeed(speed) {
    this.sendJson({ type: 'config', speed })
  }

  sendText(text) {
    this.sendJson({ type: 'text', text })
  }

  sendEnd() {
    this.sendJson({ type: 'end' })
  }

  sendPing() {
    this.sendJson({ type: 'ping' })
  }

  // ─── 内部方法 ───

  _handleMessage(msg) {
    switch (msg.type) {
      case 'status':
        // 服务器状态消息（如"已连接"），不覆盖连接状态
        console.log('服务器状态:', msg.message)
        break
      case 'error':
        if (this.onError) this.onError(msg.message)
        break
      case 'asr_result':
        if (this.onASRResult) this.onASRResult(msg.text, msg.partial)
        break
      case 'llm_reasoning_delta':
        if (this.onLLMReasoningDelta) this.onLLMReasoningDelta(msg.text)
        break
      case 'llm_delta':
        if (this.onLLMDelta) this.onLLMDelta(msg.text)
        break
      case 'llm_text':
        if (this.onLLMText) this.onLLMText(msg.text)
        break
      case 'audio_tts':
        // base64 PCM → ArrayBuffer
        if (this.onTTSAudio && msg.data) {
          const binary = atob(msg.data)
          const buf = new Uint8Array(binary.length)
          for (let i = 0; i < binary.length; i++) buf[i] = binary.charCodeAt(i)
          this.onTTSAudio(buf.buffer)
        }
        break
      case 'tts_end':
        if (this.onTTSEnd) this.onTTSEnd()
        break
      default:
        console.log('未处理的消息类型:', msg.type)
    }
  }

  _setStatus(status) {
    this._connected = status === 'connected'
    if (this.onStatusChange) this.onStatusChange(status)
  }

  _tryReconnect() {
    if (!this.shouldReconnect || this.reconnectInterval <= 0) return
    this.reconnectTimer = setTimeout(() => {
      this.connect()
    }, this.reconnectInterval)
  }
}
