<template>
  <div class="detail-page">
    <!-- Loading -->
    <div v-if="loading" class="detail-state">正在加载内容...</div>

    <!-- Dedicated About Page -->
    <template v-else-if="isAboutPage">
      <div class="reading-single vellum-sheet">
        <header class="page-head">
          <div class="about-top-row">
            <p class="page-eyebrow">ABOUT · COLOPHON</p>
            <router-link
              v-if="userStore.isGod"
              :to="node ? '/admin/editor/about' : '/admin/editor/new'"
              class="action-edit"
            >
              {{ node ? '编辑关于正文' : '新建 about 节点' }}
            </router-link>
          </div>
          <h1 class="page-title">关于 <em>BigSmartie</em></h1>
          <p class="page-subtitle">个人技术记录、阅读摘录与站点的长期建设笔记。</p>
        </header>

        <AboutShowcase />

        <div v-if="node?.content" class="about-extra-md">
          <div class="section-label">
            <span class="section-label__title">NOTES · 自述</span>
          </div>
          <div
            ref="articleRef"
            class="md-prose"
            @click="handleMarkdownClick"
            v-html="parsedContent"
          ></div>
        </div>

        <section v-if="node?.is_commentable" class="detail-comments">
          <CommentSection
            :node-id="node.id"
            :preset-quote="quotedSelection"
            @quote-consumed="quotedSelection = ''"
          />
        </section>
      </div>
    </template>

    <!-- Standard Article / Category Container / Friends -->
    <template v-else-if="node">
      <div class="reading-layout" :class="{ 'has-rail': hasReadingRail }">
        <article class="reading-main vellum-sheet">
          <PostHeader
            :node="node"
            :breadcrumbs="breadcrumbs"
            :is-god="userStore.isGod"
            :md-copied="mdCopied"
            :show-summary="showSummaryBox"
            @copy-md="copyFullMarkdown"
            @zoom-cover="openImage"
          />

          <!-- Stale Technical Content Notice (>180 days) -->
          <aside v-if="staleDays > 180" class="stale-note">
            本文最后更新于 <span class="mono-num">{{ staleDays }}</span> 天前，部分技术细节或依赖版本可能已随时间演进。
          </aside>

          <!-- Markdown Body -->
          <div
            ref="articleRef"
            class="md-prose"
            @click="handleMarkdownClick"
            @mouseup="handleSelectionToolbar"
            v-html="parsedContent"
          ></div>

          <!-- Friend Links Directory -->
          <FriendLinks v-if="node.slug === 'friends'" />

          <!-- Category Container Child Articles -->
          <section v-if="node.type === 2" class="category-children">
            <div class="section-label">
              <span class="section-label__title">ARTICLES IN COLUMN</span>
              <span class="section-label__meta">{{ childArticles.length }} 篇</span>
            </div>

            <div v-if="childArticles.length" class="child-list">
              <PostCard
                v-for="child in childArticles"
                :key="child.id"
                :post="{ ...child, category_title: node.title, category_slug: node.slug }"
              />
            </div>
            <p v-else class="empty-children">该专栏下暂时还没有发布文章。</p>
          </section>

          <!-- Standard Article Colophon, Prev/Next & Related -->
          <template v-if="isStandardArticle">
            <div class="colophon">
              <div class="colophon__row">
                <span class="colophon__key">作者</span>
                <span>BigSmartie</span>
              </div>
              <div class="colophon__row">
                <span class="colophon__key">链接</span>
                <a :href="currentFullUrl" class="mono-num" @click.prevent="copyLink">{{ displayFullUrl }}</a>
              </div>
              <div class="colophon__row">
                <span class="colophon__key">许可</span>
                <span>CC BY-NC-SA 4.0 · 转载请注明出处</span>
              </div>
            </div>

            <PostNav :prev="adjacentPosts.prev" :next="adjacentPosts.next" />
          </template>

          <!-- Comments -->
          <section v-if="node.is_commentable" class="detail-comments">
            <CommentSection
              :node-id="node.id"
              :preset-quote="quotedSelection"
              @quote-consumed="quotedSelection = ''"
            />
          </section>

          <!-- Related & Random Recommendations -->
          <section v-if="isStandardArticle && bottomRecs.length" class="detail-recs">
            <div class="recs-grid">
              <div v-if="seriesSiblings.length">
                <div class="section-label">
                  <span class="section-label__title">SAME COLUMN · 同专栏</span>
                </div>
                <ol class="recs-list">
                  <li v-for="(item, i) in seriesSiblings.slice(0, 5)" :key="item.id">
                    <span class="mono-num">{{ String(i + 1).padStart(2, '0') }}</span>
                    <router-link :to="`/n/${item.slug}`">{{ item.title }}</router-link>
                  </li>
                </ol>
              </div>

              <div>
                <div class="section-label">
                  <span class="section-label__title">FURTHER READING · 延伸阅读</span>
                </div>
                <ol class="recs-list">
                  <li v-for="(item, i) in bottomRecs" :key="item.id">
                    <span class="mono-num">{{ String(i + 1).padStart(2, '0') }}</span>
                    <router-link :to="`/n/${item.slug}`">{{ item.title }}</router-link>
                  </li>
                </ol>
              </div>
            </div>
          </section>
        </article>

        <!-- Quiet Desktop Sticky Reading Rail: TOC + Series -->
        <aside v-if="hasReadingRail" class="reading-rail vellum-sheet">
          <div v-if="tocItems.length" class="rail-section">
            <div class="rail-title">
              <span>ON THIS PAGE</span>
              <span class="mono-num">{{ percent }}%</span>
            </div>
            <ul ref="tocListRef" class="toc-list">
              <li
                v-for="item in tocItems"
                :key="item.id"
                :data-toc-id="item.id"
                class="toc-link"
                :class="[`lv-${item.level}`, { 'is-active': item.id === activeHeadingId }]"
                @click="scrollToHeading(item.id)"
              >
                {{ item.text }}
              </li>
            </ul>
          </div>

          <div v-if="seriesContext && seriesContext.items.length > 1" class="rail-section">
            <div class="rail-title">
              <router-link :to="`/n/${seriesContext.categorySlug}`" class="rail-series-cat">
                {{ seriesContext.categoryTitle }}
              </router-link>
              <span class="mono-num">
                {{ seriesContext.currentIndex + 1 }}/{{ seriesContext.items.length }}
              </span>
            </div>
            <ol class="series-list">
              <li
                v-for="(item, idx) in seriesContext.items"
                :key="item.id"
                :class="{ 'is-current': item.slug === node.slug }"
              >
                <router-link :to="`/n/${item.slug}`">
                  <span class="mono-num">{{ String(idx + 1).padStart(2, '0') }}</span>
                  <span>{{ item.title }}</span>
                </router-link>
              </li>
            </ol>
          </div>
        </aside>
      </div>
    </template>

    <!-- Not Found -->
    <div v-else class="detail-state">
      <p class="page-eyebrow">404 · NOT FOUND</p>
      <h2>未能找到该页面</h2>
      <p>这篇内容可能尚未公开，或链接已发生变更。</p>
      <router-link to="/" class="btn btn--primary" style="margin-top: 20px">返回首页</router-link>
    </div>

    <!-- Floating Text Selection Quote Toolbar -->
    <Teleport to="body">
      <div
        v-if="selectionBar.visible"
        class="sel-toolbar"
        :style="{ left: `${selectionBar.x}px`, top: `${selectionBar.y}px` }"
        @mousedown.prevent
      >
        <button type="button" @click="copySelectedText">复制</button>
        <button v-if="node?.is_commentable" type="button" @click="quoteToComment">引用到评论</button>
      </div>
    </Teleport>

    <ImageViewer ref="imageViewerRef" />
  </div>
</template>

<script setup>
import { computed, getCurrentInstance, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import 'katex/dist/katex.min.css'

import { getNodeDetail } from '@/api/node'
import PostHeader from '@/components/post/PostHeader.vue'
import AboutShowcase from '@/components/about/AboutShowcase.vue'
import PostNav from '@/components/post/PostNav.vue'
import ImageViewer from '@/components/post/ImageViewer.vue'
import PostCard from '@/components/home/PostCard.vue'
import FriendLinks from '@/components/FriendLinks.vue'
import CommentSection from '@/components/CommentSection.vue'
import { usePosts } from '@/composables/usePosts'
import { useArticleState } from '@/composables/useArticleState'
import { useScroll } from '@/composables/useScroll'
import { useUserStore } from '@/store/user'
import { renderMarkdown } from '@/utils/markdown'

const { proxy } = getCurrentInstance()
const route = useRoute()
const userStore = useUserStore()
const { percent } = useScroll()
const {
  loadNavTree,
  getBreadcrumbs,
  getAdjacentPosts,
  getSeriesContext,
  getSampledPosts,
} = usePosts()
const {
  tocItems,
  activeHeadingId,
  setArticle,
  setActiveHeading,
  clearArticle,
  scrollToHeading,
} = useArticleState()

const node = ref(null)
const loading = ref(false)
const parsedContent = ref('')
const articleRef = ref(null)
const tocListRef = ref(null)
const imageViewerRef = ref(null)
const mdCopied = ref(false)
const quotedSelection = ref('')
const bottomRecs = ref([])

const selectionBar = ref({ visible: false, x: 0, y: 0, text: '' })

let headingObserver = null

const isAboutPage = computed(() => route.params.slug === 'about')

const isStandardArticle = computed(() => {
  if (!node.value) return false
  return node.value.type === 1 && !['friends', 'about', 'home'].includes(node.value.slug)
})

const staleDays = computed(() => {
  if (!isStandardArticle.value || !node.value) return 0
  const refDate = new Date(node.value.updated_at || node.value.created_at).getTime()
  if (Number.isNaN(refDate)) return 0
  return Math.floor((Date.now() - refDate) / 86_400_000)
})

const breadcrumbs = computed(() => {
  if (!node.value?.slug) return []
  return getBreadcrumbs(node.value.slug)
})

const showSummaryBox = computed(() => {
  return (
    isStandardArticle.value &&
    Boolean(node.value?.summary?.trim()) &&
    (node.value?.content?.length || 0) > 260
  )
})

const childArticles = computed(() => {
  if (!node.value?.children) return []
  return node.value.children.filter((c) => c.type === 1)
})

const adjacentPosts = computed(() => {
  if (!node.value?.slug) return { prev: null, next: null }
  return getAdjacentPosts(node.value.slug)
})

const seriesContext = computed(() => {
  if (!node.value?.slug) return null
  return getSeriesContext(node.value.slug)
})

const seriesSiblings = computed(() => {
  if (!seriesContext.value?.items) return []
  return seriesContext.value.items.filter((item) => item.slug !== node.value.slug)
})

const hasReadingRail = computed(() => {
  return tocItems.value.length > 0 || (seriesContext.value?.items?.length || 0) > 1
})

const currentFullUrl = computed(() => {
  if (typeof window === 'undefined') return ''
  return window.location.href
})

const displayFullUrl = computed(() => {
  try {
    return decodeURI(currentFullUrl.value)
  } catch {
    return currentFullUrl.value
  }
})

function setupTocAndObserver() {
  headingObserver?.disconnect()
  if (!articleRef.value || !node.value) {
    setArticle(node.value, [])
    return
  }

  const headings = Array.from(articleRef.value.querySelectorAll('h2, h3, h4'))
  const toc = headings.map((h, i) => {
    if (!h.id) h.id = `sec-${i}`
    const cloneText = h.textContent?.replace(/#$/, '').trim() || ''
    return {
      id: h.id,
      text: cloneText,
      level: Number(h.tagName.slice(1)),
    }
  })

  setArticle(node.value, toc)

  if (headings.length && typeof IntersectionObserver !== 'undefined') {
    headingObserver = new IntersectionObserver(
      (entries) => {
        const visible = entries.filter((e) => e.isIntersecting)
        if (visible.length) {
          const topEl = visible[0].target
          const text = topEl.textContent?.replace(/#$/, '').trim() || ''
          setActiveHeading(topEl.id, text)
        }
      },
      { rootMargin: '-84px 0px -68% 0px' },
    )
    headings.forEach((h) => headingObserver.observe(h))
  }
}

async function fetchArticle() {
  const slug = String(route.params.slug || 'home')
  loading.value = true
  selectionBar.value.visible = false

  try {
    await loadNavTree()
    const data = await getNodeDetail(slug)
    node.value = data
    document.title = `${data.title} · BigSmartie`
    parsedContent.value = renderMarkdown(data.content || '')
    bottomRecs.value = getSampledPosts(5, slug)
  } catch (err) {
    if (slug !== 'about') {
      console.error('Failed to load article:', err)
    }
    node.value = null
    parsedContent.value = ''
    if (slug === 'about') {
      document.title = '关于 · BigSmartie'
    }
    clearArticle()
  } finally {
    loading.value = false
  }

  await nextTick()
  setupTocAndObserver()
}

function openImage(imgEl) {
  if (imgEl) imageViewerRef.value?.open(imgEl)
}

async function handleMarkdownClick(event) {
  const copyBtn = event.target.closest('[data-copy-code]')
  if (copyBtn) {
    const raw = decodeURIComponent(copyBtn.getAttribute('data-copy-code') || '')
    try {
      await navigator.clipboard.writeText(raw)
      copyBtn.classList.add('is-copied')
      copyBtn.textContent = '已复制'
      window.setTimeout(() => {
        copyBtn.classList.remove('is-copied')
        copyBtn.textContent = '复制'
      }, 1800)
    } catch {
      proxy?.$toast?.add('复制失败，请手动选中复制', 'error')
    }
    return
  }

  const toggleBtn = event.target.closest('[data-toggle-code]')
  if (toggleBtn) {
    const block = toggleBtn.closest('.md-code-block')
    if (block) {
      const collapsed = block.classList.toggle('is-collapsed')
      toggleBtn.textContent = collapsed ? '展开代码' : '收起代码'
    }
    return
  }

  const imgEl = event.target.closest('img[data-zoomable]')
  if (imgEl) {
    imageViewerRef.value?.open(imgEl)
  }
}

async function copyFullMarkdown() {
  if (!node.value?.content) return
  try {
    await navigator.clipboard.writeText(node.value.content)
    mdCopied.value = true
    proxy?.$toast?.add('已复制全文 Markdown', 'success')
    window.setTimeout(() => {
      mdCopied.value = false
    }, 2000)
  } catch {
    proxy?.$toast?.add('复制失败', 'error')
  }
}

async function copyLink() {
  try {
    await navigator.clipboard.writeText(currentFullUrl.value)
    proxy?.$toast?.add('链接已复制', 'success')
  } catch {}
}

function handleSelectionToolbar() {
  const sel = window.getSelection()
  const text = sel?.toString().trim() || ''
  if (!text || text.length < 4 || !articleRef.value?.contains(sel.anchorNode)) {
    selectionBar.value.visible = false
    return
  }
  const range = sel.getRangeAt(0)
  const rect = range.getBoundingClientRect()
  selectionBar.value = {
    visible: true,
    x: Math.min(window.innerWidth - 90, Math.max(90, rect.left + rect.width / 2)),
    y: Math.max(12, rect.top - 42),
    text,
  }
}

async function copySelectedText() {
  try {
    await navigator.clipboard.writeText(selectionBar.value.text)
    proxy?.$toast?.add('已复制选中内容', 'success')
  } catch {}
  selectionBar.value.visible = false
}

function quoteToComment() {
  const quoted = selectionBar.value.text
    .split('\n')
    .map((line) => `> ${line}`)
    .join('\n')
  quotedSelection.value = `${quoted}\n\n`
  selectionBar.value.visible = false
  window.getSelection()?.removeAllRanges()
  document.getElementById('comment-form-anchor')?.scrollIntoView({ behavior: 'smooth', block: 'center' })
}

function hideSelectionOnScroll() {
  if (selectionBar.value.visible) selectionBar.value.visible = false
}

watch(activeHeadingId, async (id) => {
  if (!id || !tocListRef.value) return
  await nextTick()
  const el = tocListRef.value.querySelector(`[data-toc-id="${id}"]`)
  el?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
})

watch(() => route.params.slug, fetchArticle)

onMounted(() => {
  fetchArticle()
  window.addEventListener('scroll', hideSelectionOnScroll, { passive: true })
})

onUnmounted(() => {
  headingObserver?.disconnect()
  clearArticle()
  window.removeEventListener('scroll', hideSelectionOnScroll)
})
</script>

<style scoped>
.detail-state {
  padding: 96px 0;
  text-align: center;
  color: var(--c-text-2);
}

.detail-state h2 {
  font-family: var(--font-serif);
  font-size: 26px;
  font-weight: 500;
  color: var(--c-text);
  margin-bottom: 8px;
}

.reading-single {
  max-width: 780px;
  margin: 0 auto;
}

.about-top-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.about-top-row .page-eyebrow {
  margin-bottom: 12px;
}

.action-edit {
  font-size: 12.5px;
  color: var(--c-accent);
  margin-bottom: 12px;
}

.about-extra-md {
  margin-top: 48px;
}

/* Reading Room Layout */
.reading-layout {
  max-width: 740px;
  margin: 0 auto;
}

.reading-layout.has-rail {
  max-width: var(--container);
  display: grid;
  grid-template-columns: minmax(0, 1fr) 244px;
  justify-content: space-between;
  gap: 24px;
  align-items: start;
}

.reading-main {
  min-width: 0;
}

/* Stale Notice */
.stale-note {
  margin-bottom: 28px;
  padding: 12px 16px;
  border-left: 2px solid var(--c-accent);
  background: var(--c-bg-soft);
  font-size: 13.5px;
  color: var(--c-text-2);
}

/* Category Container Children */
.category-children {
  margin-top: 44px;
}

.empty-children {
  padding: 32px 0;
  font-size: 14px;
  color: var(--c-text-3);
}

/* Colophon */
.colophon {
  margin-top: 52px;
  padding: 20px 0;
  border-top: 1px solid var(--c-border);
  display: flex;
  flex-direction: column;
  gap: 8px;
  font-size: 13px;
  color: var(--c-text-2);
}

.colophon__row {
  display: flex;
  gap: 16px;
}

.colophon__key {
  width: 36px;
  flex-shrink: 0;
  color: var(--c-text-3);
}

.colophon__row a {
  color: var(--c-accent);
  word-break: break-all;
}

.colophon__row a:hover {
  text-decoration: underline;
}

/* Comments & Related */
.detail-comments {
  margin-top: 56px;
}

.detail-recs {
  margin-top: 56px;
}

.recs-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: 36px;
}

.recs-list {
  list-style: none;
}

.recs-list li {
  display: flex;
  align-items: baseline;
  gap: 12px;
  padding: 9px 0;
  border-bottom: 1px solid var(--c-border-soft);
  font-size: 13.5px;
}

.recs-list .mono-num {
  font-size: 11px;
  color: var(--c-text-3);
  flex-shrink: 0;
}

.recs-list a {
  color: var(--c-text-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition: color var(--dur-fast);
}

.recs-list a:hover {
  color: var(--c-accent);
}

/* Sticky Reading Rail (TOC + Series) */
.reading-rail {
  position: sticky;
  top: 84px;
  max-height: calc(100vh - 112px);
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 28px;
  padding: 24px 22px;
}

.rail-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-family: var(--font-mono);
  font-size: 10.5px;
  letter-spacing: 0.14em;
  color: var(--c-text-3);
  margin-bottom: 12px;
}

.rail-series-cat {
  font-family: var(--font-body);
  font-size: 12px;
  letter-spacing: 0;
  color: var(--c-text-2);
}

.rail-series-cat:hover {
  color: var(--c-accent);
}

.toc-list {
  list-style: none;
  border-left: 1px solid var(--c-border);
}

.toc-link {
  position: relative;
  padding: 5px 0 5px 14px;
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--c-text-3);
  cursor: pointer;
  transition: color var(--dur-fast);
}

.toc-link.lv-3 {
  padding-left: 24px;
}

.toc-link.lv-4 {
  padding-left: 34px;
}

.toc-link:hover {
  color: var(--c-text);
}

.toc-link.is-active {
  color: var(--c-accent);
}

.toc-link.is-active::before {
  content: '';
  position: absolute;
  left: -1px;
  top: 4px;
  bottom: 4px;
  width: 1.5px;
  background: var(--c-accent);
}

.series-list {
  list-style: none;
}

.series-list li a {
  display: flex;
  align-items: baseline;
  gap: 8px;
  padding: 5px 0;
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--c-text-3);
  transition: color var(--dur-fast);
}

.series-list li a:hover {
  color: var(--c-text);
}

.series-list li.is-current a {
  color: var(--c-accent);
  font-weight: 500;
}

.series-list .mono-num {
  font-size: 10.5px;
  flex-shrink: 0;
}

/* Selection Quote Toolbar */
.sel-toolbar {
  position: fixed;
  z-index: 400;
  transform: translateX(-50%);
  display: inline-flex;
  gap: 2px;
  padding: 3px;
  border-radius: var(--r-sm);
  background: var(--c-text);
  color: var(--c-bg);
  box-shadow: var(--shadow-popover);
}

.sel-toolbar button {
  padding: 4px 10px;
  border-radius: var(--r-xs);
  font-size: 12px;
  color: var(--c-bg);
}

.sel-toolbar button:hover {
  background: var(--c-accent);
}

@media (max-width: 1120px) {
  .reading-layout.has-rail {
    grid-template-columns: minmax(0, 1fr) 220px;
    gap: 20px;
  }
}

@media (max-width: 900px) {
  .reading-layout.has-rail {
    display: block;
    max-width: 740px;
  }

  .reading-rail {
    display: none;
  }
}
</style>
