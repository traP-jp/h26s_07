<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { onKeyStroke } from '@vueuse/core'
import { apiClient } from '@/api/apiClient'
import { useRoomsStore } from '@/stores/rooms'

const roomsStore = useRoomsStore()

const loading = ref(false)
const errorMessage = ref('')

const props = defineProps<{
  roomCode: string
}>()

let roomId = ''

const isDisabled = ref(false)

onMounted(async () => {
  loading.value = true

  roomId = (await roomsStore.getRoomIdByCode(props.roomCode)) as string

  if (!roomId) {
    loading.value = false
    errorMessage.value = 'コードに対応するルームが見つかりませんでした。'
    return
  }

  await getLatestInfo()
  loading.value = false
})

const gameStarted = ref(true)
const pickStarted = ref(false)
const pickExhausted = ref(true)
const qrCodeShowed = ref(false)
const startModal = ref(false)
const finishModal = ref(false)
const finishedModal = ref(false)
const shortcutsOpen = ref(false)

const getLatestInfo = async () => {
  const { data, error } = await apiClient.GET('/api/rooms/{roomId}', {
    params: {
      path: {
        roomId,
      },
    },
  })

  if (error) {
    errorMessage.value = error.message
  } else {
    if (data.state === 'finished') {
      finishedModal.value = true
    }
    gameStarted.value = data.state !== 'waiting'
    pickStarted.value = data.pickState === 'picking'
    pickExhausted.value = data.pickState === 'exhausted'
    qrCodeShowed.value = data.qrCodeVisible
  }
}

const clickGameStart = () => {
  isDisabled.value = true
  startModal.value = true
}

const clickGameFinish = () => {
  isDisabled.value = true
  finishModal.value = true
}

const cancelGameStart = () => {
  startModal.value = false
  isDisabled.value = false
}

const cancelGameFinish = () => {
  finishModal.value = false
  isDisabled.value = false
}

const clickStartModal = async () => {
  const { error } = await apiClient.POST('/api/rooms/{roomId}/control/start', {
    params: {
      path: {
        roomId,
      },
    },
  })
  if (error) {
    errorMessage.value = error.message
  }
  await getLatestInfo()
  startModal.value = false
  isDisabled.value = false
}

const clickFinishModal = async () => {
  const { error } = await apiClient.POST('/api/rooms/{roomId}/control/finish', {
    params: {
      path: {
        roomId,
      },
    },
  })
  if (error) {
    errorMessage.value = error.message
  }
  await getLatestInfo()
  finishModal.value = false
  isDisabled.value = false
}

const clickPickStart = async () => {
  isDisabled.value = true
  const { error } = await apiClient.POST('/api/rooms/{roomId}/control/pick/start', {
    params: {
      path: {
        roomId,
      },
    },
  })
  if (error) {
    errorMessage.value = error.message
  }
  await getLatestInfo()
  isDisabled.value = false
}

const clickPickFinish = async () => {
  isDisabled.value = true
  const { error } = await apiClient.POST('/api/rooms/{roomId}/control/pick/finish', {
    params: {
      path: {
        roomId,
      },
    },
  })
  if (error) {
    errorMessage.value = error.message
  }
  await getLatestInfo()
  isDisabled.value = false
}

const clickPickCancel = async () => {
  isDisabled.value = true
  const { error } = await apiClient.POST('/api/rooms/{roomId}/control/pick/cancel', {
    params: {
      path: {
        roomId,
      },
    },
  })
  if (error) {
    errorMessage.value = error.message
  }
  await getLatestInfo()
  isDisabled.value = false
}

const clickShowQr = async () => {
  isDisabled.value = true
  const { error } = await apiClient.POST('/api/rooms/{roomId}/control/qrcode/show', {
    params: {
      path: {
        roomId,
      },
    },
  })
  if (error) {
    errorMessage.value = error.message
  }
  await getLatestInfo()
  isDisabled.value = false
}

const clickHideQr = async () => {
  isDisabled.value = true
  const { error } = await apiClient.POST('/api/rooms/{roomId}/control/qrcode/hide', {
    params: {
      path: {
        roomId,
      },
    },
  })
  if (error) {
    errorMessage.value = error.message
  }
  await getLatestInfo()
  isDisabled.value = false
}
const controls = ref<HTMLElement | null>(null)

onKeyStroke([' ', 'Escape', 'q'], (event) => {
  if (event.defaultPrevented || event.repeat || event.isComposing) return
  if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return
  if (startModal.value || finishModal.value || finishedModal.value || shortcutsOpen.value) return
  if (event.target instanceof Element) {
    if (event.target.closest('input, textarea, select, [contenteditable], [role="dialog"]')) return
    if (event.key === ' ' && event.target.closest('button, a, [role="button"]')) return
  }

  const key = event.key === ' ' ? 'Space' : event.key
  const button = controls.value?.querySelector<HTMLButtonElement>(
    `button[aria-keyshortcuts="${key}"]:enabled`,
  )
  if (button) {
    event.preventDefault()
    button.click()
  }
})
</script>

<template>
  <UModal
    v-model:open="startModal"
    :dismissible="false"
    title="本当にゲームを開始しますか？"
    description="ゲームを一度開始すると、以降、新たにプレイヤーがゲームに参加することはできません。"
    :ui="{ footer: 'justify-end' }"
    :close="false"
  >
    <template #footer>
      <UButton
        label="やっぱ開始しない"
        color="neutral"
        variant="outline"
        @click="cancelGameStart"
      />
      <UButton label="本当に開始する！" color="neutral" @click="clickStartModal()" />
    </template>
  </UModal>

  <UModal
    v-model:open="finishModal"
    :dismissible="false"
    title="本当にゲームを終了しますか？"
    description="ゲームを一度終了すると、再開することはできません。新たな球の抽選やチャットへの投稿はできなくなります。"
    :ui="{ footer: 'justify-end' }"
    :close="false"
  >
    <template #footer>
      <UButton
        label="やっぱ終了しない"
        color="neutral"
        variant="outline"
        @click="cancelGameFinish"
      />
      <UButton label="本当に終了する！" color="neutral" @click="clickFinishModal()" />
    </template>
  </UModal>

  <UModal
    v-model:open="finishedModal"
    :dismissible="false"
    title="このゲームは終了しました。"
    :ui="{ footer: 'justify-end' }"
    :close="false"
  >
    <template #footer>
      <UButton label="トップへ戻る" color="neutral" to="/" />
    </template>
  </UModal>

  <UContainer class="controller-page flex flex-col pt-6 pb-2 sm:pb-4">
    <div v-if="loading">読み込み中...</div>
    <div v-else-if="errorMessage">
      {{ errorMessage }}　ゲームの操作を続けるには再読み込みしてください。
    </div>
    <template v-else>
      <div class="mb-6 flex items-center gap-2">
        <h2 class="text-3xl font-bold">ルーム{{ props.roomCode }}の操作</h2>
        <UPopover v-model:open="shortcutsOpen" arrow>
          <UButton
            label="?"
            aria-label="キーボードショートカットを表示"
            color="neutral"
            variant="soft"
            class="size-7 justify-center rounded-full font-bold"
          />

          <template #content>
            <div class="space-y-3 p-4 text-sm">
              <h3 class="font-semibold">キーボードショートカット</h3>
              <dl class="grid grid-cols-[auto_1fr] items-center gap-x-3 gap-y-2">
                <dt><UKbd>Space</UKbd></dt>
                <dd>抽選を開始・終了</dd>
                <dt><UKbd>Esc</UKbd></dt>
                <dd>抽選をキャンセル</dd>
                <dt><UKbd>Q</UKbd></dt>
                <dd>QRコードの表示・非表示</dd>
              </dl>
            </div>
          </template>
        </UPopover>
      </div>

      <div ref="controls" class="controller-buttons grid min-h-0 flex-1 grid-rows-5 gap-2 sm:gap-4">
        <template v-if="!gameStarted">
          <UButton
            variant="solid"
            class="row-span-4 min-h-0 h-full w-full overflow-hidden rounded-2xl text-6xl font-extrabold leading-none grid place-items-center"
            @click="clickGameStart()"
            :disabled="isDisabled"
          >
            <span class="flex flex-col items-center justify-center gap-4">
              <UIcon name="i-lucide-power" class="size-32" />
              <div>
                <span class="whitespace-nowrap">ゲーム</span>
                <span class="whitespace-nowrap">を</span>
                <span class="whitespace-nowrap">開始</span>
              </div>
            </span>
          </UButton>
        </template>

        <template v-else>
          <template v-if="!pickStarted">
            <UButton
              variant="solid"
              class="pick-start row-span-3 min-h-0 h-full w-full overflow-hidden rounded-2xl text-[32px] font-extrabold leading-none grid place-items-center"
              @click="clickPickStart()"
              aria-keyshortcuts="Space"
              :disabled="isDisabled || pickExhausted"
            >
              <span class="pick-label flex flex-col items-center justify-center whitespace-nowrap">
                <UIcon :name="pickExhausted ? 'i-lucide-x' : 'i-lucide-circle-play'" />
                抽選を開始
              </span>
            </UButton>
          </template>

          <template v-else>
            <UButton
              variant="solid"
              class="row-span-2 min-h-0 h-full w-full overflow-hidden rounded-2xl text-[32px] font-extrabold leading-none grid place-items-center"
              @click="clickPickFinish()"
              aria-keyshortcuts="Space"
              :disabled="isDisabled"
            >
              <span class="flex flex-col items-center justify-center gap-4">
                <UIcon name="i-lucide-circle-pause" class="size-24" />
                <div>
                  <span class="whitespace-nowrap">抽選</span>
                  <span class="whitespace-nowrap">を</span>
                  <span class="whitespace-nowrap">終了</span>
                </div>
              </span>
            </UButton>

            <UButton
              variant="outline"
              class="min-h-0 h-full w-full overflow-hidden rounded-2xl text-[32px] font-extrabold leading-none grid place-items-center"
              @click="clickPickCancel()"
              aria-keyshortcuts="Escape"
              :disabled="isDisabled"
            >
              <span class="flex flex-col items-center justify-center gap-4">
                <div>
                  <span class="whitespace-nowrap">抽選</span>
                  <span class="whitespace-nowrap">を</span>
                  <span class="whitespace-nowrap">キャンセル</span>
                </div>
              </span>
            </UButton>
          </template>

          <UButton
            variant="outline"
            class="min-h-0 h-full w-full overflow-hidden rounded-2xl text-[32px] font-extrabold leading-none grid place-items-center"
            @click="clickGameFinish()"
            :disabled="isDisabled"
          >
            <span class="flex flex-col items-center justify-center gap-4">
              <div>
                <span class="whitespace-nowrap">ゲーム</span>
                <span class="whitespace-nowrap">を</span>
                <span class="whitespace-nowrap">終了</span>
              </div>
            </span>
          </UButton>
        </template>

        <template v-if="qrCodeShowed">
          <UButton
            variant="soft"
            class="min-h-0 h-full w-full overflow-hidden rounded-2xl text-[32px] font-extrabold leading-none grid place-items-center"
            @click="clickHideQr()"
            aria-keyshortcuts="q"
            :disabled="isDisabled"
          >
            <span class="flex flex-col items-center justify-center gap-4">
              <div>
                <UIcon
                  name="i-lucide-qr-code"
                  class="size-8 inline-flex shrink-0 translate-y-[-0.1em] mr-1"
                />
                <span class="whitespace-nowrap">QR</span>
                <span class="whitespace-nowrap">コード</span>
                <span class="whitespace-nowrap">を</span>
                <span class="whitespace-nowrap">非表示</span>
              </div>
            </span>
          </UButton>
        </template>
        <template v-else>
          <UButton
            variant="soft"
            class="min-h-0 h-full w-full overflow-hidden rounded-2xl text-[32px] font-extrabold leading-none grid place-items-center"
            @click="clickShowQr()"
            aria-keyshortcuts="q"
            :disabled="isDisabled"
          >
            <span class="flex flex-col items-center justify-center gap-4">
              <div>
                <UIcon
                  name="i-lucide-qr-code"
                  class="size-8 inline-flex shrink-0 translate-y-[-0.1em] mr-1"
                />
                <span class="whitespace-nowrap">QR</span>
                <span class="whitespace-nowrap">コード</span>
                <span class="whitespace-nowrap">を</span>
                <span class="whitespace-nowrap">表示</span>
              </div>
            </span>
          </UButton>
        </template>
      </div>
    </template>
  </UContainer>
</template>

<style scoped>
:global(html:has(.controller-page)) {
  overflow: hidden;
  overscroll-behavior: none;
}

.controller-page {
  height: calc(100dvh - var(--ui-header-height));
}

@media (max-height: 640px) {
  .controller-buttons {
    gap: 4px;
  }

  .controller-buttons :deep(button) {
    padding-block: 0;
    font-size: clamp(1rem, 5dvh, 1.75rem);
  }

  .controller-buttons .flex-col:not(.pick-label) {
    flex-direction: row;
    gap: 0.5rem;
  }

  .controller-buttons :deep(svg) {
    width: 1em;
    height: 1em;
  }
}

.pick-start {
  container-type: size;
}

.pick-start .pick-label {
  --icon-size: min(8rem, 58cqh);
  font-size: max(1em, min(3.75rem, 19cqw, 30cqh));
  gap: min(1rem, 4cqh);
}

.pick-start .pick-label :deep(.iconify) {
  width: var(--icon-size);
  height: var(--icon-size);
}

@container (min-aspect-ratio: 3/1) {
  .pick-start .pick-label {
    --icon-size: min(8rem, 76cqh);
    flex-direction: row;
    font-size: max(1em, min(3.75rem, 40cqh));
    gap: min(1rem, 8cqh);
  }
}
</style>
