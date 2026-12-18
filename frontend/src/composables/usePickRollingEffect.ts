import { computed, watch } from 'vue'
import { storeToRefs } from 'pinia'

import { getBallPalette } from '@/components/display/ballPalette'
import { usePickSounds } from '@/composables/usePickSounds'
import { useRoomWebSocketStore } from '@/stores/roomWebSocket'

export function usePickRollingEffect() {
  const roomWebSocketStore = useRoomWebSocketStore()
  const { latestBall, latestEvent, pickState, roomState } = storeToRefs(roomWebSocketStore)
  const { startDrumroll, stopDrumroll, playCymbal } = usePickSounds()

  const displayBall = computed(() => (roomState.value === 'playing' ? latestBall.value : null))
  const displayBallText = computed(() => String(displayBall.value ?? '?'))
  const displayBallPalette = computed(() => {
    const palette = getBallPalette(displayBall.value)
    return displayBall.value == null ? palette : { ...palette, text: '#ffffff' }
  })

  watch(
    pickState,
    (state) => {
      if (state === 'picking') {
        void startDrumroll()
      } else {
        stopDrumroll()
      }
    },
    { immediate: true },
  )

  watch(latestEvent, (event) => {
    if (event?.type === 'PickFinished') {
      void playCymbal()
    }
  })

  return {
    displayBallPalette,
    displayBallText,
    pickState,
  }
}
