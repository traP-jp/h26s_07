<script setup lang="ts">
import { computed } from 'vue'
import { useCurrentUserStore } from '@/stores/currentUser'
import UserList from '../common/UserList.vue'

const {
  users = [],
  display,
  notificationType,
} = defineProps<{
  content: string
  notificationType: 'reach' | 'bingo' | 'notice'
  users?: string[]
  display?: boolean
}>()
const label = computed(() => (notificationType === 'bingo' ? 'ビンゴ' : 'リーチ'))
const me = useCurrentUserStore()
const perRow = 5
const limit = perRow * 2
const rows = computed(() => {
  if (users.length <= perRow) return [users]
  const midpoint = Math.ceil(Math.min(users.length, limit) / 2)
  return [users.slice(0, midpoint), users.slice(midpoint, limit)]
})
</script>

<template>
  <p v-if="!users.length" class="notice">{{ content }}</p>
  <UModal
    v-else
    :title="users.length === 1 ? `${label}した人` : `同時に${label}した人（${users.length}人）`"
    :portal="display ? '.display-page' : true"
    :ui="{
      content: 'room-glass z-50 max-w-sm ring-0',
      overlay: 'z-40 bg-slate-900/15',
      header: 'border-white/70',
      title: 'text-[#193b66]',
    }"
  >
    <button
      type="button"
      class="result"
      :class="[notificationType, { compact: users.length <= 2 }]"
    >
      <span v-for="(row, index) in rows" :key="index" class="players">
        <span v-for="user in row" :key="user" class="player" :title="user">
          <UAvatar
            :src="'https://q.trap.jp/api/v3/public/icon/' + encodeURIComponent(user)"
            :alt="user"
            aria-hidden="true"
            size="sm"
          />
          <span class="name">{{ user }}</span>
        </span>
      </span>
      <span class="summary">
        <span>{{ users.length > 1 ? users.length + '人が' : '' }}{{ label }}しました！</span>
        <span v-if="users.length > limit" class="more"
          >他{{ users.length - limit }}人 <UIcon name="i-lucide-chevron-right" class="size-3"
        /></span>
      </span>
    </button>
    <template #body>
      <UserList :users="users" :self="display ? null : me.userId" />
    </template>
  </UModal>
</template>

<style scoped>
.notice {
  padding: 9px 12px;
  border-radius: 12px;
  text-align: center;
  font-size: 14px;
  font-weight: 700;
  background: #fff2ce;
  color: #805211;
}
.result {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  width: 100%;
  border-radius: 12px;
  background: #e7f1ff;
  color: #2159a8;
  cursor: pointer;
  padding: 10px 8px 8px;
  font-size: 14px;
  font-weight: 700;
}
.reach:hover {
  background: #dceaff;
}
.bingo {
  background: #2864c4;
  color: #e4efff;
}
.bingo:hover {
  background: #2057af;
}
.bingo .name {
  color: #e4efff;
}
.bingo .more {
  background: #ffffff30;
  color: white;
}
.bingo .player > :first-child {
  box-shadow: 0 0 0 2px #ffffff90;
}
.players,
.summary,
.more {
  display: flex;
  align-items: center;
  justify-content: center;
}
.players {
  width: 100%;
  gap: 3px;
}
.player {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 3px;
  flex: 1 1 auto;
  max-width: 80px;
  min-width: 0;
}
.name {
  max-width: 100%;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  color: #375984;
  font-size: 11px;
  line-height: 1.25;
  font-weight: 500;
}
.summary {
  gap: 4px;
}
.more {
  font-size: 12px;
  padding: 2px 5px 2px 8px;
  background: #ffffffc9;
  border-radius: 16px;
}
.compact {
  flex-direction: row;
  justify-content: center;
  padding-block: 10px 7px;
  gap: 12px;
}
.compact .players {
  width: auto;
  max-width: 48%;
  gap: 8px;
}
.compact .player {
  flex: 0 1 auto;
}
@media (prefers-reduced-motion: no-preference) {
  .result {
    transition: background-color 180ms ease-out;
  }
}
</style>
