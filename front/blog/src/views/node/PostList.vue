<template>
  <div class="posts-page">
    <header class="posts-head vellum-sheet">
      <div class="posts-head__copy">
        <p class="page-eyebrow">ARTICLES · ALL ESSAYS</p>
        <h1 class="page-title">全部<em>文章</em></h1>
        <p class="page-subtitle">
          工程架构、算法题解、工具折腾与日常阅读思考的完整目录。
        </p>
      </div>

      <dl class="posts-head__stats mono-num">
        <div>
          <dt>POSTS</dt>
          <dd>{{ String(stats.postCount).padStart(2, '0') }}</dd>
        </div>
        <div>
          <dt>COLUMNS</dt>
          <dd>{{ String(stats.categoryCount).padStart(2, '0') }}</dd>
        </div>
        <div>
          <dt>WORDS</dt>
          <dd>{{ formattedWords }}</dd>
        </div>
      </dl>
    </header>

    <div class="posts-grid">
      <section ref="feedTopRef" class="posts-stream vellum-sheet">
        <CategoryBar
          v-if="topCategories.length"
          :categories="topCategories"
          :model-value="activeCategory"
          @update:model-value="selectCategory"
        />

        <div v-if="loading && !allPosts.length" class="state-empty">
          正在加载文章列表...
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

      <div class="posts-rail vellum-sheet">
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

const PAGE_SIZE = 8

const route = useRoute()
const router = useRouter()
const feedTopRef = ref(null)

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
  router.replace({ path: '/posts', query })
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
  document.title = '文章 · BigSmartie'
  loadNavTree()
})
</script>

<style scoped>
.posts-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 28px;
  margin-bottom: 24px;
  padding: 30px 36px;
}

.posts-head__copy {
  max-width: 580px;
}

.posts-head__stats {
  display: flex;
  align-items: baseline;
  gap: 28px;
  flex-shrink: 0;
}

.posts-head__stats dt {
  font-size: 10px;
  letter-spacing: 0.14em;
  color: var(--c-text-3);
  margin-bottom: 3px;
}

.posts-head__stats dd {
  font-size: 20px;
  color: var(--c-text);
}

.posts-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 292px;
  gap: 24px;
  align-items: start;
}

.posts-stream {
  min-width: 0;
}

.posts-rail {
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
  .posts-head {
    flex-direction: column;
    align-items: flex-start;
    padding: 24px 22px;
  }

  .posts-grid {
    grid-template-columns: 1fr;
  }

  .posts-rail {
    position: static;
  }
}

@media (max-width: 560px) {
  .random-row__cat {
    display: none;
  }
}
</style>
