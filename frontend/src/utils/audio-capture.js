/**
 * AudioCapture — 麦克风 PCM 采集工具
 * 基于 realtime_asr 的 FileUpload.vue 中的麦克风逻辑提取
 */
export class AudioCapture {
  constructor({ sampleRate = 16000, chunkMs = 1000, onChunk, onError, onStateChange } = {}) {
    this.sampleRate = sampleRate
    this.chunkMs = chunkMs
    this.onChunk = onChunk         // (int16Buffer: ArrayBuffer) => void
    this.onError = onError         // (error: Error) => void
    this.onStateChange = onStateChange // (recording: boolean) => void

    this._audioCtx = null
    this._processor = null
    this._stream = null
    this._buffer = []              // Float32 累积缓冲
    this._recording = false
  }

  get isRecording() {
    return this._recording
  }

  async start() {
    if (this._recording) return

    try {
      // 获取麦克风权限
      this._stream = await navigator.mediaDevices.getUserMedia({
        audio: {
          sampleRate: { ideal: this.sampleRate },
          echoCancellation: true,
          noiseSuppression: true,
          autoGainControl: true,
        },
      })

      const actualSampleRate = this._stream.getAudioTracks()[0]?.getSettings()?.sampleRate || this.sampleRate

      // 创建 AudioContext
      this._audioCtx = new (window.AudioContext || window.webkitAudioContext)({
        sampleRate: actualSampleRate,
      })

      // 移动端需要 resume
      if (this._audioCtx.state === 'suspended') {
        await this._audioCtx.resume()
      }

      const source = this._audioCtx.createMediaStreamSource(this._stream)

      // ScriptProcessor 缓冲大小
      const bufferSize = Math.pow(2, Math.ceil(Math.log2(actualSampleRate * 0.25)))
      this._processor = this._audioCtx.createScriptProcessor(bufferSize, 1, 1)

      this._processor.onaudioprocess = (event) => {
        if (!this._recording) return
        const input = event.inputBuffer.getChannelData(0)
        this._buffer.push(...input)

        // 积累到 chunkMs 时长后发送
        const chunkSamples = actualSampleRate * (this.chunkMs / 1000)
        while (this._buffer.length >= chunkSamples) {
          const chunk = this._buffer.splice(0, chunkSamples)

          // 如果需要重采样
          let samples = chunk
          if (actualSampleRate !== this.sampleRate) {
            samples = this._resample(chunk, actualSampleRate, this.sampleRate)
          }

          // 转换为 Int16 PCM
          const int16 = this._float32ToInt16(samples)
          if (this.onChunk) {
            this.onChunk(int16.buffer)
          }
        }
      }

      source.connect(this._processor)
      this._processor.connect(this._audioCtx.destination)

      this._recording = true
      if (this.onStateChange) this.onStateChange(true)
    } catch (err) {
      console.error('麦克风启动失败:', err)
      if (this.onError) this.onError(err)
    }
  }

  stop() {
    if (!this._recording) return

    this._recording = false
    if (this.onStateChange) this.onStateChange(false)

    // 发送剩余缓冲
    if (this._buffer.length > 0) {
      const int16 = this._float32ToInt16(this._buffer)
      if (this.onChunk) this.onChunk(int16.buffer)
      this._buffer = []
    }

    // 清理资源
    this._cleanup()
  }

  _cleanup() {
    if (this._processor) {
      this._processor.disconnect()
      this._processor = null
    }
    if (this._audioCtx) {
      this._audioCtx.close()
      this._audioCtx = null
    }
    if (this._stream) {
      this._stream.getTracks().forEach((t) => t.stop())
      this._stream = null
    }
  }

  // 线性插值重采样
  _resample(samples, fromRate, toRate) {
    const ratio = fromRate / toRate
    const newLength = Math.round(samples.length / ratio)
    const result = new Float32Array(newLength)
    for (let i = 0; i < newLength; i++) {
      const srcIdx = i * ratio
      const srcIdxFloor = Math.floor(srcIdx)
      const srcIdxCeil = Math.min(srcIdxFloor + 1, samples.length - 1)
      const t = srcIdx - srcIdxFloor
      result[i] = samples[srcIdxFloor] * (1 - t) + samples[srcIdxCeil] * t
    }
    return result
  }

  // Float32 [-1,1] → Int16
  _float32ToInt16(float32) {
    const int16 = new Int16Array(float32.length)
    for (let i = 0; i < float32.length; i++) {
      const s = Math.max(-1, Math.min(1, float32[i]))
      int16[i] = s < 0 ? s * 0x8000 : s * 0x7FFF
    }
    return int16
  }
}
