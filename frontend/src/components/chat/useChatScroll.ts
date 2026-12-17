import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useResizeObserver, usePreferredReducedMotion } from '@vueuse/core'
import type { Message } from '@/api/schema'

export function useChatScroll(messages: () => Message[]) {
  const log = ref<HTMLElement>()
  const following = ref(true)
  const unread = ref(0)
  const reducedMotion = usePreferredReducedMotion()
  let frame = 0
  let previousTop = 0
  onBeforeUnmount(() => cancelAnimationFrame(frame))

  function onScroll() {
    const el = log.value
    if (!el) return
    // 自動スクロールの途中で「最新へ」を表示しない。上に戻ったら追従を止める。
    if (el.scrollHeight - el.clientHeight - el.scrollTop < 24) following.value = true
    else if (el.scrollTop < previousTop) {
      cancelAnimationFrame(frame)
      following.value = false
    }
    previousTop = el.scrollTop
    if (following.value) unread.value = 0
  }

  function latest(animate = true) {
    const el = log.value
    if (!el) return
    following.value = true
    unread.value = 0
    cancelAnimationFrame(frame)
    const start = el.scrollTop
    const distance = el.scrollHeight - el.clientHeight - start
    if (!animate || distance >= el.clientHeight || reducedMotion.value === 'reduce') {
      el.scrollTop = el.scrollHeight
      return
    }
    if (distance <= 0) return

    const started = performance.now()
    function step(now: number) {
      if (!el) return
      const progress = Math.min(1, Math.max(0, (now - started) / 420))
      const eased = progress * progress * (3 - 2 * progress)
      el.scrollTop = start + distance * eased
      if (progress < 1) frame = requestAnimationFrame(step)
    }
    frame = requestAnimationFrame(step)
  }

  useResizeObserver(log, () => {
    if (following.value) latest(false)
  })

  const rows = ref<HTMLElement>()
  let move: Animation | undefined
  // 下寄せの余白が縮むときは、新着も含めた一覧を一緒に動かす。
  watch(messages, async (items, previous) => {
    const el = log.value
    const list = rows.value
    if (!el || !list || !following.value || !previous.length || reducedMotion.value === 'reduce')
      return
    if (el.scrollHeight > el.clientHeight || items.at(-1)?.messageId === previous.at(-1)?.messageId)
      return

    const top = list.getBoundingClientRect().top
    await nextTick()
    if (!following.value || rows.value !== list) return
    move?.cancel()
    const offset = top - list.getBoundingClientRect().top
    if (offset > 0) {
      move = list.animate([{ transform: `translateY(${offset}px)` }, { transform: 'none' }], {
        duration: 420,
        easing: 'cubic-bezier(0.3333, 0, 0.6667, 1)',
      })
    }
  })

  watch(
    messages,
    (items, previous) => {
      if (following.value) latest(previous.length > 0)
      else {
        const last = items.findIndex((item) => item.messageId === previous.at(-1)?.messageId)
        if (last >= 0) unread.value += items.length - last - 1
      }
    },
    { flush: 'post' },
  )

  return { log, rows, following, unread, onScroll, latest }
}
