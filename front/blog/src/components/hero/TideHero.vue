<template>
  <section
    ref="heroRef"
    class="tide-hero"
    :class="{ 'is-paused': isOffscreen }"
    :data-phase="phase"
    @pointermove="handlePointerMove"
  >
    <!-- Subtle Print Grain Overlay for Illustrated Warmth -->
    <div class="hero-grain" aria-hidden="true"></div>

    <!-- Atmospheric Radial Sun/Moon Glow -->
    <div
      class="hero-atmo-glow"
      :style="{ '--gx': orbPos.x, '--gy': orbPos.y }"
      aria-hidden="true"
    ></div>

    <!-- Night Stars + Shooting Star -->
    <div class="hero-stars" style="--depth: 4" aria-hidden="true">
      <span
        v-for="(s, idx) in stars"
        :key="idx"
        class="star-dot"
        :style="{
          left: s.left,
          top: s.top,
          width: s.size,
          height: s.size,
          '--dur': s.dur,
          '--delay': s.delay,
        }"
      ></span>
      <span class="shooting-star"></span>
    </div>

    <!-- Sun / Moon Celestial Orb (Click to cycle sky phase) -->
    <button
      type="button"
      class="hero-orb"
      style="--depth: 10"
      :style="{ left: orbPos.x, top: orbPos.y }"
      :title="`当前天空：${phaseLabel}（点击切换时段预览）`"
      @click="cycleSkyPhase"
    >
      <Transition name="orb-swap" mode="out-in">
        <span v-if="phase === 'night'" key="moon" class="celestial-moon"></span>
        <span v-else key="sun" class="celestial-sun"></span>
      </Transition>
    </button>

    <!-- Soft Layered Clouds & Seagull Flock -->
    <div class="hero-clouds" style="--depth: 12" aria-hidden="true">
      <svg class="cloud-bank cloud-bank--far" viewBox="0 0 1440 240" preserveAspectRatio="none">
        <path
          d="M0 190 Q110 130 220 165 T470 150 T740 175 T1030 140 T1290 168 T1440 155 V240 H0 Z"
          fill="currentColor"
        />
      </svg>
      <span class="cloud cloud--1"></span>
      <span class="cloud cloud--2"></span>
      <span class="cloud cloud--3"></span>

      <!-- Seagull Flock (Day / Dawn / Dusk) -->
      <div v-if="phase !== 'night'" class="gull-flock">
        <svg class="gull gull--1" viewBox="0 0 44 14">
          <path d="M2 11 Q12 1 22 10 Q32 1 42 11" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
        </svg>
        <svg class="gull gull--2" viewBox="0 0 44 14">
          <path d="M2 11 Q12 1 22 10 Q32 1 42 11" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
        </svg>
        <svg class="gull gull--3" viewBox="0 0 44 14">
          <path d="M2 11 Q12 1 22 10 Q32 1 42 11" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
        </svg>
      </div>
    </div>

    <!-- Far Misty Islands Silhouette (Firewatch-style Depth Layer 1) -->
    <div class="hero-islands hero-islands--far" style="--depth: 9" aria-hidden="true">
      <svg viewBox="0 0 1440 200" preserveAspectRatio="none">
        <path
          d="M0 200 L0 145 Q90 95 210 120 Q320 142 430 168 L520 185 Q650 140 790 158 Q910 172 1040 126 Q1160 84 1280 112 Q1370 134 1440 105 L1440 200 Z"
          fill="currentColor"
        />
      </svg>
    </div>

    <!-- Near Coastal Headlands + Iconic Lighthouse (Left) & Distant Pine Isle (Right) -->
    <div class="hero-islands hero-islands--near" style="--depth: 16" aria-hidden="true">
      <!-- Left Headland with Lighthouse & Sweeping Beam -->
      <div class="headland-left">
        <div v-if="phase === 'night' || phase === 'dusk'" class="lighthouse-beam"></div>
        <svg class="headland-svg" viewBox="0 0 380 190" preserveAspectRatio="xMinYMax meet">
          <!-- Rocky Cliff -->
          <path
            d="M0 190 L0 95 Q45 86 92 98 Q145 112 188 124 Q245 140 310 166 Q345 180 380 190 Z"
            fill="var(--cliff-near)"
          />
          <path
            d="M0 190 L0 122 Q68 112 135 128 Q210 148 295 190 Z"
            fill="var(--cliff-shadow)"
          />
          <!-- Pine Trees Silhouette -->
          <g fill="var(--cliff-shadow)">
            <polygon points="36,96 46,66 56,96" />
            <polygon points="52,98 60,74 68,98" />
            <polygon points="154,118 162,94 170,118" />
            <polygon points="168,122 175,102 182,122" />
          </g>
          <!-- Keeper's Cottage -->
          <rect x="76" y="84" width="26" height="16" rx="1" fill="var(--cottage-wall)" />
          <polygon points="73,85 89,74 105,85" fill="var(--lighthouse-accent)" />
          <rect x="82" y="89" width="5" height="6" rx="0.5" fill="var(--window-glow)" />
          <rect x="92" y="89" width="5" height="6" rx="0.5" fill="var(--window-glow)" />
          <!-- Lighthouse Tower -->
          <polygon points="114,104 134,104 130,44 118,44" fill="var(--lighthouse-body)" />
          <polygon points="116,86 132,86 131,74 117,74" fill="var(--lighthouse-accent)" />
          <polygon points="118,62 130,62 129,52 119,52" fill="var(--lighthouse-accent)" />
          <!-- Lantern Room -->
          <rect x="115" y="42" width="18" height="3" rx="1" fill="var(--cliff-shadow)" />
          <rect x="118" y="31" width="12" height="11" rx="1" fill="var(--lantern-glow)" />
          <polygon points="116,32 124,22 132,32" fill="var(--lighthouse-accent)" />
          <line x1="124" y1="22" x2="124" y2="16" stroke="var(--cliff-shadow)" stroke-width="1.5" />
        </svg>
      </div>

      <!-- Right Headland & Minimalist Sailboat -->
      <div class="headland-right">
        <svg class="sailboat-svg" viewBox="0 0 64 56" width="50" height="44">
          <path d="M32 6 L32 39 L14 39 Z" fill="var(--sail-main)" />
          <path d="M35 12 L52 39 L35 39 Z" fill="var(--sail-sub)" />
          <path d="M8 41 L56 41 L48 49 L16 49 Z" fill="var(--cliff-near)" />
        </svg>

        <svg class="headland-svg headland-svg--right" viewBox="0 0 340 160" preserveAspectRatio="xMaxYMax meet">
          <path
            d="M340 160 L340 76 Q282 70 232 94 Q172 120 96 144 Q48 156 0 160 Z"
            fill="var(--cliff-near)"
          />
          <path
            d="M340 160 L340 106 Q275 102 210 126 Q150 148 80 160 Z"
            fill="var(--cliff-shadow)"
          />
          <g fill="var(--cliff-shadow)">
            <polygon points="274,80 284,48 294,80" />
            <polygon points="292,78 300,54 308,78" />
            <polygon points="256,88 263,68 270,88" />
          </g>
        </svg>
      </div>
    </div>

    <!-- Water Surface Shimmer Column below Sun/Moon -->
    <div class="hero-shimmer" :style="{ left: orbPos.x }" aria-hidden="true">
      <span v-for="n in 6" :key="n" :style="{ '--s': n }"></span>
    </div>

    <!-- Centered Koharu-style Brand & Typewriter -->
    <div class="hero-center" style="--depth: -6">
      <div class="hero-tide-pill">
        <span>{{ tideStatusText }}</span>
      </div>
      <p class="hero-kicker">= TIDE &amp; CODE JOURNAL =</p>

      <h1 class="hero-title" aria-label="BigSmartie">
        <span
          v-for="(ch, i) in 'BigSmartie'"
          :key="i"
          class="hero-ch"
          :style="{ '--i': i }"
        >{{ ch }}</span>
      </h1>

      <p class="hero-typed">
        <span>{{ typedLine }}</span>
      </p>

      <div class="hero-actions">
        <button v-magnetic type="button" class="hero-btn hero-btn--primary" @click="scrollToMain">
          开始阅读 ⌄
        </button>
        <button v-magnetic type="button" class="hero-btn hero-btn--ghost" @click="openDriftBottle">
          🍾 捡起漂流瓶
        </button>
      </div>
    </div>

    <!-- Sea Layer: Interactive Splash + Floating Bottle + 4-Layer Waves -->
    <div ref="seaRef" class="hero-sea" @click="handleSeaSplash">
      <button
        type="button"
        class="floating-bottle"
        title="海面漂着一只漂流瓶，点我打开！"
        @click.stop="openDriftBottle"
      >
        <svg viewBox="0 0 36 48" width="28" height="38" aria-hidden="true">
          <rect x="14" y="3" width="8" height="5" rx="1.5" fill="#b07543" />
          <path d="M13 8 h10 l2 7 c4 4 5 9 5 17 a8 8 0 0 1 -8 10 h-8 a8 8 0 0 1 -8 -10 c0 -8 1 -13 5 -17 z" fill="rgba(235, 250, 255, 0.78)" stroke="#fff" stroke-width="1.5" />
          <rect x="14" y="20" width="8" height="13" rx="1.5" fill="#f7deb0" transform="rotate(-8 18 26)" />
        </svg>
      </button>

      <Waves height="clamp(66px, 11vh, 112px)" />
    </div>

    <!-- Scroll Down Chevron -->
    <button
      type="button"
      class="hero-scroll-hint"
      aria-label="向下滚动到正文"
      @click="scrollToMain"
    >
      ⌄
    </button>
  </section>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import Waves from '@/components/hero/Waves.vue'
import { useFunPrefs } from '@/composables/useFunPrefs'
import { useTypewriter } from '@/composables/useTypewriter'
import { usePosts } from '@/composables/usePosts'

const { activeSkyPhase, driftBottleTarget, cycleSkyPhase } = useFunPrefs()
const { pickRandomPost } = usePosts()

const heroRef = ref(null)
const seaRef = ref(null)
const isOffscreen = ref(false)

const phase = computed(() => activeSkyPhase.value)

const phaseLabelMap = {
  dawn: '黎明微光',
  day: '晴海白昼',
  dusk: '落日熔金',
  night: '星夜潮汐',
}
const phaseLabel = computed(() => phaseLabelMap[phase.value] || '晴海白昼')

const tideStatusText = computed(() => {
  const h = new Date().getHours()
  if (phase.value === 'dawn') return '🌅 晨潮初起 · 适合开启新篇章'
  if (phase.value === 'dusk') return '🌇 落日满潮 · 宜整理今日灵感'
  if (phase.value === 'night') return '🌙 夜潮静谧 · 适合读一篇长文'
  return h % 2 === 0 ? '🌊 正在涨潮 · 宜写代码' : '🐚 退潮拾贝 · 适合慢读'
})

const typedLine = useTypewriter([
  '记录灵感、文章和一点长期主义',
  '潮起潮落，代码与生活',
  'Go · Vue · 系统设计与随笔手账',
])

const orbPos = computed(() => {
  const h = new Date().getHours()
  let p = 0.5
  if (phase.value === 'dawn') p = 0.22
  else if (phase.value === 'day') p = Math.min(0.76, Math.max(0.28, (h - 6) / 12))
  else if (phase.value === 'dusk') p = 0.78
  else p = 0.74

  const x = 14 + p * 72
  const y = 50 - Math.sin(p * Math.PI) * 32
  return { x: `${x.toFixed(1)}%`, y: `${y.toFixed(1)}%` }
})

const stars = Array.from({ length: 52 }, () => ({
  left: `${(Math.random() * 98).toFixed(1)}%`,
  top: `${(Math.random() * 64).toFixed(1)}%`,
  size: `${(1.2 + Math.random() * 2).toFixed(1)}px`,
  dur: `${(2.2 + Math.random() * 2.8).toFixed(1)}s`,
  delay: `-${(Math.random() * 4).toFixed(1)}s`,
}))

let tx = 0
let ty = 0
let cx = 0
let cy = 0
let rafId = null

function handlePointerMove(e) {
  if (!heroRef.value || window.matchMedia('(pointer: coarse)').matches) return
  const r = heroRef.value.getBoundingClientRect()
  tx = ((e.clientX - r.left) / r.width) * 2 - 1
  ty = ((e.clientY - r.top) / r.height) * 2 - 1
  if (!rafId && !isOffscreen.value) {
    rafId = requestAnimationFrame(stepParallax)
  }
}

function stepParallax() {
  cx += (tx - cx) * 0.08
  cy += (ty - cy) * 0.08
  if (heroRef.value) {
    heroRef.value.style.setProperty('--mx', cx.toFixed(3))
    heroRef.value.style.setProperty('--my', cy.toFixed(3))
  }
  if (Math.abs(tx - cx) > 0.002 || Math.abs(ty - cy) > 0.002) {
    rafId = requestAnimationFrame(stepParallax)
  } else {
    rafId = null
  }
}

function scrollToMain() {
  const target = document.querySelector('.site-main-wrap')
  target?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function openDriftBottle() {
  const picked = pickRandomPost()
  if (picked) {
    driftBottleTarget.value = picked
  }
}

function handleSeaSplash(e) {
  if (!seaRef.value) return
  const rect = seaRef.value.getBoundingClientRect()
  const x = e.clientX - rect.left
  const y = e.clientY - rect.top

  for (let k = 0; k < 2; k++) {
    const ring = document.createElement('span')
    ring.className = 'sea-ripple'
    ring.style.left = `${x}px`
    ring.style.top = `${y}px`
    seaRef.value.appendChild(ring)
    ring.animate(
      [
        { transform: 'translate(-50%, -50%) scale(0.1)', opacity: 0.85 },
        { transform: 'translate(-50%, -50%) scale(1)', opacity: 0 },
      ],
      { duration: 950, delay: k * 150, easing: 'ease-out', fill: 'backwards' },
    ).onfinish = () => ring.remove()
  }
}

let heroObserver = null

onMounted(() => {
  if (typeof IntersectionObserver !== 'undefined' && heroRef.value) {
    heroObserver = new IntersectionObserver(
      ([entry]) => {
        isOffscreen.value = !entry.isIntersecting
      },
      { threshold: 0 },
    )
    heroObserver.observe(heroRef.value)
  }
})

onUnmounted(() => {
  heroObserver?.disconnect()
  if (rafId) cancelAnimationFrame(rafId)
})
</script>

<style scoped>
.tide-hero {
  position: relative;
  width: 100%;
  height: clamp(430px, 62svh, 560px);
  overflow: hidden;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  background: linear-gradient(180deg, var(--sky-top) 0%, var(--sky-bottom) 100%);
  color: #2c2217;
  transition: --sky-top 1.4s ease, --sky-bottom 1.4s ease, --sea 1.4s ease, color 1.2s ease;

  /* Default Day Landscape Tokens */
  --island-far: rgba(74, 146, 166, 0.34);
  --cliff-near: #3c6e78;
  --cliff-shadow: #295059;
  --lighthouse-body: #fffdf8;
  --lighthouse-accent: #c86428;
  --cottage-wall: #f6eedc;
  --lantern-glow: #fff2b2;
  --window-glow: #ffe49e;
  --sail-main: #fffdf8;
  --sail-sub: #efe2c8;
  --cloud-bank-color: rgba(255, 255, 255, 0.42);
  --atmo-glow: rgba(255, 240, 195, 0.52);
}

.tide-hero[data-phase='dawn'] {
  --sky-top: #e89f82;
  --sky-bottom: #fde6c8;
  --sea: #d48c70;
  --island-far: rgba(168, 102, 86, 0.32);
  --cliff-near: #6e4e49;
  --cliff-shadow: #4d3533;
  --lighthouse-body: #fff7ec;
  --lighthouse-accent: #c85c2d;
  --cottage-wall: #f8e7d6;
  --lantern-glow: #ffdf8c;
  --window-glow: #ffcf6e;
  --sail-main: #fff5e6;
  --sail-sub: #f4d6b8;
  --cloud-bank-color: rgba(255, 232, 212, 0.48);
  --atmo-glow: rgba(255, 210, 165, 0.62);
}

.tide-hero[data-phase='day'] {
  --sky-top: #6cb8d4;
  --sky-bottom: #e2f2f4;
  --sea: #2f8f9d;
}

.tide-hero[data-phase='dusk'] {
  --sky-top: #d96f45;
  --sky-bottom: #f6c77a;
  --sea: #b85828;
  --island-far: rgba(130, 58, 42, 0.36);
  --cliff-near: #4a3130;
  --cliff-shadow: #2f1e21;
  --lighthouse-body: #f8e4cf;
  --lighthouse-accent: #b84422;
  --cottage-wall: #ecd1b8;
  --lantern-glow: #ffda6b;
  --window-glow: #ffca52;
  --sail-main: #fce8cf;
  --sail-sub: #e8b88c;
  --cloud-bank-color: rgba(255, 206, 164, 0.42);
  --atmo-glow: rgba(255, 196, 110, 0.6);
}

.tide-hero[data-phase='night'] {
  --sky-top: #0f1930;
  --sky-bottom: #263b62;
  --sea: #17304d;
  color: #f4f7fb;
  --island-far: rgba(22, 38, 66, 0.62);
  --cliff-near: #162338;
  --cliff-shadow: #0d1626;
  --lighthouse-body: #c9d5e6;
  --lighthouse-accent: #9c4a2a;
  --cottage-wall: #24344d;
  --lantern-glow: #ffe484;
  --window-glow: #ffd46b;
  --sail-main: #a8b9d0;
  --sail-sub: #7a8fa8;
  --cloud-bank-color: rgba(110, 140, 185, 0.14);
  --atmo-glow: rgba(190, 215, 255, 0.22);
}

/* Mouse Parallax Independent Translate */
[style*='--depth'] {
  translate: calc(var(--mx, 0) * var(--depth) * 1px) calc(var(--my, 0) * var(--depth) * 0.45px);
}

/* Subtle Illustrated Paper Grain */
.hero-grain {
  position: absolute;
  inset: 0;
  z-index: 1;
  pointer-events: none;
  opacity: 0.04;
  background-image: radial-gradient(rgba(0, 0, 0, 0.6) 0.6px, transparent 0.6px);
  background-size: 4px 4px;
}

/* Soft Atmospheric Halo Behind Sun/Moon */
.hero-atmo-glow {
  position: absolute;
  inset: 0;
  z-index: 1;
  pointer-events: none;
  background: radial-gradient(circle 340px at var(--gx, 50%) var(--gy, 30%), var(--atmo-glow), transparent 72%);
  transition: background 1.2s ease;
}

/* Stars & Shooting Star */
.hero-stars {
  position: absolute;
  inset: 0;
  z-index: 1;
  pointer-events: none;
  opacity: 0;
  transition: opacity 1.2s ease;
}

.tide-hero[data-phase='night'] .hero-stars {
  opacity: 1;
}

.star-dot {
  position: absolute;
  border-radius: 50%;
  background: #fff;
  animation: twinkle var(--dur) ease-in-out var(--delay) infinite;
}

.shooting-star {
  position: absolute;
  top: 16%;
  right: 18%;
  width: 110px;
  height: 1.5px;
  rotate: -28deg;
  background: linear-gradient(90deg, #fff, transparent);
  opacity: 0;
  animation: meteor-fall 8s ease-in 2s infinite;
}

@keyframes meteor-fall {
  0%, 84% { opacity: 0; transform: translateX(0); }
  88%     { opacity: 0.95; }
  96%, 100% { opacity: 0; transform: translateX(-320px); }
}

/* Sun & Moon */
.hero-orb {
  position: absolute;
  z-index: 2;
  transform: translate(-50%, -50%);
  transition: left 1.2s var(--ease-in-out), top 1.2s var(--ease-in-out);
}

.celestial-sun {
  display: block;
  width: 72px;
  height: 72px;
  border-radius: 50%;
  background: radial-gradient(circle, #fff9e4 0%, #ffd571 62%, #f5a03c 100%);
  box-shadow: 0 0 56px 18px rgba(255, 206, 112, 0.48);
  animation: sun-glow 4s ease-in-out infinite alternate;
}

.celestial-moon {
  display: block;
  width: 58px;
  height: 58px;
  border-radius: 50%;
  box-shadow: inset -15px -5px 0 0 #fff3cf;
  rotate: -22deg;
  filter: drop-shadow(0 0 18px rgba(255, 243, 207, 0.55));
}

.orb-swap-enter-active,
.orb-swap-leave-active {
  transition: opacity 0.35s, transform 0.35s var(--ease-out);
}
.orb-swap-enter-from,
.orb-swap-leave-to {
  opacity: 0;
  transform: translateY(20px) scale(0.8);
}

/* Clouds & Seagull Flock */
.hero-clouds {
  position: absolute;
  inset: 0;
  z-index: 2;
  pointer-events: none;
}

.cloud-bank {
  position: absolute;
  left: -4%;
  right: -4%;
  bottom: 54px;
  width: 108%;
  height: 150px;
  color: var(--cloud-bank-color);
  transition: color 1.2s ease;
}

.cloud {
  position: absolute;
  border-radius: 40px;
  background: rgba(255, 255, 255, 0.72);
  transition: background-color 1.2s, opacity 1.2s;
}
.cloud::before,
.cloud::after {
  content: '';
  position: absolute;
  border-radius: 50%;
  background: inherit;
}

.cloud--1 {
  width: 140px;
  height: 36px;
  top: 20%;
  animation: cloud-drift 86s linear -18s infinite;
}
.cloud--1::before { width: 56px; height: 56px; top: -26px; left: 22px; }
.cloud--1::after  { width: 42px; height: 42px; top: -18px; left: 70px; }

.cloud--2 {
  width: 104px;
  height: 28px;
  top: 32%;
  opacity: 0.56;
  animation: cloud-drift 126s linear -62s infinite;
}
.cloud--2::before { width: 44px; height: 44px; top: -20px; left: 16px; }
.cloud--2::after  { width: 32px; height: 32px; top: -14px; left: 52px; }

.cloud--3 {
  width: 120px;
  height: 30px;
  top: 14%;
  opacity: 0.42;
  animation: cloud-drift 108s linear -90s infinite;
}
.cloud--3::before { width: 48px; height: 48px; top: -22px; left: 20px; }
.cloud--3::after  { width: 36px; height: 36px; top: -15px; left: 60px; }

.tide-hero[data-phase='dusk'] .cloud {
  background: rgba(255, 218, 190, 0.68);
}
.tide-hero[data-phase='night'] .cloud {
  opacity: 0.14;
}

.gull-flock {
  position: absolute;
  top: 24%;
  right: 18%;
  width: 120px;
  height: 60px;
  color: currentColor;
  opacity: 0.48;
}

.gull {
  position: absolute;
  animation: floating 4.2s ease-in-out infinite;
}
.gull--1 { width: 28px; left: 0; top: 8px; }
.gull--2 { width: 22px; left: 46px; top: 0; animation-delay: -1.4s; }
.gull--3 { width: 17px; left: 82px; top: 18px; animation-delay: -2.6s; }

/* Layered Coastal Islands & Headlands */
.hero-islands {
  position: absolute;
  left: -3%;
  right: -3%;
  bottom: 42px;
  pointer-events: none;
}

.hero-islands--far {
  z-index: 2;
  height: 175px;
  color: var(--island-far);
  transition: color 1.2s ease;
}

.hero-islands--far svg {
  width: 100%;
  height: 100%;
}

.hero-islands--near {
  z-index: 3;
  height: 195px;
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
}

.headland-left {
  position: relative;
  width: clamp(240px, 28vw, 400px);
  height: 100%;
  display: flex;
  align-items: flex-end;
}

.headland-right {
  position: relative;
  width: clamp(210px, 24vw, 350px);
  height: 100%;
  display: flex;
  align-items: flex-end;
  justify-content: flex-end;
}

.headland-svg {
  width: 100%;
  height: auto;
  display: block;
}

/* Lighthouse Volumetric Light Beam */
.lighthouse-beam {
  position: absolute;
  left: 33%;
  bottom: 72%;
  width: 340px;
  height: 68px;
  transform-origin: left center;
  background: linear-gradient(90deg, rgba(255, 232, 148, 0.46), rgba(255, 232, 148, 0.08) 65%, transparent);
  clip-path: polygon(0 45%, 100% 0, 100% 100%, 0 55%);
  animation: beam-sweep 7.5s ease-in-out infinite alternate;
  pointer-events: none;
}

@keyframes beam-sweep {
  from { transform: rotate(-16deg); opacity: 0.8; }
  to   { transform: rotate(14deg); opacity: 0.35; }
}

/* Minimalist Sailboat on the Right Horizon */
.sailboat-svg {
  position: absolute;
  left: 14%;
  bottom: 24px;
  animation: bottle-bob 4.2s ease-in-out infinite alternate;
  filter: drop-shadow(0 4px 8px rgba(0, 0, 0, 0.12));
}

/* Water Shimmer Reflection Column */
.hero-shimmer {
  position: absolute;
  bottom: 58px;
  z-index: 3;
  transform: translateX(-50%);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  pointer-events: none;
}

.hero-shimmer span {
  display: block;
  height: 2.5px;
  width: calc(44px - var(--s) * 4px);
  border-radius: 99px;
  background: rgba(255, 248, 224, 0.55);
  animation: shimmer-dance 2.6s ease-in-out calc(var(--s) * -0.4s) infinite alternate;
}

@keyframes shimmer-dance {
  from { transform: scaleX(0.75) translateX(-4px); opacity: 0.3; }
  to   { transform: scaleX(1.18) translateX(4px); opacity: 0.8; }
}

/* Center Brand Typography */
.hero-center {
  position: relative;
  z-index: 4;
  text-align: center;
  padding: 16px 20px 52px;
}

.hero-tide-pill {
  display: inline-flex;
  align-items: center;
  padding: 3px 13px;
  border-radius: var(--r-full);
  background: rgba(255, 255, 255, 0.28);
  backdrop-filter: blur(8px);
  font-size: 11.5px;
  font-weight: 700;
  margin-bottom: 10px;
}

.tide-hero[data-phase='night'] .hero-tide-pill {
  background: rgba(255, 255, 255, 0.12);
  color: #fde6b0;
}

.hero-kicker {
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.24em;
  opacity: 0.72;
  margin-bottom: 6px;
}

.hero-title {
  font-size: clamp(38px, 6vw, 68px);
  font-weight: 800;
  letter-spacing: 0.01em;
  line-height: 1.1;
  text-shadow: 0 4px 20px rgba(255, 255, 255, 0.25);
}

.tide-hero[data-phase='night'] .hero-title {
  text-shadow: 0 4px 24px rgba(0, 0, 0, 0.42);
}

.hero-ch {
  display: inline-block;
  animation: ch-in 0.72s var(--ease-spring) calc(0.15s + var(--i) * 48ms) backwards;
  transition: translate 0.2s var(--ease-spring), color 0.2s;
}

:global(html:not(.is-loaded)) .hero-ch {
  animation-play-state: paused;
}

.hero-title:hover .hero-ch {
  animation: ch-wave 0.75s ease-in-out calc(var(--i) * 42ms);
}

.hero-ch:hover {
  translate: 0 -7px;
  color: var(--c-primary);
}

.hero-typed {
  min-height: 28px;
  margin-top: 10px;
  font-size: clamp(14.5px, 1.8vw, 17.5px);
  font-weight: 600;
  opacity: 0.9;
}

.hero-typed::after {
  content: '|';
  margin-left: 2px;
  animation: caret-blink 1s step-end infinite;
}

.hero-actions {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  margin-top: 20px;
}

.hero-btn {
  height: 38px;
  padding: 0 18px;
  border-radius: var(--r-full);
  font-size: 13.5px;
  font-weight: 700;
  transition: transform var(--dur-fast), box-shadow var(--dur-fast), background-color var(--dur-fast);
}

.hero-btn--primary {
  background: var(--c-primary-grad);
  color: #fff;
  box-shadow: 0 8px 20px -6px rgba(200, 100, 40, 0.48);
}

.hero-btn--ghost {
  background: rgba(255, 255, 255, 0.42);
  border: 1px solid rgba(255, 255, 255, 0.65);
  backdrop-filter: blur(8px);
}

.tide-hero[data-phase='night'] .hero-btn--ghost {
  background: rgba(255, 255, 255, 0.14);
  border-color: rgba(255, 255, 255, 0.28);
  color: #fff;
}

/* Sea & Floating Bottle */
.hero-sea {
  position: absolute;
  left: 0;
  right: 0;
  bottom: -1px;
  z-index: 5;
  cursor: pointer;
}

.hero-sea :deep(.waves-parallax > use:nth-child(1)) {
  fill: color-mix(in srgb, var(--sea) 58%, transparent);
}
.hero-sea :deep(.waves-parallax > use:nth-child(2)) {
  fill: color-mix(in srgb, var(--sea) 36%, transparent);
}
.hero-sea :deep(.waves-parallax > use:nth-child(3)) {
  fill: var(--c-foam);
}

.floating-bottle {
  position: absolute;
  right: 19%;
  bottom: 34%;
  z-index: 6;
  animation: bottle-bob 3.2s ease-in-out infinite alternate;
  transition: filter var(--dur-fast), scale var(--dur-fast) var(--ease-spring);
}

.floating-bottle:hover {
  scale: 1.18;
  filter: drop-shadow(0 0 10px rgba(255, 255, 255, 0.95));
}

:deep(.sea-ripple) {
  position: absolute;
  width: 130px;
  height: 34px;
  border-radius: 50%;
  border: 2px solid rgba(255, 255, 255, 0.8);
  pointer-events: none;
}

.hero-scroll-hint {
  position: absolute;
  bottom: 8px;
  z-index: 6;
  font-size: 22px;
  font-weight: 700;
  color: var(--c-text-2);
  animation: scroll-hint 1.6s ease-in-out infinite;
}

@media (max-width: 900px) {
  .headland-left {
    width: 210px;
    margin-left: -30px;
  }
  .headland-right {
    width: 180px;
    margin-right: -30px;
  }
  .sailboat-svg {
    display: none;
  }
}

@media (max-width: 640px) {
  .tide-hero {
    height: clamp(370px, 56svh, 450px);
  }
  .celestial-sun {
    width: 52px;
    height: 52px;
  }
  .headland-left {
    width: 150px;
    margin-left: -24px;
  }
  .headland-right {
    width: 130px;
    margin-right: -24px;
  }
  .gull-flock {
    display: none;
  }
  .floating-bottle {
    right: 10%;
  }
}
</style>
