<template>
  <div class="ripple-layer" aria-hidden="true"></div>
</template>

<script setup>
import { onMounted, onUnmounted } from 'vue'
import { useFunPrefs } from '@/composables/useFunPrefs'

const { rippleEnabled } = useFunPrefs()

function spawnClickRipple(e) {
  if (!rippleEnabled.value) return
  if (e.target?.closest?.('button, a, input, textarea, select, .hero__sea')) return

  const ring = document.createElement('span')
  ring.style.cssText = `
    position: fixed;
    left: ${e.clientX}px;
    top: ${e.clientY}px;
    width: 44px;
    height: 44px;
    border-radius: 50%;
    border: 1.5px solid var(--c-primary);
    pointer-events: none;
    z-index: 9990;
  `
  document.body.appendChild(ring)
  ring.animate(
    [
      { transform: 'translate(-50%, -50%) scale(0.2)', opacity: 0.65 },
      { transform: 'translate(-50%, -50%) scale(1.6)', opacity: 0 },
    ],
    { duration: 560, easing: 'cubic-bezier(0.22, 1, 0.36, 1)' },
  ).onfinish = () => ring.remove()
}

onMounted(() => {
  window.addEventListener('pointerdown', spawnClickRipple, { passive: true })
})

onUnmounted(() => {
  window.removeEventListener('pointerdown', spawnClickRipple)
})
</script>

<style scoped>
.ripple-layer {
  display: none;
}
</style>
