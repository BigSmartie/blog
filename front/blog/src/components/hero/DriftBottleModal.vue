<template>
  <Teleport to="body">
    <Transition name="letter">
      <div
        v-if="driftBottleTarget"
        class="bottle-mask"
        @click.self="throwBack"
      >
        <article class="bottle-letter">
          <div class="bottle-letter__stamp">🍾 来自潮汐的漂流瓶</div>

          <div
            class="bottle-letter__cover"
            :style="coverStyle"
          >
            <img v-if="driftBottleTarget.cover" :src="driftBottleTarget.cover" :alt="driftBottleTarget.title" />
            <span v-else class="bottle-letter__initial">{{ driftBottleTarget.title?.slice(0, 1) }}</span>
            <span class="bottle-letter__cat">{{ driftBottleTarget.category_title || '随笔' }}</span>
          </div>

          <h3 class="bottle-letter__title">{{ driftBottleTarget.title }}</h3>
          <p class="bottle-letter__excerpt">{{ extractExcerpt(driftBottleTarget, 110) }}</p>

          <div class="bottle-letter__meta">
            <span>📅 {{ formatDate(driftBottleTarget.created_at) }}</span>
            <span>⏱ 约 {{ estimateReadingMinutes(driftBottleTarget) }} 分钟阅读</span>
          </div>

          <div class="bottle-letter__actions">
            <button type="button" class="k-btn" @click="pickAnother">换一只瓶子</button>
            <button type="button" class="k-btn" @click="throwBack">扔回海里</button>
            <button type="button" class="k-btn k-btn--primary" @click="goRead">去看看 →</button>
          </div>
        </article>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useFunPrefs } from '@/composables/useFunPrefs'
import { usePosts } from '@/composables/usePosts'
import {
  estimateReadingMinutes,
  extractExcerpt,
  formatDate,
  hashToIndex,
} from '@/utils/content'

const router = useRouter()
const { driftBottleTarget } = useFunPrefs()
const { pickRandomPost } = usePosts()

const coverStyle = computed(() => {
  if (!driftBottleTarget.value || driftBottleTarget.value.cover) return {}
  const idx = hashToIndex(driftBottleTarget.value.slug || '', 4)
  return { background: `var(--grad-tide-${idx})` }
})

function throwBack() {
  driftBottleTarget.value = null
}

function pickAnother() {
  const next = pickRandomPost(driftBottleTarget.value?.slug || '')
  if (next) driftBottleTarget.value = next
}

function goRead() {
  if (!driftBottleTarget.value) return
  const slug = driftBottleTarget.value.slug
  driftBottleTarget.value = null
  router.push(`/n/${slug}`)
}
</script>

<style scoped>
.bottle-mask {
  position: fixed;
  inset: 0;
  z-index: 300;
  background: rgba(16, 23, 36, 0.52);
  backdrop-filter: blur(6px);
  display: grid;
  place-items: center;
  padding: 20px;
}

.bottle-letter {
  width: min(460px, 94vw);
  padding: 26px 26px 24px;
  border-radius: var(--r-lg);
  background: var(--c-card);
  border: 1px solid var(--c-border);
  box-shadow: var(--shadow-float);
  position: relative;
}

.bottle-letter__stamp {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  font-weight: 700;
  color: var(--c-sea);
  background: var(--c-sea-soft);
  padding: 4px 12px;
  border-radius: var(--r-full);
  margin-bottom: 14px;
}

.bottle-letter__cover {
  position: relative;
  height: 148px;
  border-radius: var(--r-md);
  overflow: hidden;
  display: grid;
  place-items: center;
  margin-bottom: 16px;
}

.bottle-letter__cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.bottle-letter__initial {
  font-size: 48px;
  font-weight: 800;
  color: rgba(255, 255, 255, 0.88);
  text-shadow: 0 4px 14px rgba(0, 0, 0, 0.16);
}

.bottle-letter__cat {
  position: absolute;
  left: 12px;
  bottom: 10px;
  padding: 3px 10px;
  border-radius: var(--r-full);
  font-size: 11.5px;
  font-weight: 700;
  background: rgba(0, 0, 0, 0.42);
  color: #fff;
  backdrop-filter: blur(6px);
}

.bottle-letter__title {
  font-size: 20px;
  font-weight: 700;
  line-height: 1.4;
  color: var(--c-text);
}

.bottle-letter__excerpt {
  margin-top: 8px;
  font-size: 14px;
  color: var(--c-text-2);
  line-height: 1.7;
}

.bottle-letter__meta {
  display: flex;
  gap: 16px;
  margin-top: 14px;
  font-size: 12px;
  color: var(--c-text-3);
}

.bottle-letter__actions {
  display: flex;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 20px;
}

.letter-enter-active,
.letter-leave-active {
  transition: opacity 0.25s var(--ease-out);
}
.letter-enter-active .bottle-letter,
.letter-leave-active .bottle-letter {
  transition: transform 0.34s var(--ease-spring), opacity 0.25s;
}
.letter-enter-from,
.letter-leave-to {
  opacity: 0;
}
.letter-enter-from .bottle-letter,
.letter-leave-to .bottle-letter {
  transform: scale(0.75) translateY(24px);
}
</style>
