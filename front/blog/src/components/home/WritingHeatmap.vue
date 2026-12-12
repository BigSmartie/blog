<template>
  <div class="heatmap">
    <div class="heatmap__body">
      <div class="heatmap__weekdays mono-num" aria-hidden="true">
        <span>一</span>
        <span>三</span>
        <span>五</span>
      </div>

      <div class="heatmap__grid" role="img" :aria-label="`近 ${WEEKS} 周发文热力图，共活跃 ${activeDaysInWindow} 天`">
        <div v-for="(week, wi) in grid" :key="wi" class="heatmap__col">
          <span
            v-for="cell in week"
            :key="cell.key"
            class="heatmap__cell"
            :class="[`lv-${cell.level}`, { 'is-future': cell.isFuture }]"
            :title="cell.tooltip"
          ></span>
        </div>
      </div>
    </div>

    <div class="heatmap__legend mono-num">
      <span class="heatmap__summary">近 {{ WEEKS }} 周 · 活跃 {{ activeDaysInWindow }} 天</span>
      <div class="heatmap__scale">
        <span>少</span>
        <span class="heatmap__cell lv-0"></span>
        <span class="heatmap__cell lv-1"></span>
        <span class="heatmap__cell lv-2"></span>
        <span class="heatmap__cell lv-3"></span>
        <span>多</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const WEEKS = 22

const props = defineProps({
  posts: {
    type: Array,
    default: () => [],
  },
})

function toDayKey(date) {
  const y = date.getFullYear()
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

const activityMap = computed(() => {
  const map = new Map()
  for (const post of props.posts) {
    const raw = post.created_at || post.updated_at
    if (!raw) continue
    const dt = new Date(raw)
    if (Number.isNaN(dt.getTime())) continue
    const key = toDayKey(dt)
    const entry = map.get(key) || { count: 0, titles: [] }
    entry.count += 1
    if (post.title) entry.titles.push(post.title)
    map.set(key, entry)
  }
  return map
})

const grid = computed(() => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  // Align end of grid to Sunday of current week (Monday = 0 ... Sunday = 6)
  const dayOfWeek = (today.getDay() + 6) % 7
  const endSunday = new Date(today)
  endSunday.setDate(today.getDate() + (6 - dayOfWeek))

  const startMonday = new Date(endSunday)
  startMonday.setDate(endSunday.getDate() - (WEEKS * 7 - 1))

  const columns = []
  const cursor = new Date(startMonday)

  for (let w = 0; w < WEEKS; w++) {
    const col = []
    for (let d = 0; d < 7; d++) {
      const key = toDayKey(cursor)
      const isFuture = cursor > today
      const rec = !isFuture ? activityMap.value.get(key) : null
      const count = rec?.count || 0
      const level = count === 0 ? 0 : count === 1 ? 1 : count === 2 ? 2 : 3
      const tooltip = isFuture
        ? ''
        : count > 0
          ? `${key} · ${count} 篇（${rec.titles.slice(0, 2).join('、')}）`
          : `${key} · 暂无发文`

      col.push({ key, count, level, isFuture, tooltip })
      cursor.setDate(cursor.getDate() + 1)
    }
    columns.push(col)
  }

  return columns
})

const activeDaysInWindow = computed(() => {
  let n = 0
  for (const col of grid.value) {
    for (const cell of col) {
      if (cell.count > 0) n += 1
    }
  }
  return n
})
</script>

<style scoped>
.heatmap {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.heatmap__body {
  display: flex;
  align-items: stretch;
  gap: 7px;
}

.heatmap__weekdays {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  padding: 1px 0 12px;
  font-size: 9.5px;
  line-height: 1;
  color: var(--c-text-3);
  user-select: none;
}

.heatmap__grid {
  flex: 1;
  display: grid;
  grid-template-columns: repeat(22, minmax(0, 1fr));
  gap: 3px;
}

.heatmap__col {
  display: grid;
  grid-template-rows: repeat(7, 1fr);
  gap: 3px;
}

.heatmap__cell {
  display: block;
  width: 100%;
  aspect-ratio: 1 / 1;
  border-radius: 2px;
  transition: transform 0.14s var(--ease);
}

.heatmap__cell:not(.is-future):hover {
  transform: scale(1.22);
}

.heatmap__cell.lv-0 {
  background: color-mix(in srgb, var(--c-text-3) 14%, transparent);
}

.heatmap__cell.lv-1 {
  background: color-mix(in srgb, var(--c-accent) 42%, var(--c-bg-soft));
}

.heatmap__cell.lv-2 {
  background: color-mix(in srgb, var(--c-accent) 72%, var(--c-bg-soft));
}

.heatmap__cell.lv-3 {
  background: var(--c-accent);
}

.heatmap__cell.is-future {
  background: transparent;
  pointer-events: none;
}

.heatmap__legend {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 10.5px;
  color: var(--c-text-3);
}

.heatmap__scale {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.heatmap__scale .heatmap__cell {
  width: 9px;
  height: 9px;
  flex-shrink: 0;
}
</style>
