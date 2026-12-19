import type { Message } from '@/api/schema'

import { chatScrollHistory, mockMessages } from './fixtures/chats'
import { crowdRoom, crowdMessages } from './fixtures/crowd'
import { chatScrollRoom } from './fixtures/rooms'

const histories = new Map([
  [chatScrollRoom.roomId, chatScrollHistory],
  [crowdRoom.roomId, crowdMessages],
])

const messagesByRoom = new Map<string, Message[]>()

export function messagesForRoom(roomId: string): Message[] {
  let messages = messagesByRoom.get(roomId)
  if (!messages) {
    const history = histories.get(roomId) ?? mockMessages
    messages = history.map((message) => ({ ...message, author: { ...message.author } }))
    messagesByRoom.set(roomId, messages)
  }

  return messages
}

export function appendMessageToRoom(roomId: string, message: Message): void {
  messagesForRoom(roomId).push(message)
}
