import { computed, ref } from 'vue'

export const PALETTES = [
  {
    id: 'sand',
    index: '01',
    label: '羊绒沙',
    en: 'Cashmere Sand',
    eyebrow: 'ARCHITECTURAL NEUTRALS',
    caption: 'Alabaster light meeting smoked espresso.',
    heroTone: 'light',
    stops: ['#F6F1E9', '#DFD1BF', '#9D8C7A', '#2F2721'],
  },
  {
    id: 'pine',
    index: '02',
    label: '黑曜松',
    en: 'Obsidian Pine',
    eyebrow: 'BOTANICAL MONOLITH',
    caption: 'Nordic fog dissolved into deep forest.',
    heroTone: 'dark',
    stops: ['#E8EFEA', '#8FA89B', '#1E4D45', '#0B1F1C'],
  },
  {
    id: 'clay',
    index: '03',
    label: '威尼斯陶',
    en: 'Venetian Clay',
    eyebrow: 'TERRACOTTA ATELIER',
    caption: 'Sun-baked plaster softened by dusk.',
    heroTone: 'light',
    stops: ['#F8ECE4', '#DFB39E', '#A85848', '#3B1E1B'],
  },
  {
    id: 'fjord',
    index: '04',
    label: '北欧峡湾',
    en: 'Nordic Fjord',
    eyebrow: 'COASTAL MINERAL',
    caption: 'Glacial mist settling over midnight water.',
    heroTone: 'dark',
    stops: ['#EDF3F7', '#A3BED0', '#3A617E', '#0F1F2E'],
  },
  {
    id: 'iris',
    index: '05',
    label: '烟熏鸢尾',
    en: 'Smoked Iris',
    eyebrow: 'COUTURE VELVET',
    caption: 'Chalky violet veiled in evening shadow.',
    heroTone: 'dark',
    stops: ['#F2EEF6', '#C8BCD6', '#6D5B7E', '#22192B'],
  },
  {
    id: 'champagne',
    index: '06',
    label: '香槟钛灰',
    en: 'Champagne Slate',
    eyebrow: 'METALLIC SILK',
    caption: 'Brushed pearl fading into wet titanium.',
    heroTone: 'light',
    stops: ['#F9F5EB', '#E2D4B7', '#8B8780', '#242321'],
  },
  {
    id: 'bordeaux',
    index: '07',
    label: '丝绒波尔多',
    en: 'Velvet Bordeaux',
    eyebrow: 'AUTUMN COUTURE',
    caption: 'Crushed silk steeped in aged burgundy.',
    heroTone: 'dark',
    stops: ['#F6ECEE', '#D5A7B1', '#7E3546', '#2A0E16'],
  },
  {
    id: 'matcha',
    index: '08',
    label: '京都苔',
    en: 'Kyoto Matcha',
    eyebrow: 'ORGANIC STILLNESS',
    caption: 'Morning shoji light across temple moss.',
    heroTone: 'light',
    stops: ['#F5F3E8', '#C9CFAF', '#68734A', '#252A18'],
  },
  {
    id: 'amber',
    index: '09',
    label: '琥珀黄昏',
    en: 'Amber Dusk',
    eyebrow: 'GOLDEN HOUR FILM',
    caption: 'Late afternoon sun over oiled walnut.',
    heroTone: 'dark',
    stops: ['#FAF2E2', '#E4BE82', '#A66332', '#2C170C'],
  },
  {
    id: 'noir',
    index: '10',
    label: '银灰档案',
    en: 'Silver Noir',
    eyebrow: 'MONOCHROME ARCHIVE',
    caption: 'Gallery daylight carving quiet obsidian.',
    heroTone: 'dark',
    stops: ['#F5F5F3', '#C4C5C1', '#5A5C60', '#131416'],
  },
]

const VALID_PALETTES = new Set(PALETTES.map((p) => p.id))

export function getTodayKey(date = new Date()) {
  return `${date.getFullYear()}-${date.getMonth() + 1}-${date.getDate()}`
}

export function getDailyPalette(date = new Date()) {
  const dayNum = Math.floor(
    Date.UTC(date.getFullYear(), date.getMonth(), date.getDate()) / 86_400_000,
  )
  const idx = ((dayNum % PALETTES.length) + PALETTES.length) % PALETTES.length
  return PALETTES[idx]
}

function readInitialTheme() {
  if (typeof localStorage === 'undefined') return 'light'
  return localStorage.getItem('theme') === 'dark' ? 'dark' : 'light'
}

function readInitialPaletteState() {
  const daily = getDailyPalette()
  if (typeof localStorage === 'undefined') {
    return { mode: 'auto', palette: daily.id }
  }
  const mode = localStorage.getItem('palette_mode') || 'auto'
  const saved = localStorage.getItem('palette') || ''
  const savedDay = localStorage.getItem('palette_day') || ''
  const today = getTodayKey()

  // Manual preview persists for today; a new calendar day automatically rotates to the new daily card!
  if (mode === 'manual' && savedDay === today && VALID_PALETTES.has(saved)) {
    return { mode: 'manual', palette: saved }
  }
  return { mode: 'auto', palette: daily.id }
}

const initial = readInitialPaletteState()
const theme = ref(readInitialTheme())
const paletteMode = ref(initial.mode)
const palette = ref(initial.palette)
const dailyPaletteId = ref(getDailyPalette().id)

function syncDom() {
  if (typeof document === 'undefined') return
  document.documentElement.setAttribute('data-theme', theme.value)
  document.documentElement.setAttribute('data-palette', palette.value)
}

syncDom()

// Automatically switch at midnight if user keeps tab open across calendar day boundary
if (typeof window !== 'undefined') {
  window.setInterval(() => {
    const nextDaily = getDailyPalette().id
    if (nextDaily !== dailyPaletteId.value) {
      dailyPaletteId.value = nextDaily
      paletteMode.value = 'auto'
      palette.value = nextDaily
      try {
        localStorage.setItem('palette_mode', 'auto')
        localStorage.removeItem('palette')
        localStorage.removeItem('palette_day')
      } catch {}
      syncDom()
    }
  }, 60_000)
}

export function useTheme() {
  const currentPalette = computed(() => {
    return PALETTES.find((p) => p.id === palette.value) || PALETTES[0]
  })

  const isDailyAuto = computed(() => paletteMode.value === 'auto')

  function setTheme(next) {
    theme.value = next === 'dark' ? 'dark' : 'light'
    try {
      localStorage.setItem('theme', theme.value)
    } catch {}
    syncDom()
  }

  function toggleTheme() {
    setTheme(theme.value === 'dark' ? 'light' : 'dark')
  }

  function setPalette(next) {
    if (!VALID_PALETTES.has(next)) return
    palette.value = next
    const isToday = next === dailyPaletteId.value
    paletteMode.value = isToday ? 'auto' : 'manual'
    try {
      localStorage.setItem('palette_mode', paletteMode.value)
      if (isToday) {
        localStorage.removeItem('palette')
        localStorage.removeItem('palette_day')
      } else {
        localStorage.setItem('palette', next)
        localStorage.setItem('palette_day', getTodayKey())
      }
    } catch {}
    syncDom()
  }

  function resetToDaily() {
    const daily = getDailyPalette()
    dailyPaletteId.value = daily.id
    paletteMode.value = 'auto'
    palette.value = daily.id
    try {
      localStorage.setItem('palette_mode', 'auto')
      localStorage.removeItem('palette')
      localStorage.removeItem('palette_day')
    } catch {}
    syncDom()
  }

  function nextPalette() {
    const idx = PALETTES.findIndex((p) => p.id === palette.value)
    setPalette(PALETTES[(idx + 1) % PALETTES.length].id)
  }

  return {
    theme,
    palette,
    paletteMode,
    isDailyAuto,
    dailyPaletteId,
    palettes: PALETTES,
    currentPalette,
    setTheme,
    toggleTheme,
    setPalette,
    resetToDaily,
    nextPalette,
  }
}
