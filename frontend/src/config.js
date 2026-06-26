/**
 * 前端配置文件
 * 修改此文件来调整 WebSocket 连接地址和默认参数
 */
const config = {
  // WebSocket 服务地址（开发环境由 Vite proxy 代理）
  wsUrl: (() => {
    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:'
    return `${proto}//${location.host}/ws/chat`
  })(),

  // 默认声音类型
  defaultVoice: 'female',

  // 可选声音列表
  voices: [
    { value: 'female', label: '女声' },
    { value: 'male', label: '男声' },
  ],

  // 默认输入模式: 'voice' | 'text'
  defaultInputMode: 'text',

  // 默认是否开启实时语音模式
  defaultVoiceMode: false,

  // 默认语速
  defaultSpeed: 1.0,

  // 自动重连间隔 (毫秒), 0 表示不重连
  reconnectInterval: 3000,

  // 音频配置
  audio: {
    micSampleRate: 16000,     // 麦克风采样率
    micChunkMs: 1000,         // 麦克风采集块时长(ms)
    ttsSampleRate: 24000,     // TTS 播放采样率
  },
}

export default config
