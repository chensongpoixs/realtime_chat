/**
 * AudioPlayback — PCM 音频实时播放工具
 * 基于 realtime_tts 的 AudioPlayer.vue 逻辑提取
 */
export class AudioPlayback {
  constructor({ sampleRate = 24000, onStart, onEnd } = {}) {
    this.sampleRate = sampleRate
    this.onStart = onStart
    this.onEnd = onEnd

    this._ctx = null
    this._chunks = []       // 待播放的 AudioBuffer 队列
    this._nextPlayTime = 0  // 下一个 buffer 的开始时间
    this._playing = false
    this._started = false
  }

  get isPlaying() {
    return this._playing
  }

  get queueLength() {
    return this._chunks.length
  }

  _getCtx() {
    if (!this._ctx) {
      this._ctx = new (window.AudioContext || window.webkitAudioContext)({
        sampleRate: this.sampleRate,
      })
    }
    if (this._ctx.state === 'suspended') {
      this._ctx.resume()
    }
    return this._ctx
  }

  // 添加 Int16 PCM 音频块到播放队列
  addChunk(int16Buffer) {
    const ctx = this._getCtx()
    const int16 = new Int16Array(int16Buffer)
    const float32 = new Float32Array(int16.length)
    for (let i = 0; i < int16.length; i++) {
      float32[i] = int16[i] / 32768.0
    }

    const audioBuffer = ctx.createBuffer(1, float32.length, this.sampleRate)
    audioBuffer.getChannelData(0).set(float32)

    this._chunks.push(audioBuffer)

    // 如果尚未开始播放，自动开始
    if (!this._started) {
      this._started = true
      this._playing = true
      if (this.onStart) this.onStart()
      this._scheduleNext()
    } else if (!this._playing) {
      // 恢复播放
      this._playing = true
      this._scheduleNext()
    }
  }

  _scheduleNext() {
    const ctx = this._getCtx()
    const now = ctx.currentTime

    while (this._chunks.length > 0) {
      const buf = this._chunks.shift()
      const source = ctx.createBufferSource()
      source.buffer = buf
      source.connect(ctx.destination)

      const startTime = Math.max(now, this._nextPlayTime)
      source.start(startTime)
      this._nextPlayTime = startTime + buf.duration

      source.onended = () => {
        if (this._chunks.length === 0 && ctx.currentTime >= this._nextPlayTime - 0.05) {
          this._playing = false
          this._started = false
          this._nextPlayTime = 0
          if (this.onEnd) this.onEnd()
        }
      }
    }
  }

  // 停止播放，清空队列
  stop() {
    this._chunks = []
    this._playing = false
    this._started = false
    this._nextPlayTime = 0
    if (this._ctx) {
      this._ctx.close()
      this._ctx = null
    }
  }

  reset() {
    this.stop()
  }
}
