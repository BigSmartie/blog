<template>
  <div class="post-detail-view">
    <!-- Full-bleed Wave Header Banner above Two-Column Layout -->
    <Teleport v-if="heroSlotEl" :to="heroSlotEl">
      <PostHeader v-if="node" :node="node" :category-title="leafCategoryTitle" />
      <PageBanner
        v-else-if="isAboutPage"
        kicker="ABOUT"
        title="关于 BigSmartie"
        subtitle="写给自己的数字花园与潮汐航行日志"
        tone="sunset"
      />
      <PageBanner
        v-else-if="!loading"
        kicker="NOT FOUND"
        title="未能找到该页面"
        subtitle="这篇内容可能还在草稿箱中，或者链接已经变更"
        tone="sea"
      />
    </Teleport>

    <!-- Loading -->
    <div v-if="loading" class="main-panel post-state">
      <span>🌊</span>
      <p>正在展开卷轴...</p>
    </div>

    <!-- Dedicated Creative About Page (works even without an 'about' node in DB!) -->
    <template v-else-if="isAboutPage">
      <article class="main-panel">
        <div class="post-topbar">
          <nav class="breadcrumbs" aria-label="面包屑导航">
            <router-link to="/" class="crumb-home">🏠 首页</router-link>
            <span class="crumb-sep">›</span>
            <span class="crumb-pill">关于我</span>
          </nav>

          <div v-if="userStore.isGod" class="post-topbar__actions">
            <button
              type="button"
              class="k-btn k-btn--primary k-btn--sm"
              @click="$router.push(node ? '/admin/editor/about' : '/admin/editor/new')"
            >
              ✎ {{ node ? '编辑关于正文' : '新建 about 节点' }}
            </button>
          </div>
        </div>

        <AboutShowcase />

        <div v-if="node?.content" class="about-extra-md">
          <div class="section-divider">
            <span class="section-divider__ornament">✦</span>
            <span>更多自述</span>
            <span class="section-divider__ornament">✦</span>
          </div>
          <div
            ref="articleRef"
            class="md-prose"
            @click="handleMarkdownClick"
            v-html="parsedContent"
          ></div>
        </div>
      </article>

      <section v-if="node?.is_commentable" class="main-panel comment-panel">
        <CommentSection :node-id="node.id" :preset-quote="quotedSelection" @quote-consumed="quotedSelection = ''" />
      </section>
    </template>

    <!-- Article Main Panel -->
    <template v-else-if="node">
      <article class="main-panel">
        <!-- Top Toolbar: Koharu Breadcrumb + Copy Markdown + Admin Edit -->
        <div class="post-topbar">
          <nav class="breadcrumbs" aria-label="面包屑导航">
            <router-link to="/" class="crumb-home">🏠 首页</router-link>
            <template v-for="crumb in breadcrumbs" :key="crumb.id">
              <span class="crumb-sep">›</span>
              <router-link :to="`/n/${crumb.slug}`" class="crumb-pill">
                {{ crumb.title }}
              </router-link>
            </template>
          </nav>

          <div class="post-topbar__actions">
            <button
              v-if="node.content"
              type="button"
              class="k-btn k-btn--sm"
              @click="copyFullMarkdown"
            >
              <span>{{ mdCopied ? '✓ 已复制 Markdown' : '📋 复制 Markdown' }}</span>
            </button>

            <button
              v-if="userStore.isGod"
              type="button"
              class="k-btn k-btn--primary k-btn--sm"
              @click="$router.push(`/admin/editor/${node.slug}`)"
            >
              ✎ 编辑
            </button>
          </div>
        </div>

        <!-- Time Hourglass Stale Notice (>180 days) -->
        <div v-if="staleDays > 180" class="hourglass-notice">
          <span>⏳</span>
          <span>
            时光沙漏提示：本文最后更新于 <strong>{{ staleDays }} 天前</strong>，部分技术细节或依赖版本可能已随时间演进。
          </span>
        </div>

        <!-- Collapsible Summary Accordion (blog.cosine.ren style!) -->
        <details v-if="showSummaryBox" class="summary-callout" open>
          <summary class="summary-callout__hd">
            <span>✦ 文章导读</span>
            <small>摘要</small>
          </summary>
          <p class="summary-callout__body">{{ node.summary }}</p>
        </details>

        <!-- Markdown Prose Container -->
        <div
          ref="articleRef"
          class="md-prose"
          @click="handleMarkdownClick"
          @mouseup="handleSelectionToolbar"
          v-html="parsedContent"
        ></div>

        <!-- Friend Links Special Section -->
        <FriendLinks v-if="node.slug === 'friends'" />

        <!-- Container Category Node: Child Articles List reusing @container PostCard -->
        <section v-if="node.type === 2" class="category-children">
          <div class="section-divider">
            <span class="section-divider__ornament">✦</span>
            <span>专栏收录文章 ({{ childArticles.length }})</span>
            <span class="section-divider__ornament">✦</span>
          </div>

          <div v-if="childArticles.length" class="child-post-list">
            <PostCard
              v-for="(child, idx) in childArticles"
              :key="child.id"
              :post="{ ...child, category_title: node.title, category_slug: node.slug }"
              :reverse="idx % 2 === 1"
            />
          </div>
          <p v-else class="empty-children">该专栏下暂时还没有发布文章～</p>
        </section>

        <!-- Regular Article Footer: Signature, Copyright, Prev/Next -->
        <template v-if="isStandardArticle">
          <div class="post-signature">
            <span v-if="finishedReading" class="finish-badge">
              🎉 你已读完本文（约 {{ estimateReadingMinutes(node) }} 分钟），感谢停留！
            </span>
            <span>— 执笔于 BigSmartie · {{ formatDate(node.updated_at || node.created_at) }}</span>
          </div>

          <div ref="copyrightRef" class="copyright-box">
            <div class="copyright-box__row">
              <strong>本文作者：</strong>
              <span>BigSmartie</span>
            </div>
            <div class="copyright-box__row">
              <strong>本文链接：</strong>
              <a :href="currentFullUrl" @click.prevent="copyLink">{{ currentFullUrl }}</a>
            </div>
            <div class="copyright-box__row">
              <strong>版权声明：</strong>
              <span>本博客所有文章除特别声明外，均采用 CC BY-NC-SA 4.0 许可协议，转载请注明出处。</span>
            </div>
          </div>

          <PostNav :prev="adjacentPosts.prev" :next="adjacentPosts.next" />
        </template>
      </article>

      <!-- Comment Card -->
      <section v-if="node.is_commentable" class="main-panel comment-panel">
        <CommentSection :node-id="node.id" :preset-quote="quotedSelection" @quote-consumed="quotedSelection = ''" />
      </section>

      <!-- Koharu Bottom Related & Random Two-Column Block -->
      <section v-if="isStandardArticle && bottomRecs.length" class="main-panel recs-panel">
        <div class="recs-cols">
          <div v-if="seriesSiblings.length">
            <h4 class="recs-heading">📂 同专栏文章</h4>
            <ol class="recs-list">
              <li v-for="(item, i) in seriesSiblings.slice(0, 5)" :key="item.id">
                <span class="num">{{ String(i + 1).padStart(2, '0') }}</span>
                <router-link :to="`/n/${item.slug}`">{{ item.title }}</router-link>
              </li>
            </ol>
          </div>

          <div>
            <h4 class="recs-heading">🌊 随机推荐</h4>
            <ol class="recs-list">
              <li v-for="(item, i) in bottomRecs" :key="item.id">
                <span class="num">{{ String(i + 1).padStart(2, '0') }}</span>
                <router-link :to="`/n/${item.slug}`">{{ item.title }}</router-link>
              </li>
            </ol>
          </div>
        </div>
      </section>
    </template>

    <!-- Not Found -->
    <div v-else class="main-panel post-state">
      <span>🐚</span>
      <h2>文章不存在或尚未公开</h2>
      <p>这篇内容可能还在草稿箱中，或者链接已变更。</p>
      <router-link to="/" class="k-btn k-btn--primary" style="margin-top: 16px">返回首页</router-link>
    </div>

    <!-- Floating Text Selection Mini Toolbar -->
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
import { computed, getCurrentInstance, inject, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import 'katex/dist/katex.min.css'

import { getNodeDetail } from '@/api/node'
import PostHeader from '@/components/post/PostHeader.vue'
import PageBanner from '@/components/layout/PageBanner.vue'
import AboutShowcase from '@/components/about/AboutShowcase.vue'
import PostNav from '@/components/post/PostNav.vue'
import ImageViewer from '@/components/post/ImageViewer.vue'
import PostCard from '@/components/home/PostCard.vue'
import FriendLinks from '@/components/FriendLinks.vue'
import CommentSection from '@/components/CommentSection.vue'
import { usePosts } from '@/composables/usePosts'
import { useArticleState } from '@/composables/useArticleState'
import { useUserStore } from '@/store/user'
import { estimateReadingMinutes, formatDate } from '@/utils/content'
import { renderMarkdown } from '@/utils/markdown'
import { fireReadingConfetti } from '@/components/effects/confetti'

const { proxy } = getCurrentInstance()
const heroSlotEl = inject('heroSlotEl', ref(null))
const route = useRoute()
const userStore = useUserStore()
const {
  loadNavTree,
  getBreadcrumbs,
  getAdjacentPosts,
  getSeriesContext,
  getSampledPosts,
} = usePosts()
const { setArticle, setActiveHeading, clearArticle } = useArticleState()

const node = ref(null)
const loading = ref(false)
const parsedContent = ref('')
const articleRef = ref(null)
const copyrightRef = ref(null)
const imageViewerRef = ref(null)
const mdCopied = ref(false)
const quotedSelection = ref('')
const bottomRecs = ref([])
const finishedReading = ref(false)
const celebratedSlugs = new Set()

const selectionBar = ref({ visible: false, x: 0, y: 0, text: '' })

let headingObserver = null
let finishObserver = null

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

const leafCategoryTitle = computed(() => {
  const trail = breadcrumbs.value
  return trail.length ? trail[trail.length - 1].title : ''
})

const isAboutPage = computed(() => route.params.slug === 'about')

const isStandardArticle = computed(() => {
  if (!node.value) return false
  return node.value.type === 1 && !['friends', 'about', 'home'].includes(node.value.slug)
})

const showSummaryBox = computed(() => {
  return isStandardArticle.value && Boolean(node.value?.summary?.trim()) && (node.value?.content?.length || 0) > 260
})

const childArticles = computed(() => {
  if (!node.value?.children) return []
  return node.value.children.filter((c) => c.type === 1)
})

const adjacentPosts = computed(() => {
  if (!node.value?.slug) return { prev: null, next: null }
  return getAdjacentPosts(node.value.slug)
})

const seriesSiblings = computed(() => {
  if (!node.value?.slug) return []
  const ctx = getSeriesContext(node.value.slug)
  return (ctx?.items || []).filter((item) => item.slug !== node.value.slug)
})

const currentFullUrl = computed(() => {
  if (typeof window === 'undefined') return ''
  return window.location.href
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
      { rootMargin: '-76px 0px -68% 0px' },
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
    console.error('Failed to load article:', err)
    node.value = null
    parsedContent.value = ''
    clearArticle()
  } finally {
    loading.value = false
  }

  await nextTick()
  setupTocAndObserver()
  setupFinishObserver()
}

function setupFinishObserver() {
  finishObserver?.disconnect()
  finishedReading.value = false
  if (!isStandardArticle.value || !copyrightRef.value || typeof IntersectionObserver === 'undefined') {
    return
  }
  const slug = node.value?.slug
  if (slug && celebratedSlugs.has(slug)) {
    finishedReading.value = true
    return
  }
  finishObserver = new IntersectionObserver(
    ([entry]) => {
      if (!entry.isIntersecting) return
      finishedReading.value = true
      if (slug && !celebratedSlugs.has(slug)) {
        celebratedSlugs.add(slug)
        fireReadingConfetti()
      }
      finishObserver?.disconnect()
    },
    { threshold: 0.4 },
  )
  finishObserver.observe(copyrightRef.value)
}

// Event Delegation for Code Copy, Code Expand, and Image Lightbox
async function handleMarkdownClick(event) {
  const copyBtn = event.target.closest('[data-copy-code]')
  if (copyBtn) {
    const raw = decodeURIComponent(copyBtn.getAttribute('data-copy-code') || '')
    try {
      await navigator.clipboard.writeText(raw)
      copyBtn.classList.add('is-copied')
      copyBtn.textContent = '✓ 已复制'
      window.setTimeout(() => {
        copyBtn.classList.remove('is-copied')
        copyBtn.textContent = '复制'
      }, 2000)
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
      toggleBtn.textContent = collapsed ? '展开代码 ▾' : '收起代码 ▴'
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
    proxy?.$toast?.add('全文 Markdown 已复制 🐚', 'success')
    window.setTimeout(() => {
      mdCopied.value = false
    }, 2200)
  } catch {
    proxy?.$toast?.add('复制失败', 'error')
  }
}

async function copyLink() {
  try {
    await navigator.clipboard.writeText(currentFullUrl.value)
    proxy?.$toast?.add('文章链接已复制', 'success')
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

watch(() => route.params.slug, fetchArticle)

onMounted(() => {
  fetchArticle()
  window.addEventListener('scroll', hideSelectionOnScroll, { passive: true })
})

onUnmounted(() => {
  headingObserver?.disconnect()
  finishObserver?.disconnect()
  clearArticle()
  window.removeEventListener('scroll', hideSelectionOnScroll)
})
</script>

<style scoped>
.post-detail-view {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.post-state {
  min-height: 280px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  gap: 8px;
  color: var(--c-text-2);
}

.post-state > span {
  font-size: 34px;
}

/* Top Breadcrumb & Actions */
.post-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
  padding-bottom: 18px;
  margin-bottom: 22px;
  border-bottom: 1px dashed var(--c-border);
}

.breadcrumbs {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  font-size: 13px;
  color: var(--c-text-2);
}

.crumb-home:hover {
  color: var(--c-primary);
}

.crumb-sep {
  color: var(--c-text-3);
}

.crumb-pill {
  padding: 2px 10px;
  border-radius: var(--r-full);
  background: var(--c-primary-soft);
  color: var(--c-primary);
  font-size: 12px;
  font-weight: 700;
}

.post-topbar__actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.k-btn--sm {
  min-height: 30px;
  padding: 0 12px;
  font-size: 12px;
}

/* Time Hourglass Notice */
.hourglass-notice {
  margin-bottom: 20px;
  padding: 11px 16px;
  border-radius: var(--r-sm);
  background: rgba(235, 168, 52, 0.14);
  border: 1px solid rgba(214, 146, 36, 0.32);
  color: var(--c-text-2);
  font-size: 13px;
  display: flex;
  align-items: center;
  gap: 8px;
}

.finish-badge {
  display: inline-block;
  margin-right: 12px;
  padding: 2px 10px;
  border-radius: var(--r-full);
  background: var(--c-sea-soft);
  color: var(--c-sea);
  font-style: normal;
  font-weight: 700;
  font-size: 12px;
}

/* Collapsible Summary Box */
.summary-callout {
  margin-bottom: 24px;
  padding: 14px 18px;
  border-radius: var(--r-md);
  background: var(--c-bg-soft);
  border: 1px solid var(--c-border);
}

.summary-callout__hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
  cursor: pointer;
  font-size: 13.5px;
  font-weight: 700;
  color: var(--c-primary);
  list-style: none;
}
.summary-callout__hd::-webkit-details-marker {
  display: none;
}

.summary-callout__hd small {
  font-size: 11px;
  color: var(--c-text-3);
}

.summary-callout__body {
  margin-top: 8px;
  font-size: 14px;
  line-height: 1.7;
  color: var(--c-text-2);
}

/* Category Children */
.category-children {
  margin-top: 28px;
}

.child-post-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.empty-children {
  text-align: center;
  padding: 28px 0;
  color: var(--c-text-3);
}

/* Signature & Copyright */
.post-signature {
  margin-top: 32px;
  text-align: right;
  font-size: 13px;
  color: var(--c-text-3);
  font-style: italic;
}

.copyright-box {
  margin-top: 18px;
  padding: 16px 20px;
  border-radius: var(--r-sm);
  background: var(--c-bg-soft);
  border-left: 4px solid var(--c-primary);
  font-size: 13px;
  color: var(--c-text-2);
  display: grid;
  gap: 6px;
}

.copyright-box__row a {
  color: var(--c-primary);
  word-break: break-all;
}
.copyright-box__row a:hover {
  text-decoration: underline;
}

/* Bottom Related & Random 2-Column Block */
.recs-cols {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: 24px;
}

.recs-heading {
  font-size: 15px;
  font-weight: 700;
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 1px dashed var(--c-border);
}

.recs-list {
  list-style: none;
  display: grid;
  gap: 8px;
}

.recs-list li {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 13.5px;
}

.recs-list .num {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--c-text-3);
}

.recs-list a {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--c-text-2);
  transition: color var(--dur-fast);
}
.recs-list a:hover {
  color: var(--c-primary);
}

/* Floating Selection Toolbar */
.sel-toolbar {
  position: fixed;
  z-index: 400;
  transform: translateX(-50%);
  display: inline-flex;
  gap: 2px;
  padding: 4px;
  border-radius: var(--r-full);
  background: var(--c-code-bg);
  color: #fff;
  box-shadow: var(--shadow-float);
}

.sel-toolbar button {
  padding: 4px 11px;
  border-radius: var(--r-full);
  font-size: 12px;
  font-weight: 600;
  color: #fff;
}
.sel-toolbar button:hover {
  background: var(--c-primary);
}
</style>
