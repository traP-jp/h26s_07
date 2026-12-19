import { nextTick, onMounted, ref, watch } from 'vue'
import { usePreferredReducedMotion, useResizeObserver, useScroll } from '@vueuse/core'
import type { Message } from '@/api/schema'

export function useChatScroll(messages: () => Message[]) {
  const log = ref<HTMLElement>()
  const rows = ref<HTMLElement>()
  const reducedMotion = usePreferredReducedMotion()
  const { arrivedState, y } = useScroll(log, { offset: { bottom: 24 } })

  function latest() {
    if (log.value) y.value = log.value.scrollHeight
  }

  onMounted(latest)
  useResizeObserver(log, () => {
    if (arrivedState.bottom) latest()
  })

  // Vue の描画後に高さが確定してから末尾に合わせる。
  watch(messages, async (items, previous) => {
    if (previous.length && !arrivedState.bottom) return
    const anchor = rows.value?.lastElementChild
    await nextTick()
    latest()
    if (
      !anchor?.isConnected ||
      !rows.value ||
      !log.value ||
      reducedMotion.value === 'reduce' ||
      items.at(-1)?.messageId === previous.at(-1)?.messageId
    )
      return
    // 連投時は進行中のアニメーションを止めず、新着分の移動を加算する。
    const offset = rows.value.getBoundingClientRect().bottom - anchor.getBoundingClientRect().bottom
    if (offset > 0 && offset < log.value.clientHeight) {
      rows.value.animate([{ transform: `translateY(${offset}px)` }, { transform: 'none' }], {
        duration: 420,
        easing: 'ease-in-out',
        composite: 'add',
      })
    }
  })
  return { log, rows, arrivedState, latest, reducedMotion }
}
