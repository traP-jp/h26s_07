<script setup lang="ts">
import { computed, ref } from 'vue'
import { useToast } from '@nuxt/ui/composables'
import { apiClient } from '@/api/apiClient'
import { useRoomWebSocketStore } from '@/stores/roomWebSocket'

const { roomId, variant = 'default' } = defineProps<{
  roomId: string
  variant?: 'default' | 'light'
}>()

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
  sending.value = true
  try {
    const response = await apiClient.POST('/api/rooms/{roomId}/chats', {
      params: { path: { roomId } },
      body: { content: newMessage.value },
    })
    if (response.error) throw new Error(`HTTP Error: ${response.error}`)
    newMessage.value = ''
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
    sending.value = false
  }
}
</script>

<template>
  <p v-if="room.roomState === 'finished'" role="status" class="chat-closed">
    <UIcon name="i-lucide-lock-keyhole" aria-hidden="true" class="size-4" />
    ゲームが終了したため送信できません
  </p>
  <div v-else class="wrapper" :class="{ 'wrapper--light': variant === 'light' }">
    <div class="newMessage">
      <input
        v-model="newMessage"
        type="text"
        placeholder="1 文字以上 500 文字以下で入力"
        @keydown.enter.prevent="post()"
      />
    </div>
    <div class="button" @click="post()">
      <svg height="30" width="30" view-box="0 0 30 30">
        <path d="M0 0v12.75l30 2.25-30 2.25v12.75l30-15z"></path>
      </svg>
    </div>
  </div>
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

.wrapper {
  display: flex;
  box-sizing: border-box;
  height: 48px;
  flex: 0 0 48px;
  gap: 6px;
  align-items: center;
  padding: 8px;
  border-top: 2px solid #cfcfcf;
}
.newMessage {
  height: 32px;
  min-width: 0;
  flex: 1 1 auto;
}
.button {
  display: flex;
  width: 32px;
  height: 32px;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}
path {
  fill: rgb(12, 185, 80);
}
.newMessage input {
  box-sizing: border-box;
  height: 32px;
  color: #cfcfcf;
  width: 100%;
  padding: 8px 10px;
  border: none;
  border-radius: 7px;
  background-color: #272727;
  font-size: 1em;
  line-height: 1.5;
}
.newMessage input:focus {
  outline: 1px solid rgb(12, 185, 80);
}

.wrapper--light {
  border-top-color: rgb(35 63 105 / 0.1);
  background: #ffffff;
}

.wrapper--light .newMessage input {
  border: 1px solid rgb(35 63 105 / 0.16);
  background-color: #f8fafc;
  color: #1f3556;
}

.wrapper--light .newMessage input::placeholder {
  color: #8a9ab0;
}
</style>
