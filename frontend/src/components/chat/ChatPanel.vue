<script setup lang="ts">
import { nextTick } from 'vue'
import { useChatScroll } from './useChatScroll'
import type { Message, RoomId } from '@/api/schema'
import ChatPost from './ChatPost.vue'
import MessageContainer from './MessageContainer.vue'
import PostMessage from './PostMessage.vue'

type ChatEntry = Message & {
  notificationType?: 'reach' | 'bingo' | 'notice'
  users?: string[]
}
const { messages, roomId, drawer, display } = defineProps<{
  messages: ChatEntry[]
  roomId: RoomId | null
  drawer?: boolean
  display?: boolean
}>()
const emit = defineEmits<{ close: []; sent: [message: Message] }>()
const { log, rows, following, unread, onScroll, latest } = useChatScroll(() => messages)

async function sent(message: Message) {
  emit('sent', message)
  await nextTick()
  latest()
}
</script>

<template>
  <section class="conversation" :class="{ drawer, display }">
    <header>
      <h2>チャット</h2>
      <UButton
        v-if="drawer"
        aria-label="閉じる"
        class="ml-auto"
        icon="i-lucide-x"
        variant="ghost"
        color="neutral"
        @click="emit('close')"
      />
    </header>
    <div class="feed">
      <div
        ref="log"
        class="timeline"
        role="log"
        aria-label="チャット履歴"
        data-vaul-no-drag
        @scroll="onScroll"
      >
        <div class="chat-stack">
          <p v-if="!messages.length" class="empty">まだメッセージはありません</p>

          <div v-else ref="rows" class="chat-rows">
            <div v-for="message in messages" :key="message.messageId">
              <MessageContainer
                v-if="message.notificationType"
                :notification-type="message.notificationType"
                :content="message.content"
                :users="message.users"
                :display="display"
              />
              <ChatPost v-else :message="message" />
            </div>
          </div>
        </div>
      </div>
      <UButton v-if="!following" class="jump" icon="i-lucide-arrow-down" @click="latest()">{{
        unread ? '新着 ' + unread + '件' : '最新へ'
      }}</UButton>
    </div>
    <PostMessage v-if="roomId" :room-id="roomId" @sent="sent" />
  </section>
</template>

<style scoped>
.conversation {
  display: flex;
  flex-direction: column;
  height: 100%;
  color: #192e50;
  --chat-bubble: rgb(255 255 255 / 0.8);
  --chat-meta: #465c78;
  --chat-time: #546881;
  background: rgb(255 255 255 / 0.44);
  border: 1px solid rgb(255 255 255 / 0.65);
  border-radius: 20px;
  backdrop-filter: blur(14px) saturate(1.25);
  box-shadow:
    inset 0 1px 0 #ffffff80,
    0 18px 45px #14376e24;
  overflow: hidden;
}
.drawer {
  background: transparent;
  backdrop-filter: none;
  box-shadow: none;
  border: none;
  border-radius: 0;
  height: 100%;
  min-height: 0;
  padding-bottom: env(safe-area-inset-bottom);
}
header {
  display: flex;
  align-items: center;
  padding: 0 18px;
  height: 50px;
  flex: none;
  background: rgb(255 255 255 / 0.52);
  border-bottom: 1px solid rgb(255 255 255 / 0.6);
  font-weight: 800;
  letter-spacing: 0.03em;
}
.drawer header {
  background: transparent;
  height: 44px;
  padding-bottom: 6px;
}
.feed {
  flex: 1;
  min-height: 0;
  position: relative;
}
.timeline {
  height: 100%;
  overflow-y: auto;
  overflow-anchor: none;
  overscroll-behavior: contain;
  scrollbar-width: none;
  padding: 14px 16px 10px;
}
.timeline::-webkit-scrollbar {
  display: none;
}
.chat-stack {
  overflow: clip;
  display: flex;
  min-height: 100%;
  flex-direction: column;
  justify-content: flex-end;
}
.display .timeline {
  padding-bottom: 16px;
}
.chat-rows {
  display: flex;
  flex-direction: column;
  gap: 13px;
}
.empty {
  text-align: center;
  color: #63758a;
  font-size: 13px;
  margin-block: auto;
}
.jump {
  position: absolute;
  bottom: 8px;
  left: 50%;
  transform: translateX(-50%);
  border-radius: 24px;
  background: #192e50;
  color: white;
  padding: 8px 15px;
  box-shadow: 0 3px 12px #192e5030;
}
.jump:hover {
  background: #245add;
}
@media (prefers-reduced-motion: no-preference) {
  .chat-rows > :last-child,
  .jump {
    animation: arrive 0.2s ease-out;
  }
  @keyframes arrive {
    from {
      opacity: 0;
    }
  }
}
</style>
