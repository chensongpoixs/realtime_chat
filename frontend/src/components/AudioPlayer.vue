<template>
  <!-- 无 UI，纯逻辑组件，自动播放 TTS 音频 -->
  <div v-if="false"></div>
</template>

<script setup>
import { AudioPlayback } from '../utils/audio-playback.js'
import config from '../config.js'

let player = null

function getPlayer() {
  if (!player) {
    player = new AudioPlayback({
      sampleRate: config.audio.ttsSampleRate,
      onStart: () => {},
      onEnd: () => {},
    })
  }
  return player
}

function addChunk(pcmData) {
  getPlayer().addChunk(pcmData)
}

function stop() {
  if (player) {
    player.stop()
    player = null
  }
}

defineExpose({ addChunk, stop })
</script>
