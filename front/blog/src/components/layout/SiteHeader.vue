<template>
  <header
    class="site-header"
    :class="{
      'is-top': isAtTop,
      'is-floating': !isAtTop,
      'is-hidden': shouldHideDesktop,
      'is-light-hero': isAtTop && isLightBannerText,
    }"
  >
    <div class="site-header__inner">
      <!-- Mobile Hamburger -->
      <button
        class="nav-icon-btn mobile-only"
        type="button"
        aria-label="打开菜单"
        @click="drawerOpen = true"
      >
        ☰
      </button>

      <!-- Brand Logo -->
      <router-link to="/" class="brand" @click="handleLogoClick">
        <span class="brand__mark" :class="{ 'is-rainbow': rainbowBurst }">✦</span>
        <span class="brand__stack">
          <span class="brand__name">BigSmartie</span>
          <span class="brand__home">返回首页</span>
        </span>
      </router-link>

      <!-- Desktop Center Nav (Koharu Pill Items + Dropdown) -->
      <nav class="nav-center desktop-only" aria-label="主导航">
        <router-link to="/" class="nav-link" exact-active-class="is-active">
          <span>首页</span>
        </router-link>

        <div class="nav-group">
          <button
            type="button"
            class="nav-link"
            :class="{ 'is-active': ['/categories', '/archives'].includes(route.path) }"
          >
            <span>文章</span>
            <small class="caret">▾</small>
          </button>
          <div class="nav-dropdown">
            <router-link to="/categories" active-class="is-active">📂 分类专栏</router-link>
            <router-link to="/archives" active-class="is-active">🗓 时间归档</router-link>
          </div>
        </div>

        <router-link to="/n/friends" class="nav-link" active-class="is-active">
          <span>友链</span>
        </router-link>

        <router-link to="/n/about" class="nav-link" active-class="is-active">
          <span>关于</span>
        </router-link>
      </nav>

      <!-- Mobile Reading Progress & Chapter Title (blog.cosine.ren style) -->
      <button
        v-if="showMobileReaderBar"
        type="button"
        class="mobile-reader-bar mobile-only"
        @click="mobileTocOpen = !mobileTocOpen"
      >
        <svg class="progress-ring" viewBox="0 0 28 28">
          <circle class="progress-ring__bg" cx="14" cy="14" r="11" />
          <circle
            class="progress-ring__bar"
            cx="14"
            cy="14"
            r="11"
            :stroke-dasharray="69.1"
            :stroke-dashoffset="69.1 - (69.1 * percent) / 100"
          />
        </svg>
        <span class="mobile-reader-bar__title">
          {{ activeHeadingText || activeNode?.title }}
        </span>
        <span v-if="tocItems.length" class="mobile-reader-bar__caret">▾</span>
      </button>

      <!-- Right Actions -->
      <div class="nav-actions">
        <button
          v-magnetic
          type="button"
          class="search-pill"
          title="搜索文章 (Ctrl K)"
          @click="$emit('open-search')"
        >
          <span>🔍</span>
          <span class="search-pill__text">搜索</span>
          <kbd class="search-pill__kbd">⌘K</kbd>
        </button>

        <button
          v-magnetic
          type="button"
          class="nav-icon-btn"
          :title="theme === 'dark' ? '切换为阳光白沙（亮色）' : '切换为月夜深海（暗色）'"
          @click="toggleTheme($event)"
        >
          {{ theme === 'dark' ? '☀' : '☾' }}
        </button>

        <button
          v-if="userStore.isLoggedIn && userStore.isGod"
          v-magnetic
          type="button"
          class="nav-icon-btn nav-icon-btn--accent"
          title="写新文章"
          @click="$router.push('/admin/editor/new')"
        >
          ＋
        </button>

        <template v-if="userStore.isLoggedIn">
          <div class="user-chip" :title="userStore.isGod ? '博主 (God Mode)' : '已登录访客'">
            <img :src="userStore.userInfo.avatar" alt="avatar" class="user-chip__avatar" />
            <button type="button" class="user-chip__logout" title="退出登录" @click="handleLogout">
              退出
            </button>
          </div>
        </template>
        <a v-else :href="giteeAuthUrl" class="login-pill">登录</a>
      </div>
    </div>

    <!-- Mobile Expandable TOC Sheet -->
    <Transition name="fade-drop">
      <div v-if="mobileTocOpen && tocItems.length" class="mobile-toc-panel mobile-only">
        <div class="mobile-toc-panel__hd">
          <strong>文章目录</strong>
          <span>{{ percent }}%</span>
        </div>
        <ul class="mobile-toc-list">
          <li
            v-for="(item, idx) in tocItems"
            :key="item.id"
            :class="[`lv-${item.level}`, { 'is-active': item.id === activeHeadingId }]"
            @click="jumpMobileHeading(item.id)"
          >
            <span class="num">{{ String(idx + 1).padStart(2, '0') }}</span>
            <span>{{ item.text }}</span>
          </li>
        </ul>
      </div>
    </Transition>
  </header>

  <!-- Mobile Navigation Drawer -->
  <Teleport to="body">
    <Transition name="drawer">
      <div v-if="drawerOpen" class="drawer-mask" @click.self="drawerOpen = false">
        <aside class="drawer-sheet">
          <div class="drawer-sheet__top">
            <div class="drawer-author">
              <img src="/favicon.png" alt="BigSmartie" />
              <div>
                <strong>BigSmartie</strong>
                <p>潮起潮落，代码与长期主义</p>
              </div>
            </div>
            <button type="button" class="drawer-close" @click="drawerOpen = false">×</button>
          </div>

          <div class="drawer-stats">
            <router-link to="/archives" @click="drawerOpen = false">
              <strong>{{ stats.postCount }}</strong>
              <span>文章</span>
            </router-link>
            <router-link to="/categories" @click="drawerOpen = false">
              <strong>{{ stats.categoryCount }}</strong>
              <span>分类</span>
            </router-link>
            <div>
              <strong>{{ stats.totalViews }}</strong>
              <span>阅读</span>
            </div>
          </div>

          <nav class="drawer-nav">
            <router-link
              v-for="(link, index) in mobileLinks"
              :key="link.to"
              :to="link.to"
              class="drawer-item"
              :style="{ '--i': index }"
              exact-active-class="is-active"
              @click="drawerOpen = false"
            >
              <span>{{ link.icon }}</span>
              <span>{{ link.label }}</span>
            </router-link>
          </nav>
        </aside>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useScroll } from '@/composables/useScroll'
import { useFunPrefs } from '@/composables/useFunPrefs'
import { useArticleState } from '@/composables/useArticleState'
import { usePosts } from '@/composables/usePosts'
import { useUserStore } from '@/store/user'
import { getGiteeAuthUrl } from '@/utils/auth'

defineEmits(['open-search'])

const route = useRoute()
const userStore = useUserStore()
const { y, direction, percent } = useScroll()
const { theme, activeSkyPhase, toggleTheme } = useFunPrefs()
const { activeNode, tocItems, activeHeadingId, activeHeadingText, scrollToHeading } = useArticleState()
const { stats } = usePosts()

const giteeAuthUrl = getGiteeAuthUrl()
const drawerOpen = ref(false)
const mobileTocOpen = ref(false)

// Easter egg: 5 rapid clicks on logo
let clickCount = 0
let clickTimer = null
const rainbowBurst = ref(false)

function handleLogoClick() {
  clickCount++
  clearTimeout(clickTimer)
  clickTimer = setTimeout(() => {
    clickCount = 0
  }, 800)
  if (clickCount >= 5) {
    clickCount = 0
    rainbowBurst.value = true
    setTimeout(() => {
      rainbowBurst.value = false
    }, 3000)
  }
}

const isAtTop = computed(() => y.value < 56)

// Over dark hero/banner, use crisp white text; over daytime pastel sky on Home, dark brown unless night
const isLightBannerText = computed(() => {
  if (route.name === 'Home') {
    return activeSkyPhase.value === 'night'
  }
  if (route.name === 'NodeDetail') {
    return Boolean(activeNode.value) || route.params.slug === 'about'
  }
  return ['Categories', 'Archives', 'Search'].includes(route.name)
})

const shouldHideDesktop = computed(() => {
  if (mobileTocOpen.value) return false
  return y.value > 280 && direction.value === 'down'
})

const showMobileReaderBar = computed(() => {
  return route.name === 'NodeDetail' && y.value > 200 && Boolean(activeNode.value)
})

const mobileLinks = [
  { to: '/', label: '首页', icon: '🏠' },
  { to: '/categories', label: '文章分类', icon: '📂' },
  { to: '/archives', label: '时间归档', icon: '🗓' },
  { to: '/n/friends', label: '友情链接', icon: '🔗' },
  { to: '/n/about', label: '关于博主', icon: '✦' },
]

function jumpMobileHeading(id) {
  mobileTocOpen.value = false
  scrollToHeading(id)
}

function handleLogout() {
  userStore.logout()
  window.location.reload()
}

watch(
  () => route.fullPath,
  () => {
    drawerOpen.value = false
    mobileTocOpen.value = false
  },
)
</script>

<style scoped>
.site-header {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 60;
  padding: 0 16px;
  transition: transform 0.32s var(--ease-out), padding 0.3s var(--ease-out);
}

.site-header.is-floating {
  padding-top: 10px;
}

.site-header.is-hidden {
  transform: translateY(-110%);
}

.site-header__inner {
  max-width: var(--container);
  height: var(--nav-h);
  margin: 0 auto;
  padding: 0 18px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  border-radius: var(--r-full);
  border: 1px solid transparent;
  transition: background-color var(--dur) var(--ease-out),
              border-color var(--dur) var(--ease-out),
              box-shadow var(--dur) var(--ease-out),
              max-width var(--dur) var(--ease-out),
              color var(--dur-fast);
}

.site-header.is-floating .site-header__inner {
  max-width: 1120px;
  height: 54px;
  background: var(--c-card-translucent);
  border-color: var(--c-border);
  box-shadow: var(--shadow-float);
  backdrop-filter: saturate(180%) blur(14px);
  -webkit-backdrop-filter: saturate(180%) blur(14px);
}

.site-header.is-light-hero .site-header__inner {
  color: #fff;
  text-shadow: 0 1px 8px rgba(0, 0, 0, 0.28);
}

/* Brand */
.brand {
  display: inline-flex;
  align-items: center;
  gap: 9px;
  font-weight: 800;
  font-size: 18px;
  letter-spacing: -0.01em;
}

.brand__mark {
  display: inline-grid;
  place-items: center;
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: var(--c-primary-grad);
  color: #fff;
  font-size: 14px;
  text-shadow: none;
  transition: transform 0.38s var(--ease-spring);
}

.brand:hover .brand__mark {
  transform: rotate(180deg) scale(1.08);
}

.brand__mark.is-rainbow {
  animation: rainbow-spin 0.6s linear infinite;
}

@keyframes rainbow-spin {
  to {
    transform: rotate(360deg);
    filter: hue-rotate(360deg);
  }
}

.brand__stack {
  position: relative;
  height: 24px;
  overflow: hidden;
  display: inline-grid;
  align-items: center;
}

.brand__name,
.brand__home {
  grid-area: 1 / 1;
  transition: transform 0.26s var(--ease-out), opacity 0.22s;
}

.brand__home {
  transform: translateY(24px);
  opacity: 0;
  font-size: 14px;
  color: var(--c-primary);
  text-shadow: none;
}

.site-header.is-light-hero .brand__home {
  color: #fff;
}

.brand:hover .brand__name {
  transform: translateY(-24px);
  opacity: 0;
}

.brand:hover .brand__home {
  transform: translateY(0);
  opacity: 1;
}

/* Center Nav */
.nav-center {
  display: flex;
  align-items: center;
  gap: 6px;
}

.nav-link {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 36px;
  padding: 0 15px;
  border-radius: var(--r-full);
  font-size: 14px;
  font-weight: 600;
  transition: background-color var(--dur-fast), color var(--dur-fast);
}

.nav-link:hover {
  background: var(--c-primary-soft);
  color: var(--c-primary);
}

.site-header.is-light-hero .nav-link:hover {
  background: rgba(255, 255, 255, 0.18);
  color: #fff;
}

.nav-link.is-active {
  background: var(--c-primary-soft);
  color: var(--c-primary);
}

.site-header.is-light-hero .nav-link.is-active {
  background: rgba(255, 255, 255, 0.22);
  color: #fff;
}

.caret {
  font-size: 11px;
  opacity: 0.75;
}

/* Dropdown */
.nav-group {
  position: relative;
}

.nav-dropdown {
  position: absolute;
  top: calc(100% + 8px);
  left: 50%;
  display: flex;
  gap: 4px;
  padding: 6px;
  background: var(--c-card);
  color: var(--c-text);
  text-shadow: none;
  border: 1px solid var(--c-border);
  border-radius: var(--r-full);
  box-shadow: var(--shadow-float);
  white-space: nowrap;
  opacity: 0;
  pointer-events: none;
  transform: translate(-50%, -6px) scale(0.94);
  transform-origin: top center;
  transition: opacity var(--dur-fast), transform var(--dur-fast) var(--ease-out);
}

.nav-dropdown::before {
  content: '';
  position: absolute;
  inset: -12px 0 auto;
  height: 12px;
}

.nav-group:hover .nav-dropdown,
.nav-group:focus-within .nav-dropdown {
  opacity: 1;
  pointer-events: auto;
  transform: translate(-50%, 0) scale(1);
}

.nav-dropdown a {
  padding: 6px 14px;
  border-radius: var(--r-full);
  font-size: 13px;
  font-weight: 600;
  transition: background-color var(--dur-fast), color var(--dur-fast);
}

.nav-dropdown a:hover,
.nav-dropdown a.is-active {
  background: var(--c-primary-grad);
  color: #fff;
}

/* Right Actions */
.nav-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.search-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 34px;
  padding: 0 12px;
  border-radius: var(--r-full);
  background: rgba(150, 135, 110, 0.12);
  border: 1px solid transparent;
  font-size: 13px;
  font-weight: 600;
  transition: background-color var(--dur-fast), border-color var(--dur-fast);
}

.site-header.is-light-hero .search-pill {
  background: rgba(255, 255, 255, 0.18);
  color: #fff;
}

.search-pill:hover {
  border-color: var(--c-primary);
  background: var(--c-primary-soft);
}

.search-pill__kbd {
  padding: 1px 6px;
  border-radius: 6px;
  font-family: var(--font-mono);
  font-size: 11px;
  opacity: 0.72;
  background: rgba(0, 0, 0, 0.06);
}

.nav-icon-btn {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  display: inline-grid;
  place-items: center;
  font-size: 15px;
  background: rgba(150, 135, 110, 0.12);
  transition: background-color var(--dur-fast), color var(--dur-fast), transform var(--dur-fast);
}

.site-header.is-light-hero .nav-icon-btn {
  background: rgba(255, 255, 255, 0.18);
  color: #fff;
}

.nav-icon-btn:hover {
  background: var(--c-primary-soft);
  color: var(--c-primary);
}

.nav-icon-btn--accent {
  background: var(--c-primary-grad);
  color: #fff !important;
  font-weight: 800;
}

.user-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px 3px 3px;
  border-radius: var(--r-full);
  background: rgba(150, 135, 110, 0.14);
}

.user-chip__avatar {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  object-fit: cover;
}

.user-chip__logout {
  font-size: 12px;
  font-weight: 600;
  opacity: 0.85;
}
.user-chip__logout:hover {
  color: var(--c-danger);
}

.login-pill {
  height: 32px;
  padding: 0 13px;
  border-radius: var(--r-full);
  display: inline-flex;
  align-items: center;
  font-size: 13px;
  font-weight: 700;
  background: var(--c-primary-grad);
  color: #fff;
  text-shadow: none;
}

/* Mobile Reader Bar */
.mobile-reader-bar {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 10px;
  border-radius: var(--r-full);
  background: var(--c-bg-soft);
  color: var(--c-text);
  text-shadow: none;
}

.progress-ring {
  width: 22px;
  height: 22px;
  flex-shrink: 0;
  transform: rotate(-90deg);
}
.progress-ring__bg {
  fill: none;
  stroke: var(--c-border);
  stroke-width: 3;
}
.progress-ring__bar {
  fill: none;
  stroke: var(--c-primary);
  stroke-width: 3;
  stroke-linecap: round;
  transition: stroke-dashoffset 0.2s;
}

.mobile-reader-bar__title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 12.5px;
  font-weight: 700;
  text-align: left;
}

.mobile-toc-panel {
  max-width: 560px;
  margin: 8px auto 0;
  padding: 14px;
  border-radius: var(--r-md);
  background: var(--c-card);
  border: 1px solid var(--c-border);
  box-shadow: var(--shadow-float);
  max-height: 60vh;
  overflow-y: auto;
}

.mobile-toc-panel__hd {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: var(--c-text-3);
  margin-bottom: 8px;
  padding: 0 6px;
}

.mobile-toc-list {
  list-style: none;
  display: grid;
  gap: 4px;
}

.mobile-toc-list li {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-radius: var(--r-sm);
  font-size: 13px;
  color: var(--c-text-2);
}

.mobile-toc-list li.lv-3 {
  padding-left: 24px;
}

.mobile-toc-list li.is-active {
  background: var(--c-primary-soft);
  color: var(--c-primary);
  font-weight: 700;
}

.mobile-toc-list .num {
  font-family: var(--font-mono);
  font-size: 11px;
  opacity: 0.65;
}

/* Mobile Drawer */
.drawer-mask {
  position: fixed;
  inset: 0;
  z-index: 200;
  background: rgba(15, 18, 26, 0.45);
  backdrop-filter: blur(4px);
  display: flex;
  justify-content: flex-end;
}

.drawer-sheet {
  width: min(300px, 84vw);
  height: 100%;
  background: var(--c-card);
  border-left: 1px solid var(--c-border);
  padding: 22px 18px;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.drawer-sheet__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.drawer-author {
  display: flex;
  align-items: center;
  gap: 12px;
}

.drawer-author img {
  width: 46px;
  height: 46px;
  border-radius: 50%;
  border: 2px solid var(--c-primary);
}

.drawer-author p {
  font-size: 12px;
  color: var(--c-text-3);
}

.drawer-close {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: var(--c-bg-soft);
  font-size: 20px;
}

.drawer-stats {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  padding: 12px;
  border-radius: var(--r-md);
  background: var(--c-bg-soft);
  text-align: center;
}

.drawer-stats strong {
  display: block;
  font-size: 18px;
  color: var(--c-text);
}

.drawer-stats span {
  font-size: 12px;
  color: var(--c-text-3);
}

.drawer-nav {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.drawer-item {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 42px;
  padding: 0 14px;
  border-radius: var(--r-full);
  font-weight: 600;
  color: var(--c-text-2);
}

.drawer-item.is-active {
  background: var(--c-primary-grad);
  color: #fff;
}

.drawer-enter-active,
.drawer-leave-active {
  transition: opacity 0.28s var(--ease-out);
}
.drawer-enter-active .drawer-sheet,
.drawer-leave-active .drawer-sheet {
  transition: transform 0.3s var(--ease-out);
}
.drawer-enter-from,
.drawer-leave-to {
  opacity: 0;
}
.drawer-enter-from .drawer-sheet,
.drawer-leave-to .drawer-sheet {
  transform: translateX(100%);
}

.fade-drop-enter-active,
.fade-drop-leave-active {
  transition: opacity 0.2s, transform 0.2s var(--ease-out);
}
.fade-drop-enter-from,
.fade-drop-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}

.mobile-only {
  display: none;
}

@media (max-width: 768px) {
  .desktop-only,
  .search-pill__text,
  .search-pill__kbd {
    display: none;
  }
  .mobile-only {
    display: inline-flex;
  }
  .mobile-toc-panel.mobile-only {
    display: block;
  }
  .brand__name {
    font-size: 16px;
  }
  .show-reader-hide-brand {
    display: none;
  }
}
</style>
