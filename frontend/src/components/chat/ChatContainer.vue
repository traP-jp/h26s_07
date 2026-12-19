<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { RoomId, ActivityLogEntry, Message, DateTime } from '@/api/schema'
import { apiClient } from '@/api/apiClient'
import { useRoomWebSocketStore } from '@/stores/roomWebSocket'
import { useCurrentUserStore } from '@/stores/currentUser'
import { useRoomsStore } from '@/stores/rooms'
import { useMediaQuery } from '@vueuse/core'
import ChatPanel from './ChatPanel.vue'
import MobileChat from './MobileChat.vue'
import { storeToRefs } from 'pinia'

const {
  roomCode,
  textarea = false,
  variant = 'default',
} = defineProps<{
  roomCode: string
  textarea?: boolean
  variant?: 'default' | 'display' | 'participant'
}>()

const emit = defineEmits<{ slide: [distance: number, dragging: boolean] }>()

const historyMessages = ref<Message[]>([])
const messages = computed(() => [
  ...historyMessages.value,
  ...(store.roomId === activeRoomId.value ? store.newChatMessages : []),
])

const mobile = useMediaQuery('(max-width: 639px)')
const activeRoomId = ref<RoomId | null>(null)
let isUnmounted = false

const me = useCurrentUserStore()
const store = useRoomWebSocketStore()
const roomsStore = useRoomsStore()
const { activityLog } = storeToRefs(store)

type NotificationType = 'bingo' | 'reach' | 'notice'
type TimelineMessage = Message & { notificationType?: NotificationType; users?: string[] }

const sortedMessages = <T extends Message>(items: T[]) =>
  [...items].sort((a, b) => {
    const diff = new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime()
    if (diff !== 0) return diff
    return a.messageId.localeCompare(b.messageId)
  })

const mergeMessages = <T extends Message>(items: T[]): T[] => {
  const messageById = new Map<string, T>()
  for (const message of items) {
    messageById.set(message.messageId, message)
  }
  return sortedMessages([...messageById.values()])
}

// messageId は重複排除と v-for の key に必要なだけで、表示には使わない。
const systemMessage = (
  content: string,
  createdAt: DateTime,
  notificationType: NotificationType,
  key: string,
): TimelineMessage => ({
  messageId: `${notificationType}:${key}`,
  content,
  author: { userId: '' },
  createdAt,
  notificationType,
})

type ActivityGroup = {
  key: string
  createdAt: DateTime
  entries: ActivityLogEntry[]
}

// 同じ抽選の記録は pickBall が同じになる。
const groupActivityEntriesByPick = (entries: ActivityLogEntry[]): ActivityGroup[] => {
  const groups = new Map<string, ActivityGroup>()
  for (const entry of entries) {
    const key = `ball:${entry.pickBall}`
    const group = groups.get(key)
    if (group) {
      group.entries.push(entry)
    } else {
      groups.set(key, { key, createdAt: entry.createdAt, entries: [entry] })
    }
  }
  return [...groups.values()]
}

const resultMessages = (entries: ActivityLogEntry[], kind: 'reach' | 'bingo') =>
  groupActivityEntriesByPick(entries).map(({ key, createdAt, entries }) => {
    const users = [...new Set(entries.map((entry) => entry.user.userId))]
    const self = variant === 'participant' ? me.userId : null
    if (self && users.includes(self)) {
      users.splice(users.indexOf(self), 1)
      users.unshift(self)
    }
    const label = kind === 'bingo' ? 'ビンゴ' : 'リーチ'
    const subject = users.length > 1 ? `${users.length}人` : users[0]
    return {
      ...systemMessage(`${subject}が${label}しました！`, createdAt, kind, key),
      users,
    }
  })

const summaryMessages = computed(() => {
  // lineCount は参加者の通算ライン数なので、1 がその人の初回ビンゴ。
  // ビンゴ通知は一人一回に絞り、同時に複数ラインが成立しても1件だけ出す。
  const bingoEntries = activityLog.value.filter(
    (entry) => entry.kind === 'bingo' && (entry.lineCount ?? 1) === 1,
  )
  const reachEntries = activityLog.value.filter((entry) => entry.kind === 'reach')
  return [...resultMessages(bingoEntries, 'bingo'), ...resultMessages(reachEntries, 'reach')]
})

const timelineMessages = computed<TimelineMessage[]>(() =>
  mergeMessages<TimelineMessage>([
    ...messages.value,
    ...summaryMessages.value,
    ...(store.roomId === activeRoomId.value && store.pickState === 'exhausted'
      ? [
          systemMessage(
            '球が枯渇しました！',
            summaryMessages.value.at(-1)?.createdAt ??
              roomsStore.rooms.find((item) => item.roomId === activeRoomId.value)?.createdAt ??
              '1970-01-01T00:00:00.000Z',
            'notice',
            `exhausted:${activeRoomId.value}`,
          ),
        ]
      : []),
  ]),
)

const latestMessagePreview = computed(() => {
  const latestMessage = timelineMessages.value.at(-1)
  if (!latestMessage) return 'まだメッセージはありません'
  if (latestMessage.author.userId === '') return latestMessage.content
  return `${latestMessage.author.userId}: ${latestMessage.content}`
})

const onSent = (message: Message) => {
  historyMessages.value = mergeMessages([...historyMessages.value, message])
}

const loadMessages = async (roomId: RoomId) => {
  if (isUnmounted) return

  const isCurrentRequest = () => !isUnmounted && activeRoomId.value === roomId

  try {
    const response = await apiClient.GET('/api/rooms/{roomId}/chats', {
      params: { path: { roomId } },
    })

    if (response.response.status === 403) {
      if (isCurrentRequest()) {
        historyMessages.value = []
      }
      return
    }

    if (response.data && isCurrentRequest()) {
      // 履歴APIは全件返すため、再取得しても同じIDは重ねない。
      historyMessages.value = mergeMessages([...historyMessages.value, ...response.data])
    }
  } catch {
    // 履歴取得に失敗してもWebSocketの新着メッセージは表示する。
  }
}

onMounted(async () => {
  try {
    const roomId = await roomsStore.getRoomIdByCode(roomCode)
    if (isUnmounted) return
    if (!roomId) throw new Error('Room not found')
    activeRoomId.value = roomId

    await loadMessages(roomId)
  } catch {
    // ルーム情報や履歴を取得できない場合は、履歴を表示せずにおく。
  }
})

watch(
  () => store.latestEvent,
  (event) => {
    // 初期化後にも履歴を取り直し、初回取得との間の投稿や切断中の投稿を補う。
    if (
      event?.type === 'Initialized' &&
      activeRoomId.value &&
      store.roomId === activeRoomId.value
    ) {
      void loadMessages(activeRoomId.value)
    }
  },
  { flush: 'sync' },
)

onBeforeUnmount(() => {
  isUnmounted = true
})
</script>

<template>
  <MobileChat
    v-if="variant === 'participant' && mobile"
    :preview="latestMessagePreview"
    @slide="(distance, dragging) => emit('slide', distance, dragging)"
  >
    <ChatPanel :messages="timelineMessages" :room-id="activeRoomId" drawer @sent="onSent" />
  </MobileChat>
  <ChatPanel
    v-else
    :messages="timelineMessages"
    :room-id="textarea || variant === 'participant' ? activeRoomId : null"
    :display="variant === 'display'"
    @sent="onSent"
  />
</template>
