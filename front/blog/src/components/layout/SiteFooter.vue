<template>
  <footer class="site-footer">
    <!-- Beach Edge with Scurrying Crab + Inverted Sea Waves -->
    <div class="footer-shore" @pointermove="handleShoreMove">
      <button
        type="button"
        class="beach-crab"
        :class="{ 'is-scared': crabScared, 'is-buried': crabBuried }"
        title="点我试试？🦀"
        @click="buryCrab"
      >
        <span class="crab-bubbles" v-if="crabBuried">🫧</span>
        <svg viewBox="0 0 44 28" width="34" height="22" aria-hidden="true">
          <path d="M8 10 C4 4, 10 2, 13 7" fill="none" stroke="#d95b26" stroke-width="2.6" stroke-linecap="round" />
          <path d="M36 10 C40 4, 34 2, 31 7" fill="none" stroke="#d95b26" stroke-width="2.6" stroke-linecap="round" />
          <ellipse cx="22" cy="16" rx="11" ry="7" fill="#e0652e" />
          <circle cx="18" cy="11" r="1.7" fill="#fff" />
          <circle cx="26" cy="11" r="1.7" fill="#fff" />
          <circle cx="18" cy="11" r="0.8" fill="#222" />
          <circle cx="26" cy="11" r="0.8" fill="#222" />
          <path d="M11 18 L5 23 M13 20 L8 25 M33 18 L39 23 M31 20 L36 25" stroke="#c8531f" stroke-width="2" stroke-linecap="round" />
        </svg>
      </button>

      <Waves height="46px" fill-color="var(--c-sea-deep)" />
    </div>

    <div class="footer-body">
      <div class="footer-metrics">
        <span>📝 {{ formattedWords }} 字</span>
        <span class="dot">·</span>
        <span>📚 {{ stats.postCount }} 篇文章</span>
        <span class="dot">·</span>
        <span>👁 {{ stats.totalViews }} 次阅读</span>
      </div>

      <p class="footer-runtime">
        已随潮汐航行 <strong>{{ runtimeText }}</strong>
      </p>

      <p class="footer-copy">
        <span>© 2026</span>
        <span class="heart">✦</span>
        <strong>BigSmartie</strong>
        <span class="dot">·</span>
        <span>潮汐与沙滩主题</span>
        <span class="dot">·</span>
        <a class="footer-link" href="/rss.xml" target="_blank" rel="noopener">RSS</a>
        <span class="dot">·</span>
        <a class="footer-link" href="/sitemap.xml" target="_blank" rel="noopener">Sitemap</a>
      </p>
    </div>
  </footer>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import Waves from '@/components/hero/Waves.vue'
import { usePosts } from '@/composables/usePosts'

const { stats } = usePosts()
const launchDate = new Date('2026-01-24T00:00:00+08:00').getTime()
const runtimeText = ref('')
let timer = null

const crabScared = ref(false)
const crabBuried = ref(false)
let scareTimer = null

const formattedWords = computed(() => {
  const w = stats.value.totalWords || 0
  return w >= 1000 ? `${(w / 1000).toFixed(1)}k` : String(w)
})

function updateClock() {
  const diff = Math.max(0, Math.floor((Date.now() - launchDate) / 1000))
  const d = Math.floor(diff / 86400)
  const h = Math.floor((diff % 86400) / 3600)
  const m = Math.floor((diff % 3600) / 60)
  const s = diff % 60
  runtimeText.value = `${d} 天 ${String(h).padStart(2, '0')} 时 ${String(m).padStart(2, '0')} 分 ${String(s).padStart(2, '0')} 秒`
}

function handleShoreMove(e) {
  if (crabBuried.value || crabScared.value) return
  const crabEl = e.currentTarget.querySelector('.beach-crab')
  if (!crabEl) return
  const r = crabEl.getBoundingClientRect()
  const dist = Math.hypot(e.clientX - (r.left + r.width / 2), e.clientY - (r.top + r.height / 2))
  if (dist < 75) {
    crabScared.value = true
    clearTimeout(scareTimer)
    scareTimer = setTimeout(() => {
      crabScared.value = false
    }, 2400)
  }
}

function buryCrab() {
  crabBuried.value = true
  setTimeout(() => {
    crabBuried.value = false
  }, 4200)
}

onMounted(() => {
  updateClock()
  timer = window.setInterval(updateClock, 1000)
})

onUnmounted(() => {
  if (timer) window.clearInterval(timer)
  if (scareTimer) clearTimeout(scareTimer)
})
</script>

<style scoped>
.site-footer {
  margin-top: auto;
  position: relative;
}

.footer-shore {
  position: relative;
  padding-top: 18px;
  overflow: hidden;
}

.beach-crab {
  position: absolute;
  bottom: 34px;
  left: 18%;
  z-index: 2;
  animation: crab-walk 24s ease-in-out infinite alternate, crab-step 0.28s steps(2) infinite;
  transition: translate 0.55s var(--ease-out), opacity 0.3s, transform 0.3s;
}

.beach-crab.is-scared {
  translate: 150px 0;
}

.beach-crab.is-buried svg {
  transform: translateY(14px) scale(0.5);
  opacity: 0.15;
}

.crab-bubbles {
  position: absolute;
  top: -18px;
  left: 6px;
  font-size: 14px;
  animation: floating 1.2s ease-in-out infinite;
}

.footer-body {
  background: var(--c-sea-deep);
  color: rgba(255, 253, 248, 0.86);
  padding: 26px 20px 34px;
  text-align: center;
  display: flex;
  flex-direction: column;
  gap: 8px;
  font-size: 13px;
}

.footer-metrics {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 8px;
  font-weight: 600;
}

.footer-runtime {
  color: rgba(255, 253, 248, 0.72);
  font-size: 12.5px;
}

.footer-runtime strong {
  font-family: var(--font-mono);
  color: #ffd79d;
  font-weight: 600;
}

.footer-copy {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 6px;
  color: rgba(255, 253, 248, 0.65);
  font-size: 12.5px;
}

.heart {
  color: #ffb07c;
  display: inline-block;
  animation: heartbeat 2.4s ease-in-out infinite;
}

.dot {
  opacity: 0.45;
}

.footer-link {
  color: rgba(255, 253, 248, 0.78);
  text-decoration: none;
  transition: color 0.2s ease;
}

.footer-link:hover {
  color: #ffd79d;
}
</style>
