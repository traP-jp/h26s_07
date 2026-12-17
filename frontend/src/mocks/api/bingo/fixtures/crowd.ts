import type { ActivityLogEntry, Message, Room } from '@/api/schema'

const participants = [
  'kurosaki',
  'rurun',
  'howard127',
  'kurao',
  'minami',
  'yamada',
  'sora',
  'nagi',
  'suzu',
  'ichika',
  'tomo',
  'riku',
  'haru',
  'yuki',
  'momo',
  'ren',
  'aki',
  'aoi',
  'nana',
  'jun',
  'mika',
  'kana',
  'kaito',
  'kaede',
  'natsu',
  'rio',
  'tsuki',
  'iroha',
  'mumumu',
  'shiro',
  'rei',
  'hachi',
  'kiri',
  'saki',
  'oto',
  'hina',
].map((userId) => ({ user: { userId }, joinedAt: '2026-06-28T13:01:00.000Z' }))

const at = (minute: number) => new Date(Date.UTC(2026, 5, 28, 13, minute)).toISOString()
export const crowdBalls = [
  4, 18, 33, 56, 11, 49, 3, 68, 41, 24, 7, 37, 63, 52, 15, 31, 46, 70, 13, 64, 20, 72, 9, 58, 27,
  44, 61, 17, 22, 45, 35, 60, 29, 42, 12, 53, 73, 26,
]

// 同じ抽選で発生した記録は時刻も球もそろえる。先にリーチしてからビンゴする人も含める。
function draw(
  minute: number,
  pickBall: number,
  kind: ActivityLogEntry['kind'],
  from: number,
  to: number,
): ActivityLogEntry[] {
  return participants.slice(from, to).map(({ user }, index) => ({
    id: `00000000-0000-4000-8000-${String(pickBall * 100 + index).padStart(12, '0')}`,
    kind,
    pickBall,
    user,
    createdAt: at(minute),
    ...(kind === 'bingo' ? { lineCount: 1, bingoRank: from + index + 1 } : {}),
  }))
}

export const crowdActivity = [
  ...draw(5, 61, 'reach', 0, 2),
  ...draw(7, 17, 'bingo', 0, 2),
  ...draw(9, 22, 'reach', 2, 10),
  ...draw(11, 45, 'reach', 10, 12),
  ...draw(13, 35, 'reach', 12, 13),
  ...draw(15, 60, 'reach', 13, 19),
  ...draw(17, 29, 'bingo', 2, 9),
  ...draw(19, 42, 'reach', 22, 29),
  ...draw(21, 12, 'bingo', 9, 10),
  ...draw(22, 53, 'reach', 19, 20),
  ...draw(23, 73, 'reach', 20, 22),
  ...draw(24, 26, 'bingo', 10, 12),
]

const winners = crowdActivity.filter((entry) => entry.kind === 'bingo')
const winnerIds = new Set(winners.map((entry) => entry.user.userId))
export const crowdRoom: Room = {
  roomId: '00000000-0000-4000-8000-000000000014',
  roomCode: '444444',
  state: 'playing',
  pickState: 'idle',
  qrCodeVisible: false,
  participants,
  bingoSummaries: winners.map(({ user, createdAt, bingoRank }) => ({
    user,
    createdAt,
    bingoOrders: [bingoRank!],
  })),
  reachSummaries: crowdActivity
    .filter((entry) => entry.kind === 'reach' && !winnerIds.has(entry.user.userId))
    .map(({ user, createdAt }) => ({ user, createdAt })),
  settings: {
    name: '7人同時ビンゴ・リーチ',
    description:
      '36人が参加中。人数にカーソルを合わせると内訳が、チャットのビンゴ・リーチ通知を押すと全員の一覧が開きます。',
    admins: [{ userId: 'mumumu' }],
  },
  createdAt: at(0),
  updatedAt: at(24),
}

const lines: [number, string, string][] = [
  [2, 'mumumu', 'みんなカード見えてる？'],
  [3, 'rurun', '見えてるよ！'],
  [4, 'kurao', '真ん中の列、あと2つ！'],
  [6, 'yuki', 'もうリーチ？ 早い！'],
  [8, 'sora', '一番乗りおめでとう！'],
  [10, 'suzu', 'こっちもリーチきた！'],
  [12, 'tomo', '斜めもいけそう'],
  [14, 'ren', '次こそ60番！'],
  [16, 'aoi', '60きた！！'],
  [16, 'nana', 'あとひとつ！'],
  [18, 'kurosaki', '一気に7人！？'],
  [18, 'rurun', 'みんなビンゴおめでとう！'],
  [20, 'mumumu', '次は何番かな？'],
]
export const crowdMessages: Message[] = lines.map(([minute, userId, content], index) => ({
  messageId: `00000000-0000-4000-8000-${String(9000 + index).padStart(12, '0')}`,
  author: { userId },
  content,
  createdAt: at(minute),
}))
