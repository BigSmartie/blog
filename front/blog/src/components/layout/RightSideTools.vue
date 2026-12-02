<template>
  <!-- Top Route Transition Progress Bar -->
  <div
    class="route-progress"
    :class="{ 'is-loading': routeLoading, 'is-done': routeDone }"
    aria-hidden="true"
  ></div>

  <!-- Right-edge Slim Vertical Scroll Progress Rail (blog.cosine.ren detail) -->
  <div class="edge-progress" aria-hidden="true">
    <div class="edge-progress__bar" :style="{ transform: `scaleY(${percent / 100})` }"></div>
  </div>

  <!-- Bottom-right Floating Tools: Fun Settings + Water Orb to Top -->
  <div class="floating-dock">
    <!-- Settings Popover -->
    <Transition name="pop-corner">
      <div v-if="settingsOpen" class="fun-popover k-card">
        <div class="fun-popover__hd">
          <strong>🌊 潮汐偏好设置</strong>
          <button type="button" @click="settingsOpen = false">×</button>
        </div>

        <label class="fun-row">
          <span>季节飘落粒子</span>
          <input
            type="checkbox"
            :checked="particlesEnabled"
            @change="setParticles($event.target.checked)"
          />
        </label>

        <label class="fun-row">
          <span>点击水波涟漪</span>
          <input
            type="checkbox"
            :checked="rippleEnabled"
            @change="setRipple($event.target.checked)"
          />
        </label>

        <div class="fun-group">
          <span>首页天空时段</span>
          <div class="phase-pills">
            <button
              v-for="opt in phaseOptions"
              :key="opt.value"
              type="button"
              :class="{ 'is-active': skyMode === opt.value }"
              @click="setSkyMode(opt.value)"
            >
              {{ opt.label }}
            </button>
          </div>
        </div>
      </div>
    </Transition>

    <button
      v-magnetic
      type="button"
      class="dock-gear"
      :class="{ 'is-open': settingsOpen }"
      title="潮汐趣味设置"
      @click="settingsOpen = !settingsOpen"
    >
      ⚙
    </button>

    <!-- Water Orb Back-to-Top Button -->
    <button
      v-magnetic
      type="button"
      class="water-orb"
      :class="{ 'is-visible': y > 260 }"
      :style="{ '--level': percent, '--slosh': sloshDeg }"
      title="回到顶部"
      @click="scrollToTop"
    >
      <div class="water-orb__fill">
        <svg class="water-orb__wave" viewBox="0 0 120 12" preserveAspectRatio="none">
          <path d="M0 6q15-6 30 0t30 0 30 0 30 0v10H0z" />
        </svg>
      </div>
      <span class="water-orb__num">{{ percent }}%</span>
      <span class="water-orb__arrow">↑</span>
    </button>
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useScroll } from '@/composables/useScroll'
import { useFunPrefs } from '@/composables/useFunPrefs'

const router = useRouter()
const { y, percent, velocity } = useScroll()
const { skyMode, particlesEnabled, rippleEnabled, setSkyMode, setParticles, setRipple } =
  useFunPrefs()

const settingsOpen = ref(false)
const routeLoading = ref(false)
const routeDone = ref(false)
let doneTimer = null

const sloshDeg = computed(() => {
  const raw = Math.max(-14, Math.min(14, velocity.value * 8))
  return raw.toFixed(1)
})

const phaseOptions = [
  { value: 'auto', label: '自动' },
  { value: 'dawn', label: '黎明' },
  { value: 'day', label: '晴海' },
  { value: 'dusk', label: '黄昏' },
  { value: 'night', label: '星夜' },
]

function scrollToTop() {
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

let removeBefore = null
let removeAfter = null

onMounted(() => {
  removeBefore = router.beforeEach(() => {
    clearTimeout(doneTimer)
    routeDone.value = false
    routeLoading.value = true
  })
  removeAfter = router.afterEach(() => {
    routeLoading.value = false
    routeDone.value = true
    doneTimer = setTimeout(() => {
      routeDone.value = false
    }, 500)
  })
})

onUnmounted(() => {
  removeBefore?.()
  removeAfter?.()
  clearTimeout(doneTimer)
})

watch(y, () => {
  if (settingsOpen.value && Math.abs(velocity.value) > 1.8) {
    settingsOpen.value = false
  }
})
</script>

<style scoped>
/* Route Progress */
.route-progress {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  height: 3px;
  z-index: 120;
  background: linear-gradient(90deg, var(--c-sea), var(--c-primary));
  transform-origin: left;
  transform: scaleX(0);
  pointer-events: none;
}

.route-progress.is-loading {
  transform: scaleX(0.82);
  transition: transform 6s var(--ease-out);
}

.route-progress.is-done {
  transform: scaleX(1);
  opacity: 0;
  transition: transform 0.18s, opacity 0.32s 0.16s;
}

/* Right Edge Vertical Progress */
.edge-progress {
  position: fixed;
  top: 0;
  right: 0;
  bottom: 0;
  width: 3px;
  z-index: 55;
  pointer-events: none;
}

.edge-progress__bar {
  width: 100%;
  height: 100%;
  background: linear-gradient(180deg, var(--c-sea), var(--c-primary));
  transform-origin: top;
}

/* Floating Dock */
.floating-dock {
  position: fixed;
  right: 20px;
  bottom: 24px;
  z-index: 70;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
}

.dock-gear {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: var(--c-card);
  border: 1px solid var(--c-border);
  box-shadow: var(--shadow-card);
  color: var(--c-text-2);
  font-size: 17px;
  display: grid;
  place-items: center;
  transition: transform var(--dur) var(--ease-spring), border-color var(--dur-fast), color var(--dur-fast);
}

.dock-gear:hover,
.dock-gear.is-open {
  border-color: var(--c-primary);
  color: var(--c-primary);
  transform: rotate(120deg);
}

/* Water Orb */
.water-orb {
  position: relative;
  width: 46px;
  height: 46px;
  border-radius: 50%;
  overflow: hidden;
  background: var(--c-card);
  border: 2px solid var(--c-sea);
  box-shadow: var(--shadow-float);
  display: grid;
  place-items: center;
  transform: scale(0);
  opacity: 0;
  pointer-events: none;
  transition: transform 0.35s var(--ease-spring), opacity 0.25s;
}

.water-orb.is-visible {
  transform: scale(1);
  opacity: 1;
  pointer-events: auto;
}

.water-orb__fill {
  position: absolute;
  inset: 0;
  background: var(--c-sea);
  transform: translateY(calc((100 - var(--level, 0)) * 1%));
  transition: transform 0.25s var(--ease-out);
}

.water-orb__wave {
  position: absolute;
  bottom: calc(100% - 1px);
  left: 0;
  width: 200%;
  height: 8px;
  fill: var(--c-sea);
  animation: orb-wave 2.2s linear infinite;
  rotate: calc(var(--slosh, 0) * 1deg);
}

.water-orb__num,
.water-orb__arrow {
  position: relative;
  z-index: 1;
  grid-area: 1 / 1;
  font-family: var(--font-mono);
  font-size: 11px;
  font-weight: 800;
  color: var(--c-text);
  transition: opacity var(--dur-fast), transform var(--dur-fast);
}

.water-orb__arrow {
  opacity: 0;
  font-size: 16px;
  transform: translateY(6px);
}

.water-orb:hover .water-orb__num {
  opacity: 0;
  transform: scale(1.3);
}

.water-orb:hover .water-orb__arrow {
  opacity: 1;
  transform: translateY(0);
}

/* Settings Popover */
.fun-popover {
  position: absolute;
  right: 54px;
  bottom: 0;
  width: 244px;
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  box-shadow: var(--shadow-float);
  transform-origin: bottom right;
}

.fun-popover__hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 13px;
  padding-bottom: 8px;
  border-bottom: 1px dashed var(--c-border);
}

.fun-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 13px;
  color: var(--c-text-2);
  cursor: pointer;
}

.fun-row input {
  accent-color: var(--c-primary);
  width: 16px;
  height: 16px;
}

.fun-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12.5px;
  color: var(--c-text-2);
}

.phase-pills {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 4px;
}

.phase-pills button {
  height: 26px;
  border-radius: 6px;
  font-size: 11px;
  font-weight: 600;
  background: var(--c-bg-soft);
  color: var(--c-text-2);
}

.phase-pills button.is-active {
  background: var(--c-primary);
  color: #fff;
}

.pop-corner-enter-active,
.pop-corner-leave-active {
  transition: opacity 0.2s, transform 0.24s var(--ease-spring);
}
.pop-corner-enter-from,
.pop-corner-leave-to {
  opacity: 0;
  transform: scale(0.85);
}

@media (max-width: 640px) {
  .floating-dock {
    right: 12px;
    bottom: 16px;
  }
}
</style>
