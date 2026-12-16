<script setup lang="ts">
import { computed } from 'vue'
import { useQRCode } from '@vueuse/integrations/useQRCode'

const props = defineProps<{
  roomCode: string
  open: boolean
}>()

const participantUrl = computed(() => {
  return `${window.location.origin}/${props.roomCode}/participant`
})

const qrCode = useQRCode(participantUrl, {
  errorCorrectionLevel: 'M',
  margin: 2,
  width: 520,
})
</script>

<template>
  <UModal
    :open="props.open"
    :overlay="false"
    :close="false"
    :dismissible="false"
    fullscreen
    :ui="{
      content: 'w-full h-full bg-transparent p-[min(3vw,2rem)]',
    }"
  >
    <template #content>
      <div class="display-participant-qr">
        <div class="display-participant-qr__panel">
          <p class="display-participant-qr__title">参加はこちら</p>
          <img class="display-participant-qr__image" :src="qrCode" />
          <p class="display-participant-qr__url">{{ participantUrl }}</p>
        </div>
      </div>
    </template>
  </UModal>
</template>

<style scoped>
.display-participant-qr {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: flex-start;
  justify-content: flex-start;
}

.display-participant-qr__panel {
  width: min(40vh, 85vw);
  aspect-ratio: 1 / 1;
  flex: none;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: space-evenly;
  border-radius: 12px;
  background: rgb(255 255 255 / 0.92);
  box-shadow: 0 12px 32px rgb(14 39 78 / 0.16);
}

.display-participant-qr__title {
  margin: 0;
  font-size: min(24px, 3.5vh);
  line-height: 1.2;
  font-weight: 900;
  color: #173f75;
}

.display-participant-qr__image {
  width: 67%;
  height: auto;
  aspect-ratio: 1 / 1;
  flex-shrink: 0;
}

.display-participant-qr__url {
  width: 90%;
  margin: 0;
  font-size: min(12px, 1.6vh);
  line-height: 1.2;
  overflow-wrap: anywhere;
  font-weight: 700;
  text-align: center;
  color: #395875;
}
</style>
