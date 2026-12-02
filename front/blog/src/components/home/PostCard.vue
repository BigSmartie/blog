<template>
  <article
    class="post-card"
    :class="{ 'post-card--reverse': reverse }"
  >
    <!-- Diagonal Clip-Path Cover (with 4-Phase Tide Gradient LQIP Fallback) -->
    <router-link :to="`/n/${post.slug}`" class="post-card__cover" :style="fallbackBgStyle">
      <img
        v-if="post.cover"
        :src="post.cover"
        :alt="post.title"
        loading="lazy"
        class="post-card__img"
      />
      <div v-else class="post-card__placeholder">
        <span class="post-card__glyph">{{ post.title?.slice(0, 1) || '✦' }}</span>
        <span class="post-card__watermark">{{ categoryLabel }}</span>
        <svg class="post-card__wave" viewBox="0 0 200 24" preserveAspectRatio="none">
          <path d="M0 12 Q25 2 50 12 T100 12 T150 12 T200 12 V24 H0 Z" fill="rgba(255,255,255,0.25)" />
        </svg>
      </div>
    </router-link>

    <!-- Text Info Half -->
    <div class="post-card__info">
      <!-- Top Metadata Strip (blog.cosine.ren layout) -->
      <div class="post-card__topline">
        <div class="post-card__badges">
          <span v-if="post.is_pinned" class="k-badge">📌 置顶</span>
          <span v-else-if="isLatest" class="k-badge k-badge--sea">NEW</span>
          <router-link
            v-if="post.category_slug"
            :to="`/n/${post.category_slug}`"
            class="post-card__cat"
          >
            🚩 {{ categoryLabel }}
          </router-link>
          <span v-else class="post-card__cat">🚩 {{ categoryLabel }}</span>
        </div>

        <div class="post-card__metrics">
          <span>📅 {{ formatDate(post.created_at) }}</span>
          <span>{{ formatWordCount(wordCount) }}</span>
          <span>⏱ {{ readingMins }} min</span>
          <span v-if="post.view_count">👁 {{ post.view_count }}</span>
        </div>
      </div>

      <!-- Title -->
      <router-link :to="`/n/${post.slug}`" class="post-card__title-link">
        <h3 class="post-card__title">{{ post.title }}</h3>
      </router-link>

      <!-- Excerpt -->
      <p class="post-card__excerpt">{{ excerpt }}</p>

      <!-- Bottom Opposite-Corner "more..." Pill Tab (blog.cosine.ren signature!) -->
      <div class="post-card__footer">
        <div class="post-card__crumbs">
          <template v-if="post.breadcrumbs?.length > 1">
            <span v-for="crumb in post.breadcrumbs" :key="crumb.id" class="crumb-tag">
              #{{ crumb.title }}
            </span>
          </template>
        </div>

        <router-link :to="`/n/${post.slug}`" class="post-card__more">
          more...
        </router-link>
      </div>
    </div>
  </article>
</template>

<script setup>
import { computed } from 'vue'
import {
  estimateReadingMinutes,
  extractExcerpt,
  formatDate,
  formatWordCount,
  getWordCount,
  hashToIndex,
} from '@/utils/content'

const props = defineProps({
  post: {
    type: Object,
    required: true,
  },
  reverse: {
    type: Boolean,
    default: false,
  },
  isLatest: {
    type: Boolean,
    default: false,
  },
})

const categoryLabel = computed(() => {
  return props.post.category_title || props.post.parent_title || '随笔手记'
})

const excerpt = computed(() => extractExcerpt(props.post, 115))
const wordCount = computed(() => getWordCount(props.post))
const readingMins = computed(() => estimateReadingMinutes(props.post))

const fallbackBgStyle = computed(() => {
  const idx = hashToIndex(props.post.slug || String(props.post.id || ''), 4)
  return { background: `var(--grad-tide-${idx})` }
})
</script>

<style scoped>
.post-card {
  position: relative;
  display: flex;
  min-height: 190px;
  border-radius: var(--r-md);
  background: var(--c-bg-elevated);
  border: 1px solid var(--c-border);
  overflow: hidden;
  box-shadow: var(--shadow-card);
  transition: border-color var(--dur) var(--ease-in-out),
              box-shadow var(--dur) var(--ease-in-out),
              transform var(--dur) var(--ease-out);
}

.post-card:hover {
  border-color: var(--c-primary);
  box-shadow: var(--shadow-hover);
  transform: translateY(-2px);
}

/* Cover Half with Diagonal Clip-Path */
.post-card__cover {
  position: relative;
  flex: 0 0 43%;
  max-height: 210px;
  overflow: hidden;
  clip-path: polygon(0 0, 100% 0, 91% 100%, 0 100%);
}

.post-card--reverse .post-card__cover {
  order: 2;
  clip-path: polygon(9% 0, 100% 0, 100% 100%, 0 100%);
}

.post-card__img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.55s var(--ease-out), filter var(--dur);
}

.post-card:hover .post-card__img {
  transform: scale(1.06);
  filter: brightness(0.92);
}

/* Tide LQIP Placeholder */
.post-card__placeholder {
  width: 100%;
  height: 100%;
  min-height: 186px;
  position: relative;
  display: grid;
  place-items: center;
  padding: 16px;
  transition: transform 0.55s var(--ease-out);
}

.post-card:hover .post-card__placeholder {
  transform: scale(1.04);
}

.post-card__glyph {
  font-size: 52px;
  font-weight: 800;
  color: rgba(255, 255, 255, 0.88);
  text-shadow: 0 6px 18px rgba(0, 0, 0, 0.15);
  user-select: none;
}

.post-card__watermark {
  position: absolute;
  top: 12px;
  left: 14px;
  padding: 2px 10px;
  border-radius: var(--r-full);
  font-size: 11px;
  font-weight: 700;
  color: rgba(255, 255, 255, 0.92);
  background: rgba(0, 0, 0, 0.18);
  backdrop-filter: blur(4px);
}

.post-card--reverse .post-card__watermark {
  left: auto;
  right: 14px;
}

.post-card__wave {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  width: 100%;
  height: 22px;
}

/* Info Half */
.post-card__info {
  flex: 1;
  min-width: 0;
  padding: 18px 22px 16px;
  display: flex;
  flex-direction: column;
}

.post-card__topline {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 6px 12px;
  margin-bottom: 8px;
}

.post-card__badges {
  display: flex;
  align-items: center;
  gap: 8px;
}

.post-card__cat {
  font-size: 12px;
  font-weight: 700;
  color: var(--c-primary);
}
.post-card__cat:hover {
  text-decoration: underline;
}

.post-card__metrics {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  font-size: 11.5px;
  color: var(--c-text-3);
}

.post-card__title {
  font-size: 19px;
  font-weight: 700;
  line-height: 1.4;
  color: var(--c-text);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  transition: color var(--dur-fast);
}

.post-card:hover .post-card__title {
  color: var(--c-primary);
}

.post-card__excerpt {
  margin-top: 8px;
  font-size: 13.8px;
  line-height: 1.68;
  color: var(--c-text-2);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.post-card__footer {
  margin-top: auto;
  padding-top: 12px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.post-card--reverse .post-card__footer {
  flex-direction: row-reverse;
}

.post-card__crumbs {
  display: flex;
  gap: 6px;
  overflow: hidden;
}

.crumb-tag {
  font-size: 11.5px;
  color: var(--c-text-3);
}

/* Koharu Opposite-Corner "more..." Tab */
.post-card__more {
  margin-right: -22px;
  margin-bottom: -16px;
  padding: 6px 16px;
  border-radius: var(--r-md) 0 var(--r-md) 0;
  background: var(--c-primary-grad);
  color: #fff;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.03em;
  transition: filter var(--dur-fast), padding var(--dur-fast);
}

.post-card--reverse .post-card__more {
  margin-right: 0;
  margin-left: -22px;
  border-radius: 0 var(--r-md) 0 var(--r-md);
}

.post-card__more:hover {
  filter: brightness(1.08);
  padding-inline: 20px;
}

/* Native CSS Container Query (blog.cosine.ren technique!) */
@container maincol (max-width: 620px) {
  .post-card {
    flex-direction: column;
    min-height: auto;
  }
  .post-card__cover,
  .post-card--reverse .post-card__cover {
    order: 0;
    flex-basis: 168px;
    max-height: 168px;
    clip-path: none;
  }
  .post-card--reverse .post-card__footer {
    flex-direction: row;
  }
  .post-card--reverse .post-card__more {
    margin-left: 0;
    margin-right: -22px;
    border-radius: var(--r-md) 0 var(--r-md) 0;
  }
}

/* Fallback Media Query if container query context is absent */
@media (max-width: 680px) {
  .post-card {
    flex-direction: column;
    min-height: auto;
  }
  .post-card__cover,
  .post-card--reverse .post-card__cover {
    order: 0;
    flex-basis: 168px;
    max-height: 168px;
    clip-path: none;
  }
}
</style>
