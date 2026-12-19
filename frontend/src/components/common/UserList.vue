<script setup lang="ts">
defineProps<{ users: string[]; self?: string | null }>()
</script>
<template>
  <ul class="grid gap-3">
    <li v-for="user in users" :key="user" class="flex items-center gap-3 wrap-anywhere">
      <UAvatar
        :src="'https://q.trap.jp/api/v3/public/icon/' + encodeURIComponent(user)"
        :alt="user"
        aria-hidden="true"
      />
      {{ user }}<span v-if="user === self" class="text-sm text-blue-700">あなた</span>
    </li>
  </ul>
</template>
