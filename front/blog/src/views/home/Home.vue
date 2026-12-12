<template>
  <div class="home-page">
    <!-- Open Window Editorial Hero directly over the Live WebGL Liquid Ripples -->
    <section class="lux-hero">
      <div class="lux-hero__top mono-num">
        <span class="lux-hero__kicker">BIGSMARTIE · JOURNAL</span>

        <div class="lux-hero__badges">
          <button
            v-if="!isDailyAuto"
            type="button"
            class="lux-hero__auto"
            title="恢复按天自动轮换的今日色卡"
            @click="resetToDaily"
          >
            恢复今日色卡
          </button>

          <button
            type="button"
            class="lux-hero__edition"
            title="点击切换下一组流动色卡"
            @click="nextPalette"
          >
            <span>{{ isDailyAuto ? '今日色卡' : '预览' }}</span>
            <span class="lux-sep">·</span>
            <span>{{ currentPalette.en.toUpperCase() }}</span>
            <span class="lux-sep">·</span>
            <span>{{ currentPalette.index }}/10</span>
          </button>
        </div>
      </div>

      <div class="lux-hero__body">
        <div class="lux-hero__copy">
          <p class="lux-hero__eyebrow mono-num">{{ currentPalette.eyebrow }}</p>
          <h1 class="lux-hero__title">记录灵感、文章与一点长期主义</h1>
          <p class="lux-hero__caption">{{ currentPalette.caption }}</p>
        </div>

        <!-- Frosted Hairline Capsules + 10-Card Daily/Preview Swatch Strip -->
        <div class="lux-hero__aside">
          <dl class="lux-capsules mono-num">
            <div class="lux-pill">
              <span class="lux-pill__dot" :style="{ background: currentPalette.stops[0] }"></span>
              <dt>POSTS</dt>
              <dd>{{ String(stats.postCount).padStart(2, '0') }}</dd>
            </div>
            <div class="lux-pill">
              <span class="lux-pill__dot" :style="{ background: currentPalette.stops[1] }"></span>
              <dt>COLUMNS</dt>
              <dd>{{ String(stats.categoryCount).padStart(2, '0') }}</dd>
            </div>
            <div class="lux-pill">
              <span class="lux-pill__dot" :style="{ background: currentPalette.stops[2] }"></span>
              <dt>WORDS</dt>
              <dd>{{ formattedWords }}</dd>
            </div>
          </dl>

          <div class="lux-swatches" role="group" aria-label="10 组静奢流光色卡（每日自动轮换）">
            <button
              v-for="p in palettes"
              :key="p.id"
              type="button"
              class="lux-swatch"
              :class="{
                'is-active': palette === p.id,
                'is-today': dailyPaletteId === p.id,
              }"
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
    </section>

    <!-- Translucent Vellum Two-Column Editorial Body -->
    <div class="home-grid">
      <section ref="feedTopRef" class="home-stream vellum-sheet">
        <CategoryBar
          v-if="topCategories.length"
          :categories="topCategories"
          :model-value="activeCategory"
          @update:model-value="selectCategory"
        />

        <div v-if="loading && !allPosts.length" class="state-empty">
          正在加载文章目录...
        </div>

        <template v-else>
          <div v-if="showPinnedSection" class="pinned-group">
            <PostCard
              v-for="(post, idx) in pinnedPosts"
              :key="post.id"
              :post="post"
              :featured="idx === 0"
            />
          </div>

          <div v-if="pagedPosts.length" class="entry-stream">
            <PostCard
              v-for="(post, idx) in pagedPosts"
              :key="post.id"
              :post="post"
              :featured="currentPage === 1 && activeCategory === 'all' && !pinnedPosts.length && idx === 0"
            />
          </div>

          <div v-else class="state-empty">
            当前分类下暂无已发布文章。
          </div>

          <Pagination
            :current-page="currentPage"
            :total-pages="totalPages"
            @update:current-page="handlePageChange"
          />

          <section v-if="sampledPosts.length" class="random-section">
            <div class="section-label">
              <span class="section-label__title">ARCHIVE PICKS · 随机重读</span>
              <button type="button" class="shuffle-link" @click="refreshRandom">换一批</button>
            </div>

            <ol class="random-list">
              <li v-for="(item, idx) in sampledPosts" :key="item.id" class="random-row">
                <span class="random-row__idx mono-num">{{ String(idx + 1).padStart(2, '0') }}</span>
                <router-link :to="`/n/${item.slug}`" class="random-row__title">
                  {{ item.title }}
                </router-link>
                <span class="random-row__cat">{{ item.category_title }}</span>
              </li>
            </ol>
          </section>
        </template>
      </section>

      <div class="home-rail vellum-sheet">
        <LeftSidebar />
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import CategoryBar from '@/components/home/CategoryBar.vue'
import PostCard from '@/components/home/PostCard.vue'
import Pagination from '@/components/home/Pagination.vue'
import LeftSidebar from '@/components/aside/LeftSidebar.vue'
import { usePosts } from '@/composables/usePosts'
import { useTheme } from '@/composables/useTheme'

const PAGE_SIZE = 8

const route = useRoute()
const router = useRouter()
const feedTopRef = ref(null)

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
const {
  loading,
  allPosts,
  pinnedPosts,
  regularPosts,
  topCategories,
  stats,
  loadNavTree,
  getSampledPosts,
} = usePosts()

const activeCategory = ref(String(route.query.category || 'all'))
const currentPage = ref(1)
const sampledPosts = ref([])

const formattedWords = computed(() => {
  const w = stats.value.totalWords || 0
  return w >= 1000 ? `${(w / 1000).toFixed(1)}k` : String(w)
})

const showPinnedSection = computed(() => {
  return activeCategory.value === 'all' && currentPage.value === 1 && pinnedPosts.value.length > 0
})

const filteredStream = computed(() => {
  if (activeCategory.value === 'all') {
    return pinnedPosts.value.length ? regularPosts.value : allPosts.value
  }
  return allPosts.value.filter(
    (p) =>
      p.category_slug === activeCategory.value ||
      p.top_category_slug === activeCategory.value ||
      p.breadcrumbs?.some((b) => b.slug === activeCategory.value),
  )
})

const totalPages = computed(() => {
  return Math.max(1, Math.ceil(filteredStream.value.length / PAGE_SIZE))
})

const pagedPosts = computed(() => {
  const start = (currentPage.value - 1) * PAGE_SIZE
  return filteredStream.value.slice(start, start + PAGE_SIZE)
})

function selectCategory(slug) {
  activeCategory.value = slug
  currentPage.value = 1
  const query = slug === 'all' ? {} : { category: slug }
  router.replace({ path: '/', query })
}

async function handlePageChange(page) {
  currentPage.value = page
  await nextTick()
  feedTopRef.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function refreshRandom() {
  sampledPosts.value = getSampledPosts(6)
}

watch(
  () => route.query.category,
  (q) => {
    activeCategory.value = q ? String(q) : 'all'
    currentPage.value = 1
  },
)

watch(
  () => allPosts.value.length,
  (len) => {
    if (len && !sampledPosts.value.length) {
      refreshRandom()
    }
  },
  { immediate: true },
)

onMounted(() => {
  document.title = 'BigSmartie · 记录灵感、文章与一点长期主义'
  loadNavTree()
})
</script>

<style scoped>
/* Clear Architectural Window over the Live WebGL Liquid Silk Ripples */
.lux-hero {
  position: relative;
  min-height: 288px;
  padding: 28px 36px 32px;
  margin-bottom: 24px;
  border-radius: var(--r-lg);
  border: 1px solid var(--c-border);
  background: color-mix(in srgb, var(--p-1) 14%, transparent);
  color: var(--c-text);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 36px;
}

:global([data-theme='dark']) .lux-hero {
  background: color-mix(in srgb, var(--p-4) 18%, transparent);
}

.lux-hero__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  font-size: 11px;
  letter-spacing: 0.16em;
  color: var(--c-text-2);
}

.lux-hero__badges {
  display: flex;
  align-items: center;
  gap: 8px;
}

.lux-hero__auto,
.lux-hero__edition {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 11px;
  border-radius: 999px;
  border: 1px solid var(--c-border);
  background: var(--c-sheet);
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  color: var(--c-text);
  font-size: 10.5px;
  letter-spacing: 0.12em;
  transition: border-color var(--dur-fast), color var(--dur-fast);
}

.lux-hero__auto {
  color: var(--c-accent);
  border-color: var(--c-accent-border);
}

.lux-hero__edition:hover,
.lux-hero__auto:hover {
  border-color: var(--c-text-2);
}

.lux-sep {
  opacity: 0.45;
}

.lux-hero__body {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 32px;
}

.lux-hero__copy {
  max-width: 560px;
}

.lux-hero__eyebrow {
  font-size: 10.5px;
  letter-spacing: 0.18em;
  color: var(--c-text-2);
  margin-bottom: 10px;
}

.lux-hero__title {
  font-family: var(--font-serif);
  font-size: clamp(28px, 3.8vw, 40px);
  font-weight: 500;
  line-height: 1.24;
  letter-spacing: -0.015em;
  color: var(--c-text);
}

.lux-hero__caption {
  margin-top: 10px;
  font-family: var(--font-serif);
  font-style: italic;
  font-size: 15px;
  color: var(--c-text-2);
}

/* Frosted Hairline Capsules + 10-Card Swatches */
.lux-hero__aside {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 14px;
  flex-shrink: 0;
}

.lux-capsules {
  display: flex;
  flex-direction: column;
  gap: 7px;
  width: 178px;
}

.lux-pill {
  display: flex;
  align-items: center;
  gap: 9px;
  height: 30px;
  padding: 0 12px 0 8px;
  border-radius: 999px;
  background: var(--c-sheet);
  border: 1px solid var(--c-border);
  backdrop-filter: blur(14px);
  -webkit-backdrop-filter: blur(14px);
  font-size: 11px;
  letter-spacing: 0.08em;
}

.lux-pill__dot {
  width: 14px;
  height: 14px;
  border-radius: 50%;
  border: 1px solid var(--c-border);
  flex-shrink: 0;
}

.lux-pill dt {
  color: var(--c-text-2);
  font-size: 10px;
}

.lux-pill dd {
  margin-left: auto;
  font-size: 12px;
  font-weight: 500;
  color: var(--c-text);
}

.lux-swatches {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 5px 9px;
  border-radius: 999px;
  background: var(--c-sheet);
  border: 1px solid var(--c-border);
  backdrop-filter: blur(14px);
  -webkit-backdrop-filter: blur(14px);
}

.lux-swatch {
  position: relative;
  width: 13px;
  height: 13px;
  border-radius: 50%;
  background: var(--sw-bg);
  border: 1px solid rgba(255, 255, 255, 0.35);
  transition: transform var(--dur-fast) var(--ease);
}

.lux-swatch:hover {
  transform: scale(1.22);
}

.lux-swatch.is-active {
  outline: 1.5px solid var(--c-text);
  outline-offset: 2px;
}

/* Main Grid */
.home-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 292px;
  gap: 24px;
  align-items: start;
}

.home-stream {
  min-width: 0;
}

.home-rail {
  position: sticky;
  top: 84px;
  padding: 26px 24px;
}

.state-empty {
  padding: 56px 0;
  text-align: center;
  font-size: 14px;
  color: var(--c-text-3);
}

/* Random Reading Ledger */
.random-section {
  margin-top: 44px;
}

.shuffle-link {
  font-size: 12px;
  color: var(--c-text-3);
  transition: color var(--dur-fast);
}

.shuffle-link:hover {
  color: var(--c-accent);
}

.random-list {
  list-style: none;
}

.random-row {
  display: flex;
  align-items: baseline;
  gap: 14px;
  padding: 11px 0;
  border-bottom: 1px solid var(--c-border-soft);
}

.random-row__idx {
  font-size: 11.5px;
  color: var(--c-text-3);
  width: 22px;
  flex-shrink: 0;
}

.random-row__title {
  flex: 1;
  min-width: 0;
  font-size: 14.5px;
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition: color var(--dur-fast);
}

.random-row__title:hover {
  color: var(--c-accent);
}

.random-row__cat {
  font-size: 12px;
  color: var(--c-text-3);
  flex-shrink: 0;
}

@media (max-width: 960px) {
  .lux-hero {
    padding: 24px 24px 26px;
    min-height: 240px;
  }

  .lux-hero__body {
    flex-direction: column;
    align-items: flex-start;
    gap: 24px;
  }

  .lux-hero__aside {
    align-items: flex-start;
    width: 100%;
  }

  .lux-capsules {
    flex-direction: row;
    flex-wrap: wrap;
    width: auto;
  }

  .home-grid {
    grid-template-columns: 1fr;
  }

  .home-rail {
    position: static;
  }
}

@media (max-width: 560px) {
  .lux-hero {
    padding: 20px 18px 22px;
  }

  .random-row__cat {
    display: none;
  }
}
</style>
