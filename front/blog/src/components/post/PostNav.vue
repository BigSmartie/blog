<template>
  <nav v-if="prev || next" class="post-nav" aria-label="相邻文章导航">
    <router-link
      v-if="prev"
      :to="`/n/${prev.slug}`"
      class="post-nav__card"
      :style="cardBg(prev)"
    >
      <div class="post-nav__shade"></div>
      <span class="post-nav__label">← 上一篇（较新）</span>
      <strong class="post-nav__title">{{ prev.title }}</strong>
    </router-link>
    <div v-else class="post-nav__empty">
      <span>已经是最新一篇啦 🐚</span>
    </div>

    <router-link
      v-if="next"
      :to="`/n/${next.slug}`"
      class="post-nav__card post-nav__card--right"
      :style="cardBg(next)"
    >
      <div class="post-nav__shade"></div>
      <span class="post-nav__label">下一篇（较早） →</span>
      <strong class="post-nav__title">{{ next.title }}</strong>
    </router-link>
    <div v-else class="post-nav__empty post-nav__card--right">
      <span>已经是第一篇啦 🌊</span>
    </div>
  </nav>
</template>

<script setup>
import { hashToIndex } from '@/utils/content'

defineProps({
  prev: {
    type: Object,
    default: null,
  },
  next: {
    type: Object,
    default: null,
  },
})

function cardBg(post) {
  if (post.cover) {
    return {
      backgroundImage: `url(${post.cover})`,
      backgroundSize: 'cover',
      backgroundPosition: 'center',
    }
  }
  const idx = hashToIndex(post.slug || '', 4)
  return { background: `var(--grad-tide-${idx})` }
}
</script>

<style scoped>
.post-nav {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
  margin-top: 24px;
}

.post-nav__card,
.post-nav__empty {
  position: relative;
  min-height: 108px;
  padding: 18px 20px;
  border-radius: var(--r-md);
  overflow: hidden;
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 6px;
}

.post-nav__card {
  color: #fff;
  box-shadow: var(--shadow-card);
  transition: transform var(--dur) var(--ease-out), box-shadow var(--dur);
}

.post-nav__card--right {
  text-align: right;
  align-items: flex-end;
}

.post-nav__shade {
  position: absolute;
  inset: 0;
  background: rgba(16, 23, 36, 0.5);
  transition: background-color var(--dur);
}

.post-nav__card:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-float);
}

.post-nav__card:hover .post-nav__shade {
  background: rgba(16, 23, 36, 0.34);
}

.post-nav__label,
.post-nav__title {
  position: relative;
  z-index: 1;
}

.post-nav__label {
  font-size: 12px;
  opacity: 0.85;
  font-weight: 600;
}

.post-nav__title {
  font-size: 15.5px;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.post-nav__empty {
  background: var(--c-bg-soft);
  border: 1px dashed var(--c-border);
  color: var(--c-text-3);
  font-size: 13px;
}

@media (max-width: 640px) {
  .post-nav {
    grid-template-columns: 1fr;
  }
}
</style>
