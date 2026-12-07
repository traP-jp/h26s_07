import { roomDeletedCloseCode } from '@/api/apiClient'
import type { User, UserId, WebSocketEventType, WebSocketMode } from '@/api/schema'

type JsonRequest = {
  json(): Promise<unknown>
}

export type MockSocketConnection = {
  roomId: string
  mode: WebSocketMode
  userId: UserId
  send(data: string): void
  close(code?: number, reason?: string): void
}

const socketConnections = new Set<MockSocketConnection>()

export function setSocketConnection(connection: MockSocketConnection): void {
  socketConnections.add(connection)
}

export function clearSocketConnection(connection: MockSocketConnection): void {
  socketConnections.delete(connection)
}

export function closeDeletedRoom(roomId: string): void {
  for (const connection of socketConnections) {
    if (connection.roomId === roomId) {
      clearSocketConnection(connection)
      connection.close(roomDeletedCloseCode, 'room deleted')
    }
  }
}

export function sendEvent<TBody>(
  event: { type: WebSocketEventType; body: TBody },
  target: { roomId: string; mode?: WebSocketMode },
): void {
  const serializedEvent = JSON.stringify(event)
  for (const connection of socketConnections) {
    if (connection.roomId !== target.roomId) continue
    if (target.mode && connection.mode !== target.mode) continue
    connection.send(serializedEvent)
  }
}

export function sendEventToConnection<TBody>(
  connection: MockSocketConnection,
  event: { type: WebSocketEventType; body: TBody },
): boolean {
  if (!socketConnections.has(connection)) return false
  connection.send(JSON.stringify(event))
  return true
}

export function currentUser(request: Request): User {
  const forwardedUser = request.headers.get('X-Forwarded-User')?.trim()
  return {
    userId: forwardedUser || 'mumumu',
  }
}

export async function readJson<T>(request: JsonRequest): Promise<T | undefined> {
  try {
    return (await request.json()) as T
  } catch {
    return undefined
  }
}

export function pathParam(value: unknown): string | undefined {
  if (Array.isArray(value)) {
    return typeof value[0] === 'string' ? value[0] : undefined
  }

  return typeof value === 'string' ? value : undefined
}

const CANONICAL_UUID_PATTERN = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
const HEX_UUID_PATTERN = /^[0-9a-f]{32}$/i

export const normalizeRoomId = (value: string): string | undefined => {
  let candidate = value
  if (candidate.length === 45) {
    if (candidate.slice(0, 9).toLowerCase() !== 'urn:uuid:') return undefined
    candidate = candidate.slice('urn:uuid:'.length)
  } else if (candidate.length === 38) {
    if (candidate[0] !== '{' || candidate[37] !== '}') return undefined
    candidate = candidate.slice(1, 37)
  }

  if (HEX_UUID_PATTERN.test(candidate)) {
    candidate = `${candidate.slice(0, 8)}-${candidate.slice(8, 12)}-${candidate.slice(12, 16)}-${candidate.slice(16, 20)}-${candidate.slice(20)}`
  }

  return CANONICAL_UUID_PATTERN.test(candidate) ? candidate.toLowerCase() : undefined
}
