<template>
  <div class="categories-page vellum-sheet">
    <header class="page-head">
      <p class="page-eyebrow">INDEX · COLUMNS</p>
      <h1 class="page-title">分类<em>专栏</em></h1>
      <p class="page-subtitle mono-num">
        共 {{ allCategories.length }} 个主题专栏 · 收录 {{ stats.postCount }} 篇文章
      </p>
    </header>

    <div v-if="loading && !allCategories.length" class="state-empty">正在整理专栏目录...</div>

    <div v-else-if="allCategories.length" class="cat-grid">
      <article v-for="(cat, idx) in allCategories" :key="cat.id" class="cat-item">
        <div class="cat-item__top mono-num">
          <span>{{ String(idx + 1).padStart(2, '0') }}</span>
          <span v-if="cat.parentTitle" class="cat-item__parent">{{ cat.parentTitle }} /</span>
          <span class="cat-item__count">{{ cat.articleCount }} 篇</span>
        </div>

        <router-link :to="`/n/${cat.slug}`" class="cat-item__title-link">
          <h2 class="cat-item__title">{{ cat.title }}</h2>
        </router-link>

        <p class="cat-item__desc">
          {{ cat.summary || `收录 ${cat.title} 相关的技术笔记与思考整理。` }}
        </p>

        <ul v-if="cat.recentPosts?.length" class="cat-item__recent">
          <li v-for="post in cat.recentPosts" :key="post.id">
            <router-link :to="`/n/${post.slug}`">{{ post.title }}</router-link>
          </li>
        </ul>

        <div class="cat-item__foot">
          <div v-if="cat.subCategories?.length" class="sub-links">
            <router-link
              v-for="sub in cat.subCategories"
              :key="sub.id"
              :to="`/n/${sub.slug}`"
              class="tag-chip"
            >
              {{ sub.title }}
            </router-link>
          </div>
          <router-link :to="`/n/${cat.slug}`" class="cat-item__enter">
            浏览专栏 →
          </router-link>
        </div>
      </article>
    </div>

    <div v-else class="state-empty">暂时还没有创建分类专栏。</div>
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { usePosts } from '@/composables/usePosts'

const { loading, allCategories, stats, loadNavTree } = usePosts()

onMounted(() => {
  document.title = '分类专栏 · BigSmartie'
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

.cat-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 44px;
}

.cat-item {
  padding: 28px 0;
  border-bottom: 1px solid var(--c-border);
  display: flex;
  flex-direction: column;
}

.cat-item__top {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 11.5px;
  color: var(--c-text-3);
  margin-bottom: 10px;
}

.cat-item__parent {
  color: var(--c-text-3);
}

.cat-item__count {
  margin-left: auto;
}

.cat-item__title {
  font-family: var(--font-serif);
  font-size: 23px;
  font-weight: 500;
  line-height: 1.3;
  color: var(--c-text);
  transition: color var(--dur-fast);
}

.cat-item__title-link:hover .cat-item__title {
  color: var(--c-accent);
}

.cat-item__desc {
  margin-top: 8px;
  font-size: 14px;
  line-height: 1.68;
  color: var(--c-text-2);
}

.cat-item__recent {
  list-style: none;
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px solid var(--c-border-soft);
  display: grid;
  gap: 6px;
}

.cat-item__recent a {
  display: block;
  font-size: 13.5px;
  color: var(--c-text-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition: color var(--dur-fast);
}

.cat-item__recent a::before {
  content: '— ';
  color: var(--c-text-3);
}

.cat-item__recent a:hover {
  color: var(--c-accent);
}

.cat-item__foot {
  margin-top: auto;
  padding-top: 16px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.sub-links {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.cat-item__enter {
  margin-left: auto;
  font-size: 12.5px;
  color: var(--c-accent);
  white-space: nowrap;
}

.cat-item__enter:hover {
  color: var(--c-accent-hover);
}

@media (max-width: 768px) {
  .cat-grid {
    grid-template-columns: 1fr;
  }
}
</style>
