<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import ConnectionBadge from '@/components/common/ConnectionBadge.vue'
import BingoCardPaper from '@/components/bingo/BingoCardPaper.vue'
import ChatContainer from '@/components/chat/ChatContainer.vue'
import { useRoomWebSocketStore } from '@/stores/roomWebSocket'
import { useRoute } from 'vue-router'
import type { RoomCode } from '@/api/schema'
import { useRoomConnection } from '@/composables/useRoomConnection'
import { storeToRefs } from 'pinia'
import { createTimeline } from 'animejs'
import confetti from 'canvas-confetti'
import { Fireworks } from 'fireworks-js'

const route = useRoute()
const roomCode = computed(() => route.params.roomCode as RoomCode | undefined)
const roomWebSocketStore = useRoomWebSocketStore()
const { roomState, card, latestCardChanges } = storeToRefs(roomWebSocketStore)
const { joinError: errorMessage } = storeToRefs(roomWebSocketStore)

const fireworksOverlay = ref<HTMLElement | null>(null)
const cardElement = ref<HTMLElement | null>(null)
const winId = ref(0)
let celebration: ReturnType<typeof createTimeline> | undefined
let fireworks: Fireworks | undefined
const isGameWaiting = computed(() => roomState.value === 'waiting')

useRoomConnection(roomCode, { mode: 'participant', join: true })

onBeforeUnmount(stopCelebration)

watch(
  () => latestCardChanges.value?.newBingoLines,
  (newBingoLines) => {
    if (!newBingoLines?.length) return

    stopCelebration()
    winId.value = card.value?.bingoLines.length ?? 0
    playBingoFireworks()
    celebration = createTimeline()
      .call(() => fireworks?.launch(9), 420)
      .call(() => launchConfetti(76), 630)
      .call(() => fireworks?.launch(6), 940)
      .call(() => launchConfetti(76), 1180)
      .call(() => fireworks?.launch(5), 1680)
      .call(() => launchConfetti(48), 1960)
      .call(() => fireworks?.stop(true), 3600)
  },
)

function launchConfetti(particleCount: number) {
  if (!cardElement.value) return
  const { left, top, width, height } = cardElement.value.getBoundingClientRect()
  const center = (left + width / 2) / window.innerWidth
  const offset = Math.min(0.46, (width / window.innerWidth) * 0.56)

  for (const side of [-1, 1]) {
    void confetti({
      particleCount,
      angle: 90 + side * 44,
      spread: 58,
      gravity: 1.18,
      ticks: 145,
      scalar: 0.95,
      startVelocity: window.innerWidth < 550 ? 34 : 45,
      origin: {
        x: center + side * offset,
        y: (top + height / 2) / window.innerHeight + 0.16,
      },
      zIndex: 32,
      colors: ['#ff4267', '#29bded', '#ffa700', '#9357ee', '#37cb93'],
    })
  }
}

function playBingoFireworks() {
  if (!fireworksOverlay.value) return

  fireworks = new Fireworks(fireworksOverlay.value, {
    autoresize: true,
    opacity: 0.78,
    acceleration: 1.03,
    friction: 0.965,
    gravity: 1.18,
    particles: 120,
    explosion: 8,
    intensity: 46,
    traceLength: 3.1,
    traceSpeed: 8,
    rocketsPoint: { min: 8, max: 92 },
    hue: { min: 185, max: 345 },
    delay: { min: 8, max: 20 },
    brightness: { min: 84, max: 100 },
    decay: { min: 0.011, max: 0.022 },
    flickering: 42,
    lineWidth: {
      explosion: { min: 1.8, max: 4.4 },
      trace: { min: 1.4, max: 3.4 },
    },
    lineStyle: 'round',
    mouse: {
      click: false,
      move: false,
      max: 0,
    },
    sound: {
      enabled: false,
      files: [],
      volume: { min: 0, max: 0 },
    },
  })

  fireworks.start()
  fireworks.launch(12)
}

function stopCelebration() {
  celebration?.cancel()
  confetti.reset()
  fireworks?.stop(true)
  fireworks = undefined
}
</script>

<template>
  <div class="participant-room">
    <ConnectionBadge />
    <UAlert v-if="errorMessage" :description="errorMessage" color="error" />
    <div class="participant-room__card">
      <div v-if="isGameWaiting" class="participant-room__waiting">
        <p class="participant-room__waiting-title">ゲームはまだ始まっていません</p>
        <p class="participant-room__waiting-text">開始されるまでお待ちください</p>
      </div>
      <template v-else>
        <p role="status" class="participant-room__status">
          <span
            v-if="roomState === 'finished'"
            class="block transition-opacity duration-500 ease-out starting:opacity-0"
          >
            ゲームが終了しました
          </span>
          <span v-else-if="latestCardChanges?.newBingoLines.length" class="sr-only">ビンゴ！</span>
        </p>
        <div ref="cardElement" class="participant-room__bingo-card">
          <div
            v-if="winId"
            :key="winId"
            class="bingo-celebration"
            aria-hidden="true"
            @animationend.self="winId = 0"
          >
            <span class="bingo-celebration__text">BINGO!!</span>
          </div>
          <BingoCardPaper
            :card="card"
            :card-changes="latestCardChanges"
            :placeholder="card === null"
          />
        </div>
      </template>
    </div>
    <ChatContainer
      v-if="roomCode"
      class="participant-room__chat"
      :room-code="roomCode"
      textarea
      variant="participant"
    />

    <div ref="fireworksOverlay" class="participant-room__fireworks"></div>
  </div>
</template>

<style scoped>
.participant-room {
  display: flex;
  height: 100dvh;
  padding: 18px;

  background:
    radial-gradient(circle at 12% 18%, rgb(176 226 255 / 0.75), transparent 34%),
    radial-gradient(circle at 82% 16%, rgb(255 197 223 / 0.7), transparent 32%),
    radial-gradient(circle at 24% 82%, rgb(194 255 231 / 0.65), transparent 36%),
    radial-gradient(circle at 78% 76%, rgb(211 198 255 / 0.7), transparent 34%),
    linear-gradient(135deg, #f7fbff 0%, #fff8fd 48%, #f4fff9 100%);
}

.participant-room__card {
  display: flex;
  flex-direction: column;
  flex: 1;
  align-items: center;
  justify-content: center;
  container-type: size;
}

.participant-room__status {
  min-height: 1lh;
  margin-bottom: 3cqh;
  color: #173f75;
  font-size: clamp(18px, 6cqw, 32px);
  font-weight: 900;
  letter-spacing: 0.04em;
}

.bingo-celebration {
  position: absolute;
  top: 50%;
  left: 50%;
  z-index: 33;
  display: grid;
  width: 81%;
  aspect-ratio: 1 / 0.58;
  place-items: center;
  pointer-events: none;
  transform: translate(-50%, -50%);
  animation: celebration-pop 1800ms ease-out 480ms both;
}

.bingo-celebration__text {
  position: relative;
  z-index: 2;
  padding: 2.1cqw 3.8cqw;
  border-radius: 3.4cqw;
  background: rgb(255 255 255 / 0.84);
  box-shadow: 0 10px 28px rgb(255 154 209 / 0.24);
  color: #f06fb1;
  font-size: clamp(30px, 10.5cqw, 72px);
  font-weight: 950;
  line-height: 1;
  text-shadow:
    0 2px 0 #ffffff,
    0 0 18px rgb(255 214 239 / 0.9);
  animation: bingo-text-bounce 1500ms ease-out 480ms both;
}

@keyframes celebration-pop {
  0% {
    opacity: 0;
    transform: translate(-50%, -50%) scale(0.88);
  }
  12%,
  76% {
    opacity: 1;
  }
  100% {
    opacity: 0;
    transform: translate(-50%, -50%) scale(1.02);
  }
}

@keyframes bingo-text-bounce {
  0% {
    transform: scale(0.7) rotate(-2deg);
  }
  26% {
    transform: scale(1.06) rotate(1deg);
  }
  48%,
  100% {
    transform: scale(1) rotate(0);
  }
}

.participant-room__bingo-card {
  position: relative;
  container-type: inline-size;
  width: min(85cqw, 72cqh);
}

.participant-room__chat {
  width: 360px;
  flex-shrink: 0;
  height: 100%;
}

.participant-room__waiting {
  width: 60%;
  padding: 30px;
  border: 1px solid rgb(255 255 255 / 0.7);
  border-radius: 14px;
  background: rgb(255 255 255 / 0.82);
  box-shadow: 0 14px 40px rgb(20 55 110 / 0.14);
  color: #1f3556;
  text-align: center;
  backdrop-filter: blur(12px) saturate(1.15);
}

.participant-room__waiting-title {
  margin: 0;
  font-size: 22px;
  font-weight: 900;
  line-height: 1.35;
}

.participant-room__waiting-text {
  margin: 10px 0 0;
  color: #50627d;
  font-size: 15px;
  font-weight: 700;
  line-height: 1.45;
}

.participant-room__fireworks {
  position: fixed;
  inset: 0;
  z-index: 30;
  overflow: hidden;
  mix-blend-mode: screen;
  pointer-events: none;
}

.participant-room__fireworks :deep(canvas) {
  display: block;
  width: 100% !important;
  height: 100% !important;
}

@media (max-width: 639px) {
  .participant-room {
    height: 100dvh;
    align-items: center;
    justify-content: center;
    gap: 0;
    padding: 8px 8px 68px;
  }

  .participant-room__card {
    width: 100%;
    height: 100%;
  }

  .participant-room__waiting {
    width: min(100%, 340px);
    padding: 22px 18px;
  }

  .participant-room__waiting-title {
    font-size: 18px;
  }

  .participant-room__waiting-text {
    font-size: 13px;
  }

  .participant-room__chat {
    width: auto;
    height: auto;
    min-height: 0;
  }
}
</style>
