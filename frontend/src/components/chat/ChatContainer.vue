<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { RoomId, ActivityLogEntry, Message, DateTime } from '@/api/schema'
import { apiClient } from '@/api/apiClient'
import { useRoomWebSocketStore } from '@/stores/roomWebSocket'
import { useCurrentUserStore } from '@/stores/currentUser'
import { useRoomsStore } from '@/stores/rooms'
import { useMediaQuery } from '@vueuse/core'
import ChatPanel from './ChatPanel.vue'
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

const historyMessages = ref<Message[]>([])
const messages = computed(() => [
  ...historyMessages.value,
  ...(store.roomId === activeRoomId.value ? store.newChatMessages : []),
])

const mobile = useMediaQuery('(max-width: 639px)')
const activeRoomId = ref<RoomId | null>(null)
const participantChatOpen = ref(false)
const participantChatClosing = ref(false)
let participantChatClosingTimer: ReturnType<typeof setTimeout> | undefined
let isUnmounted = false

const me = useCurrentUserStore()
const store = useRoomWebSocketStore()
const roomsStore = useRoomsStore()
const { activityLog } = storeToRefs(store)

type NotificationType = 'bingo' | 'reach' | 'notice'
type TimelineMessage = Message & { notificationType?: NotificationType; reachUsers?: string[] }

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

const bingoMessages = (entries: ActivityLogEntry[]) =>
  groupActivityEntriesByPick(entries).map(({ key, createdAt, entries }) =>
    systemMessage(
      `${entries.map((entry) => entry.user.userId).join('、')} がビンゴしました！`,
      createdAt,
      'bingo',
      key,
    ),
  )

const reachMessages = (entries: ActivityLogEntry[]) =>
  groupActivityEntriesByPick(entries).map(({ key, createdAt, entries }) => {
    const users = [...new Set(entries.map((entry) => entry.user.userId))]
    const self = variant === 'participant' ? me.userId : null
    if (self && users.includes(self)) {
      users.splice(users.indexOf(self), 1)
      users.unshift(self)
    }
    const others = users.length > 3 ? ` ほか${users.length - 3}人` : ''
    return {
      ...systemMessage(
        `${users.slice(0, 3).join('、')}${others} がリーチしました！`,
        createdAt,
        'reach',
        key,
      ),
      reachUsers: users,
    }
  })

const summaryMessages = computed(() => {
  // lineCount は参加者の通算ライン数なので、1 がその人の初回ビンゴ。
  // ビンゴ通知は一人一回に絞り、同時に複数ラインが成立しても1件だけ出す。
  const bingoEntries = activityLog.value.filter(
    (entry) => entry.kind === 'bingo' && (entry.lineCount ?? 1) === 1,
  )
  const reachEntries = activityLog.value.filter((entry) => entry.kind === 'reach')
  return [...bingoMessages(bingoEntries), ...reachMessages(reachEntries)]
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
  if (!latestMessage) return 'チャット'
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
  if (participantChatClosingTimer) clearTimeout(participantChatClosingTimer)
})

watch(participantChatOpen, (open) => {
  if (participantChatClosingTimer) clearTimeout(participantChatClosingTimer)

  if (open) {
    participantChatClosing.value = false
    return
  }

  participantChatClosing.value = true
  participantChatClosingTimer = setTimeout(() => {
    participantChatClosing.value = false
  }, 360)
})
</script>

<template>
  <div v-if="variant === 'participant'" class="participant-chat">
    <ChatPanel v-if="!mobile" :messages="timelineMessages" :room-id="activeRoomId" @sent="onSent" />
    <UDrawer
      v-else
      v-model:open="participantChatOpen"
      title="チャット"
      direction="bottom"
      :handle="true"
      :ui="{
        content: 'bg-white p-0 sm:hidden h-[82dvh] max-h-[82dvh]',
      }"
    >
      <button
        class="participant-chat__mobile-peek"
        :class="{ 'participant-chat__mobile-peek--closing': participantChatClosing }"
        type="button"
      >
        <span class="participant-chat__mobile-handle"></span>
        <span class="participant-chat__mobile-peek-row">
          <span class="participant-chat__mobile-label">チャット</span>
          <span class="participant-chat__mobile-message">{{ latestMessagePreview }}</span>
        </span>
      </button>

      <template #content>
        <ChatPanel
          :messages="timelineMessages"
          :room-id="activeRoomId"
          drawer
          @close="participantChatOpen = false"
          @sent="onSent"
        />
      </template>
    </UDrawer>
  </div>

  <ChatPanel
    v-else
    :messages="timelineMessages"
    :room-id="textarea ? activeRoomId : null"
    :display="variant === 'display'"
    @sent="onSent"
  />
</template>

<style scoped>
.participant-chat {
  height: 100%;
  min-width: 0;
  min-height: 0;
  overflow: hidden;
}

.participant-chat__mobile-peek {
  position: fixed;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 20;
  display: flex;
  height: calc(58px + env(safe-area-inset-bottom));
  min-width: 0;
  flex-direction: column;
  align-items: stretch;
  gap: 6px;
  padding: 8px 16px calc(8px + env(safe-area-inset-bottom));
  overflow: hidden;
  border: 0;
  border-top: 1px solid rgb(35 63 105 / 0.14);
  border-radius: 18px 18px 0 0;
  background: rgb(255 255 255 / 0.97);
  box-shadow: 0 -10px 30px rgb(24 47 85 / 0.18);
  color: #233f69;
  text-align: left;
}

.participant-chat__mobile-handle {
  width: 42px;
  height: 5px;
  flex: 0 0 auto;
  align-self: center;
  border-radius: 999px;
  background: rgb(35 63 105 / 0.24);
}

.participant-chat__mobile-peek-row {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 10px;
  transition: opacity 120ms ease;
}

.participant-chat__mobile-peek--closing .participant-chat__mobile-peek-row {
  opacity: 0;
}

.participant-chat__mobile-label {
  color: #245add;
  flex: 0 0 auto;
  font-size: 13px;
  font-weight: 900;
}

.participant-chat__mobile-message {
  min-width: 0;
  overflow: hidden;
  font-size: 14px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
