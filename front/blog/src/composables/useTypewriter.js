import { onMounted, onUnmounted, ref } from 'vue'

export function useTypewriter(
  lines = [],
  { typeSpeed = 105, eraseSpeed = 45, holdMs = 2400, startDelay = 700 } = {},
) {
  const text = ref(lines[0] || '')
  let lineIdx = 0
  let charIdx = 0
  let deleting = false
  let timer = null

  function tick() {
    if (!lines.length) return
    const current = lines[lineIdx] || ''
    text.value = current.slice(0, charIdx)

    if (!deleting && charIdx >= current.length) {
      deleting = true
      timer = window.setTimeout(tick, holdMs)
      return
    }

    if (deleting && charIdx <= 0) {
      deleting = false
      lineIdx = (lineIdx + 1) % lines.length
    }

    charIdx += deleting ? -1 : 1
    const delay = deleting ? eraseSpeed : typeSpeed + Math.random() * 50
    timer = window.setTimeout(tick, delay)
  }

  onMounted(() => {
    text.value = ''
    timer = window.setTimeout(tick, startDelay)
  })

  onUnmounted(() => {
    if (timer) window.clearTimeout(timer)
  })

  return text
}
