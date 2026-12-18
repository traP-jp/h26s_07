<script setup lang="ts">
import type { Card, CardCell as CardCellType, CardChanges } from '@/api/schema'
import CardCell from '@/components/bingo/CardCell.vue'
import { computed } from 'vue'

const {
  card,
  cardChanges = null,
  placeholder = false,
} = defineProps<{
  card?: Card | null
  cardChanges?: CardChanges | null
  placeholder?: boolean
}>()

const cardNo = computed(() => card?.cardNumber ?? 'not assigned')
const title = ['B', 'I', 'N', 'G', 'O']
const placeholderCells: CardCellType[] = Array.from({ length: 25 }, (_, index) => ({
  index,
  number: index === 12 ? null : 0,
  displayText: index === 12 ? 'FREE' : '?',
  cellState: index === 12 ? 'open' : 'closed',
}))
const cells = computed(() => card?.cells ?? placeholderCells)

const waves = computed(() => {
  const delays = new Map<number, string>()
  for (const line of cardChanges?.newBingoLines ?? []) {
    line.forEach((index, order) => {
      if (!delays.has(index)) delays.set(index, `${420 + order * 90}ms`)
    })
  }
  return delays
})
</script>

<template>
  <div class="bingo-paper">
    <div :key="card?.bingoLines.length" class="bingo-title" :class="{ celebrate: waves.size }">
      <div
        v-for="(letter, index) in title"
        :key="letter"
        class="bingo-title-cell"
        :style="{ '--delay': 740 + index * 60 + 'ms' }"
      >
        {{ letter }}
      </div>
    </div>

    <div class="bingo-cells">
      <div
        v-for="cell in cells"
        :key="cell.index"
        class="grid-cell"
        :class="{
          'new-reach':
            cell.cellState === 'reach' &&
            cardChanges?.newReachLines.some((line) => line.includes(cell.index)),
          wave: waves.has(cell.index),
          hit: cardChanges?.openedCellIndices.includes(cell.index),
        }"
        :style="{ '--delay': waves.get(cell.index) }"
      >
        <span v-if="cell.cellState === 'reach'" class="reach-corner">
          <span class="sr-only">リーチ、あと</span>
        </span>
        <CardCell :cell="cell" />
      </div>
    </div>

    <div class="card-no">Card No. {{ cardNo }}</div>
    <div v-if="placeholder || !card" class="bingo-placeholder-message">
      カードはまだ配られていません
    </div>
  </div>
</template>

<style scoped>
.bingo-paper {
  position: relative;
  box-sizing: border-box;
  padding: 3% 2.5% 1%;
  border-radius: 3px;
  --paper: #c32020;
  --mark: #31b477;
  background: var(--paper);
  box-shadow: 0 4px 14px rgb(0 0 0 / 18%);
  container-type: inline-size;
}

.bingo-title {
  display: grid;
  margin-bottom: 0.5em;
  grid-template-columns: repeat(5, 1fr);
}

.bingo-title-cell {
  text-align: center;
  color: #ffffff;
  font-weight: 900;
  line-height: 1;
  font-size: 12cqw;
  user-select: none;
}

.celebrate .bingo-title-cell {
  animation: cheer 460ms ease-out var(--delay);
}

.bingo-cells {
  position: relative;
  display: grid;
  aspect-ratio: 1 / 1;
  grid-template-columns: repeat(5, 1fr);
  grid-template-rows: repeat(5, 1fr);
  grid-auto-flow: column;
  background:
    linear-gradient(
      to right,
      var(--paper) 2px,
      transparent 2px calc(100% - 2px),
      var(--paper) calc(100% - 2px)
    ),
    linear-gradient(
        to bottom,
        var(--paper) 2px,
        transparent 2px calc(100% - 2px),
        var(--paper) calc(100% - 2px)
      )
      white;
  background-size: 20% 20%;
}

.grid-cell {
  position: relative;
  display: grid;
  place-items: center;
}

.grid-cell :deep(.ball) {
  width: calc(80% - 3.2px);
  animation: none;
}

.reach-corner {
  position: absolute;
  top: 2px;
  right: 2px;
  width: 25%;
  aspect-ratio: 1;
  background: #f5a719;
  clip-path: polygon(0 0, 100% 0, 100% 100%);
  transform-origin: top right;
}

.new-reach .reach-corner {
  animation: reach 360ms ease-out 300ms backwards;
}

.hit :deep(.ball) {
  /* 裏返る瞬間まで、リーチを含め直前の色を保つ。 */
  transition:
    background-color 0s 224ms,
    color 0s 224ms;
  animation: flip 560ms ease-in-out;
}

.hit::after {
  content: '';
  position: absolute;
  width: 78%;
  aspect-ratio: 1;
  border-radius: 50%;
  border: 0.8cqw solid var(--mark);
  pointer-events: none;
  animation: ripple 420ms ease-out 280ms both;
}

.wave {
  animation: stamp 420ms cubic-bezier(0.22, 0.72, 0.25, 1) var(--delay);
}

.wave :deep(.ball) {
  position: relative;
  overflow: hidden;
}

.wave :deep(.ball)::after {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(110deg, transparent 20%, #ffffffa6 50%, transparent 80%);
  animation: glint 420ms ease-in-out var(--delay) both;
}

.card-no {
  display: block;
  margin-top: 8px;
  color: #ffffff;
  overflow-wrap: anywhere;
  font-style: italic;
  line-height: 1.2;
  font-size: 3.1cqw;
  text-align: right;
}

.bingo-placeholder-message {
  position: absolute;
  top: 50%;
  left: 50%;
  width: 82%;
  padding: 10px 12px;
  transform: translate(-50%, -50%);
  border-radius: 10px;
  background: rgb(255 255 255 / 0.92);
  box-shadow: 0 10px 28px rgb(0 0 0 / 0.16);
  color: #1f3556;
  font-size: clamp(14px, 4.3cqw, 20px);
  font-weight: 800;
  line-height: 1.4;
  text-align: center;
}

@keyframes reach {
  from {
    transform: scale(0);
  }
  60% {
    transform: scale(1.2);
  }
}

@keyframes flip {
  0%,
  12% {
    transform: perspective(60cqw) rotateY(0) scale(0.94);
  }
  40% {
    transform: perspective(60cqw) translateY(-2cqw) rotateY(90deg) scale(1.2);
  }
  40.1% {
    transform: perspective(60cqw) translateY(-2cqw) rotateY(-90deg) scale(1.2);
  }
  68% {
    transform: perspective(60cqw) rotateY(0) scale(1.16);
  }
  84% {
    transform: scale(0.94, 0.9);
  }
  100% {
    transform: scale(1);
  }
}

@keyframes ripple {
  from {
    opacity: 0.9;
    transform: scale(0.9);
  }
  to {
    opacity: 0;
    transform: scale(1.56);
  }
}

@keyframes stamp {
  35% {
    transform: scale(1.15);
    filter: brightness(1.22);
  }
  70% {
    transform: scale(0.97);
  }
}

@keyframes cheer {
  35% {
    transform: translateY(-0.17em) scale(1.06);
    color: #adffcb;
  }
  70% {
    transform: translateY(0.025em);
  }
}

@keyframes glint {
  from {
    transform: translateX(-100%);
  }
  to {
    transform: translateX(100%);
  }
}
</style>
