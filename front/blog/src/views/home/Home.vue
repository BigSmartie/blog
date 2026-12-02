<template>
  <div class="home-view">
    <!-- Full-bleed 60svh Tide Hero above Two-Column Layout -->
    <Teleport v-if="heroSlotEl" :to="heroSlotEl">
      <TideHero />
    </Teleport>

    <div ref="feedTopRef" class="main-panel">
      <!-- Category Quick Filter Bar -->
      <CategoryBar
        v-if="topCategories.length"
        :categories="topCategories"
        :model-value="activeCategory"
        @update:model-value="selectCategory"
      />

      <!-- Loading Skeleton -->
      <div v-if="loading && !allPosts.length" class="home-empty">
        <span>🌊</span>
        <p>正在随潮水打捞文章...</p>
      </div>

      <template v-else>
        <!-- Section 1: Pinned Posts (Shown on Page 1 of 'all', Koharu style) -->
        <template v-if="showPinnedSection">
          <div class="section-divider">
            <span class="section-divider__ornament">✦</span>
            <span>置顶文章</span>
            <span class="section-divider__ornament">✦</span>
          </div>

          <div class="post-feed">
            <PostCard
              v-for="(post, idx) in pinnedPosts"
              :key="post.id"
              v-reveal="idx * 70"
              :post="post"
              :reverse="idx % 2 === 1"
            />
          </div>
        </template>

        <!-- Section 2: Main Article Stream -->
        <div class="section-divider">
          <span class="section-divider__ornament">✦</span>
          <span>{{ activeCategoryTitle }}</span>
          <span class="section-divider__ornament">✦</span>
        </div>

        <div v-if="pagedPosts.length" :key="`${activeCategory}-${currentPage}`" class="post-feed">
          <PostCard
            v-for="(post, idx) in pagedPosts"
            :key="post.id"
            v-reveal="idx * 65"
            :post="post"
            :reverse="idx % 2 === 1"
            :is-latest="currentPage === 1 && activeCategory === 'all' && idx === 0 && !pinnedPosts.length"
          />
        </div>

        <div v-else class="home-empty">
          <span>🐚</span>
          <p>这片沙滩暂时还没有留下足迹～</p>
        </div>

        <Pagination
          :current-page="currentPage"
          :total-pages="totalPages"
          @update:current-page="handlePageChange"
        />

        <!-- Section 3: Featured Categories Grid (blog.cosine.ren signature block!) -->
        <template v-if="featuredCategories.length">
          <div class="section-divider">
            <span class="section-divider__ornament">✦</span>
            <span>精选分类</span>
            <span class="section-divider__ornament">✦</span>
          </div>

          <div class="featured-cats-grid">
            <div
              v-for="(cat, idx) in featuredCategories"
              :key="cat.id"
              v-reveal:zoom="idx * 70"
              class="feat-cat-card"
              :style="getCatBg(cat, idx)"
            >
              <div class="feat-cat-card__shade"></div>

              <div class="feat-cat-card__top">
                <span class="feat-cat-card__count">{{ cat.articleCount }} 篇文章</span>
                <span v-if="cat.parentTitle" class="feat-cat-card__parent">{{ cat.parentTitle }}</span>
              </div>

              <router-link :to="`/n/${cat.slug}`" class="feat-cat-card__title">
                <h3>{{ cat.title }}</h3>
              </router-link>

              <ul v-if="cat.recentPosts?.length" class="feat-cat-card__posts">
                <li v-for="p in cat.recentPosts.slice(0, 2)" :key="p.id">
                  <router-link :to="`/n/${p.slug}`">· {{ p.title }}</router-link>
                </li>
              </ul>

              <router-link :to="`/n/${cat.slug}`" class="feat-cat-card__more">
                more...
              </router-link>
            </div>
          </div>
        </template>

        <!-- Section 4: Random Posts 2-Column Numbered List (blog.cosine.ren signature block!) -->
        <template v-if="sampledPosts.length">
          <div class="section-divider">
            <span class="section-divider__ornament">✦</span>
            <span>随机漫游</span>
            <button type="button" class="shuffle-btn" title="换一批" @click="refreshRandom">
              ↻
            </button>
          </div>

          <ol class="random-grid">
            <li v-for="(item, idx) in sampledPosts" :key="item.id" class="random-item">
              <span class="random-item__num">{{ String(idx + 1).padStart(2, '0') }}</span>
              <div class="random-item__body">
                <span class="random-item__cat">{{ item.category_title }}</span>
                <router-link :to="`/n/${item.slug}`" class="random-item__title">
                  {{ item.title }}
                </router-link>
              </div>
            </li>
          </ol>
        </template>
      </template>
    </div>
  </div>
</template>

<script setup>
import { computed, inject, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import TideHero from '@/components/hero/TideHero.vue'
import CategoryBar from '@/components/home/CategoryBar.vue'
import PostCard from '@/components/home/PostCard.vue'
import Pagination from '@/components/home/Pagination.vue'
import { usePosts } from '@/composables/usePosts'

const PAGE_SIZE = 8

const heroSlotEl = inject('heroSlotEl', ref(null))
const route = useRoute()
const router = useRouter()
const feedTopRef = ref(null)

const {
  loading,
  allPosts,
  pinnedPosts,
  regularPosts,
  topCategories,
  allCategories,
  loadNavTree,
  getSampledPosts,
} = usePosts()

const activeCategory = ref(String(route.query.category || 'all'))
const currentPage = ref(1)
const sampledPosts = ref([])

const showPinnedSection = computed(() => {
  return activeCategory.value === 'all' && currentPage.value === 1 && pinnedPosts.value.length > 0
})

const activeCategoryTitle = computed(() => {
  if (activeCategory.value === 'all') return '文章列表'
  const found = allCategories.value.find((c) => c.slug === activeCategory.value)
  return found ? `${found.title} · 专栏文章` : '文章列表'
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

const featuredCategories = computed(() => {
  return allCategories.value.slice(0, 4)
})

function getCatBg(cat, idx) {
  if (cat.cover) {
    return { backgroundImage: `url(${cat.cover})`, backgroundSize: 'cover', backgroundPosition: 'center' }
  }
  return { background: `var(--grad-tide-${idx % 4})` }
}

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
  sampledPosts.value = getSampledPosts(10)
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
  loadNavTree()
})
</script>

<style scoped>
.post-feed {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.home-empty {
  padding: 56px 20px;
  text-align: center;
  color: var(--c-text-3);
}
.home-empty span {
  display: block;
  font-size: 32px;
  margin-bottom: 10px;
}

/* Featured Categories 2-Column Grid */
.featured-cats-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.feat-cat-card {
  position: relative;
  min-height: 158px;
  padding: 16px 18px;
  border-radius: var(--r-md);
  overflow: hidden;
  color: #fff;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  box-shadow: var(--shadow-card);
  transition: transform var(--dur) var(--ease-out), box-shadow var(--dur);
}

.feat-cat-card:hover {
  transform: translateY(-3px);
  box-shadow: var(--shadow-float);
}

.feat-cat-card__shade {
  position: absolute;
  inset: 0;
  background: linear-gradient(155deg, rgba(16, 23, 36, 0.24) 0%, rgba(16, 23, 36, 0.62) 100%);
  pointer-events: none;
}

.feat-cat-card__top,
.feat-cat-card__title,
.feat-cat-card__posts,
.feat-cat-card__more {
  position: relative;
  z-index: 1;
}

.feat-cat-card__top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 11.5px;
  font-weight: 700;
}

.feat-cat-card__count,
.feat-cat-card__parent {
  padding: 2px 9px;
  border-radius: var(--r-full);
  background: rgba(255, 255, 255, 0.2);
  backdrop-filter: blur(4px);
}

.feat-cat-card__title h3 {
  margin-top: 8px;
  font-size: 20px;
  font-weight: 800;
  text-shadow: 0 2px 8px rgba(0, 0, 0, 0.25);
}

.feat-cat-card__posts {
  list-style: none;
  margin-top: 8px;
  font-size: 12.5px;
  opacity: 0.9;
  display: grid;
  gap: 3px;
}

.feat-cat-card__posts a {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.feat-cat-card__posts a:hover {
  text-decoration: underline;
}

.feat-cat-card__more {
  align-self: flex-end;
  margin-right: -18px;
  margin-bottom: -16px;
  padding: 4px 13px;
  border-radius: var(--r-sm) 0 var(--r-md) 0;
  background: rgba(255, 255, 255, 0.22);
  font-size: 11.5px;
  font-weight: 700;
  backdrop-filter: blur(6px);
}
.feat-cat-card__more:hover {
  background: var(--c-primary);
}

/* Random Posts 2-Column Numbered List */
.shuffle-btn {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: var(--c-bg-soft);
  color: var(--c-primary);
  font-size: 13px;
  font-weight: 800;
  transition: transform 0.35s var(--ease-spring);
}
.shuffle-btn:hover {
  transform: rotate(180deg);
}

.random-grid {
  list-style: none;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px 22px;
}

.random-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 9px 12px;
  border-radius: var(--r-sm);
  transition: background-color var(--dur-fast);
}

.random-item:hover {
  background: var(--c-bg-soft);
}

.random-item__num {
  font-family: var(--font-mono);
  font-size: 15px;
  font-weight: 800;
  color: var(--c-text-3);
  opacity: 0.65;
  width: 24px;
  flex-shrink: 0;
}

.random-item:hover .random-item__num {
  color: var(--c-primary);
  opacity: 1;
}

.random-item__body {
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.random-item__cat {
  font-size: 11px;
  color: var(--c-text-3);
}

.random-item__title {
  font-size: 13.8px;
  font-weight: 600;
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition: color var(--dur-fast);
}

.random-item:hover .random-item__title {
  color: var(--c-primary);
}

@media (max-width: 720px) {
  .featured-cats-grid,
  .random-grid {
    grid-template-columns: 1fr;
  }
}
</style>
