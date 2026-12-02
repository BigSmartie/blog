<template>
  <div class="site-shell" :class="{ 'is-tsunami': tsunamiActive }">
    <MarginDecor />
    <SiteHeader @open-search="showSearch = true" />

    <!-- Full-bleed Hero / Banner Outlet mounted synchronously for child Teleports -->
    <div ref="heroSlotEl" class="hero-outlet"></div>

    <!-- Koharu Two-Column Body: Sticky Left Sidebar + Right Main Content -->
    <div class="site-main-wrap">
      <div class="two-col-layout">
        <div class="sider-column">
          <LeftSidebar />
        </div>

        <main class="main-column">
          <router-view v-slot="{ Component, route: childRoute }">
            <Transition v-if="childRoute.name !== 'Editor'" name="page" mode="out-in">
              <component :is="Component" :key="childRoute.path" />
            </Transition>
            <component v-else :is="Component" />
          </router-view>
        </main>
      </div>
    </div>

    <SiteFooter />
    <RightSideTools />
    <SeasonParticles />
    <ClickRipple />
    <DriftBottleModal />

    <!-- Konami Tsunami Easter Egg Wave -->
    <Transition name="tsunami-sweep">
      <div v-if="tsunamiActive" class="tsunami-wave" aria-hidden="true">🌊</div>
    </Transition>

    <CommandPalette v-if="showSearch" :visible="showSearch" @close="showSearch = false" />
  </div>
</template>

<script setup>
import { onMounted, onUnmounted, provide, ref } from 'vue'
import SiteHeader from '@/components/layout/SiteHeader.vue'
import MarginDecor from '@/components/layout/MarginDecor.vue'
import LeftSidebar from '@/components/aside/LeftSidebar.vue'
import SiteFooter from '@/components/layout/SiteFooter.vue'
import RightSideTools from '@/components/layout/RightSideTools.vue'
import SeasonParticles from '@/components/effects/SeasonParticles.vue'
import ClickRipple from '@/components/effects/ClickRipple.vue'
import DriftBottleModal from '@/components/hero/DriftBottleModal.vue'
import CommandPalette from '@/components/CommandPalette.vue'
import { usePosts } from '@/composables/usePosts'

const { navTree, loadNavTree } = usePosts()
const heroSlotEl = ref(null)
const showSearch = ref(false)
const tsunamiActive = ref(false)

provide('heroSlotEl', heroSlotEl)
provide('navTree', navTree)

// Konami Code + Tab visibility title easter egg
const konamiSeq = [
  'ArrowUp',
  'ArrowUp',
  'ArrowDown',
  'ArrowDown',
  'ArrowLeft',
  'ArrowRight',
  'ArrowLeft',
  'ArrowRight',
  'b',
  'a',
]
let konamiPos = 0
let savedTitle = ''
let titleTimer = null

function triggerTsunami() {
  if (tsunamiActive.value) return
  tsunamiActive.value = true
  setTimeout(() => {
    tsunamiActive.value = false
  }, 1600)
}

function onKeydown(event) {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    showSearch.value = !showSearch.value
    return
  }

  const key = event.key.length === 1 ? event.key.toLowerCase() : event.key
  if (key === konamiSeq[konamiPos]) {
    konamiPos++
    if (konamiPos === konamiSeq.length) {
      konamiPos = 0
      triggerTsunami()
    }
  } else {
    konamiPos = 0
  }
}

function onVisibilityChange() {
  clearTimeout(titleTimer)
  if (document.hidden) {
    savedTitle = document.title
    document.title = '🌊 潮水退了，快回来～'
  } else if (savedTitle) {
    document.title = '🐚 欢迎回到岸边！'
    titleTimer = setTimeout(() => {
      document.title = savedTitle
    }, 1800)
  }
}

onMounted(() => {
  loadNavTree()
  window.addEventListener('keydown', onKeydown)
  window.addEventListener('trigger-tsunami', triggerTsunami)
  document.addEventListener('visibilitychange', onVisibilityChange)
  console.log('%c≈≈≈ BigSmartie Blog ≈≈≈', 'font-size:18px;color:#2F8F9D;font-weight:bold')
  console.log('%c潮起潮落，代码与生活 → https://github.com/BigSmartie', 'color:#C86428')
})

onUnmounted(() => {
  window.removeEventListener('keydown', onKeydown)
  window.removeEventListener('trigger-tsunami', triggerTsunami)
  document.removeEventListener('visibilitychange', onVisibilityChange)
  clearTimeout(titleTimer)
})
</script>

<style scoped>
.hero-outlet {
  width: 100%;
}

.site-shell.is-tsunami .main-column,
.site-shell.is-tsunami .sider-column {
  animation: tsunami-shake 0.7s ease-in-out 0.3s;
}

@keyframes tsunami-shake {
  25% { transform: rotate(-1.2deg) translateY(4px); }
  50% { transform: rotate(1.2deg) translateY(-4px); }
  75% { transform: rotate(-0.6deg); }
}

.tsunami-wave {
  position: fixed;
  inset: 0;
  z-index: 500;
  pointer-events: none;
  background: linear-gradient(90deg, transparent, rgba(47, 143, 157, 0.78), rgba(255, 253, 248, 0.9), transparent);
  display: grid;
  place-items: center;
  font-size: 96px;
}

.tsunami-sweep-enter-active {
  animation: sweep-across 1.5s var(--ease-in-out) forwards;
}

@keyframes sweep-across {
  from { transform: translateX(-110%); }
  to   { transform: translateX(110%); }
}
</style>
