import { computed, ref } from 'vue'

const STORAGE_KEY = 'bigsmartie_fun_prefs'

function loadSaved() {
  try {
    return JSON.parse(localStorage.getItem(STORAGE_KEY) || '{}')
  } catch {
    return {}
  }
}

const saved = loadSaved()
const initialTheme =
  localStorage.getItem('theme') === 'dark' ? 'dark' : 'light'

const theme = ref(initialTheme)
const skyMode = ref(saved.skyMode || 'auto') // 'auto' | 'dawn' | 'day' | 'dusk' | 'night'
const particlesEnabled = ref(saved.particlesEnabled !== false)
const rippleEnabled = ref(saved.rippleEnabled !== false)
const driftBottleTarget = ref(null)

if (typeof document !== 'undefined') {
  document.documentElement.setAttribute('data-theme', theme.value)
}

function persist() {
  localStorage.setItem(
    STORAGE_KEY,
    JSON.stringify({
      skyMode: skyMode.value,
      particlesEnabled: particlesEnabled.value,
      rippleEnabled: rippleEnabled.value,
    }),
  )
}

export function computeAutoPhase(hour = new Date().getHours()) {
  if (hour >= 5 && hour < 8) return 'dawn'
  if (hour >= 8 && hour < 16) return 'day'
  if (hour >= 16 && hour < 19) return 'dusk'
  return 'night'
}

const clockHour = ref(new Date().getHours())
if (typeof window !== 'undefined') {
  window.setInterval(() => {
    clockHour.value = new Date().getHours()
  }, 60_000)
}

export function useFunPrefs() {
  const activeSkyPhase = computed(() => {
    if (skyMode.value !== 'auto') return skyMode.value
    if (theme.value === 'dark') return 'night'
    return computeAutoPhase(clockHour.value)
  })

  function applyThemeValue(next) {
    theme.value = next
    localStorage.setItem('theme', next)
    document.documentElement.setAttribute('data-theme', next)
  }

  function toggleTheme(event) {
    const next = theme.value === 'dark' ? 'light' : 'dark'
    if (
      typeof document === 'undefined' ||
      !document.startViewTransition ||
      window.matchMedia('(prefers-reduced-motion: reduce)').matches ||
      !event?.clientX
    ) {
      applyThemeValue(next)
      return
    }

    const x = event.clientX
    const y = event.clientY
    const endRadius = Math.hypot(
      Math.max(x, window.innerWidth - x),
      Math.max(y, window.innerHeight - y),
    )

    const transition = document.startViewTransition(() => {
      applyThemeValue(next)
    })

    transition.ready.then(() => {
      document.documentElement.animate(
        {
          clipPath: [
            `circle(0px at ${x}px ${y}px)`,
            `circle(${endRadius}px at ${x}px ${y}px)`,
          ],
        },
        {
          duration: 460,
          easing: 'cubic-bezier(0.22, 1, 0.36, 1)',
          pseudoElement: '::view-transition-new(root)',
        },
      )
    }).catch(() => {})
  }

  function setSkyMode(mode) {
    skyMode.value = mode
    persist()
  }

  function cycleSkyPhase() {
    const order = ['dawn', 'day', 'dusk', 'night']
    const idx = order.indexOf(activeSkyPhase.value)
    skyMode.value = order[(idx + 1) % order.length]
    persist()
  }

  function setParticles(val) {
    particlesEnabled.value = val
    persist()
  }

  function setRipple(val) {
    rippleEnabled.value = val
    persist()
  }

  return {
    theme,
    skyMode,
    activeSkyPhase,
    particlesEnabled,
    rippleEnabled,
    driftBottleTarget,
    toggleTheme,
    setSkyMode,
    cycleSkyPhase,
    setParticles,
    setRipple,
  }
}
