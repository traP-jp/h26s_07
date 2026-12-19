import { onBeforeUnmount, onMounted } from 'vue'

import cymbalUrl from '@/assets/sounds/cymbal.mp3'
import drumrollUrl from '@/assets/sounds/drumroll.mp3'

export function usePickSounds() {
  const context = new AudioContext()
  const drumrollBuffer = loadSound(drumrollUrl)
  const cymbalBuffer = loadSound(cymbalUrl)
  let drumroll: AudioBufferSourceNode | null = null
  let picking = false

  async function loadSound(url: string) {
    try {
      const response = await fetch(url)
      if (!response.ok) return null
      return await context.decodeAudioData(await response.arrayBuffer())
    } catch {
      return null
    }
  }

  function createSource(buffer: AudioBuffer) {
    const source = context.createBufferSource()
    source.buffer = buffer
    source.connect(context.destination)
    return source
  }

  async function startDrumroll() {
    picking = true
    const buffer = await drumrollBuffer
    if (!picking || !buffer || drumroll) return

    drumroll = createSource(buffer)
    // 元音源のアタックを鳴らしたあと、減衰が始まる前の打音だけを繰り返す。
    drumroll.loop = true
    drumroll.loopStart = 0.669
    drumroll.loopEnd = 3.194
    drumroll.start()
  }

  function stopDrumroll() {
    picking = false
    drumroll?.stop()
    drumroll = null
  }

  async function playCymbal() {
    if (context.state !== 'running') return
    const buffer = await cymbalBuffer
    if (!buffer || picking || context.state !== 'running') return
    createSource(buffer).start()
  }

  function enableSound() {
    if (context.state !== 'running') void context.resume().catch(() => {})
  }

  onMounted(() => {
    document.addEventListener('click', enableSound, true)
    document.addEventListener('keydown', enableSound, true)
  })

  onBeforeUnmount(() => {
    document.removeEventListener('click', enableSound, true)
    document.removeEventListener('keydown', enableSound, true)
    stopDrumroll()
    void context.close()
  })

  return { startDrumroll, stopDrumroll, playCymbal }
}
