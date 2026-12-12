<template>
  <header class="site-header" :class="{ 'is-scrolled': y > 8 }">
    <div class="site-header__inner">
      <!-- Brand Wordmark -->
      <router-link to="/" class="brand">
        <span class="brand__title">BigSmartie</span>
        <span class="brand__sub">Journal</span>
      </router-link>

      <!-- Desktop Primary Navigation -->
      <nav class="nav-links desktop-only" aria-label="主导航">
        <router-link to="/" class="nav-link" exact-active-class="is-active">主页</router-link>
        <router-link to="/posts" class="nav-link" active-class="is-active">文章</router-link>
        <router-link to="/categories" class="nav-link" active-class="is-active">专栏</router-link>
        <router-link to="/archives" class="nav-link" active-class="is-active">归档</router-link>
        <router-link to="/n/friends" class="nav-link" active-class="is-active">友链</router-link>
        <router-link to="/n/about" class="nav-link" active-class="is-active">关于</router-link>
      </nav>

      <!-- Mobile Reading Progress & TOC Trigger -->
      <button
        v-if="showMobileReaderBar"
        type="button"
        class="mobile-toc-trigger mobile-toc-only"
        @click="mobileTocOpen = !mobileTocOpen"
      >
        <span class="mobile-toc-trigger__pct mono-num">{{ percent }}%</span>
        <span class="mobile-toc-trigger__text">{{ activeHeadingText || activeNode?.title }}</span>
      </button>

      <!-- Right Utility Actions -->
      <div class="nav-utils">
        <button
          type="button"
          class="util-btn util-search"
          title="搜索文章 (Ctrl+K)"
          @click="$emit('open-search')"
        >
          <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.6">
            <circle cx="11" cy="11" r="7" />
            <path d="M20 20l-3.5-3.5" stroke-linecap="round" />
          </svg>
          <span class="util-search__label">搜索</span>
          <kbd class="util-search__kbd">⌘K</kbd>
        </button>

        <button
          type="button"
          class="util-icon"
          :title="theme === 'dark' ? '切换浅色纸面' : '切换深色暗室'"
          :aria-label="theme === 'dark' ? '切换浅色' : '切换深色'"
          @click="toggleTheme"
        >
          <svg v-if="theme === 'dark'" viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.6">
            <circle cx="12" cy="12" r="4.5" />
            <path d="M12 2.5v2M12 19.5v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2.5 12h2M19.5 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" stroke-linecap="round" />
          </svg>
          <svg v-else viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.6">
            <path d="M20 14.5A8.5 8.5 0 0 1 9.5 4a8.5 8.5 0 1 0 10.5 10.5Z" stroke-linejoin="round" />
          </svg>
        </button>

        <router-link
          v-if="userStore.isLoggedIn && userStore.isGod"
          to="/admin/editor/new"
          class="util-text util-text--accent desktop-only"
        >
          写作
        </router-link>

        <template v-if="userStore.isLoggedIn">
          <div class="user-menu desktop-only">
            <img :src="userStore.userInfo.avatar || '/favicon.png'" alt="avatar" class="user-avatar" />
            <button type="button" class="util-text" @click="handleLogout">退出</button>
          </div>
        </template>
        <a v-else :href="giteeAuthUrl" class="util-text desktop-only">登录</a>

        <!-- Mobile Menu Button -->
        <button
          type="button"
          class="util-icon mobile-only"
          aria-label="打开菜单"
          @click="drawerOpen = true"
        >
          <svg viewBox="0 0 24 24" width="17" height="17" fill="none" stroke="currentColor" stroke-width="1.6">
            <path d="M4 7h16M4 12h16M4 17h16" stroke-linecap="round" />
          </svg>
        </button>
      </div>
    </div>

    <!-- Mobile Article TOC Panel -->
    <Transition name="fade">
      <div v-if="mobileTocOpen && tocItems.length" class="mobile-toc-sheet mobile-toc-only">
        <div class="mobile-toc-sheet__hd">
          <span>目录</span>
          <span class="mono-num">{{ percent }}%</span>
        </div>
        <ul class="mobile-toc-list">
          <li
            v-for="(item, idx) in tocItems"
            :key="item.id"
            :class="[`lv-${item.level}`, { 'is-active': item.id === activeHeadingId }]"
            @click="jumpMobileHeading(item.id)"
          >
            <span class="mono-num">{{ String(idx + 1).padStart(2, '0') }}</span>
            <span>{{ item.text }}</span>
          </li>
        </ul>
      </div>
    </Transition>
  </header>

  <!-- Mobile Navigation Sheet -->
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="drawerOpen" class="drawer-mask" @click.self="drawerOpen = false">
        <aside class="drawer-panel">
          <div class="drawer-top">
            <span class="brand__title">BigSmartie</span>
            <button type="button" class="util-icon" aria-label="关闭菜单" @click="drawerOpen = false">
              <svg viewBox="0 0 24 24" width="17" height="17" fill="none" stroke="currentColor" stroke-width="1.6">
                <path d="M6 6l12 12M18 6L6 18" stroke-linecap="round" />
              </svg>
            </button>
          </div>

          <nav class="drawer-nav" aria-label="移动端导航">
            <router-link to="/" exact-active-class="is-active" @click="drawerOpen = false">主页</router-link>
            <router-link to="/posts" active-class="is-active" @click="drawerOpen = false">文章</router-link>
            <router-link to="/categories" active-class="is-active" @click="drawerOpen = false">专栏</router-link>
            <router-link to="/archives" active-class="is-active" @click="drawerOpen = false">归档</router-link>
            <router-link to="/n/friends" active-class="is-active" @click="drawerOpen = false">友链</router-link>
            <router-link to="/n/about" active-class="is-active" @click="drawerOpen = false">关于</router-link>
          </nav>

          <div class="drawer-foot">
            <div class="drawer-palettes">
              <span class="drawer-label">纸面色调</span>
              <div class="swatch-row">
                <button
                  v-for="p in palettes"
                  :key="p.id"
                  type="button"
                  class="swatch-dot"
                  :class="{ 'is-active': palette === p.id }"
                  :style="{ '--swatch': `linear-gradient(135deg, ${p.stops[0]}, ${p.stops[2]}, ${p.stops[3]})` }"
                  :title="`${p.index}/10 ${p.label} · ${p.en}`"
                  @click="setPalette(p.id)"
                ></button>
              </div>
            </div>

            <div class="drawer-account">
              <router-link
                v-if="userStore.isLoggedIn && userStore.isGod"
                to="/admin/editor/new"
                class="btn btn--primary btn--sm"
                @click="drawerOpen = false"
              >
                写新文章
              </router-link>
              <button v-if="userStore.isLoggedIn" type="button" class="btn btn--sm" @click="handleLogout">
                退出登录
              </button>
              <a v-else :href="giteeAuthUrl" class="btn btn--sm">Gitee 登录</a>
            </div>
          </div>
        </aside>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useScroll } from '@/composables/useScroll'
import { useTheme } from '@/composables/useTheme'
import { useArticleState } from '@/composables/useArticleState'
import { useUserStore } from '@/store/user'
import { getGiteeAuthUrl } from '@/utils/auth'

defineEmits(['open-search'])

const route = useRoute()
const userStore = useUserStore()
const { y, percent } = useScroll()
const { theme, palette, palettes, toggleTheme, setPalette } = useTheme()
const { activeNode, tocItems, activeHeadingId, activeHeadingText, scrollToHeading } = useArticleState()

const giteeAuthUrl = getGiteeAuthUrl()
const drawerOpen = ref(false)
const mobileTocOpen = ref(false)

const showMobileReaderBar = computed(() => {
  return route.name === 'NodeDetail' && y.value > 180 && Boolean(activeNode.value) && tocItems.value.length > 0
})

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
  position: sticky;
  top: 0;
  z-index: 60;
  background: var(--c-header-bg);
  backdrop-filter: blur(18px) saturate(112%);
  -webkit-backdrop-filter: blur(18px) saturate(112%);
  border-bottom: 1px solid var(--c-border);
  transition: background-color 0.28s var(--ease), border-color 0.28s var(--ease);
}

.site-header__inner {
  max-width: var(--container);
  height: var(--nav-h);
  margin: 0 auto;
  padding: 0 28px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
}

/* Brand */
.brand {
  display: inline-flex;
  align-items: baseline;
  gap: 8px;
  flex-shrink: 0;
}

.brand__title {
  font-family: var(--font-serif);
  font-size: 21px;
  font-weight: 500;
  letter-spacing: -0.015em;
  color: var(--c-text);
}

.brand__sub {
  font-family: var(--font-serif);
  font-style: italic;
  font-size: 14px;
  color: var(--c-text-3);
}

/* Nav Links */
.nav-links {
  display: flex;
  align-items: center;
  gap: 26px;
}

.nav-link {
  position: relative;
  font-size: 14px;
  color: var(--c-text-2);
  padding: 4px 0;
  transition: color var(--dur-fast) var(--ease);
}

.nav-link::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  bottom: -1px;
  height: 1px;
  background: var(--c-accent);
  transform: scaleX(0);
  transform-origin: left;
  transition: transform 0.24s var(--ease);
}

.nav-link:hover,
.nav-link.is-active {
  color: var(--c-text);
}

.nav-link.is-active::after {
  transform: scaleX(1);
}

/* Utilities */
.nav-utils {
  display: flex;
  align-items: center;
  gap: 12px;
}

.util-btn {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: 30px;
  padding: 0 10px;
  border-radius: var(--r-sm);
  border: 1px solid var(--c-border);
  color: var(--c-text-2);
  font-size: 12.5px;
  transition: border-color var(--dur-fast), color var(--dur-fast);
}

.util-btn:hover {
  border-color: var(--c-text-3);
  color: var(--c-text);
}

.util-search__kbd {
  font-family: var(--font-mono);
  font-size: 10.5px;
  color: var(--c-text-3);
}

.util-icon {
  width: 30px;
  height: 30px;
  display: inline-grid;
  place-items: center;
  border-radius: var(--r-sm);
  color: var(--c-text-2);
  transition: color var(--dur-fast), background-color var(--dur-fast);
}

.util-icon:hover {
  color: var(--c-text);
  background: var(--c-bg-hover);
}

.util-text {
  font-size: 13px;
  color: var(--c-text-2);
  transition: color var(--dur-fast);
}

.util-text:hover {
  color: var(--c-text);
}

.util-text--accent {
  color: var(--c-accent);
}

.util-text--accent:hover {
  color: var(--c-accent-hover);
}

.user-menu {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding-left: 8px;
  border-left: 1px solid var(--c-border);
}

.user-avatar {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  object-fit: cover;
  border: 1px solid var(--c-border);
}

/* Mobile Reader TOC Trigger */
.mobile-toc-trigger {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 10px;
  border: 1px solid var(--c-border);
  border-radius: var(--r-sm);
  background: var(--c-surface);
  text-align: left;
}

.mobile-toc-trigger__pct {
  font-size: 11px;
  color: var(--c-accent);
  flex-shrink: 0;
}

.mobile-toc-trigger__text {
  font-size: 12px;
  color: var(--c-text-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.mobile-toc-sheet {
  border-top: 1px solid var(--c-border);
  background: var(--c-surface);
  padding: 12px 20px 16px;
  max-height: 55vh;
  overflow-y: auto;
}

.mobile-toc-sheet__hd {
  display: flex;
  justify-content: space-between;
  font-family: var(--font-mono);
  font-size: 11px;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: var(--c-text-3);
  margin-bottom: 10px;
}

.mobile-toc-list {
  list-style: none;
  display: grid;
  gap: 2px;
}

.mobile-toc-list li {
  display: flex;
  align-items: baseline;
  gap: 10px;
  padding: 6px 0;
  font-size: 13px;
  color: var(--c-text-2);
  cursor: pointer;
}

.mobile-toc-list li.lv-3 {
  padding-left: 16px;
}

.mobile-toc-list li.is-active {
  color: var(--c-accent);
}

.mobile-toc-list .mono-num {
  font-size: 11px;
  color: var(--c-text-3);
}

/* Mobile Drawer */
.drawer-mask {
  position: fixed;
  inset: 0;
  z-index: 200;
  background: rgba(18, 16, 14, 0.42);
  display: flex;
  justify-content: flex-end;
}

.drawer-panel {
  width: min(300px, 84vw);
  height: 100%;
  background: var(--c-bg);
  border-left: 1px solid var(--c-border);
  padding: 20px 24px 28px;
  display: flex;
  flex-direction: column;
}

.drawer-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-bottom: 16px;
  border-bottom: 1px solid var(--c-border);
}

.drawer-nav {
  display: flex;
  flex-direction: column;
  margin-top: 12px;
}

.drawer-nav a {
  padding: 13px 0;
  border-bottom: 1px solid var(--c-border-soft);
  font-family: var(--font-serif);
  font-size: 18px;
  color: var(--c-text-2);
}

.drawer-nav a.is-active {
  color: var(--c-accent);
}

.drawer-foot {
  margin-top: auto;
  padding-top: 20px;
  border-top: 1px solid var(--c-border);
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.drawer-palettes {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.drawer-label {
  font-family: var(--font-mono);
  font-size: 11px;
  letter-spacing: 0.1em;
  color: var(--c-text-3);
}

.swatch-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.swatch-dot {
  width: 14px;
  height: 14px;
  border-radius: 50%;
  background: var(--swatch);
  border: 1px solid var(--c-border);
}

.swatch-dot.is-active {
  outline: 1.5px solid var(--c-text);
  outline-offset: 2px;
}

.drawer-account {
  display: flex;
  gap: 8px;
}

.mobile-only {
  display: none;
}

.mobile-toc-only {
  display: none;
}

@media (max-width: 900px) {
  .mobile-toc-only {
    display: inline-flex;
  }

  .mobile-toc-sheet.mobile-toc-only {
    display: block;
  }
}

@media (max-width: 768px) {
  .site-header__inner {
    padding: 0 20px;
    gap: 12px;
  }

  .desktop-only {
    display: none;
  }

  .mobile-only {
    display: inline-flex;
  }

  .mobile-toc-sheet.mobile-only {
    display: block;
  }

  .util-search__label,
  .util-search__kbd {
    display: none;
  }

  .util-btn {
    padding: 0 8px;
    border-color: transparent;
  }
}

@media (max-width: 480px) {
  .site-header__inner {
    padding: 0 16px;
  }
  .brand__sub {
    display: none;
  }
}
</style>
