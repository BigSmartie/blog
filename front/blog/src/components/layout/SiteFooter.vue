<template>
  <footer class="site-footer">
    <div class="site-footer__inner">
      <div class="footer-col">
        <p class="footer-brand">
          <span class="footer-brand__name">BigSmartie</span>
          <span class="footer-sep">/</span>
          <span class="mono-num">© {{ currentYear }}</span>
        </p>
        <p class="footer-meta mono-num">
          <span>{{ stats.postCount }} 篇文章</span>
          <span class="footer-sep">·</span>
          <span>{{ formattedWords }} 字</span>
          <span class="footer-sep">·</span>
          <span>运行 {{ runDays }} 天</span>
        </p>
      </div>

      <div class="footer-right">
        <!-- Quiet Luxury 10-Card Flowing Palette Selector -->
        <div class="palette-picker" role="group" aria-label="10 组静奢流光色卡">
          <button
            type="button"
            class="palette-picker__label"
            :class="{ 'is-clickable': !isDailyAuto }"
            :title="isDailyAuto ? '当前为按天自动轮换色卡' : '点击恢复今日自动轮换色卡'"
            @click="resetToDaily"
          >
            {{ isDailyAuto ? `今日 ${currentPalette.index}/10` : '恢复今日' }}
          </button>
          <button
            v-for="p in palettes"
            :key="p.id"
            type="button"
            class="palette-dot"
            :class="{ 'is-active': palette === p.id }"
            :style="{ '--swatch': `linear-gradient(135deg, ${p.stops[0]} 0%, ${p.stops[2]} 65%, ${p.stops[3]} 100%)` }"
            :title="`${p.index}/10 ${p.label} · ${p.en}${dailyPaletteId === p.id ? '（今日）' : ''}`"
            :aria-label="`切换至${p.label}色调`"
            @click="setPalette(p.id)"
          ></button>
        </div>

        <nav class="footer-links mono-num" aria-label="站点订阅">
          <a href="/rss.xml" target="_blank" rel="noopener">RSS</a>
          <a href="/sitemap.xml" target="_blank" rel="noopener">Sitemap</a>
          <a href="https://github.com/BigSmartie" target="_blank" rel="noopener noreferrer">GitHub</a>
        </nav>
      </div>
    </div>
  </footer>
</template>

<script setup>
import { computed } from 'vue'
import { usePosts } from '@/composables/usePosts'
import { useTheme } from '@/composables/useTheme'

const { stats } = usePosts()
const { palette, palettes, currentPalette, isDailyAuto, dailyPaletteId, setPalette, resetToDaily } = useTheme()

const currentYear = new Date().getFullYear()
const launchTimestamp = new Date('2026-01-24T00:00:00+08:00').getTime()

const runDays = computed(() => {
  return Math.max(1, Math.floor((Date.now() - launchTimestamp) / 86_400_000))
})

const formattedWords = computed(() => {
  const w = stats.value.totalWords || 0
  return w >= 1000 ? `${(w / 1000).toFixed(1)}k` : String(w)
})
</script>

<style scoped>
.site-footer {
  position: relative;
  z-index: 1;
  margin-top: auto;
  background: var(--c-header-bg);
  backdrop-filter: blur(18px);
  -webkit-backdrop-filter: blur(18px);
  border-top: 1px solid var(--c-border);
}

.site-footer__inner {
  max-width: var(--container);
  margin: 0 auto;
  padding: 28px 28px 36px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 18px;
}

.footer-col {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.footer-brand {
  display: flex;
  align-items: baseline;
  gap: 8px;
  font-size: 13px;
  color: var(--c-text-2);
}

.footer-brand__name {
  font-family: var(--font-serif);
  font-size: 15px;
  color: var(--c-text);
}

.footer-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11.5px;
  color: var(--c-text-3);
}

.footer-sep {
  opacity: 0.45;
}

.footer-right {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 24px;
}

.palette-picker {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.palette-picker__label {
  font-family: var(--font-mono);
  font-size: 10.5px;
  letter-spacing: 0.1em;
  color: var(--c-text-3);
  margin-right: 2px;
}

.palette-picker__label.is-clickable {
  color: var(--c-accent);
}

.palette-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: var(--swatch);
  border: 1px solid var(--c-border);
  transition: transform var(--dur-fast) var(--ease);
}

.palette-dot:hover {
  transform: scale(1.15);
}

.palette-dot.is-active {
  outline: 1.5px solid var(--c-text);
  outline-offset: 2px;
}

.footer-links {
  display: flex;
  align-items: center;
  gap: 16px;
  font-size: 12px;
  color: var(--c-text-3);
}

.footer-links a {
  transition: color var(--dur-fast);
}

.footer-links a:hover {
  color: var(--c-text);
}

@media (max-width: 768px) {
  .site-footer__inner {
    padding: 24px 20px 30px;
  }
}

@media (max-width: 480px) {
  .site-footer__inner {
    padding: 22px 16px 28px;
  }
}
</style>
