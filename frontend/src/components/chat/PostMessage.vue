<script setup lang="ts">
import { computed, ref } from 'vue'
import { useToast } from '@nuxt/ui/composables'
import type { Message } from '@/api/schema'
import { apiClient } from '@/api/apiClient'
import { useRoomWebSocketStore } from '@/stores/roomWebSocket'

const { roomId } = defineProps<{ roomId: string }>()
const emit = defineEmits<{ sent: [message: Message, origin?: DOMRect] }>()
const input = ref<HTMLTextAreaElement>()
const room = useRoomWebSocketStore()
const newMessage = ref('')
const sending = ref(false)
const toast = useToast()
const messageLength = computed(() => Array.from(newMessage.value).length)
const canSend = computed(() => newMessage.value.trim().length > 0 && !sending.value)

const post = async () => {
  if (!canSend.value || sending.value) return
  if (messageLength.value > 500) {
    toast.add({
      title: '500文字を超えています',
      description: `現在 ${messageLength.value} 文字です。短くしてから送信してください。`,
      color: 'warning',
      icon: 'i-lucide-text',
      class: 'mb-12',
    })
    return
  }
  input.value?.focus({ preventScroll: true })
  const content = newMessage.value
  // 通信中も押した瞬間に反応させ、成功したら縮んだ位置から吹き出しを飛ばす。
  const press = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    ? undefined
    : input.value?.form?.animate([{ transform: 'scale(1)' }, { transform: 'scale(.982)' }], {
        duration: 60,
        easing: 'ease-out',
        fill: 'forwards',
      })
  sending.value = true
  try {
    const response = await apiClient.POST('/api/rooms/{roomId}/chats', {
      params: { path: { roomId } },
      body: { content },
    })
    if (response.error) throw new Error(`HTTP Error: ${response.error}`)
    await press?.finished
    const unchanged = newMessage.value === content
    const origin = unchanged ? input.value?.form?.getBoundingClientRect() : undefined
    if (unchanged) newMessage.value = ''
    if (response.data) emit('sent', response.data, origin)
  } catch (error) {
    console.error('Error', error)
    if (room.roomState !== 'finished') {
      toast.add({
        title: '送信できませんでした',
        description: '時間をおいて再度お試しください。',
        color: 'error',
        icon: 'i-lucide-circle-alert',
        class: 'mb-12',
      })
    }
  } finally {
    press?.cancel()
    sending.value = false
  }
}
</script>

<template>
  <p v-if="room.roomState === 'finished'" role="status" class="chat-closed">
    <UIcon name="i-lucide-lock-keyhole" aria-hidden="true" class="size-4" />
    ゲームが終了したため送信できません
  </p>
  <form v-else class="composer" @submit.prevent="post">
    <textarea
      ref="input"
      v-model="newMessage"
      rows="1"
      placeholder="メッセージを入力"
      aria-label="メッセージ"
      enterkeyhint="send"
      @keydown.enter.exact="
        (event) => {
          if (!event.isComposing && event.keyCode !== 229) {
            event.preventDefault()
            post()
          }
        }
      "
    />
    <span v-if="messageLength >= 450" class="count" :class="{ over: messageLength > 500 }"
      >{{ messageLength }}/500</span
    >
    <UChatPromptSubmit
      aria-label="送信"
      icon="i-lucide-arrow-up"
      :disabled="!canSend"
      :loading="sending"
      class="send"
      @mousedown.prevent
    />
  </form>
</template>

<style scoped>
.chat-closed {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  flex: 0 0 48px;
  border-top: 1px solid #e2e8f0;
  background: #f8fafc;
  color: #475569;
  font-size: 14px;
  font-weight: 600;
}

.composer {
  display: flex;
  align-items: flex-end;
  gap: 6px;
  margin: 10px 14px 14px;
  padding: 5px 5px 5px 16px;
  border-radius: 25px;
  background: #f3f6fb;
  border: 1px solid #dfe6f1;
  transition:
    border-color 0.16s,
    box-shadow 0.16s;
}
.composer:focus-within {
  background: white;
  border-color: #719bfd;
  box-shadow: 0 0 0 3px #245add12;
}
textarea {
  field-sizing: content;
  resize: none;
  flex: 1;
  min-width: 0;
  max-height: 120px;
  line-height: 24px;
  padding: 7px 0;
  font-size: 16px;
  outline: none;
  color: #192e50;
}
textarea::placeholder {
  color: #64748b;
  font-size: 14px;
}
.count {
  font: 12px/38px system-ui;
  color: #526580;
}
.over {
  color: #bf2645;
}
.send {
  width: 38px;
  height: 38px;
  justify-content: center;
  border-radius: 50%;
  background: #245add;
  color: white;
  transition:
    background 0.15s,
    transform 0.15s;
}
.send:enabled:hover {
  background: #1548bf;
}
.send:enabled:active {
  transform: scale(0.92);
}
.send:disabled {
  background: #dce4f1;
  color: #607592;
  opacity: 1;
}
</style>
