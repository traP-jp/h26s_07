<script setup lang="ts">
import type { Card, CardCell as CardCellType, CardChanges, Line } from '@/api/schema'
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
const lines = computed(() => card?.bingoLines.map(lineInfo) ?? [])

function lineInfo(line: Line) {
  const key = line.join('-')
  return {
    id: key,
    points: line
      .map((index) => `${Math.floor(index / 5) * 20 + 10},${(index % 5) * 20 + 10}`)
      .join(' '),
    fresh: cardChanges?.newBingoLines.some((candidate) => candidate.join('-') === key),
  }
}

const waves = computed(() => {
  const delays = new Map<number, string>()
  for (const line of cardChanges?.newBingoLines ?? []) {
    line.forEach((index, order) => {
      if (!delays.has(index)) delays.set(index, `${400 + order * 78}ms`)
    })
  }
  return delays
})
</script>

<template>
  <div class="bingo-paper">
    <div class="bingo-title">
      <div v-for="letter in title" :key="letter" class="bingo-title-cell">
        {{ letter }}
      </div>
    </div>

    <div class="bingo-cells">
      <svg v-if="lines.length" class="lines" viewBox="0 0 100 100" aria-hidden="true">
        <polyline
          v-for="line in lines"
          :key="line.id"
          :points="line.points"
          :class="{ fresh: line.fresh }"
          pathLength="100"
        />
      </svg>
      <div
        v-for="cell in cells"
        :key="cell.index"
        class="grid-cell"
        :class="{
          target: cell.cellState === 'reach',
          winner: cell.cellState === 'bingo',
          wave: waves.has(cell.index),
          hit: cardChanges?.openedCellIndices.includes(cell.index),
        }"
        :style="{ '--delay': waves.get(cell.index) }"
      >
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
  background: #c32020;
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
      #c32020 2px,
      transparent 2px calc(100% - 2px),
      #c32020 calc(100% - 2px)
    ),
    linear-gradient(
        to bottom,
        #c32020 2px,
        transparent 2px calc(100% - 2px),
        #c32020 calc(100% - 2px)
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

.target :deep(.ball) {
  box-shadow: 0 0 1.8cqw 0.6cqw rgb(76 175 80 / 35%);
}

.winner :deep(.ball) {
  box-shadow:
    inset 0 0 0 0.8cqw #e99707,
    inset 0 0 0 1.3cqw #fff1a2;
}

.hit :deep(.ball) {
  animation:
    flip 560ms ease-in-out,
    unopened 224ms step-end;
}

.hit::after {
  content: '';
  position: absolute;
  width: 78%;
  aspect-ratio: 1;
  border-radius: 50%;
  border: 0.8cqw solid #4caf50;
  pointer-events: none;
  animation: ripple 420ms ease-out 280ms both;
}

.hit.winner::after {
  border-color: #ffbe13;
}

.wave {
  animation: stamp 440ms ease-out var(--delay);
}

.lines {
  position: absolute;
  inset: 0;
  width: 100%;
  pointer-events: none;
  fill: none;
}

.lines polyline {
  stroke: #f5a900;
  stroke-width: 3.5;
}

.lines .fresh {
  stroke-dasharray: 100;
  animation: draw 312ms linear 400ms backwards;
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

@keyframes unopened {
  from {
    color: #333;
    background-color: #ddd;
    box-shadow: none;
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
  0% {
    transform: scale(0.85);
  }
  35% {
    transform: scale(1.22);
    filter: drop-shadow(0 0 1.5cqw #ffbd18);
  }
  65% {
    transform: scale(0.97);
  }
}

@keyframes draw {
  from {
    stroke-dashoffset: 100;
  }
}
</style>
