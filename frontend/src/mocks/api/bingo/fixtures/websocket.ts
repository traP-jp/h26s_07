import type {
  ActivityLogEntry,
  Card,
  ParticipantPickFinishedBody,
  Message,
  PickedBall,
  WebSocketEventType,
} from '@/api/schema'
import type { MockSocketConnection } from '../core'
import { cardDemoRoom, chatScrollRoom, fallbackRoom, mockRooms } from './rooms'

export const initialPickedBalls: PickedBall[] = [4, 18, 33]
export const demoBingoLine = [1, 6, 11, 16, 21]

export type MockWebSocketEvent<TBody = unknown> = {
  type: WebSocketEventType
  body: TBody
}

export type ModeWebSocketEvent = {
  participant: MockWebSocketEvent
  display: MockWebSocketEvent
}

export type MockWebSocketScriptEvent = MockWebSocketEvent | ModeWebSocketEvent

export type MockWebSocketScriptItem = {
  delayMs: number
  event: MockWebSocketScriptEvent
}

export type MockRoomWebSocketScript = {
  onConnect: MockWebSocketScriptItem[]
}

export const mockCards: Card[] = [
  {
    cardId: '00000000-0000-4000-8000-000000000201',
    cardNumber: '111111111111111111111111111111111111',
    ownerUserId: 'demo',
    cells: [
      { index: 0, number: 1, displayText: '1', cellState: 'closed' },
      { index: 1, number: 16, displayText: '16', cellState: 'closed' },
      { index: 2, number: 31, displayText: '31', cellState: 'closed' },
      { index: 3, number: 46, displayText: '46', cellState: 'closed' },
      { index: 4, number: 61, displayText: '61', cellState: 'closed' },

      { index: 5, number: 2, displayText: '2', cellState: 'closed' },
      { index: 6, number: 17, displayText: '17', cellState: 'closed' },
      { index: 7, number: 32, displayText: '32', cellState: 'closed' },
      { index: 8, number: 47, displayText: '47', cellState: 'closed' },
      { index: 9, number: 62, displayText: '62', cellState: 'closed' },

      { index: 10, number: 3, displayText: '3', cellState: 'closed' },
      { index: 11, number: 18, displayText: '18', cellState: 'closed' },
      { index: 12, number: null, displayText: 'FREE', cellState: 'open' },
      { index: 13, number: 48, displayText: '48', cellState: 'closed' },
      { index: 14, number: 63, displayText: '63', cellState: 'closed' },

      { index: 15, number: 4, displayText: '4', cellState: 'closed' },
      { index: 16, number: 19, displayText: '19', cellState: 'closed' },
      { index: 17, number: 34, displayText: '34', cellState: 'closed' },
      { index: 18, number: 49, displayText: '49', cellState: 'closed' },
      { index: 19, number: 64, displayText: '64', cellState: 'closed' },

      { index: 20, number: 5, displayText: '5', cellState: 'closed' },
      { index: 21, number: 20, displayText: '20', cellState: 'closed' },
      { index: 22, number: 35, displayText: '35', cellState: 'closed' },
      { index: 23, number: 50, displayText: '50', cellState: 'closed' },
      { index: 24, number: 65, displayText: '65', cellState: 'closed' },
    ],
    bingoLines: [],
    reachLines: [],
  },

  {
    cardId: '00000000-0000-4000-8000-000000000202',
    cardNumber: '222222222222222222222222222222222222',
    ownerUserId: 'demo',
    cells: [
      { index: 0, number: 1, displayText: '1', cellState: 'closed' },
      { index: 1, number: 16, displayText: '16', cellState: 'closed' },
      { index: 2, number: 31, displayText: '31', cellState: 'closed' },
      { index: 3, number: 46, displayText: '46', cellState: 'closed' },
      { index: 4, number: 61, displayText: '61', cellState: 'closed' },

      { index: 5, number: 2, displayText: '2', cellState: 'closed' },
      { index: 6, number: 17, displayText: '17', cellState: 'open' },
      { index: 7, number: 32, displayText: '32', cellState: 'closed' },
      { index: 8, number: 47, displayText: '47', cellState: 'closed' },
      { index: 9, number: 62, displayText: '62', cellState: 'closed' },

      { index: 10, number: 3, displayText: '3', cellState: 'closed' },
      { index: 11, number: 18, displayText: '18', cellState: 'closed' },
      { index: 12, number: null, displayText: 'FREE', cellState: 'open' },
      { index: 13, number: 48, displayText: '48', cellState: 'closed' },
      { index: 14, number: 63, displayText: '63', cellState: 'closed' },

      { index: 15, number: 4, displayText: '4', cellState: 'closed' },
      { index: 16, number: 19, displayText: '19', cellState: 'closed' },
      { index: 17, number: 34, displayText: '34', cellState: 'closed' },
      { index: 18, number: 49, displayText: '49', cellState: 'closed' },
      { index: 19, number: 64, displayText: '64', cellState: 'closed' },

      { index: 20, number: 5, displayText: '5', cellState: 'closed' },
      { index: 21, number: 20, displayText: '20', cellState: 'closed' },
      { index: 22, number: 35, displayText: '35', cellState: 'closed' },
      { index: 23, number: 50, displayText: '50', cellState: 'closed' },
      { index: 24, number: 65, displayText: '65', cellState: 'closed' },
    ],
    bingoLines: [],
    reachLines: [],
  },

  {
    cardId: '00000000-0000-4000-8000-000000000203',
    cardNumber: '333333333333333333333333333333333333',
    ownerUserId: 'demo',
    cells: [
      { index: 0, number: 1, displayText: '1', cellState: 'closed' },
      { index: 1, number: 16, displayText: '16', cellState: 'reach' },
      { index: 2, number: 31, displayText: '31', cellState: 'closed' },
      { index: 3, number: 46, displayText: '46', cellState: 'closed' },
      { index: 4, number: 61, displayText: '61', cellState: 'closed' },

      { index: 5, number: 2, displayText: '2', cellState: 'closed' },
      { index: 6, number: 17, displayText: '17', cellState: 'open' },
      { index: 7, number: 32, displayText: '32', cellState: 'closed' },
      { index: 8, number: 47, displayText: '47', cellState: 'closed' },
      { index: 9, number: 62, displayText: '62', cellState: 'closed' },

      { index: 10, number: 3, displayText: '3', cellState: 'closed' },
      { index: 11, number: 18, displayText: '18', cellState: 'open' },
      { index: 12, number: null, displayText: 'FREE', cellState: 'open' },
      { index: 13, number: 48, displayText: '48', cellState: 'closed' },
      { index: 14, number: 63, displayText: '63', cellState: 'closed' },

      { index: 15, number: 4, displayText: '4', cellState: 'closed' },
      { index: 16, number: 19, displayText: '19', cellState: 'open' },
      { index: 17, number: 34, displayText: '34', cellState: 'closed' },
      { index: 18, number: 49, displayText: '49', cellState: 'closed' },
      { index: 19, number: 64, displayText: '64', cellState: 'closed' },

      { index: 20, number: 5, displayText: '5', cellState: 'closed' },
      { index: 21, number: 20, displayText: '20', cellState: 'open' },
      { index: 22, number: 35, displayText: '35', cellState: 'closed' },
      { index: 23, number: 50, displayText: '50', cellState: 'closed' },
      { index: 24, number: 65, displayText: '65', cellState: 'closed' },
    ],
    bingoLines: [],
    reachLines: [demoBingoLine],
  },

  {
    cardId: '00000000-0000-4000-8000-000000000204',
    cardNumber: '444444444444444444444444444444444444',
    ownerUserId: 'demo',
    cells: [
      { index: 0, number: 1, displayText: '1', cellState: 'closed' },
      { index: 1, number: 16, displayText: '16', cellState: 'bingo' },
      { index: 2, number: 31, displayText: '31', cellState: 'closed' },
      { index: 3, number: 46, displayText: '46', cellState: 'closed' },
      { index: 4, number: 61, displayText: '61', cellState: 'open' },

      { index: 5, number: 2, displayText: '2', cellState: 'closed' },
      { index: 6, number: 17, displayText: '17', cellState: 'bingo' },
      { index: 7, number: 32, displayText: '32', cellState: 'closed' },
      { index: 8, number: 47, displayText: '47', cellState: 'closed' },
      { index: 9, number: 62, displayText: '62', cellState: 'closed' },

      { index: 10, number: 3, displayText: '3', cellState: 'closed' },
      { index: 11, number: 18, displayText: '18', cellState: 'bingo' },
      { index: 12, number: null, displayText: 'FREE', cellState: 'open' },
      { index: 13, number: 48, displayText: '48', cellState: 'closed' },
      { index: 14, number: 63, displayText: '63', cellState: 'closed' },

      { index: 15, number: 4, displayText: '4', cellState: 'closed' },
      { index: 16, number: 19, displayText: '19', cellState: 'bingo' },
      { index: 17, number: 34, displayText: '34', cellState: 'closed' },
      { index: 18, number: 49, displayText: '49', cellState: 'closed' },
      { index: 19, number: 64, displayText: '64', cellState: 'closed' },

      { index: 20, number: 5, displayText: '5', cellState: 'closed' },
      { index: 21, number: 20, displayText: '20', cellState: 'bingo' },
      { index: 22, number: 35, displayText: '35', cellState: 'closed' },
      { index: 23, number: 50, displayText: '50', cellState: 'closed' },
      { index: 24, number: 65, displayText: '65', cellState: 'closed' },
    ],
    bingoLines: [demoBingoLine],
    reachLines: [],
  },
]

const demoUsers = {
  kurosaki: { userId: 'kurosaki' },
  rurun: { userId: 'rurun' },
  howard127: { userId: 'howard127' },
  kurao: { userId: 'kurao' },
  minami: { userId: 'minami' },
  yamada: { userId: 'yamada' },
} as const

const emptyCardChanges = {
  openedCellIndices: [],
  newReachLines: [],
  newBingoLines: [],
}

type PickSnapshot = Omit<ParticipantPickFinishedBody, 'pickState'>
const pickSnapshots: PickSnapshot[] = [
  {
    pickedBall: 17,
    pickedBalls: [...initialPickedBalls, 17],
    card: mockCards[1]!,
    cardChanges: {
      openedCellIndices: [6],
      newReachLines: [],
      newBingoLines: [],
    },
    newActivityLog: [
      {
        id: 'reach-17-kurosaki',
        kind: 'reach',
        pickBall: 17,
        user: demoUsers.kurosaki,
        createdAt: '2026-06-27T11:11:00.000Z',
      },
      {
        id: 'reach-17-rurun',
        kind: 'reach',
        pickBall: 17,
        user: demoUsers.rurun,
        createdAt: '2026-06-27T11:11:00.000Z',
      },
    ],
  },
  {
    pickedBall: 22,
    pickedBalls: [...initialPickedBalls, 17, 22],
    card: mockCards[2]!,
    cardChanges: {
      openedCellIndices: [11, 16, 21],
      newReachLines: [demoBingoLine],
      newBingoLines: [],
    },
    newActivityLog: [
      {
        id: 'reach-22-howard127',
        kind: 'reach',
        pickBall: 22,
        user: demoUsers.howard127,
        createdAt: '2026-06-27T11:12:00.000Z',
      },
      {
        id: 'reach-22-kurao',
        kind: 'reach',
        pickBall: 22,
        user: demoUsers.kurao,
        createdAt: '2026-06-27T11:12:00.000Z',
      },
      {
        id: 'bingo-22-kurosaki',
        kind: 'bingo',
        pickBall: 22,
        user: demoUsers.kurosaki,
        createdAt: '2026-06-27T11:12:00.000Z',
        bingoRank: 1,
        lineCount: 1,
      },
    ],
  },
  {
    pickedBall: 45,
    pickedBalls: [...initialPickedBalls, 17, 22, 45],
    card: mockCards[3]!,
    cardChanges: {
      openedCellIndices: [1],
      newReachLines: [],
      newBingoLines: [demoBingoLine],
    },
    newActivityLog: [
      {
        id: 'reach-45-minami',
        kind: 'reach',
        pickBall: 45,
        user: demoUsers.minami,
        createdAt: '2026-06-27T11:13:00.000Z',
      },
      {
        id: 'bingo-45-rurun',
        kind: 'bingo',
        pickBall: 45,
        user: demoUsers.rurun,
        createdAt: '2026-06-27T11:13:00.000Z',
        bingoRank: 2,
        lineCount: 1,
      },
    ],
  },
  {
    pickedBall: 61,
    pickedBalls: [...initialPickedBalls, 17, 22, 45, 61],
    card: mockCards[3]!,
    cardChanges: {
      openedCellIndices: [4],
      newReachLines: [],
      newBingoLines: [],
    },
    newActivityLog: [
      {
        id: 'reach-61-yamada',
        kind: 'reach',
        pickBall: 61,
        user: demoUsers.yamada,
        createdAt: '2026-06-27T11:14:00.000Z',
      },
      {
        id: 'bingo-61-howard127',
        kind: 'bingo',
        pickBall: 61,
        user: demoUsers.howard127,
        createdAt: '2026-06-27T11:14:00.000Z',
        bingoRank: 3,
        lineCount: 1,
      },
      {
        id: 'bingo-61-kurao',
        kind: 'bingo',
        pickBall: 61,
        user: demoUsers.kurao,
        createdAt: '2026-06-27T11:14:00.000Z',
        bingoRank: 4,
        lineCount: 1,
      },
    ],
  },
]

const lastPickSnapshot = pickSnapshots[3]!

const pickFinishedEvent = (snapshot: PickSnapshot): ModeWebSocketEvent => ({
  participant: {
    type: 'PickFinished',
    body: {
      newActivityLog: snapshot.newActivityLog,
      pickedBall: snapshot.pickedBall,
      pickState: 'idle',
      card: snapshot.card,
      cardChanges: snapshot.cardChanges,
      pickedBalls: snapshot.pickedBalls,
    },
  },
  display: {
    type: 'PickFinished',
    body: {
      newActivityLog: snapshot.newActivityLog,
      pickedBall: snapshot.pickedBall,
      pickState: 'idle',
      pickedBalls: snapshot.pickedBalls,
    },
  },
})

const pickStartedEvent: MockWebSocketEvent = { type: 'PickStarted', body: {} }

export const waitingWebSocketScript: MockRoomWebSocketScript = {
  onConnect: [
    { delayMs: 1000, event: { type: 'ShowQRCode', body: {} } },
    { delayMs: 5000, event: { type: 'HideQRCode', body: {} } },
  ],
}

export const playingWebSocketScript: MockRoomWebSocketScript = {
  onConnect: [
    {
      delayMs: 0,
      event: {
        participant: { type: 'GameStarted', body: { card: mockCards[0]! } },
        display: { type: 'GameStarted', body: {} },
      },
    },
    { delayMs: 1800, event: pickStartedEvent },
    { delayMs: 2500, event: pickFinishedEvent(pickSnapshots[0]!) },
    { delayMs: 4200, event: pickStartedEvent },
    { delayMs: 4900, event: pickFinishedEvent(pickSnapshots[1]!) },
    { delayMs: 6600, event: pickStartedEvent },
    { delayMs: 7300, event: pickFinishedEvent(pickSnapshots[2]!) },
    { delayMs: 9000, event: pickStartedEvent },
    { delayMs: 9700, event: pickFinishedEvent(pickSnapshots[3]!) },
    {
      delayMs: 11000,
      event: { type: 'PickStarted', body: {} },
    },
    {
      delayMs: 11700,
      event: pickFinishedEvent({
        ...lastPickSnapshot,
        pickedBall: 2,
        pickedBalls: [...lastPickSnapshot.pickedBalls, 2],
        cardChanges: emptyCardChanges,
        newActivityLog: [],
      }),
    },
    { delayMs: 13000, event: pickStartedEvent },
    {
      delayMs: 13700,
      event: pickFinishedEvent({
        ...lastPickSnapshot,
        pickedBall: 24,
        pickedBalls: [...lastPickSnapshot.pickedBalls, 2, 24],
        cardChanges: emptyCardChanges,
        newActivityLog: [],
      }),
    },
    { delayMs: 15000, event: pickStartedEvent },
    {
      delayMs: 15700,
      event: pickFinishedEvent({
        ...lastPickSnapshot,
        pickedBall: 28,
        pickedBalls: [...lastPickSnapshot.pickedBalls, 2, 24, 28],
        cardChanges: emptyCardChanges,
        newActivityLog: [],
      }),
    },
    { delayMs: 17000, event: pickStartedEvent },
    {
      delayMs: 17700,
      event: pickFinishedEvent({
        ...lastPickSnapshot,
        pickedBall: 32,
        pickedBalls: [...lastPickSnapshot.pickedBalls, 2, 24, 28, 32],
        cardChanges: emptyCardChanges,
        newActivityLog: [],
      }),
    },
  ],
}

export const finishedWebSocketScript: MockRoomWebSocketScript = {
  onConnect: [
    {
      delayMs: 0,
      event: {
        participant: {
          type: 'GameFinished',
          body: {
            state: 'finished',
            pickState: 'idle',
            card: lastPickSnapshot.card,
          },
        },
        display: {
          type: 'GameFinished',
          body: {
            state: 'finished',
            pickState: 'idle',
          },
        },
      },
    },
  ],
}

// カードのマスは列ごとに上から並ぶ。
const positions = [0, 1, 2, 3, 4]
const demoLines = [
  ...positions.map((row) => positions.map((column) => column * 5 + row)),
  ...positions.map((column) => positions.map((row) => column * 5 + row)),
  [0, 6, 12, 18, 24],
  [4, 8, 12, 16, 20],
]
const demoNumbers = [
  3,
  7,
  8,
  11,
  15,
  16,
  22,
  23,
  26,
  29,
  32,
  36,
  null,
  41,
  45,
  46,
  51,
  54,
  56,
  59,
  61,
  64,
  68,
  71,
  75,
]
export const cardDemoBalls = [3, 7, 36, 56, 64]

function demoCard(picked: number[]): Card {
  const opened = demoNumbers.map((number) => number === null || picked.includes(number))
  const reachLines = demoLines.filter((line) => line.filter((i) => !opened[i]).length === 1)
  const bingoLines = demoLines.filter((line) => line.every((i) => opened[i]))

  return {
    cardId: '00000000-0000-4000-8000-000000000205',
    cardNumber: '5'.repeat(36),
    ownerUserId: 'mumumu',
    cells: demoNumbers.map((number, index) => ({
      index,
      number,
      displayText: number === null ? 'FREE' : String(number),
      cellState: bingoLines.some((line) => line.includes(index))
        ? 'bingo'
        : opened[index]
          ? 'open'
          : reachLines.some((line) => line.includes(index))
            ? 'reach'
            : 'closed',
    })),
    reachLines,
    bingoLines,
  }
}

export const initialDemoCard = demoCard(cardDemoBalls)

// 最初の3球で横と斜めが同時に揃う。その後は外れも挟んで全12列を開ける。
const demoDraws = [
  51, 75, 22, 12, 8, 53, 41, 16, 70, 23, 11, 54, 38, 15, 30, 68, 32, 6, 26, 59, 44, 45, 73, 46, 19,
  61, 10, 29, 49, 71,
]

function createCardDemoScript(): MockRoomWebSocketScript {
  const onConnect: MockWebSocketScriptItem[] = []
  let delayMs = 2000
  let reached = false
  for (const [index, pickedBall] of demoDraws.entries()) {
    const pickedBalls = [...cardDemoBalls, ...demoDraws.slice(0, index + 1)]
    const card = demoCard(pickedBalls)
    const opened = demoNumbers.indexOf(pickedBall)
    // 今回開いたマスを含む列だけが新しいリーチ・ビンゴになる。
    const newReachLines = card.reachLines.filter((line) => line.includes(opened))
    const newBingoLines = card.bingoLines.filter((line) => line.includes(opened))
    const activity = {
      pickBall: pickedBall,
      user: { userId: card.ownerUserId },
      createdAt: cardDemoRoom.createdAt,
    }
    const newActivityLog: ActivityLogEntry[] = []
    if (newReachLines.length && !reached) {
      newActivityLog.push({ ...activity, id: 'demo-reach', kind: 'reach' })
      reached = true
    }
    newBingoLines.forEach((_, i) => {
      const lineCount = card.bingoLines.length - newBingoLines.length + i + 1
      newActivityLog.push({
        ...activity,
        id: `demo-bingo-${lineCount}`,
        kind: 'bingo',
        lineCount,
        bingoRank: 1,
      })
    })

    onConnect.push(
      { delayMs: delayMs - 700, event: pickStartedEvent },
      {
        delayMs,
        event: pickFinishedEvent({
          pickedBall,
          pickedBalls,
          card,
          cardChanges: {
            openedCellIndices: opened === -1 ? [] : [opened],
            newReachLines,
            newBingoLines,
          },
          newActivityLog,
        }),
      },
    )
    // ビンゴ演出が終わってから次の抽選を始める。
    delayMs += index < 2 || newBingoLines.length ? 4000 : 2000
  }
  return { onConnect }
}

export const roomWebSocketScripts: Record<string, MockRoomWebSocketScript> = {
  [cardDemoRoom.roomCode]: createCardDemoScript(),
  '111111': waitingWebSocketScript,
  '123456': waitingWebSocketScript,
  '234567': playingWebSocketScript,
  '345678': finishedWebSocketScript,
  '456789': waitingWebSocketScript,
  '567890': playingWebSocketScript,
  '678901': finishedWebSocketScript,
  '789012': waitingWebSocketScript,
  '890123': playingWebSocketScript,
  '901234': finishedWebSocketScript,
  '012345': waitingWebSocketScript,
  [chatScrollRoom.roomCode]: { onConnect: [] },
}

export function roomByPathParam(roomParam: string) {
  return (
    mockRooms.find((room) => room.roomId === roomParam || room.roomCode === roomParam) ??
    fallbackRoom
  )
}

export function eventForMode(
  event: MockWebSocketScriptEvent,
  mode: MockSocketConnection['mode'],
): MockWebSocketEvent {
  return 'participant' in event ? event[mode] : event
}

export function scriptForRoom(room: ReturnType<typeof roomByPathParam>): MockRoomWebSocketScript {
  return roomWebSocketScripts[room.roomCode] ?? waitingWebSocketScript
}

export const demoChatMessages = [
  {
    author: { userId: 'mumumu' },
    content: 'いい感じに進んでる',
  },
  {
    author: { userId: 'rurun' },
    content: 'リーチきた！',
  },
  {
    author: { userId: 'kurao' },
    content: '次こそビンゴしたい',
  },
  {
    author: { userId: 'howard127' },
    content: 'あと1個でいけそう',
  },
  {
    author: { userId: 'kurosaki' },
    content: '今の演出めっちゃ目立つ',
  },
  {
    author: { userId: 'howard127' },
    content: 'B列ぜんぜん来ない',
  },
  {
    author: { userId: 'rurun' },
    content: 'ビンゴした人おめでとう！',
  },
  {
    author: { userId: 'mumumu' },
    content: '次の抽選お願いします',
  },
] satisfies Pick<Message, 'author' | 'content'>[]
