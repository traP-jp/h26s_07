<script lang="ts">
const time = new Intl.DateTimeFormat('ja-JP', { hour: '2-digit', minute: '2-digit' })
</script>
<script setup lang="ts">
import type { Message } from '@/api/schema'
defineProps<{ message: Message }>()
</script>
<template>
  <article>
    <UAvatar
      :src="'https://q.trap.jp/api/v3/public/icon/' + encodeURIComponent(message.author.userId)"
      :alt="message.author.userId"
      size="md"
      class="avatar"
    />
    <div class="body">
      <div class="meta">
        <strong>{{ message.author.userId }}</strong
        ><time :datetime="message.createdAt">{{ time.format(new Date(message.createdAt)) }}</time>
      </div>
      <p class="bubble" :data-message-id="message.messageId">{{ message.content }}</p>
    </div>
  </article>
</template>
<style scoped>
article {
  display: flex;
  gap: 9px;
  align-items: center;
  overflow-wrap: anywhere;
}
.avatar {
  background: #e5ecff;
  color: #3458a9;
}
.body {
  min-width: 0;
  max-width: 82%;
}
.meta {
  display: flex;
  align-items: baseline;
  gap: 7px;
  margin: 0 0 3px 2px;
  color: var(--chat-meta, #50647e);
  font-size: 12px;
}
.meta strong {
  font-weight: 500;
}
time {
  flex-shrink: 0;
  color: var(--chat-time, #6b7b91);
  font: 11px/1.4 system-ui;
  font-variant-numeric: tabular-nums;
}
.bubble {
  overflow-wrap: anywhere;
  color: #162d4e;
  padding: 8px 13px;
  border-radius: 4px 17px 17px;
  background: var(--chat-bubble, #f0f4fa);
  font-size: 15px;
  line-height: 1.55;
  white-space: pre-wrap;
  width: fit-content;
}
</style>
