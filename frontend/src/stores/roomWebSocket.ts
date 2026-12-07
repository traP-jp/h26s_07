import { computed, onScopeDispose, ref, shallowRef } from 'vue'
import { defineStore } from 'pinia'

import type {
  User,
  ActivityLogEntry,
  Card,
  CardChanges,
  DisplayGameFinishedBody,
  DisplayInitializedBody,
  EmptyObject,
  DisplayPickFinishedBody,
  GameSettings,
  Message,
  ParticipantGameFinishedBody,
  ParticipantGameStartedBody,
  ParticipantInitializedBody,
  ParticipantPickFinishedBody,
  PickState,
  PickedBall,
  RoomCode,
  RoomId,
  RoomState,
  DisplayWebSocketEvent,
  ParticipantWebSocketEvent,
  WebSocketMode,
} from '@/api/schema'
import { roomDeletedCloseCode } from '@/api/apiClient'
import { useCurrentUserStore } from '@/stores/currentUser'
import { useRoomsStore } from '@/stores/rooms'

export type RoomWebSocketEvent = ParticipantWebSocketEvent | DisplayWebSocketEvent

/** WebSocket 接続自体の状態。 */
export type RoomWebSocketConnectionStatus = 'idle' | 'connecting' | 'open' | 'closed' | 'error'

type InitializedBody = ParticipantInitializedBody | DisplayInitializedBody
type GameStartedBody = ParticipantGameStartedBody | EmptyObject
type PickFinishedBody = ParticipantPickFinishedBody | DisplayPickFinishedBody
type GameFinishedBody = ParticipantGameFinishedBody | DisplayGameFinishedBody

type ConnectOptions = {
  roomId: RoomId
  mode: WebSocketMode
}

export const useRoomWebSocketStore = defineStore('roomWebSocket', () => {
  const currentUserStore = useCurrentUserStore()
  const roomsStore = useRoomsStore()

  function createRoomWebSocketUrl(roomId: RoomId, mode: WebSocketMode) {
    const url = new URL(`/api/rooms/${roomId}/ws`, window.location.origin)
    url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
    url.searchParams.set('mode', mode)
    if (
      import.meta.env.DEV &&
      import.meta.env.VITE_API_MOCK === 'true' &&
      mode === 'participant' &&
      currentUserStore.userId
    ) {
      url.searchParams.set('userId', currentUserStore.userId)
    }
    return url.toString()
  }

  const socket = shallowRef<WebSocket | null>(null)
  const roomId = ref<RoomId | null>(null)
  const mode = ref<WebSocketMode | null>(null)
  const status = ref<RoomWebSocketConnectionStatus>('idle')
  const reconnectAttempt = ref(0)
  const joinError = ref('')
  const deletedRoomId = ref<RoomId | null>(null)
  let reconnectTimer: ReturnType<typeof setTimeout> | undefined
  let generation = 0
  let sawOffline = false
  let enabled = false
  let lastMessageAt = 0
  const staleAfter = 120_000
  const errorMessage = ref<string | null>(null)

  const latestEvent = ref<RoomWebSocketEvent | null>(null)
  const latestBall = ref<PickedBall | null>(null)
  const latestCardChanges = ref<CardChanges | null>(null)
  const participants = ref<User[]>([])
  const activityLog = ref<ActivityLogEntry[]>([])
  const newChatMessages = ref<Message[]>([])

  const roomState = ref<RoomState | null>(null)
  const settings = ref<GameSettings | null>(null)
  const pickState = ref<PickState | null>(null)
  const pickedBalls = ref<PickedBall[]>([])
  const card = ref<Card | null>(null)
  const participantCount = computed(() => participants.value.length)
  const bingoParticipantCount = computed(() => {
    const userIds = new Set(
      activityLog.value.filter((entry) => entry.kind === 'bingo').map((entry) => entry.user.userId),
    )
    return userIds.size
  })
  const reachParticipantCount = computed(() => {
    const bingoUserIds = new Set(
      activityLog.value.filter((entry) => entry.kind === 'bingo').map((entry) => entry.user.userId),
    )
    const reachUserIds = new Set(
      activityLog.value.filter((entry) => entry.kind === 'reach').map((entry) => entry.user.userId),
    )
    for (const userId of bingoUserIds) reachUserIds.delete(userId)
    return reachUserIds.size
  })
  const qrCodeVisible = ref<boolean | null>(null)

  const isConnected = computed(() => status.value === 'open')
  const canUseParticipantCard = computed(() => mode.value === 'participant' && card.value !== null)

  function isActiveConnection(options: ConnectOptions) {
    return (
      roomId.value === options.roomId &&
      mode.value === options.mode &&
      (status.value === 'connecting' || status.value === 'open')
    )
  }

  async function connectToRoom(
    roomCode: RoomCode | undefined,
    options: { mode: WebSocketMode; join?: boolean },
  ): Promise<void> {
    const connectionMode = options.mode
    const join = options.join ?? false
    if (mode.value === connectionMode) disconnect()
    joinError.value = ''
    deletedRoomId.value = null

    if (!roomCode) return

    try {
      const userId = join ? currentUserStore.userId : undefined
      const room = await roomsStore.getRoomByCode(roomCode)
      const roomId = room?.roomId ?? null

      if (!roomId) return

      if (join) {
        const isParticipant =
          room?.participants.some((participant) => participant.user.userId === userId) ?? false

        if (!isParticipant) {
          if (room?.state !== 'waiting') {
            joinError.value = 'このルームには参加できません。'
            return
          }

          await roomsStore.joinRoom(roomId)
        }
      }

      if (!isActiveConnection({ roomId, mode: connectionMode })) {
        openSocket({ roomId, mode: connectionMode })
      }
    } catch (error) {
      joinError.value = error instanceof Error ? error.message : 'ルームに参加できませんでした。'
    }
  }

  function resetRoomState() {
    participants.value = []
    activityLog.value = []
    newChatMessages.value = []
    latestEvent.value = null
    latestBall.value = null
    latestCardChanges.value = null
    roomState.value = null
    settings.value = null
    pickState.value = null
    pickedBalls.value = []
    card.value = null
    qrCodeVisible.value = null
  }

  function appendActivityLogEntries(entries: ActivityLogEntry[]) {
    const knownIds = new Set(activityLog.value.map((entry) => entry.id))
    for (const entry of entries) {
      if (knownIds.has(entry.id)) continue
      knownIds.add(entry.id)
      activityLog.value.push(entry)
    }
  }

  function applyEvent(event: RoomWebSocketEvent) {
    if (
      event.type === 'ParticipantJoined' &&
      (!event.body ||
        !event.body.participant ||
        typeof event.body.participant.userId !== 'string' ||
        event.body.participant.userId.length === 0)
    ) {
      errorMessage.value = 'Invalid ParticipantJoined event'
      return
    }

    if (event.type === 'PickFinished') {
      const body = event.body as PickFinishedBody
      // 古い抽選結果や重複イベントでカード状態や演出を巻き戻さない。
      if (
        body.pickedBalls.length <= pickedBalls.value.length ||
        !pickedBalls.value.every((ball, index) => body.pickedBalls[index] === ball)
      ) {
        return
      }
    }

    latestEvent.value = event

    switch (event.type) {
      case 'ParticipantJoined':
        if (
          !participants.value.some(
            (participant) => participant.userId === event.body.participant.userId,
          )
        ) {
          participants.value.push(event.body.participant)
        }
        break
      case 'Initialized': {
        const body = event.body as InitializedBody

        activityLog.value = body.activityLog
        roomState.value = body.state
        settings.value = body.settings
        pickState.value = body.pickState
        latestBall.value = body.pickedBalls.at(-1) ?? null
        latestCardChanges.value = null
        pickedBalls.value = body.pickedBalls
        if (mode.value === 'participant') {
          card.value = (body as ParticipantInitializedBody).card ?? null
        } else {
          const displayBody = body as DisplayInitializedBody
          participants.value = displayBody.participants
          qrCodeVisible.value = displayBody.qrCodeVisible
        }
        break
      }
      case 'GameStarted': {
        const body = event.body as GameStartedBody

        roomState.value = 'playing'
        pickState.value = 'idle'
        if (mode.value === 'participant') {
          card.value = (body as ParticipantGameStartedBody).card
        }
        break
      }
      case 'PickStarted':
        pickState.value = 'picking'
        break
      case 'PickCanceled':
        pickState.value = 'idle'
        break
      case 'PickFinished': {
        const body = event.body as PickFinishedBody

        appendActivityLogEntries(body.newActivityLog)
        latestBall.value = body.pickedBall
        pickState.value = body.pickState
        pickedBalls.value = body.pickedBalls
        if (mode.value === 'participant') {
          const participantBody = body as ParticipantPickFinishedBody
          card.value = participantBody.card
          latestCardChanges.value = participantBody.cardChanges
        } else {
          latestCardChanges.value = null
        }
        break
      }
      case 'GameFinished': {
        const body = event.body as GameFinishedBody

        roomState.value = body.state
        pickState.value = body.pickState
        if (mode.value === 'participant') {
          card.value = (body as ParticipantGameFinishedBody).card
        }
        break
      }
      case 'ShowQRCode':
        qrCodeVisible.value = true
        break
      case 'HideQRCode':
        qrCodeVisible.value = false
        break
      case 'MessageCreated':
        if (
          !newChatMessages.value.some(
            (message) => message.messageId === event.body.message.messageId,
          )
        ) {
          newChatMessages.value.push(event.body.message)
        }
        break
      case 'AllPicked':
        pickedBalls.value = event.body.pickedBalls
        pickState.value = 'exhausted'
        break
      case 'GameSettingsUpdated':
        settings.value = event.body.settings
        break
    }
  }

  function openSocket(options: ConnectOptions) {
    if (isActiveConnection(options)) {
      return
    }

    const changed = roomId.value !== options.roomId || mode.value !== options.mode
    disconnect()
    if (changed) {
      resetRoomState()
      reconnectAttempt.value = 0
    }
    enabled = true
    const connectionGeneration = generation
    installListeners()

    const wsUrl = createRoomWebSocketUrl(options.roomId, options.mode)

    roomId.value = options.roomId
    mode.value = options.mode
    status.value = 'connecting'
    errorMessage.value = null

    let nextSocket: WebSocket
    try {
      nextSocket = new WebSocket(wsUrl)
    } catch {
      status.value = 'error'
      scheduleReconnect()
      return
    }
    socket.value = nextSocket

    nextSocket.addEventListener('open', () => {
      if (generation !== connectionGeneration || socket.value !== nextSocket) {
        return
      }
      status.value = 'open'
      reconnectAttempt.value = 0
      lastMessageAt = Date.now()
    })

    nextSocket.addEventListener('message', (messageEvent: MessageEvent<string>) => {
      if (generation !== connectionGeneration || socket.value !== nextSocket) {
        return
      }

      lastMessageAt = Date.now()
      try {
        const event = JSON.parse(messageEvent.data) as RoomWebSocketEvent
        applyEvent(event)
      } catch (error) {
        errorMessage.value =
          error instanceof Error ? error.message : 'Failed to parse WebSocket event'
      }
    })

    nextSocket.addEventListener('error', () => {
      if (generation !== connectionGeneration || socket.value !== nextSocket) {
        return
      }
      status.value = 'error'
      errorMessage.value = 'WebSocket connection failed'
      nextSocket.close()
      scheduleReconnect()
    })

    nextSocket.addEventListener('close', (event) => {
      if (generation !== connectionGeneration || socket.value !== nextSocket) {
        return
      }
      socket.value = null
      if (event.code === roomDeletedCloseCode) {
        disconnect()
        resetRoomState()
        roomsStore.removeRoom(options.roomId)
        deletedRoomId.value = options.roomId
        return
      }
      status.value = 'closed'
      scheduleReconnect()
    })
  }

  function scheduleReconnect() {
    if (!enabled || reconnectTimer) return
    const delay = Math.min(10_000, 500 * 2 ** Math.min(reconnectAttempt.value, 5))
    reconnectAttempt.value += 1
    const scheduledGeneration = generation
    reconnectTimer = setTimeout(
      () => {
        reconnectTimer = undefined
        if (generation === scheduledGeneration) reconnectNow()
      },
      delay * (0.75 + Math.random() * 0.25),
    )
  }

  function reconnectNow() {
    const currentRoomId = roomId.value
    const currentMode = mode.value
    if (!enabled || !currentRoomId || !currentMode) return
    clearTimeout(reconnectTimer)
    reconnectTimer = undefined
    const attempt = reconnectAttempt.value
    const options = {
      roomId: currentRoomId,
      mode: currentMode,
    }
    // OPEN に見えるソケットでも、アプリ側の状態が古い可能性があれば置き換える。
    disconnect()
    reconnectAttempt.value = attempt
    openSocket(options)
  }

  function resumeConnection() {
    if (document.visibilityState === 'hidden' || !enabled || !navigator.onLine) return
    if (
      sawOffline ||
      socket.value?.readyState !== WebSocket.OPEN ||
      Date.now() - lastMessageAt > staleAfter
    ) {
      sawOffline = false
      reconnectNow()
    }
  }

  function installListeners() {
    window.addEventListener('offline', markOffline)
    window.addEventListener('online', resumeConnection)
    document.addEventListener('visibilitychange', resumeConnection)
  }

  function markOffline() {
    sawOffline = true
  }

  function disconnect() {
    generation += 1
    enabled = false
    sawOffline = false
    clearTimeout(reconnectTimer)
    reconnectTimer = undefined
    window.removeEventListener('offline', markOffline)
    window.removeEventListener('online', resumeConnection)
    document.removeEventListener('visibilitychange', resumeConnection)
    const currentSocket = socket.value
    if (currentSocket) {
      socket.value = null
      currentSocket.close()
    }
    status.value = 'closed'
  }

  onScopeDispose(disconnect)

  return {
    activityLog,
    newChatMessages,
    reconnectAttempt,
    joinError,
    deletedRoomId,
    socket,
    roomId,
    mode,
    status,
    errorMessage,
    latestEvent,
    latestBall,
    latestCardChanges,
    participants,
    roomState,
    settings,
    pickState,
    pickedBalls,
    bingoParticipantCount,
    reachParticipantCount,
    card,
    participantCount,
    qrCodeVisible,
    isConnected,
    canUseParticipantCard,
    connectToRoom,
    openSocket,
    disconnect,
    resetRoomState,
  }
})
