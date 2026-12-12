<template>
  <article class="entry" :class="{ 'entry--featured': featured }">
    <div class="entry__body">
      <div class="entry__meta mono-num">
        <span v-if="post.is_pinned" class="entry__pin">置顶</span>
        <time>{{ formatDate(post.created_at) }}</time>
        <span class="entry__sep">·</span>
        <router-link
          v-if="post.category_slug"
          :to="`/n/${post.category_slug}`"
          class="entry__cat"
        >
          {{ categoryLabel }}
        </router-link>
        <span v-else class="entry__cat">{{ categoryLabel }}</span>
        <span class="entry__sep">·</span>
        <span>{{ readingMins }} min</span>
        <template v-if="post.view_count">
          <span class="entry__sep">·</span>
          <span>{{ post.view_count }} 阅读</span>
        </template>
      </div>

      <router-link :to="`/n/${post.slug}`" class="entry__title-link">
        <h3 class="entry__title">{{ post.title }}</h3>
      </router-link>

      <p class="entry__excerpt">{{ excerpt }}</p>
    </div>

    <router-link
      v-if="post.cover"
      :to="`/n/${post.slug}`"
      class="entry__media"
      tabindex="-1"
      aria-hidden="true"
    >
      <img :src="post.cover" :alt="post.title" loading="lazy" />
    </router-link>
  </article>
</template>

<script setup>
import { computed } from 'vue'
import { estimateReadingMinutes, extractExcerpt, formatDate } from '@/utils/content'

const props = defineProps({
  post: { type: Object, required: true },
  featured: { type: Boolean, default: false },
})

const categoryLabel = computed(() => {
  return props.post.category_title || props.post.parent_title || '随笔'
})

const excerpt = computed(() => extractExcerpt(props.post, props.featured ? 150 : 115))
const readingMins = computed(() => estimateReadingMinutes(props.post))
</script>

<style scoped>
.entry {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 28px;
  padding: 26px 0;
  border-bottom: 1px solid var(--c-border);
}

.entry--featured {
  padding: 30px 0;
}

.entry__body {
  flex: 1;
  min-width: 0;
}

.entry__meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
  font-size: 12px;
  color: var(--c-text-3);
  margin-bottom: 8px;
}

.entry__pin {
  padding: 1px 6px;
  border-radius: var(--r-xs);
  border: 1px solid var(--c-accent-border);
  background: var(--c-accent-soft);
  color: var(--c-accent);
  font-size: 10.5px;
  letter-spacing: 0.04em;
}

.entry__sep {
  opacity: 0.45;
}

.entry__cat {
  color: var(--c-text-2);
  transition: color var(--dur-fast);
}

a.entry__cat:hover {
  color: var(--c-accent);
}

.entry__title-link {
  display: block;
}

.entry__title {
  font-family: var(--font-serif);
  font-size: 21px;
  font-weight: 500;
  line-height: 1.38;
  letter-spacing: -0.01em;
  color: var(--c-text);
  transition: color var(--dur-fast) var(--ease);
}

.entry--featured .entry__title {
  font-size: clamp(23px, 2.6vw, 27px);
}

.entry__title-link:hover .entry__title {
  color: var(--c-accent);
}

.entry__excerpt {
  margin-top: 8px;
  font-size: 14.5px;
  line-height: 1.72;
  color: var(--c-text-2);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.entry__media {
  flex-shrink: 0;
  width: 156px;
  aspect-ratio: 16 / 10;
  margin-top: 4px;
  border-radius: var(--r-xs);
  overflow: hidden;
  border: 1px solid var(--c-border-soft);
  background: var(--c-bg-soft);
}

.entry--featured .entry__media {
  width: 210px;
}

.entry__media img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: opacity var(--dur) var(--ease);
}

.entry:hover .entry__media img {
  opacity: 0.88;
}

@media (max-width: 640px) {
  .entry {
    flex-direction: column-reverse;
    gap: 14px;
    padding: 22px 0;
  }

  .entry__media,
  .entry--featured .entry__media {
    width: 100%;
    max-height: 200px;
    margin-top: 0;
  }

  .entry__title {
    font-size: 19px;
  }
}
</style>
