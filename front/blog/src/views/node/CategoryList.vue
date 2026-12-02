<template>
  <div class="categories-view">
    <Teleport v-if="heroSlotEl" :to="heroSlotEl">
      <PageBanner
        kicker="CATEGORIES"
        title="分类专栏"
        :subtitle="`共整理 ${allCategories.length} 个主题专栏 · ${stats.postCount} 篇文章`"
        tone="sunset"
      />
    </Teleport>

    <div class="main-panel">
      <div v-if="loading && !allCategories.length" class="cat-empty">正在整理专栏目录...</div>

      <div v-else-if="allCategories.length" class="cat-grid">
        <article
          v-for="(cat, idx) in allCategories"
          :key="cat.id"
          v-reveal:zoom="idx * 60"
          class="cat-card k-card"
        >
          <router-link :to="`/n/${cat.slug}`" class="cat-card__banner" :style="bannerStyle(cat, idx)">
            <div class="cat-card__shade"></div>
            <span class="cat-card__count">{{ cat.articleCount }} 篇</span>
            <span v-if="cat.parentTitle" class="cat-card__parent">上级：{{ cat.parentTitle }}</span>
            <h3>{{ cat.title }}</h3>
          </router-link>

          <div class="cat-card__body">
            <p class="cat-card__desc">
              {{ cat.summary || `收录 ${cat.title} 相关的实践笔记与思考总结。` }}
            </p>

            <ul v-if="cat.recentPosts?.length" class="cat-card__recent">
              <li v-for="post in cat.recentPosts" :key="post.id">
                <router-link :to="`/n/${post.slug}`">
                  <span>📄 {{ post.title }}</span>
                </router-link>
              </li>
            </ul>

            <div class="cat-card__ft">
              <div class="subcat-pills">
                <router-link
                  v-for="sub in cat.subCategories"
                  :key="sub.id"
                  :to="`/n/${sub.slug}`"
                  class="k-pill"
                >
                  📂 {{ sub.title }}
                </router-link>
              </div>
              <router-link :to="`/n/${cat.slug}`" class="cat-card__enter">
                进入专栏 →
              </router-link>
            </div>
          </div>
        </article>
      </div>

      <div v-else class="cat-empty">暂时还没有创建分类专栏～</div>
    </div>
  </div>
</template>

<script setup>
import { inject, onMounted, ref } from 'vue'
import PageBanner from '@/components/layout/PageBanner.vue'
import { usePosts } from '@/composables/usePosts'

const heroSlotEl = inject('heroSlotEl', ref(null))
const { loading, allCategories, stats, loadNavTree } = usePosts()

function bannerStyle(cat, idx) {
  if (cat.cover) {
    return {
      backgroundImage: `url(${cat.cover})`,
      backgroundSize: 'cover',
      backgroundPosition: 'center',
    }
  }
  return { background: `var(--grad-tide-${idx % 4})` }
}

onMounted(() => {
  document.title = '分类专栏 · BigSmartie'
  loadNavTree()
})
</script>

<style scoped>
.cat-empty {
  padding: 48px 20px;
  text-align: center;
  color: var(--c-text-3);
}

.cat-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(270px, 1fr));
  gap: 18px;
}

.cat-card {
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.cat-card:hover {
  border-color: var(--c-primary);
  box-shadow: var(--shadow-hover);
}

.cat-card__banner {
  position: relative;
  height: 124px;
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  color: #fff;
  overflow: hidden;
}

.cat-card__shade {
  position: absolute;
  inset: 0;
  background: linear-gradient(180deg, rgba(12, 18, 28, 0.12), rgba(12, 18, 28, 0.58));
}

.cat-card__count,
.cat-card__parent,
.cat-card__banner h3 {
  position: relative;
  z-index: 1;
}

.cat-card__count {
  position: absolute;
  top: 12px;
  right: 12px;
  padding: 2px 10px;
  border-radius: var(--r-full);
  background: rgba(255, 255, 255, 0.22);
  backdrop-filter: blur(4px);
  font-size: 11.5px;
  font-weight: 700;
}

.cat-card__parent {
  position: absolute;
  top: 12px;
  left: 12px;
  padding: 2px 9px;
  border-radius: var(--r-full);
  background: rgba(0, 0, 0, 0.28);
  font-size: 11px;
}

.cat-card__banner h3 {
  font-size: 20px;
  font-weight: 800;
  text-shadow: 0 2px 10px rgba(0, 0, 0, 0.25);
}

.cat-card__body {
  flex: 1;
  padding: 16px 18px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.cat-card__desc {
  font-size: 13.5px;
  color: var(--c-text-2);
  line-height: 1.65;
}

.cat-card__recent {
  list-style: none;
  display: grid;
  gap: 6px;
  padding-top: 8px;
  border-top: 1px dashed var(--c-border);
}

.cat-card__recent a {
  display: block;
  font-size: 13px;
  color: var(--c-text-2);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.cat-card__recent a:hover {
  color: var(--c-primary);
}

.cat-card__ft {
  margin-top: auto;
  padding-top: 8px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.subcat-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.cat-card__enter {
  margin-left: auto;
  font-size: 12.5px;
  font-weight: 700;
  color: var(--c-primary);
  white-space: nowrap;
}
</style>
