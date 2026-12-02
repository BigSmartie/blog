<template>
  <canvas
    v-show="particlesEnabled"
    ref="canvasRef"
    class="season-canvas"
    aria-hidden="true"
  ></canvas>
</template>

<script setup>
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { useFunPrefs } from '@/composables/useFunPrefs'

const { particlesEnabled } = useFunPrefs()
const canvasRef = ref(null)

let rafId = null
let particles = []
let width = 0
let height = 0

function getSeasonType() {
  const m = new Date().getMonth() + 1
  if (m >= 3 && m <= 5) return 'sakura'
  if (m >= 6 && m <= 8) return 'firefly'
  if (m >= 9 && m <= 11) return 'leaf'
  return 'snow'
}

const season = getSeasonType()

function createParticle() {
  const isCoarse = window.matchMedia('(pointer: coarse)').matches
  return {
    x: Math.random() * width,
    y: Math.random() * height,
    size: season === 'snow' ? 2 + Math.random() * 3.5 : 5 + Math.random() * 5,
    vx: (Math.random() - 0.5) * 0.7,
    vy: season === 'firefly' ? -0.25 - Math.random() * 0.35 : 0.6 + Math.random() * (isCoarse ? 0.8 : 1.1),
    rot: Math.random() * Math.PI * 2,
    vrot: (Math.random() - 0.5) * 0.025,
    alpha: 0.35 + Math.random() * 0.45,
    phase: Math.random() * Math.PI * 2,
  }
}

function initCanvas() {
  const canvas = canvasRef.value
  if (!canvas) return
  width = window.innerWidth
  height = window.innerHeight
  canvas.width = width
  canvas.height = height

  const isMobile = width < 768
  const count = isMobile ? 16 : 30
  particles = Array.from({ length: count }, createParticle)
}

function draw() {
  if (!particlesEnabled.value || document.hidden) {
    rafId = null
    return
  }
  const canvas = canvasRef.value
  if (!canvas) return
  const ctx = canvas.getContext('2d')
  ctx.clearRect(0, 0, width, height)

  for (const p of particles) {
    p.phase += 0.02
    p.x += p.vx + Math.sin(p.phase) * 0.35
    p.y += p.vy
    p.rot += p.vrot

    if (p.y > height + 16) {
      p.y = -12
      p.x = Math.random() * width
    } else if (p.y < -16 && season === 'firefly') {
      p.y = height + 12
      p.x = Math.random() * width
    }
    if (p.x > width + 16) p.x = -12
    if (p.x < -16) p.x = width + 12

    ctx.save()
    ctx.translate(p.x, p.y)
    ctx.rotate(p.rot)

    if (season === 'sakura') {
      ctx.fillStyle = `rgba(246, 178, 192, ${p.alpha})`
      ctx.beginPath()
      ctx.ellipse(0, 0, p.size, p.size * 0.6, 0, 0, Math.PI * 2)
      ctx.fill()
    } else if (season === 'leaf') {
      ctx.fillStyle = `rgba(214, 122, 56, ${p.alpha})`
      ctx.beginPath()
      ctx.ellipse(0, 0, p.size, p.size * 0.52, 0, 0, Math.PI * 2)
      ctx.fill()
    } else if (season === 'firefly') {
      const glow = 0.25 + (Math.sin(p.phase * 2) + 1) * 0.32
      ctx.fillStyle = `rgba(250, 224, 130, ${glow})`
      ctx.beginPath()
      ctx.arc(0, 0, 2.5, 0, Math.PI * 2)
      ctx.fill()
    } else {
      // Winter snow (current December!)
      ctx.fillStyle = `rgba(215, 232, 245, ${p.alpha})`
      ctx.beginPath()
      ctx.arc(0, 0, p.size * 0.65, 0, Math.PI * 2)
      ctx.fill()
    }
    ctx.restore()
  }

  rafId = requestAnimationFrame(draw)
}

function startLoop() {
  if (!rafId && particlesEnabled.value && !document.hidden) {
    rafId = requestAnimationFrame(draw)
  }
}

function stopLoop() {
  if (rafId) {
    cancelAnimationFrame(rafId)
    rafId = null
  }
}

function onVisibility() {
  if (document.hidden) stopLoop()
  else startLoop()
}

watch(particlesEnabled, (enabled) => {
  if (enabled) startLoop()
  else stopLoop()
})

onMounted(() => {
  initCanvas()
  startLoop()
  window.addEventListener('resize', initCanvas, { passive: true })
  document.addEventListener('visibilitychange', onVisibility)
})

onUnmounted(() => {
  stopLoop()
  window.removeEventListener('resize', initCanvas)
  document.removeEventListener('visibilitychange', onVisibility)
})
</script>

<style scoped>
.season-canvas {
  position: fixed;
  inset: 0;
  z-index: 45;
  pointer-events: none;
}
</style>
