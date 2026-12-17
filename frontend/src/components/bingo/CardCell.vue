<script setup lang="ts">
import type { CardCell } from '@/api/schema'
import NumberBall from '@/components/common/NumberBall.vue'
import { computed } from 'vue'
const props = defineProps<{
  cell: CardCell
}>()

const ballColor = computed(() => {
  switch (props.cell.cellState) {
    case 'bingo':
      return '#ffdb54'
    case 'open':
      return '#4caf50'
    case 'reach':
    case 'closed':
    default:
      return '#dddddd'
  }
})

const textColor = computed(() => {
  switch (props.cell.cellState) {
    case 'bingo':
      return '#513100'
    case 'open':
      return '#ffffff'
    case 'reach':
    case 'closed':
    default:
      return '#333333'
  }
})
</script>

<template>
  <NumberBall
    :key="props.cell.cellState"
    :ball-color="ballColor"
    :text-color="textColor"
    :text="props.cell.displayText"
  />
</template>
