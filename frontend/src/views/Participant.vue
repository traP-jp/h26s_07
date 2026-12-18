<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useElementSize, useWindowSize } from '@vueuse/core'
import RollingBall from '@/components/bingo/RollingBall.vue'
import { getBallPalette } from '@/components/display/ballPalette'
import ConnectionBadge from '@/components/common/ConnectionBadge.vue'
import BingoCardPaper from '@/components/bingo/BingoCardPaper.vue'
import ChatContainer from '@/components/chat/ChatContainer.vue'
import { useRoomWebSocketStore } from '@/stores/roomWebSocket'
import { useRoute } from 'vue-router'
import type { RoomCode } from '@/api/schema'
import { useRoomConnection } from '@/composables/useRoomConnection'
import { storeToRefs } from 'pinia'
import { createTimeline, stagger } from 'animejs'
import confetti from 'canvas-confetti'
import { Fireworks } from 'fireworks-js'

const route = useRoute()
const roomCode = computed(() => route.params.roomCode as RoomCode | undefined)
const roomWebSocketStore = useRoomWebSocketStore()
const { height: viewportHeight } = useWindowSize({ type: 'visual' })
const stage = ref<HTMLElement>()
const board = ref<HTMLElement>()
const { height: stageHeight } = useElementSize(stage)
const { height: boardHeight } = useElementSize(board)
const chatDistance = ref(0)
const dragging = ref(false)

function slideChat(distance: number, active: boolean) {
  chatDistance.value = distance
  dragging.value = active
}

// 開閉中もマスを再レイアウトせず、履歴とカードを残りの領域の中央に収める。
const boardStyle = computed(() => {
  if (!chatDistance.value || !boardHeight.value) return undefined
  const available = stageHeight.value - chatDistance.value
  const scale = Math.min(1, (available * 0.86) / boardHeight.value)
  return {
    transform: `translateY(-${chatDistance.value / 2}px) scale(${scale})`,
    '--history-scale': Math.min(1.5, Math.max(1, 0.75 / scale)),
  }
})

const { roomState, card, latestCardChanges, pickedBalls, pickState } =
  storeToRefs(roomWebSocketStore)
const recentBalls = computed(() =>
  pickState.value === 'picking'
    ? [...pickedBalls.value.slice(-4), 'rolling' as const]
    : pickedBalls.value.slice(-5),
)
const latestBall = computed(() => recentBalls.value.at(-1))
const { joinError: errorMessage } = storeToRefs(roomWebSocketStore)

const fireworksOverlay = ref<HTMLElement | null>(null)
const confettiCanvas = ref<HTMLCanvasElement | null>(null)
let fireConfetti: ReturnType<typeof confetti.create> | undefined
const cardElement = ref<HTMLElement | null>(null)
const backdrop = ref<HTMLElement | null>(null)
const winLabel = ref<HTMLElement | null>(null)
let celebration: ReturnType<typeof createTimeline> | undefined
let fireworks: Fireworks | undefined
const isGameWaiting = computed(() => roomState.value === 'waiting')

useRoomConnection(roomCode, { mode: 'participant', join: true })

onBeforeUnmount(stopCelebration)

// 途中参加や再接続で復元したカードは、そのまま表示する。
watch(
  roomState,
  (state, previous) => {
    if (
      previous !== 'waiting' ||
      state !== 'playing' ||
      roomWebSocketStore.latestEvent?.type !== 'GameStarted'
    )
      return

    cardElement.value?.animate(
      [
        {
          transform:
            'perspective(1100px) translate(18%, -110dvh) rotateX(32deg) rotateZ(14deg) scale(.78)',
          easing: 'cubic-bezier(.24,.35,.25,1)',
        },
        {
          offset: 0.72,
          transform:
            'perspective(1100px) translate(-.8%, 1.4%) rotateX(0deg) rotateZ(-1.6deg) scale(1.01)',
          easing: 'ease-out',
        },
        { transform: 'none' },
      ],
      { duration: 760 },
    )
  },
  { flush: 'post' },
)

watch(
  () => latestCardChanges.value?.newBingoLines,
  (newBingoLines) => {
    if (!newBingoLines?.length || !backdrop.value || !winLabel.value) return

    stopCelebration()
    playBingoFireworks()
    celebration = createTimeline()
      .add(backdrop.value, { opacity: [0, 1], duration: 220 }, 380)
      .call(() => fireworks?.launch(9), 420)
      .add(
        winLabel.value.querySelectorAll('span'),
        {
          scale: [2.2, 1],
          opacity: [0, 1],
          duration: 320,
          ease: 'outBack(2)',
          delay: stagger(35, { from: 'center' }),
        },
        625,
      )
      .call(() => launchConfetti(76), 630)
      .call(() => fireworks?.launch(6), 940)
      .call(() => launchConfetti(76), 1180)
      .call(() => fireworks?.launch(5), 1680)
      .call(() => launchConfetti(48), 1960)
      .add([winLabel.value, backdrop.value], { opacity: 0, duration: 300 }, 2170)
      .call(() => fireworks?.stop(true), 3600)
  },
)

function launchConfetti(particleCount: number) {
  if (!cardElement.value || !confettiCanvas.value) return
  fireConfetti ??= confetti.create(confettiCanvas.value, { resize: true })
  const { left, top, width, height } = cardElement.value.getBoundingClientRect()
  const center = (left + width / 2) / window.innerWidth
  const offset = Math.min(0.46, (width / window.innerWidth) * 0.56)

  for (const side of [-1, 1]) {
    void fireConfetti({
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
  celebration?.revert()
  fireConfetti?.reset()
  fireworks?.stop(true)
  fireworks = undefined
}
</script>

<template>
  <div class="participant-room" :style="{ '--viewport': viewportHeight + 'px' }">
    <ConnectionBadge />
    <UAlert v-if="errorMessage" :description="errorMessage" color="error" />
    <div ref="stage" class="participant-room__card">
      <div v-if="roomState === null" class="participant-room__waiting" role="status">
        <p class="participant-room__waiting-title">読み込み中...</p>
      </div>
      <div v-else-if="isGameWaiting" class="participant-room__waiting">
        <p class="participant-room__waiting-title">ゲームはまだ始まっていません</p>
        <p class="participant-room__waiting-text">開始されるまでお待ちください</p>
      </div>
      <div v-else ref="board" class="board" :class="{ dragging }" :style="boardStyle">
        <div role="status" class="participant-room__status">
          <span
            v-if="roomState === 'finished'"
            class="block transition-opacity duration-500 ease-out starting:opacity-0"
          >
            ゲームが終了しました
          </span>
          <div v-else-if="latestBall !== undefined" class="draws">
            <span v-if="latestBall === 'rolling'" class="sr-only">抽選中</span>
            <span v-else class="sr-only">直近の抽選番号 {{ latestBall }}</span>
            <TransitionGroup
              tag="div"
              name="draw"
              class="draw-track"
              aria-hidden="true"
              :style="{ '--history': recentBalls.length - 1 }"
            >
              <span
                v-for="(ball, index) in recentBalls"
                :key="ball"
                class="draw-slot"
                :class="{ 'latest-ball': ball === latestBall }"
                :style="{
                  '--age': recentBalls.length - 1 - index,
                  '--ball': ball === 'rolling' ? undefined : getBallPalette(ball).picked,
                }"
              >
                <RollingBall v-if="ball === 'rolling'" />
                <span v-else class="draw-number">{{ ball }}</span>
              </span>
            </TransitionGroup>
          </div>
          <span v-if="latestCardChanges?.newBingoLines.length" class="sr-only">ビンゴ！</span>
        </div>
        <div ref="cardElement" class="participant-room__bingo-card">
          <div ref="winLabel" class="bingo-celebration" aria-hidden="true">
            <span v-for="letter in 'BINGO'" :key="letter">{{ letter }}</span>
          </div>
          <BingoCardPaper
            :card="card"
            :card-changes="latestCardChanges"
            :placeholder="card === null"
          />
        </div>
      </div>
    </div>
    <ChatContainer
      v-if="roomCode"
      class="participant-room__chat"
      :room-code="roomCode"
      textarea
      variant="participant"
      @slide="slideChat"
    />

    <div ref="backdrop" class="bingo-backdrop" aria-hidden="true"></div>
    <canvas ref="confettiCanvas" class="bingo-confetti" aria-hidden="true"></canvas>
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

.board {
  display: flex;
  flex-direction: column;
  align-items: center;
  flex: none;
}

.participant-room__status {
  display: flex;
  align-items: center;
  gap: 12px;
  --size: clamp(34px, min(10cqh, 16cqw), 72px);
  --inset: clamp(6px, 2cqh, 12px);
  height: calc(var(--size) + 2 * var(--inset) + 2px);
  margin-bottom: clamp(7cqh, 13cqh - 28px, 9cqh);
  flex: none;
  color: #173f75;
  font-size: clamp(14px, min(6cqw, 7cqh), 32px);
  font-weight: 900;
  letter-spacing: 0.04em;
}

.draws {
  overflow: hidden;
  padding: var(--inset);
  border: 1px solid rgb(255 255 255 / 75%);
  border-radius: 999px;
  background: rgb(255 255 255 / 38%);
  backdrop-filter: blur(14px) saturate(1.2);
  box-shadow: 0 4px 16px rgb(23 63 117 / 7%);
}

/* 最新の球を基準に、同じ数字を履歴の位置まで動かす。 */
.draw-track {
  --step: max(31px, var(--size) * 0.74);
  --gap: calc(var(--size) * 0.18);
  --slide: 440ms cubic-bezier(0.22, 0.72, 0.22, 1);
  position: relative;
  height: var(--size);
  width: calc(var(--size) + var(--history) * var(--step) + min(1, var(--history)) * var(--gap));
  transition: width var(--slide);
  letter-spacing: normal;
  font-variant-numeric: tabular-nums;
}
.draw-slot {
  position: absolute;
  right: 0;
  width: var(--size);
  height: var(--size);
  --position: calc(-50% - var(--gap) - (var(--age) - 0.5) * var(--step));
  translate: var(--position);
  transition: translate var(--slide);
}
.latest-ball {
  translate: 0;
}
.draw-number {
  display: grid;
  place-items: center;
  height: 100%;
  border-radius: 50%;
  font-size: calc(var(--size) * 0.42);
  font-weight: 800;
  color: #486082;
  scale: 0.8;
  transition:
    scale var(--slide),
    color 260ms ease 60ms,
    background-color 260ms ease 60ms,
    box-shadow 260ms ease;
}
.latest-ball .draw-number {
  scale: 1;
  color: white;
  background-color: var(--ball);
  box-shadow: 0 3px 9px rgb(0 0 0 / 8%);
}
.draw-enter-active {
  transition:
    scale 320ms ease-out 100ms,
    opacity 200ms ease-out 100ms;
}
.draw-leave-active:where(:not(.latest-ball)) {
  transition:
    translate var(--slide),
    opacity 160ms ease-in;
}
.draw-leave-to:where(:not(.latest-ball)) {
  translate: calc(var(--position) - var(--step) - var(--inset));
  opacity: 0;
}
.draw-leave-active:where(.latest-ball) {
  transition:
    scale 180ms ease-in,
    opacity 180ms ease-in;
}
.draw-enter-from,
.draw-leave-to:where(.latest-ball) {
  opacity: 0;
  scale: 0.78;
}
.bingo-confetti {
  position: fixed;
  inset: 0;
  z-index: 32;
  width: 100%;
  height: 100%;
  pointer-events: none;
}

.bingo-backdrop {
  position: fixed;
  inset: 0;
  z-index: 29;
  opacity: 0;
  background: rgb(28 16 33 / 46%);
  pointer-events: none;
}

.bingo-celebration {
  position: absolute;
  inset: 0;
  z-index: 33;
  display: flex;
  align-items: center;
  justify-content: center;
  pointer-events: none;
  color: #ffdb4d;
  font-size: 21cqw;
  font-weight: 900;
  line-height: 1;
  text-shadow: 0 0.04em 0.16em rgb(0 0 0 / 55%);
}

.bingo-celebration span {
  opacity: 0;
}

.participant-room__bingo-card {
  position: relative;
  container-type: inline-size;
  width: min(92cqw, 59cqh, 70cqh - 40px);
}

@media (min-width: 640px) {
  .participant-room__chat {
    width: clamp(320px, 34vw, 440px);
    flex-shrink: 0;
    height: 100%;
  }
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
    --chat-peek: calc(58px + env(safe-area-inset-bottom));
    --chat-motion: 380ms cubic-bezier(0.22, 0.78, 0.24, 1);
    position: relative;
    overflow: clip;
    height: var(--viewport);
    flex-direction: column;
    padding: 0;
  }

  .participant-room__card {
    min-height: 0;
    margin-bottom: var(--chat-peek);
    padding: 6px 8px;
  }

  .participant-room__status {
    transform: scale(var(--history-scale, 1));
  }

  .board:not(.dragging) .participant-room__status,
  .board:not(.dragging) {
    transition: transform var(--chat-motion);
  }

  .participant-room__bingo-card {
    width: min(92cqw, 63cqh, 70cqh - 40px);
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
}
</style>
