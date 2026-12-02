<template>
  <div class="archives-view">
    <Teleport v-if="heroSlotEl" :to="heroSlotEl">
      <PageBanner
        kicker="ARCHIVES"
        title="时间归档"
        :subtitle="`共记录 ${chronologicalPosts.length} 篇文章 · 按时间脉络回溯`"
        tone="sea"
      />
    </Teleport>

    <div class="main-panel">
      <div v-if="loading && !chronologicalPosts.length" class="arc-empty">正在整理时间轴...</div>

      <div v-else-if="years.length" class="arc-timeline">
        <section v-for="year in years" :key="year" class="year-group">
          <header class="year-hd">
            <span class="year-hd__num">{{ year }}</span>
            <span class="year-hd__count">{{ grouped[year].length }} 篇</span>
          </header>

          <div class="year-list">
            <router-link
              v-for="(post, idx) in grouped[year]"
              :key="post.id"
              v-reveal="idx * 35"
              :to="`/n/${post.slug}`"
              class="arc-row"
            >
              <span class="arc-row__dot"></span>

              <div class="arc-row__thumb" :style="thumbStyle(post)">
                <img v-if="post.cover" :src="post.cover" :alt="post.title" loading="lazy" />
                <span v-else>{{ post.title?.slice(0, 1) }}</span>
              </div>

              <time class="arc-row__date">{{ formatMonthDay(post.created_at) }}</time>

              <strong class="arc-row__title">{{ post.title }}</strong>

              <span v-if="post.category_title" class="arc-row__cat">
                {{ post.category_title }}
              </span>
            </router-link>
          </div>
        </section>
      </div>

      <div v-else class="arc-empty">还没有归档文章～</div>
    </div>
  </div>
</template>

<script setup>
import { computed, inject, onMounted, ref } from 'vue'
import PageBanner from '@/components/layout/PageBanner.vue'
import { usePosts } from '@/composables/usePosts'
import { formatMonthDay, hashToIndex } from '@/utils/content'

const heroSlotEl = inject('heroSlotEl', ref(null))
const { loading, chronologicalPosts, loadNavTree } = usePosts()

const grouped = computed(() => {
  return chronologicalPosts.value.reduce((acc, post) => {
    const y = new Date(post.created_at).getFullYear() || '更早'
    if (!acc[y]) acc[y] = []
    acc[y].push(post)
    return acc
  }, {})
})

const years = computed(() => {
  return Object.keys(grouped.value).sort((a, b) => Number(b) - Number(a))
})

function thumbStyle(post) {
  if (post.cover) return {}
  const idx = hashToIndex(post.slug || '', 4)
  return { background: `var(--grad-tide-${idx})` }
}

onMounted(() => {
  document.title = '时间归档 · BigSmartie'
  loadNavTree()
})
</script>

<style scoped>
.arc-empty {
  padding: 48px 20px;
  text-align: center;
  color: var(--c-text-3);
}

.arc-timeline {
  display: flex;
  flex-direction: column;
  gap: 28px;
}

.year-hd {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin-bottom: 12px;
}

.year-hd__num {
  font-size: 28px;
  font-weight: 800;
  color: var(--c-text);
  font-family: var(--font-mono);
}

.year-hd__count {
  font-size: 12.5px;
  color: var(--c-text-3);
  padding: 2px 9px;
  border-radius: var(--r-full);
  background: var(--c-bg-soft);
}

.year-list {
  position: relative;
  padding-left: 20px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.year-list::before {
  content: '';
  position: absolute;
  left: 6px;
  top: 12px;
  bottom: 12px;
  width: 2px;
  background: var(--c-border);
}

.arc-row {
  position: relative;
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 10px 14px;
  border-radius: var(--r-sm);
  transition: background-color var(--dur-fast), transform var(--dur-fast);
}

.arc-row:hover {
  background: var(--c-bg-soft);
  transform: translateX(4px);
}

.arc-row__dot {
  position: absolute;
  left: -18px;
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: var(--c-card);
  border: 2px solid var(--c-primary);
  transition: background-color var(--dur-fast), transform var(--dur-fast);
}

.arc-row:hover .arc-row__dot {
  background: var(--c-primary);
  transform: scale(1.25);
}

.arc-row__thumb {
  width: 44px;
  height: 44px;
  border-radius: 8px;
  overflow: hidden;
  flex-shrink: 0;
  display: grid;
  place-items: center;
  color: #fff;
  font-weight: 800;
  font-size: 16px;
}

.arc-row__thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.arc-row__date {
  font-family: var(--font-mono);
  font-size: 13px;
  color: var(--c-text-3);
  flex-shrink: 0;
}

.arc-row__title {
  flex: 1;
  min-width: 0;
  font-size: 15.5px;
  font-weight: 600;
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition: color var(--dur-fast);
}

.arc-row:hover .arc-row__title {
  color: var(--c-primary);
}

.arc-row__cat {
  padding: 2px 10px;
  border-radius: var(--r-full);
  background: var(--c-primary-soft);
  color: var(--c-primary);
  font-size: 11.5px;
  font-weight: 700;
  flex-shrink: 0;
}

@media (max-width: 640px) {
  .arc-row__cat {
    display: none;
  }
}
</style>
