<template>
  <div class="room-stats-bar">
    <UPopover
      v-for="stat in stats"
      :key="stat.label"
      :mode="hover ? 'hover' : 'click'"
      :open-delay="0"
      :close-delay="0"
      portal="#display-stats-layer"
      :content="{ side: 'top', sideOffset: 15 }"
      :ui="{
        content:
          'pointer-events-auto !animate-none rounded-3xl bg-transparent ring-0 shadow-none overflow-visible',
      }"
    >
      <button type="button" class="room-stats-bar__item">
        <span class="room-stats-bar__label">{{ stat.label }}</span>
        <span class="room-stats-bar__value">
          <span>{{ stat.users.length }}</span>
          <span class="room-stats-bar__unit">人</span>
        </span>
      </button>
      <template #content>
        <section class="breakdown room-glass">
          <h3>
            {{ stat.title }}<span>{{ stat.users.length }}人</span>
          </h3>
          <UserList v-if="stat.users.length" class="members" :users="stat.users" />
          <p v-else>まだいません</p>
        </section>
      </template>
    </UPopover>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useRoomWebSocketStore } from '@/stores/roomWebSocket'
import UserList from '@/components/common/UserList.vue'

const room = useRoomWebSocketStore()
const hover = useMediaQuery('(hover: hover)')
const stats = computed(() => [
  { label: '参加', title: '参加者', users: room.participants.map((user) => user.userId) },
  { label: 'ビンゴ', title: 'ビンゴした人', users: [...room.bingoUserIds] },
  { label: 'リーチ', title: 'リーチ中の人', users: [...room.reachUserIds] },
])
</script>

<style scoped>
.room-stats-bar {
  display: flex;
  box-sizing: border-box;
  width: 100%;
  max-width: 360px;
  height: 65px;
  align-items: center;
  justify-content: center;
  gap: 2px;
  padding: 5px;
  border: 1px solid rgb(255 255 255 / 0.46);
  border-radius: 999px;
  background: rgb(255 255 255 / 0.28);
  box-shadow:
    inset 0 1px 0 rgb(255 255 255 / 0.58),
    0 16px 42px rgb(73 41 142 / 0.12);
  backdrop-filter: blur(12px) saturate(1.18);
}

.breakdown {
  display: flex;
  flex-direction: column;
  width: min(368px, 90vw);
  max-height: min(383px, 60dvh);
  overflow: hidden;
  font-size: 14px;
}
.breakdown h3 {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 18px;
  font-size: 16px;
  font-weight: 800;
  border-bottom: 1px solid #ffffffb3;
}
.breakdown h3 span {
  font-size: 14px;
  font-variant-numeric: tabular-nums;
  color: #28599e;
}
.members {
  grid-template-columns: repeat(2, minmax(0, 1fr));
  overflow-y: auto;
  scrollbar-width: thin;
  scrollbar-color: #30538240 transparent;
  overscroll-behavior: contain;
  padding: 14px 18px 18px;
}
.breakdown p {
  padding: 18px;
  color: #52657e;
}
.room-stats-bar__item:is(:hover, :focus-visible, [data-state='open']) {
  background-color: rgb(255 255 255 / 0.58);
  box-shadow:
    inset 0 0 0 1px #ffffffa3,
    0 3px 9px #123c7914;
}
.room-stats-bar__item {
  cursor: pointer;
  border-radius: 999px;
  height: 100%;
  box-sizing: border-box;
  flex: 1 1 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 3px;
  min-width: 62px;
  color: #1f4f8f;
  line-height: 1;
}

.room-stats-bar__label,
.room-stats-bar__value {
  white-space: nowrap;
}

.room-stats-bar__label {
  color: #43678f;
  font-size: 0.75em;
  font-weight: 700;
}

.room-stats-bar__value {
  display: inline-flex;
  align-items: baseline;
  gap: 1px;
  min-width: 2.4em;
  justify-content: center;
  color: #1f4f8f;
  font-size: 1.8125em;
  font-weight: 800;
  letter-spacing: 0;
}

.room-stats-bar__unit {
  font-size: 0.68em;
}
@media (prefers-reduced-motion: no-preference) {
  .room-stats-bar__item {
    transition:
      background-color 220ms ease-out,
      box-shadow 220ms ease-out;
  }
}
</style>
