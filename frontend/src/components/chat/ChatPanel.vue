<script setup lang="ts">
import { nextTick } from 'vue'
import { useChatScroll } from './useChatScroll'
import type { Message, RoomId } from '@/api/schema'
import { useCurrentUserStore } from '@/stores/currentUser'
import ChatPost from './ChatPost.vue'
import MessageContainer from './MessageContainer.vue'
import PostMessage from './PostMessage.vue'

type ChatEntry = Message & {
  notificationType?: 'reach' | 'bingo' | 'notice'
  reachUsers?: string[]
}
const { messages, roomId, drawer, display } = defineProps<{
  messages: ChatEntry[]
  roomId: RoomId | null
  drawer?: boolean
  display?: boolean
}>()
const emit = defineEmits<{ close: []; sent: [message: Message] }>()
const me = useCurrentUserStore()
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
              >
                <template v-if="message.reachUsers && message.reachUsers.length > 3">
                  {{ message.reachUsers.slice(0, 3).join('、') }}
                  <UModal
                    :title="`同時にリーチした人（${message.reachUsers.length}人）`"
                    :ui="{ content: 'max-w-sm' }"
                  >
                    <button class="more" type="button">
                      ほか{{ message.reachUsers.length - 3 }}人
                    </button>
                    <template #body>
                      <ul class="grid gap-3">
                        <li
                          v-for="user in message.reachUsers"
                          :key="user"
                          class="flex items-center gap-3 wrap-anywhere"
                        >
                          <UAvatar
                            :src="
                              'https://q.trap.jp/api/v3/public/icon/' + encodeURIComponent(user)
                            "
                            :alt="user"
                          />
                          {{ user
                          }}<span
                            v-if="!display && user === me.userId"
                            class="text-sm text-blue-700"
                            >あなた</span
                          >
                        </li>
                      </ul>
                    </template>
                  </UModal>
                  がリーチしました！
                </template>
                <template v-else>{{ message.content }}</template>
              </MessageContainer>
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
  background: #fff;
  border-radius: 20px;
  border: 1px solid #192e5014;
  box-shadow: 0 12px 38px #223c7114;
  overflow: hidden;
}
.drawer {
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
  border-bottom: 1px solid #edf0f6;
  font-weight: 800;
  letter-spacing: 0.03em;
}
.drawer header {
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
.more {
  cursor: pointer;
  text-decoration: underline;
  text-underline-offset: 3px;
  padding: 0 4px;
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
