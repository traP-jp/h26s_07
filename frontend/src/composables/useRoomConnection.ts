import { onBeforeUnmount, watch, type WatchSource } from 'vue'
import { useRouter } from 'vue-router'

import type { RoomCode, WebSocketMode } from '@/api/schema'
import { useRoomWebSocketStore } from '@/stores/roomWebSocket'

export function useRoomDeletionRedirect() {
  const roomWebSocketStore = useRoomWebSocketStore()
  const router = useRouter()

  watch(
    () => roomWebSocketStore.deletedRoomId,
    (id) => {
      if (!id) return
      void router.replace({ name: 'NotFound', query: { message: 'このルームは削除されました。' } })
    },
  )
}

export function useRoomConnection(
  roomCode: WatchSource<RoomCode | undefined>,
  options: { mode: WebSocketMode; join?: boolean },
) {
  const roomWebSocketStore = useRoomWebSocketStore()
  useRoomDeletionRedirect()

  watch(
    roomCode,
    (code) => {
      void roomWebSocketStore.connectToRoom(code, options)
    },
    { immediate: true },
  )

  onBeforeUnmount(() => {
    roomWebSocketStore.disconnect()
  })
}
