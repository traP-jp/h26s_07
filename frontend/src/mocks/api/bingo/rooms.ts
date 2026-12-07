import type { CreateRoomRequest, GameSettings, Room } from '@/api/schema'

import { http } from '../../http'
import { closeDeletedRoom, currentUser, normalizeRoomId, readJson } from './core'
import { fallbackRoom, mockRooms } from './fixtures/index'

function roomFromSettings(settings: GameSettings): Room {
  const createdAt = new Date().toISOString()
  let code = 100000
  while (mockRooms.some((room) => room.roomCode === String(code))) code++
  return {
    ...fallbackRoom,
    roomCode: String(code),
    roomId: crypto.randomUUID(),
    settings,
    participants: [],
    bingoSummaries: [],
    reachSummaries: [],
    createdAt,
    updatedAt: createdAt,
  }
}

export const roomHandlers = [
  http.get('/api/rooms', ({ response }) => {
    return response(200).json(mockRooms)
  }),

  http.post('/api/rooms', async ({ request, response }) => {
    const body = await readJson<CreateRoomRequest>(request)
    const settings: GameSettings = {
      name: body?.settings.name ?? 'デモビンゴ',
      description: body?.settings.description ?? 'モック API で作成したビンゴルームです。',
      admins: [
        ...new Set([currentUser(request).userId, ...(body?.settings.adminUserIds ?? [])]),
      ].map((userId) => ({ userId })),
    }

    const room = roomFromSettings(settings)
    mockRooms.push(room)
    return response(200).json(room)
  }),

  http.get('/api/rooms/{roomId}', ({ params, response }) => {
    const room = mockRooms.find((item) => item.roomId === params.roomId)
    if (!room) return response(404).json({ message: 'room not found' })
    return response(200).json(room)
  }),

  http.delete('/api/rooms/{roomId}', ({ params, request, response }) => {
    const id = normalizeRoomId(params.roomId)
    if (!id) return response(400).json({ message: 'Invalid roomId' })
    const room = mockRooms.find((item) => item.roomId === id)
    if (!room) return response(404).json({ message: 'room not found' })
    if (!room.settings.admins.some((admin) => admin.userId === currentUser(request).userId)) {
      return response(403).json({ message: 'admin required' })
    }
    mockRooms.splice(mockRooms.indexOf(room), 1)
    closeDeletedRoom(id)
    return response(204).empty()
  }),
]
