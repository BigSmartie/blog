<template>
  <div class="archives-page vellum-sheet">
    <header class="page-head">
      <p class="page-eyebrow">CHRONOLOGY · ARCHIVES</p>
      <h1 class="page-title">时间<em>归档</em></h1>
      <p class="page-subtitle mono-num">
        共记录 {{ chronologicalPosts.length }} 篇文章 · 按时间倒序排列
      </p>
    </header>

    <div v-if="loading && !chronologicalPosts.length" class="state-empty">正在整理时间轴...</div>

    <div v-else-if="years.length" class="archive-ledger">
      <section v-for="year in years" :key="year" class="year-block">
        <div class="year-aside">
          <h2 class="year-num mono-num">{{ year }}</h2>
          <span class="year-count mono-num">{{ grouped[year].length }} 篇</span>
        </div>

        <ol class="year-rows">
          <li v-for="post in grouped[year]" :key="post.id">
            <router-link :to="`/n/${post.slug}`" class="arc-row">
              <time class="arc-row__date mono-num">{{ formatMonthDay(post.created_at) }}</time>
              <span class="arc-row__title">{{ post.title }}</span>
              <span v-if="post.category_title" class="arc-row__cat">{{ post.category_title }}</span>
            </router-link>
          </li>
        </ol>
      </section>
    </div>

    <div v-else class="state-empty">暂时还没有归档文章。</div>
  </div>
</template>

<script setup>
import { computed, onMounted } from 'vue'
import { usePosts } from '@/composables/usePosts'
import { formatMonthDay } from '@/utils/content'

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

onMounted(() => {
  document.title = '时间归档 · BigSmartie'
  loadNavTree()
})
</script>

<style scoped>
.state-empty {
  padding: 64px 0;
  text-align: center;
  font-size: 14px;
  color: var(--c-text-3);
}

.archive-ledger {
  display: flex;
  flex-direction: column;
  gap: 44px;
}

.year-block {
  display: grid;
  grid-template-columns: 120px minmax(0, 1fr);
  gap: 32px;
  align-items: start;
}

.year-aside {
  position: sticky;
  top: 88px;
  padding-top: 8px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.year-num {
  font-size: 24px;
  font-weight: 400;
  color: var(--c-text);
  line-height: 1.2;
}

.year-count {
  font-size: 11.5px;
  color: var(--c-text-3);
}

.year-rows {
  list-style: none;
  border-top: 1px solid var(--c-border);
}

.arc-row {
  display: flex;
  align-items: baseline;
  gap: 20px;
  padding: 13px 0;
  border-bottom: 1px solid var(--c-border-soft);
  transition: color var(--dur-fast);
}

.arc-row__date {
  font-size: 12.5px;
  color: var(--c-text-3);
  flex-shrink: 0;
  width: 46px;
}

.arc-row__title {
  flex: 1;
  min-width: 0;
  font-family: var(--font-serif);
  font-size: 17px;
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition: color var(--dur-fast);
}

.arc-row:hover .arc-row__title {
  color: var(--c-accent);
}

.arc-row__cat {
  font-size: 12px;
  color: var(--c-text-3);
  flex-shrink: 0;
}

@media (max-width: 720px) {
  .year-block {
    grid-template-columns: 1fr;
    gap: 12px;
  }

  .year-aside {
    position: static;
    flex-direction: row;
    align-items: baseline;
    gap: 12px;
  }

  .arc-row__cat {
    display: none;
  }
}
</style>
