import { readonly, ref } from 'vue'

const y = ref(0)
const direction = ref('up')
const percent = ref(0)
const velocity = ref(0)

let initialized = false
let ticking = false
let lastTime = 0

function updateScroll() {
  const top = window.scrollY || document.documentElement.scrollTop || 0
  const now = performance.now()
  const dt = Math.max(now - lastTime, 1)
  const delta = top - y.value

  velocity.value = delta / dt
  if (Math.abs(delta) > 4) {
    direction.value = delta > 0 ? 'down' : 'up'
  }
  y.value = top
  lastTime = now

  const max = document.documentElement.scrollHeight - window.innerHeight
  percent.value = max > 0 ? Math.min(100, Math.max(0, Math.round((top / max) * 100))) : 0
  ticking = false
}

export function useScroll() {
  if (!initialized && typeof window !== 'undefined') {
    initialized = true
    lastTime = performance.now()
    updateScroll()
    window.addEventListener(
      'scroll',
      () => {
        if (!ticking) {
          ticking = true
          requestAnimationFrame(updateScroll)
        }
      },
      { passive: true },
    )
    window.addEventListener('resize', updateScroll, { passive: true })
  }

  return {
    y: readonly(y),
    direction: readonly(direction),
    percent: readonly(percent),
    velocity: readonly(velocity),
    refresh: updateScroll,
  }
}
