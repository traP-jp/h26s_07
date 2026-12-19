<script setup lang="ts">
import type { CardCell } from '@/api/schema'
import NumberBall from '@/components/common/NumberBall.vue'
import { computed } from 'vue'
const props = defineProps<{
  cell: CardCell
}>()

const marked = computed(() => props.cell.cellState === 'open' || props.cell.cellState === 'bingo')
</script>

<template>
  <NumberBall
    :ball-color="marked ? 'var(--mark)' : '#e1e6e4'"
    :text-color="marked ? '#fff' : '#283932'"
    :text="props.cell.displayText"
  />
</template>
