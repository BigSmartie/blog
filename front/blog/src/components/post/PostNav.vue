<template>
  <nav v-if="prev || next" class="post-nav" aria-label="相邻文章导航">
    <router-link v-if="prev" :to="`/n/${prev.slug}`" class="post-nav__item">
      <span class="post-nav__label mono-num">← PREV</span>
      <strong class="post-nav__title">{{ prev.title }}</strong>
    </router-link>
    <div v-else class="post-nav__empty">
      <span class="post-nav__label mono-num">PREV</span>
      <span>已是最新一篇</span>
    </div>

    <router-link v-if="next" :to="`/n/${next.slug}`" class="post-nav__item post-nav__item--right">
      <span class="post-nav__label mono-num">NEXT →</span>
      <strong class="post-nav__title">{{ next.title }}</strong>
    </router-link>
    <div v-else class="post-nav__empty post-nav__item--right">
      <span class="post-nav__label mono-num">NEXT</span>
      <span>已是第一篇</span>
    </div>
  </nav>
</template>

<script setup>
defineProps({
  prev: { type: Object, default: null },
  next: { type: Object, default: null },
})
</script>

<style scoped>
.post-nav {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 24px;
  margin-top: 36px;
  padding: 24px 0;
  border-top: 1px solid var(--c-border);
  border-bottom: 1px solid var(--c-border);
}

.post-nav__item,
.post-nav__empty {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.post-nav__item--right {
  text-align: right;
  align-items: flex-end;
}

.post-nav__label {
  font-size: 10.5px;
  letter-spacing: 0.14em;
  color: var(--c-text-3);
}

.post-nav__title {
  font-family: var(--font-serif);
  font-size: 16.5px;
  font-weight: 500;
  line-height: 1.4;
  color: var(--c-text);
  transition: color var(--dur-fast);
}

.post-nav__item:hover .post-nav__title {
  color: var(--c-accent);
}

.post-nav__empty {
  font-size: 13px;
  color: var(--c-text-3);
}

@media (max-width: 640px) {
  .post-nav {
    grid-template-columns: 1fr;
    gap: 20px;
  }

  .post-nav__item--right {
    text-align: left;
    align-items: flex-start;
    padding-top: 16px;
    border-top: 1px solid var(--c-border-soft);
  }
}
</style>
