<script setup lang="ts">
import { useRoomWebSocketStore } from '@/stores/roomWebSocket'

// 同じ抽選なら両画面で同じ数字が回る。確定番号はサーバーから受け取る。
const round = useRoomWebSocketStore().pickedBalls.length
const numbers = Array.from({ length: 6 }, (_, i) => 1 + ((round * 31 + i * 17) % 75))
</script>

<template>
  <div class="rolling-ball" aria-hidden="true">
    <div class="reel">
      <span
        v-for="(number, index) in numbers"
        :key="index"
        :style="{ transform: `rotateX(${index * 60}deg) translateZ(46cqw)` }"
        >{{ number }}</span
      >
    </div>
  </div>
</template>

<style scoped>
.rolling-ball {
  --blue: #4f7fe8;
  position: relative;
  container-type: inline-size;
  width: 100%;
  aspect-ratio: 1;
  overflow: hidden;
  border-radius: 50%;
  background: var(--blue);
  box-shadow: 0 3px 9px rgb(0 0 0 / 8%);
  color: white;
}
.rolling-ball::after {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(var(--blue) 6%, transparent 40% 60%, var(--blue) 94%);
}
.reel {
  height: 100%;
  transform-style: preserve-3d;
  animation: roll 640ms linear infinite;
}
.reel span {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  font-weight: 900;
  font-size: 40cqw;
  backface-visibility: hidden;
}
@keyframes roll {
  to {
    transform: rotateX(-360deg);
  }
}
</style>
