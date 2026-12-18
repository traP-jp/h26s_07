import type { ActivityLogEntry, Card } from '@/api/schema'
import { sendEvent, sendEventToConnection, type MockSocketConnection } from './core'
import { appendMessageToRoom } from './chatHistory'
import { chatScrollLiveMessages } from './fixtures/chats'
import {
  demoChatMessages,
  eventForMode,
  initialPickedBalls,
  type MockRoomWebSocketScript,
  type MockWebSocketEvent,
  roomByPathParam,
  scriptForRoom,
} from './fixtures/index'
import { cardDemoRoom, chatScrollRoom, dealDemoRoom, quickFinishRoom } from './fixtures/rooms'
import { crowdRoom, crowdActivity, crowdBalls } from './fixtures/crowd'
import { cardDemoBalls, initialDemoCard, mockCards } from './fixtures/websocket'

const scheduledDemoChatRoomIds = new Set<string>()
const activityLogsByRoom = new Map<string, ActivityLogEntry[]>()
const participantCards = new Map<string, Card>()
const activityLogIdsByConnection = new WeakMap<MockSocketConnection, Set<string>>()
const scriptProgressByConnection = new Map<string, number>()
const latestPickByConnection = new Map<string, MockWebSocketEvent>()
const pickStateByConnection = new Map<string, 'idle' | 'picking'>()

function connectionKey(connection: MockSocketConnection): string {
  return `${connection.roomId}:${connection.mode}:${connection.userId}`
}

function orderedActivityLog(entries: ActivityLogEntry[]): ActivityLogEntry[] {
  return [...entries].sort((a, b) => {
    const timeA = /^(.*T\d\d:\d\d:\d\d)(?:\.(\d+))?(Z|[+-]\d\d:\d\d)$/.exec(a.createdAt)
    const timeB = /^(.*T\d\d:\d\d:\d\d)(?:\.(\d+))?(Z|[+-]\d\d:\d\d)$/.exec(b.createdAt)
    if (timeA && timeB) {
      const secondDifference =
        Date.parse(`${timeA[1]}${timeA[3]}`) - Date.parse(`${timeB[1]}${timeB[3]}`)
      if (secondDifference !== 0) return secondDifference
      const precision = Math.max(timeA[2]?.length ?? 0, timeB[2]?.length ?? 0)
      const fractionA = (timeA[2] ?? '').padEnd(precision, '0')
      const fractionB = (timeB[2] ?? '').padEnd(precision, '0')
      if (fractionA !== fractionB) return fractionA < fractionB ? -1 : 1
    } else {
      const timeDifference = Date.parse(a.createdAt) - Date.parse(b.createdAt)
      if (timeDifference !== 0) return timeDifference
    }
    return a.id < b.id ? -1 : a.id > b.id ? 1 : 0
  })
}

function appendActivityLog(roomId: string, entries: ActivityLogEntry[]): void {
  const uniqueEntries = new Map(
    [...(activityLogsByRoom.get(roomId) ?? []), ...entries].map((entry) => [entry.id, entry]),
  )
  activityLogsByRoom.set(roomId, orderedActivityLog([...uniqueEntries.values()]))
}

function participantCard(
  connection: MockSocketConnection,
  template: Card,
  pickedBalls: number[],
): Card {
  const key = `${connection.roomId}:${connection.userId}`
  let card = participantCards.get(key)
  if (!card) {
    card = {
      ...template,
      cardId: crypto.randomUUID(),
      ownerUserId: connection.userId,
    }
  }
  const matchesLayout =
    card.cells.length === template.cells.length &&
    card.cells.every(
      (cell, index) =>
        cell.index === template.cells[index]?.index &&
        cell.number === template.cells[index]?.number,
    )
  const nextCard = matchesLayout
    ? {
        ...template,
        cardId: card.cardId,
        cardNumber: card.cardNumber,
        ownerUserId: connection.userId,
      }
    : card
  const updatedCard = cardWithPickedBalls(nextCard, pickedBalls)
  participantCards.set(key, updatedCard)
  return updatedCard
}

function cardWithPickedBalls(card: Card, pickedBalls: number[]): Card {
  const picked = new Set(pickedBalls)
  return {
    ...card,
    cells: card.cells.map((cell) =>
      cell.number !== null && picked.has(cell.number) && cell.cellState === 'closed'
        ? { ...cell, cellState: 'open' }
        : cell,
    ),
  }
}

export function eventForConnection(
  connection: MockSocketConnection,
  event: MockWebSocketEvent,
): MockWebSocketEvent {
  if (connection.mode !== 'participant') return event

  switch (event.type) {
    case 'GameStarted':
    case 'PickFinished':
    case 'GameFinished': {
      const body = event.body as { card: Card; pickedBalls?: number[] }
      const pickedBalls =
        body.pickedBalls ?? (event.type === 'GameStarted' ? initialPickedBalls : [])
      return {
        ...event,
        body: { ...body, card: participantCard(connection, body.card, pickedBalls) },
      }
    }
    default:
      return event
  }
}

function initializedEvent(connection: MockSocketConnection): MockWebSocketEvent {
  const room = roomByPathParam(connection.roomId)
  const key = connectionKey(connection)
  const latestPick = latestPickByConnection.get(key)
  const latestPickBody = latestPick?.body as
    | {
        card?: Card
        pickedBalls?: number[]
      }
    | undefined
  const isCardDemo = room.roomId === cardDemoRoom.roomId
  const startingBalls = isCardDemo
    ? cardDemoBalls
    : room.roomId === crowdRoom.roomId
      ? crowdBalls
      : initialPickedBalls
  const pickedBalls = latestPickBody?.pickedBalls ?? (room.state === 'waiting' ? [] : startingBalls)

  if (connection.mode === 'participant') {
    const participantIndex = room.participants.findIndex(
      (participant) => participant.user.userId === connection.userId,
    )
    const card =
      room.state === 'waiting' || participantIndex < 0
        ? undefined
        : (latestPickBody?.card ??
          participantCard(
            connection,
            isCardDemo ? initialDemoCard : mockCards[participantIndex % mockCards.length]!,
            pickedBalls,
          ))

    return {
      type: 'Initialized',
      body: {
        activityLog: activityLogsByRoom.get(connection.roomId) ?? [],
        state: room.state,
        settings: room.settings,
        pickState: pickStateByConnection.get(key) ?? room.pickState,
        pickedBalls,
        ...(card ? { card } : {}),
      },
    }
  }

  return {
    type: 'Initialized',
    body: {
      participants: room.participants.map((participant) => participant.user),
      activityLog: activityLogsByRoom.get(connection.roomId) ?? [],
      state: room.state,
      settings: room.settings,
      pickState: pickStateByConnection.get(key) ?? room.pickState,
      pickedBalls,
      qrCodeVisible: room.qrCodeVisible,
    },
  }
}

function scheduleScript(
  connection: MockSocketConnection,
  script: MockRoomWebSocketScript['onConnect'],
): void {
  const key = connectionKey(connection)
  const progress = scriptProgressByConnection.get(key) ?? 0
  script.forEach((item, index) => {
    if (index < progress) return
    window.setTimeout(() => {
      const event = eventForMode(item.event, connection.mode)
      if (event.type === 'PickFinished') {
        const body = event.body as { newActivityLog: ActivityLogEntry[] }
        const knownIds = new Set(activityLogIdsByConnection.get(connection) ?? [])
        // ライブチャットと同じ時計を使い、同じ抽選の通知は同時刻にする。
        const createdAt = new Date().toISOString()
        const newActivityLog = orderedActivityLog(
          body.newActivityLog
            .filter((entry) => {
              if (knownIds.has(entry.id)) return false
              knownIds.add(entry.id)
              return true
            })
            .map((entry) => ({ ...entry, createdAt })),
        )
        const connectionEvent = eventForConnection(connection, {
          ...event,
          body: { ...body, newActivityLog },
        })
        const delivered = sendEventToConnection(connection, connectionEvent)
        if (!delivered) return
        appendActivityLog(connection.roomId, newActivityLog)
        activityLogIdsByConnection.set(connection, knownIds)
        latestPickByConnection.set(key, connectionEvent)
        pickStateByConnection.set(key, 'idle')
        scriptProgressByConnection.set(key, index + 1)
        return
      }
      if (sendEventToConnection(connection, eventForConnection(connection, event))) {
        if (event.type === 'PickStarted') pickStateByConnection.set(key, 'picking')
        scriptProgressByConnection.set(key, index + 1)
      }
    }, item.delayMs)
  })
}

function scheduleDemoChatMessages(connection: MockSocketConnection): void {
  const { roomId } = connection
  if (scheduledDemoChatRoomIds.has(roomId)) {
    return
  }

  scheduledDemoChatRoomIds.add(roomId)

  const isChatScrollRoom = roomId === chatScrollRoom.roomId
  const messages = isChatScrollRoom ? chatScrollLiveMessages : demoChatMessages

  for (const [index, messageTemplate] of messages.entries()) {
    window.setTimeout(
      () => {
        const message = {
          ...messageTemplate,
          messageId: crypto.randomUUID(),
          createdAt: new Date().toISOString(),
        }
        appendMessageToRoom(roomId, message)
        // 履歴へ保存したroomイベントなので、同じroomの再接続先にも配信する。
        sendEvent({ type: 'MessageCreated', body: { message } }, { roomId })
      },
      (index + 1) * 2_000,
    )
  }
}

export function startMockRoomWebSocket(connection: MockSocketConnection): void {
  const room = roomByPathParam(connection.roomId)
  const event = initializedEvent(connection)
  const body = event.body as { activityLog: ActivityLogEntry[]; card?: Card }
  const isCrowdRoom = room.roomId === crowdRoom.roomId
  if (isCrowdRoom) {
    body.activityLog = [...crowdActivity]
  } else if (new URLSearchParams(location.search).get('reach') === 'all') {
    const createdAt = new Date().toISOString()
    const pickBall = initialPickedBalls.at(-1)!
    body.activityLog = [
      ...body.activityLog,
      ...room.participants.map(({ user }) => ({
        id: `reach-${pickBall}-${user.userId}`,
        kind: 'reach' as const,
        pickBall,
        user,
        createdAt,
      })),
    ]
  }
  activityLogIdsByConnection.set(connection, new Set(body.activityLog.map((entry) => entry.id)))
  sendEventToConnection(connection, event)

  // 一覧を確認する間、デモ投稿で通知が流れないようにする。
  if (isCrowdRoom) return

  if (room.roomId === dealDemoRoom.roomId) {
    window.setTimeout(() => {
      const body =
        connection.mode === 'participant'
          ? { card: participantCard(connection, mockCards[0]!, []) }
          : {}
      sendEventToConnection(connection, { type: 'GameStarted', body })
    }, 2000)
    return
  }

  if (room.roomId === quickFinishRoom.roomId) {
    window.setTimeout(() => {
      sendEventToConnection(connection, {
        type: 'GameFinished',
        body: { state: 'finished', pickState: 'idle', card: body.card },
      })
    }, 5000)
    return
  }

  if (room.roomId !== cardDemoRoom.roomId) scheduleDemoChatMessages(connection)

  if (room.state !== 'waiting' || connection.mode === 'display') {
    scheduleScript(connection, scriptForRoom(room).onConnect)
  }
}
