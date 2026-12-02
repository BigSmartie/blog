<template>
  <aside class="koharu-sider">
    <!-- Article Mode: 3-Tab Switcher (Overview / TOC / Series) -->
    <div v-if="isArticleMode" class="sider-tabs k-card">
      <button
        type="button"
        class="sider-tab"
        :class="{ 'is-active': currentTab === 'overview' }"
        @click="currentTab = 'overview'"
      >
        <span>✦</span>
        <span>概览</span>
      </button>
      <button
        type="button"
        class="sider-tab"
        :class="{ 'is-active': currentTab === 'toc' }"
        @click="currentTab = 'toc'"
      >
        <span>☰</span>
        <span>目录</span>
      </button>
      <button
        type="button"
        class="sider-tab"
        :class="{ 'is-active': currentTab === 'series' }"
        @click="currentTab = 'series'"
      >
        <span>📂</span>
        <span>系列</span>
      </button>
    </div>

    <!-- Main Scrollable Sider Body -->
    <div class="sider-panel k-card">
      <!-- TAB 1: OVERVIEW (Default on Home/Archives/Categories, or selectable on Article) -->
      <div v-if="!isArticleMode || currentTab === 'overview'" class="sider-overview">
        <!-- Greeting Pill (Clickable Easter Egg) -->
        <button type="button" class="hi-pill" @click="cycleGreeting">
          <Transition name="flip-up" mode="out-in">
            <span :key="greetingIndex">{{ currentGreeting }}</span>
          </Transition>
        </button>

        <!-- Avatar with Hover Bio Flip -->
        <div class="avatar-stage">
          <img :src="avatarUrl" alt="BigSmartie" class="avatar-img" />
          <span class="avatar-status" :title="statusTooltip">{{ statusEmoji }}</span>
          <div class="avatar-bio-overlay">
            <p>热爱后端架构与前端交互细节，用文字对抗遗忘。</p>
          </div>
        </div>

        <h2 class="author-name">{{ displayName }}</h2>
        <p class="author-tags">Go · Vue · 系统设计 · 长期主义</p>

        <!-- Social Icon Bar -->
        <div class="social-row">
          <a
            href="https://github.com/BigSmartie"
            target="_blank"
            rel="noopener noreferrer"
            class="social-btn"
            title="GitHub"
          >
            <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor">
              <path
                d="M12 .5C5.65.5.5 5.65.5 12c0 5.08 3.29 9.39 7.86 10.91.58.11.79-.25.79-.56 0-.28-.01-1.02-.02-2-3.2.7-3.88-1.54-3.88-1.54-.52-1.33-1.28-1.68-1.28-1.68-1.05-.71.08-.7.08-.7 1.16.08 1.77 1.19 1.77 1.19 1.03 1.76 2.7 1.25 3.36.96.1-.75.4-1.25.73-1.54-2.55-.29-5.24-1.28-5.24-5.68 0-1.25.45-2.28 1.18-3.08-.12-.29-.51-1.46.11-3.04 0 0 .97-.31 3.17 1.18a11 11 0 0 1 5.78 0c2.2-1.49 3.16-1.18 3.16-1.18.63 1.58.24 2.75.12 3.04.74.8 1.18 1.83 1.18 3.08 0 4.41-2.7 5.38-5.26 5.67.41.36.78 1.06.78 2.14 0 1.55-.01 2.79-.01 3.17 0 .31.21.68.8.56A11.51 11.51 0 0 0 23.5 12C23.5 5.65 18.35.5 12 .5Z"
              />
            </svg>
          </a>
          <button
            v-if="wechatQrUrl"
            type="button"
            class="social-btn"
            :class="{ 'is-active': showWechatQr }"
            title="微信二维码"
            @click="showWechatQr = !showWechatQr"
          >
            💬
          </button>
          <button
            v-if="contactEmail"
            type="button"
            class="social-btn"
            title="复制邮箱"
            @click="copyEmail"
          >
            ✉
          </button>
          <button type="button" class="social-btn" title="捡起随机漂流瓶" @click="openRandomDrift">
            🍾
          </button>
        </div>

        <Transition name="fade-drop">
          <div v-if="showWechatQr && wechatQrUrl" class="wechat-pop">
            <img :src="wechatQrUrl" alt="微信二维码" />
            <span>微信扫一扫交流</span>
          </div>
        </Transition>

        <!-- 3-Column Stats (blog.cosine.ren layout) -->
        <div class="stats-strip">
          <router-link to="/archives" class="stats-cell">
            <strong>{{ stats.postCount }}</strong>
            <span>文章</span>
          </router-link>
          <router-link to="/categories" class="stats-cell">
            <strong>{{ stats.categoryCount }}</strong>
            <span>分类</span>
          </router-link>
          <div class="stats-cell">
            <strong>{{ formattedWords }}</strong>
            <span>总字数</span>
          </div>
        </div>

        <!-- QQ Music Vinyl + Tide Ambient Player -->
        <MusicVinylCard />

        <!-- Announcement from home node (renders real Markdown with line breaks!) -->
        <div v-if="announcementHtml || announcementText" class="sider-notice">
          <div class="sider-notice__hd">
            <span>🐚 潮汐公告</span>
            <router-link
              v-if="userStore.isGod && homeAnnouncementNode"
              :to="`/admin/editor/home`"
              class="sider-notice__edit"
            >
              编辑
            </router-link>
          </div>
          <div v-if="announcementHtml" class="sider-notice__body" v-html="announcementHtml"></div>
          <p v-else class="sider-notice__plain">{{ announcementText }}</p>
        </div>

        <!-- Vertical Pill Navigation Menu (blog.cosine.ren style) -->
        <nav class="sider-nav" aria-label="侧栏导航">
          <router-link to="/" class="sider-nav__item" exact-active-class="is-active">
            <span>🏠</span>
            <span>首页动态</span>
          </router-link>
          <router-link to="/categories" class="sider-nav__item" active-class="is-active">
            <span>📂</span>
            <span>分类专栏</span>
          </router-link>
          <router-link to="/archives" class="sider-nav__item" active-class="is-active">
            <span>🗓</span>
            <span>时间归档</span>
          </router-link>
          <router-link to="/n/friends" class="sider-nav__item" active-class="is-active">
            <span>🔗</span>
            <span>友情链接</span>
          </router-link>
          <router-link to="/n/about" class="sider-nav__item" active-class="is-active">
            <span>✦</span>
            <span>关于博主</span>
          </router-link>
        </nav>
      </div>

      <!-- TAB 2: TABLE OF CONTENTS (Numbered Rail + Glowing Active Dot) -->
      <div v-else-if="currentTab === 'toc'" class="sider-toc">
        <div class="sider-subhead">
          <span>文章目录</span>
          <small>{{ percent }}%</small>
        </div>

        <ul v-if="tocItems.length" ref="tocListRef" class="toc-rail">
          <li
            v-for="(item, index) in tocItems"
            :key="item.id"
            :data-toc-id="item.id"
            class="toc-item"
            :class="[
              `toc-item--lv${item.level}`,
              {
                'is-active': item.id === activeHeadingId,
                'is-read': readHeadings.has(item.id),
              },
            ]"
            @click="scrollToHeading(item.id)"
          >
            <span class="toc-dot"></span>
            <span class="toc-num">{{ String(index + 1).padStart(2, '0') }}</span>
            <span class="toc-text">{{ item.text }}</span>
          </li>
        </ul>
        <div v-else class="sider-empty">
          <span>🐚</span>
          <p>本文篇幅精炼，暂无章节目录</p>
        </div>
      </div>

      <!-- TAB 3: SERIES / SIBLING TREE (Consumes backend parent_id hierarchy!) -->
      <div v-else-if="currentTab === 'series'" class="sider-series">
        <div class="sider-subhead">
          <router-link
            v-if="seriesContext"
            :to="`/n/${seriesContext.categorySlug}`"
            class="series-cat-link"
          >
            📂 {{ seriesContext.categoryTitle }}
          </router-link>
          <span v-else>近期文章</span>
          <small>{{ seriesList.length }} 篇</small>
        </div>

        <ol class="series-rail">
          <li
            v-for="(post, idx) in seriesList"
            :key="post.id"
            class="series-item"
            :class="{ 'is-current': post.slug === activeNode?.slug }"
          >
            <router-link :to="`/n/${post.slug}`" class="series-link">
              <span class="series-dot"></span>
              <span class="series-index">{{ idx + 1 }} / {{ seriesList.length }}</span>
              <span class="series-title">{{ post.title }}</span>
            </router-link>
          </li>
        </ol>
      </div>
    </div>

    <!-- Bottom Pinned Series Tick-Mark Ruler (blog.cosine.ren signature widget!) -->
    <div v-if="isArticleMode && seriesContext && seriesContext.items.length > 1" class="series-ruler k-card">
      <div class="series-ruler__top">
        <router-link :to="`/n/${seriesContext.categorySlug}`" class="series-ruler__cat">
          {{ seriesContext.categoryTitle }}
        </router-link>
        <span class="series-ruler__pos">
          第 {{ seriesContext.currentIndex + 1 }} / {{ seriesContext.items.length }} 篇
        </span>
      </div>

      <div class="series-ruler__bar">
        <button
          type="button"
          class="ruler-nav"
          :disabled="!seriesContext.prev"
          :title="seriesContext.prev ? `上一篇：${seriesContext.prev.title}` : '已是第一篇'"
          @click="seriesContext.prev && $router.push(`/n/${seriesContext.prev.slug}`)"
        >
          ‹
        </button>

        <div class="ruler-ticks">
          <router-link
            v-for="(item, idx) in seriesContext.items"
            :key="item.id"
            :to="`/n/${item.slug}`"
            class="ruler-tick"
            :class="{ 'is-active': idx === seriesContext.currentIndex }"
            :title="`${idx + 1}. ${item.title}`"
          >
            <span></span>
          </router-link>
        </div>

        <button
          type="button"
          class="ruler-nav"
          :disabled="!seriesContext.next"
          :title="seriesContext.next ? `下一篇：${seriesContext.next.title}` : '已是最后一篇'"
          @click="seriesContext.next && $router.push(`/n/${seriesContext.next.slug}`)"
        >
          ›
        </button>
      </div>
    </div>
  </aside>
</template>

<script setup>
import { computed, getCurrentInstance, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import MusicVinylCard from '@/components/aside/MusicVinylCard.vue'
import { getNodeDetail } from '@/api/node'
import { renderMarkdown } from '@/utils/markdown'
import { usePosts } from '@/composables/usePosts'
import { useArticleState } from '@/composables/useArticleState'
import { useScroll } from '@/composables/useScroll'
import { useFunPrefs } from '@/composables/useFunPrefs'
import { useUserStore } from '@/store/user'
import { extractExcerpt } from '@/utils/content'

const { proxy } = getCurrentInstance()
const route = useRoute()
const userStore = useUserStore()
const { percent } = useScroll()
const { driftBottleTarget } = useFunPrefs()
const {
  stats,
  homeAnnouncementNode,
  chronologicalPosts,
  getSeriesContext,
  pickRandomPost,
} = usePosts()
const { activeNode, tocItems, activeHeadingId, readHeadings, scrollToHeading } = useArticleState()

const currentTab = ref('overview')
const showWechatQr = ref(false)
const tocListRef = ref(null)

const isArticleMode = computed(() => route.name === 'NodeDetail' && Boolean(activeNode.value))

// Auto-switch to TOC when entering an article with headings, else Series or Overview
watch(
  [isArticleMode, () => tocItems.value.length, () => activeNode.value?.slug],
  ([inArticle, tocLen]) => {
    if (!inArticle) {
      currentTab.value = 'overview'
      return
    }
    if (tocLen > 0) {
      currentTab.value = 'toc'
    } else if (seriesContext.value?.items?.length > 1) {
      currentTab.value = 'series'
    } else {
      currentTab.value = 'overview'
    }
  },
  { immediate: true },
)

// Keep active TOC item visible inside sidebar scroll container
watch(activeHeadingId, async (id) => {
  if (!id || !tocListRef.value) return
  await nextTick()
  const el = tocListRef.value.querySelector(`[data-toc-id="${id}"]`)
  el?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
})

const displayName = computed(() => {
  return userStore.userInfo?.nickname || userStore.userInfo?.username || 'BigSmartie'
})

const avatarUrl = computed(() => {
  return userStore.userInfo?.avatar || '/favicon.png'
})

const hour = new Date().getHours()
const timeGreeting =
  hour < 6
    ? '夜深了 🌙'
    : hour < 11
      ? '早上好 ☀'
      : hour < 14
        ? '中午好 🍵'
        : hour < 19
          ? '下午好 ✨'
          : '晚上好 🌊'

const greetings = [
  timeGreeting,
  '今天也要保持好奇 🐚',
  '潮起潮落，慢慢写代码 💻',
  '再点就要涨潮啦 🌊',
]
const greetingIndex = ref(0)
const currentGreeting = computed(() => greetings[greetingIndex.value % greetings.length])

function cycleGreeting() {
  greetingIndex.value++
  if (greetingIndex.value > 0 && greetingIndex.value % 7 === 0) {
    window.dispatchEvent(new CustomEvent('trigger-tsunami'))
  }
}

const statusEmoji = computed(() => {
  if (hour >= 23 || hour < 6) return '😴'
  if (hour >= 6 && hour < 10) return '☕'
  return '💻'
})

const statusTooltip = computed(() => {
  if (hour >= 23 || hour < 6) return '休眠充电中'
  if (hour >= 6 && hour < 10) return '早咖唤醒中'
  return '编码与写作中'
})

const formattedWords = computed(() => {
  const w = stats.value.totalWords || 0
  return w >= 1000 ? `${(w / 1000).toFixed(1)}k` : String(w)
})

const announcementHtml = ref('')

const announcementText = computed(() => {
  if (!homeAnnouncementNode.value) return ''
  return extractExcerpt(homeAnnouncementNode.value, 120)
})

onMounted(async () => {
  try {
    const homeDetail = await getNodeDetail('home')
    if (homeDetail?.content?.trim()) {
      announcementHtml.value = renderMarkdown(homeDetail.content)
    }
  } catch {}
})

const seriesContext = computed(() => {
  if (!activeNode.value?.slug) return null
  return getSeriesContext(activeNode.value.slug)
})

const seriesList = computed(() => {
  if (seriesContext.value?.items?.length) {
    return seriesContext.value.items
  }
  return chronologicalPosts.value.slice(0, 8)
})

const contactEmail = (import.meta.env.VITE_CONTACT_EMAIL || '').trim()
const wechatQrUrl = (import.meta.env.VITE_WECHAT_QR_URL || '').trim()

async function copyEmail() {
  if (!contactEmail) return
  try {
    await navigator.clipboard.writeText(contactEmail)
    proxy?.$toast?.add('博主邮箱已复制到剪贴板 🐚', 'success')
  } catch {
    proxy?.$toast?.add(contactEmail, 'info')
  }
}

function openRandomDrift() {
  const picked = pickRandomPost(activeNode.value?.slug || '')
  if (!picked) {
    proxy?.$toast?.add('海里暂时还没有漂流瓶～', 'info')
    return
  }
  driftBottleTarget.value = picked
}
</script>

<style scoped>
.koharu-sider {
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-height: calc(100vh - 92px);
}

/* 3-Tab Segmented Switcher */
.sider-tabs {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  padding: 5px;
  gap: 4px;
  border-radius: var(--r-full);
  flex-shrink: 0;
}

.sider-tab {
  height: 32px;
  border-radius: var(--r-full);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  font-size: 12.5px;
  font-weight: 700;
  color: var(--c-text-2);
  transition: background-color var(--dur-fast), color var(--dur-fast);
}

.sider-tab:hover {
  color: var(--c-primary);
}

.sider-tab.is-active {
  background: var(--c-primary-grad);
  color: #fff;
  box-shadow: 0 4px 12px -2px rgba(200, 100, 40, 0.35);
}

/* Main Panel */
.sider-panel {
  padding: 20px 18px;
  overflow-y: auto;
  flex: 1;
}

.sider-overview {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

.hi-pill {
  height: 26px;
  padding: 0 12px;
  border-radius: var(--r-full);
  background: var(--c-primary-soft);
  color: var(--c-primary);
  font-size: 12px;
  font-weight: 700;
  margin-bottom: 14px;
  transition: transform var(--dur-fast) var(--ease-spring), background-color var(--dur-fast);
}

.hi-pill:hover {
  transform: scale(1.06);
}

.flip-up-enter-active,
.flip-up-leave-active {
  transition: opacity 0.18s, transform 0.18s var(--ease-out);
}
.flip-up-enter-from {
  opacity: 0;
  transform: translateY(8px);
}
.flip-up-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}

/* Avatar Stage */
.avatar-stage {
  position: relative;
  width: 96px;
  height: 96px;
  margin-bottom: 12px;
}

.avatar-img {
  width: 100%;
  height: 100%;
  border-radius: 50%;
  object-fit: cover;
  border: 3px solid var(--c-primary-ring);
  padding: 3px;
  background: var(--c-card);
  transform-origin: bottom center;
  transition: transform var(--dur) var(--ease-spring), opacity var(--dur);
}

.avatar-status {
  position: absolute;
  right: 2px;
  bottom: 2px;
  width: 26px;
  height: 26px;
  border-radius: 50%;
  background: var(--c-card);
  border: 1px solid var(--c-border);
  display: grid;
  place-items: center;
  font-size: 13px;
  box-shadow: var(--shadow-card);
}

.avatar-bio-overlay {
  position: absolute;
  inset: -4px -18px;
  display: grid;
  place-items: center;
  padding: 8px;
  font-size: 12.5px;
  line-height: 1.55;
  color: var(--c-text-2);
  opacity: 0;
  filter: blur(4px);
  pointer-events: none;
  transition: opacity var(--dur), filter var(--dur);
}

.avatar-stage:hover .avatar-img,
.avatar-stage:hover .avatar-status {
  transform: scale(0);
  opacity: 0;
}

.avatar-stage:hover .avatar-bio-overlay {
  opacity: 1;
  filter: none;
}

.author-name {
  font-size: 19px;
  font-weight: 800;
  color: var(--c-text);
}

.author-tags {
  margin-top: 4px;
  font-size: 12px;
  color: var(--c-text-3);
}

/* Social Buttons */
.social-row {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  margin-top: 14px;
}

.social-btn {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  background: var(--c-bg-soft);
  color: var(--c-text-2);
  display: inline-grid;
  place-items: center;
  font-size: 14px;
  transition: transform var(--dur-fast) var(--ease-spring),
              background-color var(--dur-fast),
              color var(--dur-fast);
}

.social-btn:hover,
.social-btn.is-active {
  transform: translateY(-2px) scale(1.06);
  background: var(--c-primary);
  color: #fff;
}

.wechat-pop {
  width: 100%;
  margin-top: 12px;
  padding: 10px;
  border-radius: var(--r-sm);
  background: var(--c-bg-soft);
  text-align: center;
}

.wechat-pop img {
  width: 136px;
  height: 136px;
  margin: 0 auto 6px;
  border-radius: 8px;
  object-fit: cover;
}

.wechat-pop span {
  font-size: 11.5px;
  color: var(--c-text-2);
}

/* 3-Column Stats */
.stats-strip {
  width: 100%;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  margin-top: 16px;
  padding: 12px 4px;
  border-top: 1px dashed var(--c-border);
  border-bottom: 1px dashed var(--c-border);
}

.stats-cell {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
  transition: color var(--dur-fast), transform var(--dur-fast);
}

a.stats-cell:hover {
  color: var(--c-primary);
  transform: translateY(-1px);
}

.stats-cell strong {
  font-size: 17px;
  font-weight: 800;
  color: var(--c-text);
}

a.stats-cell:hover strong {
  color: var(--c-primary);
}

.stats-cell span {
  font-size: 11.5px;
  color: var(--c-text-3);
}

/* Notice */
.sider-notice {
  width: 100%;
  margin-top: 14px;
  padding: 10px 12px;
  border-radius: var(--r-sm);
  background: var(--c-bg-soft);
  text-align: left;
  font-size: 12.5px;
  color: var(--c-text-2);
  line-height: 1.6;
}

.sider-notice__hd {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-weight: 700;
  color: var(--c-text);
  margin-bottom: 4px;
  font-size: 12px;
}

.sider-notice__edit {
  color: var(--c-primary);
  font-size: 11px;
}

.sider-notice__body {
  font-size: 12.2px;
  line-height: 1.65;
  color: var(--c-text-2);
  word-break: break-word;
}

.sider-notice__body :deep(h1),
.sider-notice__body :deep(h2),
.sider-notice__body :deep(h3),
.sider-notice__body :deep(h4) {
  font-size: 13px;
  font-weight: 700;
  color: var(--c-text);
  margin: 8px 0 4px;
}

.sider-notice__body :deep(h1:first-child),
.sider-notice__body :deep(h2:first-child),
.sider-notice__body :deep(h3:first-child),
.sider-notice__body :deep(p:first-child) {
  margin-top: 0;
}

.sider-notice__body :deep(p) {
  margin: 4px 0;
}

.sider-notice__body :deep(ul),
.sider-notice__body :deep(ol) {
  padding-left: 16px;
  margin: 4px 0;
}

.sider-notice__body :deep(.md-anchor) {
  display: none;
}

.sider-notice__plain {
  white-space: pre-line;
  word-break: break-word;
}

/* Sider Nav Pills */
.sider-nav {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 5px;
  margin-top: 14px;
}

.sider-nav__item {
  height: 38px;
  padding: 0 14px;
  border-radius: var(--r-full);
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--c-text-2);
  transition: background-color var(--dur-fast), color var(--dur-fast), transform var(--dur-fast);
}

.sider-nav__item:hover {
  background: var(--c-primary-soft);
  color: var(--c-primary);
  transform: translateX(2px);
}

.sider-nav__item.is-active {
  background: var(--c-primary-grad);
  color: #fff;
  box-shadow: 0 6px 14px -4px rgba(200, 100, 40, 0.35);
}

/* TOC Rail */
.sider-subhead {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 1px dashed var(--c-border);
  font-size: 13px;
  font-weight: 700;
  color: var(--c-text);
}

.sider-subhead small {
  font-family: var(--font-mono);
  color: var(--c-primary);
  font-size: 12px;
}

.toc-rail {
  position: relative;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding-left: 14px;
}

.toc-rail::before {
  content: '';
  position: absolute;
  left: 4px;
  top: 8px;
  bottom: 8px;
  width: 1.5px;
  background: var(--c-border);
}

.toc-item {
  position: relative;
  display: flex;
  align-items: baseline;
  gap: 7px;
  padding: 6px 10px;
  border-radius: var(--r-sm);
  cursor: pointer;
  font-size: 13px;
  line-height: 1.45;
  color: var(--c-text-2);
  transition: background-color var(--dur-fast), color var(--dur-fast);
}

.toc-item--lv3 {
  padding-left: 20px;
  font-size: 12.5px;
}
.toc-item--lv4 {
  padding-left: 30px;
  font-size: 12px;
}

.toc-dot {
  position: absolute;
  left: -13px;
  top: 12px;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--c-card);
  border: 1.5px solid var(--c-border);
  transition: transform var(--dur-fast), background-color var(--dur-fast), border-color var(--dur-fast);
}

.toc-item:hover {
  color: var(--c-primary);
  background: var(--c-primary-soft);
}

.toc-item.is-read {
  opacity: 0.62;
}

.toc-item.is-active {
  background: var(--c-primary-soft);
  color: var(--c-primary);
  font-weight: 700;
}

.toc-item.is-active .toc-dot {
  background: var(--c-primary);
  border-color: var(--c-primary);
  transform: scale(1.35);
  box-shadow: 0 0 0 3px var(--c-primary-ring);
}

.toc-num {
  font-family: var(--font-mono);
  font-size: 11px;
  opacity: 0.65;
  flex-shrink: 0;
}

.toc-text {
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

/* Series Rail */
.series-cat-link {
  color: var(--c-primary);
}
.series-cat-link:hover {
  text-decoration: underline;
}

.series-rail {
  position: relative;
  list-style: none;
  padding-left: 14px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.series-rail::before {
  content: '';
  position: absolute;
  left: 4px;
  top: 10px;
  bottom: 10px;
  width: 1.5px;
  background: var(--c-border);
}

.series-link {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 7px 10px;
  border-radius: var(--r-sm);
  transition: background-color var(--dur-fast), color var(--dur-fast);
}

.series-link:hover {
  background: var(--c-primary-soft);
  color: var(--c-primary);
}

.series-dot {
  position: absolute;
  left: -13px;
  top: 13px;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--c-card);
  border: 1.5px solid var(--c-border);
}

.series-item.is-current .series-link {
  background: var(--c-primary-soft);
  color: var(--c-primary);
  font-weight: 700;
}

.series-item.is-current .series-dot {
  background: var(--c-primary);
  border-color: var(--c-primary);
  box-shadow: 0 0 0 3px var(--c-primary-ring);
}

.series-index {
  font-family: var(--font-mono);
  font-size: 10.5px;
  color: var(--c-text-3);
}

.series-title {
  font-size: 13px;
  line-height: 1.4;
}

.sider-empty {
  padding: 28px 10px;
  text-align: center;
  color: var(--c-text-3);
  font-size: 12.5px;
}
.sider-empty span {
  display: block;
  font-size: 22px;
  margin-bottom: 6px;
}

/* Bottom Series Tick-Mark Ruler */
.series-ruler {
  padding: 12px 14px;
  flex-shrink: 0;
}

.series-ruler__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  margin-bottom: 8px;
}

.series-ruler__cat {
  font-weight: 700;
  color: var(--c-primary);
}

.series-ruler__pos {
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--c-text-3);
}

.series-ruler__bar {
  display: flex;
  align-items: center;
  gap: 6px;
}

.ruler-nav {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: var(--c-bg-soft);
  font-size: 15px;
  font-weight: 700;
  color: var(--c-text-2);
  display: grid;
  place-items: center;
}
.ruler-nav:hover:not(:disabled) {
  background: var(--c-primary);
  color: #fff;
}
.ruler-nav:disabled {
  opacity: 0.35;
  cursor: not-allowed;
}

.ruler-ticks {
  flex: 1;
  height: 22px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 2px;
  padding: 0 4px;
}

.ruler-tick {
  flex: 1;
  height: 100%;
  display: grid;
  place-items: center;
}

.ruler-tick span {
  width: 2px;
  height: 8px;
  border-radius: 2px;
  background: var(--c-border);
  transition: height var(--dur-fast) var(--ease-spring), background-color var(--dur-fast);
}

.ruler-tick:hover span {
  height: 14px;
  background: var(--c-sea);
}

.ruler-tick.is-active span {
  width: 3px;
  height: 18px;
  background: var(--c-primary);
}
</style>
