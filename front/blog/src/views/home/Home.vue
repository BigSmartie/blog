<template>
  <div class="foyer-page">
    <!-- Whisper-Quiet Top Bar: Space Label + Daily 10-Card Flowing Palette Controls -->
    <div class="foyer-bar mono-num">
      <span class="foyer-bar__label">DIGITAL SPACE · {{ currentPalette.eyebrow }}</span>

      <div class="foyer-bar__controls">
        <button
          v-if="!isDailyAuto"
          type="button"
          class="foyer-chip foyer-chip--accent"
          title="恢复按自然日自动轮换的今日色卡"
          @click="resetToDaily"
        >
          恢复今日
        </button>

        <button
          type="button"
          class="foyer-chip"
          title="点击切换下一组流动色卡"
          @click="nextPalette"
        >
          <span>{{ isDailyAuto ? '今日色卡' : '预览' }}</span>
          <span class="sep">·</span>
          <span>{{ currentPalette.en.toUpperCase() }}</span>
          <span class="sep">·</span>
          <span>{{ currentPalette.index }}/10</span>
        </button>

        <div class="foyer-swatches" role="group" aria-label="10 组静奢流光色卡（每日自动轮换）">
          <button
            v-for="p in palettes"
            :key="p.id"
            type="button"
            class="foyer-swatch"
            :class="{ 'is-active': palette === p.id }"
            :style="{
              '--sw-bg': `linear-gradient(135deg, ${p.stops[0]} 0%, ${p.stops[2]} 62%, ${p.stops[3]} 100%)`,
            }"
            :title="`${p.index}/10 ${p.label} · ${p.en}${dailyPaletteId === p.id ? '（今日）' : ''}`"
            :aria-label="`切换至 ${p.label} ${p.en}`"
            @click="setPalette(p.id)"
          ></button>
        </div>
      </div>
    </div>

    <!-- Personal Foyer Two-Column Layout -->
    <div class="foyer-grid">
      <!-- LEFT COLUMN: Personal Greeting, Self-Intro, Site Note & Recent Activity -->
      <section class="foyer-left">
        <!-- Open-Window Greeting & Self-Introduction -->
        <div class="foyer-hero">
          <span class="foyer-quote-mark" aria-hidden="true">“</span>

          <h1 class="foyer-greeting">
            Hi, here is <em>BigSmartie</em>
          </h1>

          <p class="foyer-motto">
            <span class="foyer-motto__en">— {{ currentPalette.caption }}</span>
            <span class="foyer-motto__zh">记录后端架构、算法思考、AI Agent 与一点长期主义。</span>
          </p>

          <div class="foyer-bio">
            <p>
              你好，欢迎来到我的个人数字空间。这里不追求热点与流量，只用来安放长期沉淀下来的技术实践、解题复盘与阅读随笔。
            </p>
            <p>
              平时主要写 Go 与 Vue，喜欢把复杂系统拆解成克制而清晰的结构——正如这座博客背后的单表节点内核与眼前随日轮换的十色流光。
            </p>
            <p>
              如果你恰好读到一篇有用的笔记，欢迎留言，也欢迎交换友链。
            </p>
          </div>

          <!-- Optional Dynamic Note from `home` node in DB -->
          <div v-if="homeNoteHtml" class="foyer-note">
            <div class="foyer-note__hd mono-num">
              <span>NOTE · 近况注记</span>
              <router-link v-if="userStore.isGod" to="/admin/editor/home" class="foyer-note__edit">
                编辑
              </router-link>
            </div>
            <div class="foyer-note__body" v-html="homeNoteHtml"></div>
          </div>
        </div>

        <!-- Shelf: Books, Films & Excerpts -->
        <ShelfCard />
      </section>

      <!-- RIGHT COLUMN: Profile Card, Live Heatmap, Curated Entrances, Socials & Audio -->
      <aside class="foyer-right vellum-sheet">
        <!-- Identity -->
        <div class="profile-head">
          <img :src="avatarUrl" alt="BigSmartie" class="profile-avatar" />
          <h2 class="profile-name">{{ displayName }}</h2>
          <p class="profile-handle mono-num">@BigSmartie</p>
          <p class="profile-tag">Go · Vue · AI Agent · 长期主义</p>
        </div>

        <!-- 3-Column Real Stats -->
        <dl class="profile-stats mono-num">
          <div>
            <dd>{{ stats.postCount }}</dd>
            <dt>总文章</dt>
          </div>
          <div>
            <dd>{{ activeWritingDays }}</dd>
            <dt>创作天数</dt>
          </div>
          <div>
            <dd>{{ formattedWords }}</dd>
            <dt>累计字数</dt>
          </div>
        </dl>

        <!-- Latest Post Strip -->
        <router-link v-if="latestPost" :to="`/n/${latestPost.slug}`" class="latest-pill">
          <div class="latest-pill__top mono-num">
            <span>最新</span>
            <span>{{ formatDate(latestPost.created_at) }} ↗</span>
          </div>
          <div class="latest-pill__title">{{ latestPost.title }}</div>
        </router-link>

        <!-- Real Writing Activity Heatmap -->
        <div class="foyer-heatmap">
          <WritingHeatmap :posts="chronologicalPosts" />
        </div>

        <!-- Curated Entrances -->
        <nav class="entrances" aria-label="精选入口">
          <router-link to="/posts" class="entrance-card">
            <div class="entrance-icon" aria-hidden="true">
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.6">
                <path d="M4 6h16M4 12h16M4 18h10" stroke-linecap="round" />
              </svg>
            </div>
            <div class="entrance-body">
              <strong>文章列表</strong>
              <span>算法、Agent 与系统工程实践</span>
            </div>
            <span class="entrance-arrow">↗</span>
          </router-link>

          <router-link to="/categories" class="entrance-card">
            <div class="entrance-icon" aria-hidden="true">
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.6">
                <rect x="4" y="4" width="6.5" height="6.5" rx="1" />
                <rect x="13.5" y="4" width="6.5" height="6.5" rx="1" />
                <rect x="4" y="13.5" width="6.5" height="6.5" rx="1" />
                <rect x="13.5" y="13.5" width="6.5" height="6.5" rx="1" />
              </svg>
            </div>
            <div class="entrance-body">
              <strong>分类专栏</strong>
              <span>{{ stats.categoryCount }} 个主题知识目录</span>
            </div>
            <span class="entrance-arrow">↗</span>
          </router-link>

          <router-link to="/archives" class="entrance-card">
            <div class="entrance-icon" aria-hidden="true">
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.6">
                <circle cx="12" cy="12" r="8.5" />
                <path d="M12 7.5v4.5l3 2" stroke-linecap="round" stroke-linejoin="round" />
              </svg>
            </div>
            <div class="entrance-body">
              <strong>时间归档</strong>
              <span>按年份脉络回溯写作轨迹</span>
            </div>
            <span class="entrance-arrow">↗</span>
          </router-link>
        </nav>

        <!-- Clean Social Icon Strip -->
        <div class="social-strip">
          <a
            href="https://github.com/BigSmartie"
            target="_blank"
            rel="noopener noreferrer"
            class="social-icon"
            title="GitHub"
            aria-label="GitHub"
          >
            <svg viewBox="0 0 24 24" width="15" height="15" fill="currentColor">
              <path
                d="M12 .5C5.65.5.5 5.65.5 12c0 5.08 3.29 9.39 7.86 10.91.58.11.79-.25.79-.56 0-.28-.01-1.02-.02-2-3.2.7-3.88-1.54-3.88-1.54-.52-1.33-1.28-1.68-1.28-1.68-1.05-.71.08-.7.08-.7 1.16.08 1.77 1.19 1.77 1.19 1.03 1.76 2.7 1.25 3.36.96.1-.75.4-1.25.73-1.54-2.55-.29-5.24-1.28-5.24-5.68 0-1.25.45-2.28 1.18-3.08-.12-.29-.51-1.46.11-3.04 0 0 .97-.31 3.17 1.18a11 11 0 0 1 5.78 0c2.2-1.49 3.16-1.18 3.16-1.18.63 1.58.24 2.75.12 3.04.74.8 1.18 1.83 1.18 3.08 0 4.41-2.7 5.38-5.26 5.67.41.36.78 1.06.78 2.14 0 1.55-.01 2.79-.01 3.17 0 .31.21.68.8.56A11.51 11.51 0 0 0 23.5 12C23.5 5.65 18.35.5 12 .5Z"
              />
            </svg>
          </a>

          <button
            v-if="contactEmail"
            type="button"
            class="social-icon"
            title="复制邮箱"
            aria-label="复制邮箱"
            @click="copyEmail"
          >
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.6">
              <rect x="3" y="5" width="18" height="14" rx="2" />
              <path d="m4 7 8 6 8-6" stroke-linejoin="round" />
            </svg>
          </button>

          <button
            v-if="wechatQrUrl"
            type="button"
            class="social-icon"
            :class="{ 'is-active': showWechatQr }"
            title="微信二维码"
            aria-label="微信二维码"
            @click="showWechatQr = !showWechatQr"
          >
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.6">
              <path d="M9.5 16.5c-3.3 0-6-2.2-6-5s2.7-5 6-5 6 2.2 6 5-2.7 5-6 5Z" />
              <path d="M15.2 13.5c2.9 0 5.3 1.8 5.3 4 0 1.1-.6 2.1-1.5 2.8l.4 1.7-1.9-.9c-.7.2-1.5.4-2.3.4-2.5 0-4.6-1.3-5.1-3" stroke-linecap="round" stroke-linejoin="round" />
            </svg>
          </button>

          <a href="/rss.xml" target="_blank" rel="noopener" class="social-icon" title="RSS 订阅" aria-label="RSS 订阅">
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.6">
              <path d="M5 19a1 1 0 1 0 0 .01M5 12a7 7 0 0 1 7 7M5 5a14 14 0 0 1 14 14" stroke-linecap="round" />
            </svg>
          </a>

          <router-link to="/n/friends" class="social-icon" title="友情链接" aria-label="友情链接">
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.6">
              <path d="M10 14a4 4 0 0 0 5.7 0l2.8-2.8a4 4 0 0 0-5.7-5.7L11 7.3M14 10a4 4 0 0 0-5.7 0l-2.8 2.8a4 4 0 0 0 5.7 5.7L13 16.7" stroke-linecap="round" />
            </svg>
          </router-link>

          <router-link to="/n/about" class="social-icon" title="关于我" aria-label="关于我">
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.6">
              <circle cx="12" cy="8.5" r="3.5" />
              <path d="M5 19.5c1.5-3.2 4.1-4.8 7-4.8s5.5 1.6 7 4.8" stroke-linecap="round" />
            </svg>
          </router-link>
        </div>

        <Transition name="fade">
          <div v-if="showWechatQr && wechatQrUrl" class="wechat-pop">
            <img :src="wechatQrUrl" alt="微信二维码" />
            <span>微信扫码交流</span>
          </div>
        </Transition>

        <!-- Minimalist Audio Companion -->
        <MusicVinylCard />
      </aside>
    </div>
  </div>
</template>

<script setup>
import { computed, getCurrentInstance, onMounted, ref } from 'vue'
import WritingHeatmap from '@/components/home/WritingHeatmap.vue'
import ShelfCard from '@/components/home/ShelfCard.vue'
import MusicVinylCard from '@/components/aside/MusicVinylCard.vue'
import { getNodeDetail } from '@/api/node'
import { renderMarkdown } from '@/utils/markdown'
import { formatDate } from '@/utils/content'
import { usePosts } from '@/composables/usePosts'
import { useTheme } from '@/composables/useTheme'
import { useUserStore } from '@/store/user'

const { proxy } = getCurrentInstance()
const userStore = useUserStore()
const { chronologicalPosts, stats, loadNavTree } = usePosts()
const {
  palette,
  palettes,
  currentPalette,
  isDailyAuto,
  dailyPaletteId,
  setPalette,
  resetToDaily,
  nextPalette,
} = useTheme()

const showWechatQr = ref(false)
const homeNoteHtml = ref('')

const displayName = computed(() => {
  return userStore.userInfo?.nickname || userStore.userInfo?.username || 'BigSmartie'
})

const avatarUrl = computed(() => {
  return userStore.userInfo?.avatar || '/favicon.png'
})

const latestPost = computed(() => chronologicalPosts.value[0] || null)

const activeWritingDays = computed(() => {
  const days = new Set()
  for (const p of chronologicalPosts.value) {
    if (p.created_at) {
      const d = formatDate(p.created_at)
      if (d) days.add(d)
    }
  }
  return days.size
})

const formattedWords = computed(() => {
  const w = stats.value.totalWords || 0
  return w >= 1000 ? `${(w / 1000).toFixed(1)}k` : String(w)
})

const contactEmail = (import.meta.env.VITE_CONTACT_EMAIL || '').trim()
const wechatQrUrl = (import.meta.env.VITE_WECHAT_QR_URL || '').trim()

async function copyEmail() {
  if (!contactEmail) return
  try {
    await navigator.clipboard.writeText(contactEmail)
    proxy?.$toast?.add('邮箱已复制到剪贴板', 'success')
  } catch {
    proxy?.$toast?.add(contactEmail, 'info')
  }
}

onMounted(async () => {
  document.title = 'BigSmartie · 个人数字空间'
  loadNavTree()
  try {
    const homeDetail = await getNodeDetail('home')
    if (homeDetail?.content?.trim()) {
      homeNoteHtml.value = renderMarkdown(homeDetail.content)
    }
  } catch {}
})
</script>

<style scoped>
.foyer-page {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

/* Slim Daily Palette Control Strip */
.foyer-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  font-size: 11px;
  letter-spacing: 0.14em;
  color: var(--c-text-2);
}

.foyer-bar__controls {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.foyer-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  padding: 0 11px;
  border-radius: 999px;
  border: 1px solid var(--c-border);
  background: var(--c-sheet);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  color: var(--c-text);
  font-size: 10.5px;
  letter-spacing: 0.1em;
  transition: border-color var(--dur-fast);
}

.foyer-chip:hover {
  border-color: var(--c-text-2);
}

.foyer-chip--accent {
  color: var(--c-accent);
  border-color: var(--c-accent-border);
}

.sep {
  opacity: 0.45;
}

.foyer-swatches {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  padding: 0 9px;
  border-radius: 999px;
  background: var(--c-sheet);
  border: 1px solid var(--c-border);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
}

.foyer-swatch {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: var(--sw-bg);
  border: 1px solid rgba(255, 255, 255, 0.35);
  transition: transform var(--dur-fast) var(--ease);
}

.foyer-swatch:hover {
  transform: scale(1.22);
}

.foyer-swatch.is-active {
  outline: 1.5px solid var(--c-text);
  outline-offset: 2px;
}

/* Foyer Two-Column Grid */
.foyer-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.38fr) 338px;
  gap: 28px;
  align-items: start;
}

.foyer-left {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 24px;
}

/* Open-Window Personal Greeting */
.foyer-hero {
  padding: 32px 36px 34px;
  border-radius: var(--r-lg);
  border: 1px solid var(--c-border);
  background: color-mix(in srgb, var(--p-1) 44%, transparent);
  backdrop-filter: blur(12px) saturate(118%);
  -webkit-backdrop-filter: blur(12px) saturate(118%);
}

:global([data-theme='dark']) .foyer-hero {
  background: color-mix(in srgb, var(--p-4) 66%, transparent);
}

.foyer-quote-mark {
  display: block;
  font-family: var(--font-serif);
  font-size: 38px;
  line-height: 0.7;
  color: var(--c-accent);
  opacity: 0.65;
  margin-bottom: 10px;
}

.foyer-greeting {
  font-family: var(--font-serif);
  font-size: clamp(32px, 4.4vw, 46px);
  font-weight: 500;
  line-height: 1.18;
  letter-spacing: -0.02em;
  color: var(--c-text);
}

.foyer-greeting em {
  font-style: italic;
  font-weight: 400;
  color: var(--c-accent);
}

.foyer-motto {
  margin-top: 14px;
  padding-left: 16px;
  border-left: 1.5px solid var(--c-accent-border);
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 14.5px;
  line-height: 1.75;
  color: var(--c-text-2);
}

.foyer-motto__en {
  font-family: var(--font-serif);
  font-style: italic;
  font-size: 15px;
}

.foyer-bio {
  margin-top: 24px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  font-size: 15.5px;
  line-height: 1.85;
  color: var(--c-text);
}

.foyer-note {
  margin-top: 24px;
  padding-top: 18px;
  border-top: 1px solid var(--c-border-soft);
}

.foyer-note__hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 10.5px;
  letter-spacing: 0.14em;
  color: var(--c-text-3);
  margin-bottom: 8px;
}

.foyer-note__edit {
  color: var(--c-accent);
  font-family: var(--font-body);
  letter-spacing: 0;
  font-size: 12px;
}

.foyer-note__body {
  font-size: 14px;
  line-height: 1.78;
  color: var(--c-text-2);
}

.foyer-note__body :deep(h1),
.foyer-note__body :deep(h2),
.foyer-note__body :deep(h3) {
  font-size: 14.5px;
  font-weight: 500;
  color: var(--c-text);
  margin: 0 0 6px;
}

.foyer-note__body :deep(p) {
  margin: 4px 0;
}

.foyer-note__body :deep(.md-anchor) {
  display: none;
}

/* RIGHT COLUMN: Profile, Heatmap, Entrances & Audio */
.foyer-right {
  padding: 28px 24px 24px;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.profile-head {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

.profile-avatar {
  width: 64px;
  height: 64px;
  border-radius: 50%;
  object-fit: cover;
  border: 1px solid var(--c-border);
  margin-bottom: 12px;
}

.profile-name {
  font-family: var(--font-serif);
  font-size: 21px;
  font-weight: 500;
  color: var(--c-text);
  line-height: 1.2;
}

.profile-handle {
  margin-top: 2px;
  font-size: 11.5px;
  color: var(--c-text-3);
}

.profile-tag {
  margin-top: 8px;
  font-size: 12.5px;
  color: var(--c-text-2);
}

.profile-stats {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  padding: 14px 0;
  border-top: 1px solid var(--c-border-soft);
  border-bottom: 1px solid var(--c-border-soft);
  text-align: center;
}

.profile-stats dd {
  font-size: 18px;
  color: var(--c-text);
  line-height: 1.25;
}

.profile-stats dt {
  margin-top: 3px;
  font-family: var(--font-body);
  font-size: 11px;
  color: var(--c-text-3);
}

.latest-pill {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 10px 12px;
  border-radius: var(--r-sm);
  border: 1px solid var(--c-border);
  background: var(--c-bg-hover);
  transition: border-color var(--dur-fast);
}

.latest-pill:hover {
  border-color: var(--c-accent-border);
}

.latest-pill__top {
  display: flex;
  justify-content: space-between;
  font-size: 10.5px;
  color: var(--c-accent);
}

.latest-pill__title {
  font-size: 13px;
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.foyer-heatmap {
  padding: 2px 0;
}

/* Curated Entrances */
.entrances {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding-top: 16px;
  border-top: 1px solid var(--c-border-soft);
}

.entrance-card {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 12px;
  border-radius: var(--r-sm);
  border: 1px solid var(--c-border-soft);
  transition: border-color var(--dur-fast), background-color var(--dur-fast);
}

.entrance-card:hover {
  border-color: var(--c-accent-border);
  background: var(--c-bg-hover);
}

.entrance-icon {
  width: 30px;
  height: 30px;
  border-radius: var(--r-xs);
  border: 1px solid var(--c-border-soft);
  color: var(--c-text-2);
  display: grid;
  place-items: center;
  flex-shrink: 0;
}

.entrance-body {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.entrance-body strong {
  font-size: 13.5px;
  font-weight: 500;
  color: var(--c-text);
  transition: color var(--dur-fast);
}

.entrance-card:hover .entrance-body strong {
  color: var(--c-accent);
}

.entrance-body span {
  font-size: 11.5px;
  color: var(--c-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.entrance-arrow {
  font-size: 12px;
  color: var(--c-text-3);
  flex-shrink: 0;
}

/* Social Icon Strip */
.social-strip {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-top: 14px;
  border-top: 1px solid var(--c-border-soft);
}

.social-icon {
  width: 32px;
  height: 32px;
  border-radius: var(--r-sm);
  color: var(--c-text-2);
  display: inline-grid;
  place-items: center;
  transition: color var(--dur-fast), background-color var(--dur-fast);
}

.social-icon:hover,
.social-icon.is-active {
  color: var(--c-accent);
  background: var(--c-bg-hover);
}

.wechat-pop {
  padding: 12px;
  border: 1px solid var(--c-border);
  border-radius: var(--r-sm);
  background: var(--c-surface);
  text-align: center;
}

.wechat-pop img {
  width: 140px;
  height: 140px;
  margin: 0 auto 6px;
  border-radius: var(--r-xs);
  object-fit: cover;
}

.wechat-pop span {
  font-size: 11.5px;
  color: var(--c-text-3);
}

@media (max-width: 960px) {
  .foyer-grid {
    grid-template-columns: 1fr;
  }

  .foyer-hero {
    padding: 24px 22px 26px;
  }
}
</style>
