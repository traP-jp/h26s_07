<script setup lang="ts">
defineProps<{
  content: string
  notificationType: 'bingo' | 'reach' | 'notice'
}>()
</script>

<template>
  <p class="event" :class="notificationType">
    <slot>{{ content }}</slot>
  </p>
</template>

<style scoped>
.event {
  padding: 9px 12px;
  border-radius: 12px;
  text-align: center;
  font-size: 14px;
  line-height: 1.5;
  font-weight: 700;
  overflow-wrap: anywhere;
}
.bingo {
  color: #e4efff;
  background: #2864c4;
  font-size: 15px;
  font-weight: 700;
}
.reach {
  background: #e7f1ff;
  color: #2159a8;
}
.notice {
  background: #fff2ce;
  color: #805211;
}
</style>
