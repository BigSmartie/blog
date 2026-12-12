<template>
  <!-- Slim Top Route Loading Bar -->
  <div
    class="route-progress"
    :class="{ 'is-loading': routeLoading, 'is-done': routeDone }"
    aria-hidden="true"
  ></div>

  <!-- Minimal Back-to-Top Button -->
  <Transition name="fade">
    <button
      v-if="y > 380"
      type="button"
      class="back-top"
      title="回到顶部"
      aria-label="回到顶部"
      @click="scrollToTop"
    >
      <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.6">
        <path d="M12 19V5M6 11l6-6 6 6" stroke-linecap="round" stroke-linejoin="round" />
      </svg>
    </button>
  </Transition>
</template>

<script setup>
import { onMounted, onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useScroll } from '@/composables/useScroll'

const router = useRouter()
const { y } = useScroll()

const routeLoading = ref(false)
const routeDone = ref(false)
let doneTimer = null
let removeBefore = null
let removeAfter = null

function scrollToTop() {
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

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
    }, 400)
  })
})

onUnmounted(() => {
  removeBefore?.()
  removeAfter?.()
  clearTimeout(doneTimer)
})
</script>

<style scoped>
.route-progress {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  height: 2px;
  z-index: 120;
  background: var(--c-accent);
  transform-origin: left;
  transform: scaleX(0);
  pointer-events: none;
}

.route-progress.is-loading {
  transform: scaleX(0.8);
  transition: transform 5s var(--ease);
}

.route-progress.is-done {
  transform: scaleX(1);
  opacity: 0;
  transition: transform 0.16s, opacity 0.28s 0.14s;
}

.back-top {
  position: fixed;
  right: 24px;
  bottom: 84px;
  z-index: 50;
  width: 36px;
  height: 36px;
  border-radius: var(--r-sm);
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  color: var(--c-text-2);
  display: grid;
  place-items: center;
  transition: border-color var(--dur-fast), color var(--dur-fast);
}

.back-top:hover {
  border-color: var(--c-text-2);
  color: var(--c-text);
}

@media (max-width: 640px) {
  .back-top {
    right: 16px;
    bottom: 20px;
  }
}
</style>
