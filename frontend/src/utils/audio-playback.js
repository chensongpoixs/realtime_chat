/**
 * AudioPlayback — PCM 音频实时播放工具
 *
 * 业界流式音频播放方案对比：
 * 1. onended 链式调度 — source.onended 中取下一块播放（当前采用）
 * 2. setInterval 定时轮询 — 每 50ms 检查队列，简单但有延迟
 * 3. MediaSource Extensions (MSE) — 浏览器原生流式，适合长音频
 * 4. AudioWorklet — 独立线程处理，最低延迟，适合实时场景
 */
export class AudioPlayback {
  constructor({ sampleRate = 24000, onStart, onEnd } = {}) {
    this.sampleRate = sampleRate
    this.onStart = onStart
    this.onEnd = onEnd

    this._ctx = null
    this._chunks = []         // AudioBuffer 队列
    this._nextPlayTime = 0    // 下一个 buffer 的绝对播放时间
    this._playing = false
    this._started = false     // 是否曾经开始过播放
    this._scheduling = false  // 是否正在调度中（防重入）
    this._totalChunks = 0
  }

  get isPlaying() { return this._playing }
  get queueLength() { return this._chunks.length }

  async _getCtx() {
    if (!this._ctx) {
      try {
        this._ctx = new (window.AudioContext || window.webkitAudioContext)({
          sampleRate: this.sampleRate,
        })
      } catch (e) {
        this._ctx = new (window.AudioContext || window.webkitAudioContext)()
      }
      console.log('AudioPlayback: AudioContext 创建, sampleRate=', this._ctx.sampleRate)
    }
    if (this._ctx.state === 'suspended') {
      await this._ctx.resume()
    }
    return this._ctx
  }

  /**
   * 添加 Int16 PCM 音频块
   * @param {ArrayBuffer} int16Buffer Int16 PCM 原始字节
   */
  async addChunk(int16Buffer) {
    const ctx = await this._getCtx()
    this._totalChunks++

    if (!int16Buffer || int16Buffer.byteLength === 0) {
      console.warn('AudioPlayback: 收到空数据, chunk=', this._totalChunks)
      return
    }

    const int16 = new Int16Array(int16Buffer)
    if (int16.length === 0) {
      console.warn('AudioPlayback: Int16Array 为空, chunk=', this._totalChunks)
      return
    }

    // Int16 → Float32 转换
    const float32 = new Float32Array(int16.length)
    for (let i = 0; i < int16.length; i++) {
      float32[i] = int16[i] / 32768.0
    }

    const audioBuffer = ctx.createBuffer(1, float32.length, this.sampleRate)
    audioBuffer.getChannelData(0).set(float32)

    // 放入队列
    this._chunks.push(audioBuffer)
    console.log('AudioPlayback: chunk=', this._totalChunks, 'samples=', int16.length, 'queue=', this._chunks.length)

    // 首次开始 或 调度器空闲时 启动调度
    if (!this._started) {
      this._started = true
      console.log('AudioPlayback: 开始播放')
      if (this.onStart) this.onStart()
      this._playLoop()
    } else if (!this._scheduling) {
      // 上一个调度链已结束，新数据到达，重启调度
      console.log('AudioPlayback: 新数据到达，重启调度')
      this._playLoop()
    }
    // else: 调度器正在运行，onended 回调会自动取队列中的下一块
  }

  /**
   * 播放循环：从队列取数据并调度播放
   * 用 _scheduling 防重入，onended 回调链式触发
   */
  _playLoop() {
    if (this._scheduling) return  // 已经在调度中
    this._scheduling = true
    this._playing = true

    const ctx = this._ctx
    if (!ctx) {
      this._scheduling = false
      return
    }

    const scheduleNext = () => {
      if (this._chunks.length === 0) {
        // 队列空了，标记调度结束
        this._scheduling = false
        // 检查是否已经完全停止
        if (ctx.currentTime >= this._nextPlayTime - 0.05) {
          this._playing = false
          this._started = false
          this._nextPlayTime = 0
          console.log('AudioPlayback: 播放结束, total_chunks=', this._totalChunks)
          if (this.onEnd) this.onEnd()
        }
        return
      }

      const buf = this._chunks.shift()
      const source = ctx.createBufferSource()
      source.buffer = buf
      source.connect(ctx.destination)

      const now = ctx.currentTime
      const startTime = Math.max(now, this._nextPlayTime)
      source.start(startTime)
      this._nextPlayTime = startTime + buf.duration

      // 关键：当前块结束时，尝试调度下一块
      source.onended = () => {
        scheduleNext()
      }
    }

    scheduleNext()
  }

  /** 停止播放，清空队列 */
  stop() {
    this._chunks = []
    this._playing = false
    this._started = false
    this._scheduling = false
    this._nextPlayTime = 0
    this._totalChunks = 0
    if (this._ctx) {
      this._ctx.close()
      this._ctx = null
    }
  }

  reset() { this.stop() }
}
