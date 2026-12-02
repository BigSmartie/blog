<template>
  <header class="post-hd" :style="fallbackGradStyle">
    <!-- Optional Tilted Blurred Cover Layer -->
    <div v-if="node.cover" class="post-hd__cover-wrap" aria-hidden="true">
      <img :src="node.cover" alt="" class="post-hd__cover" />
    </div>
    <CoastalBackdrop variant="post" />
    <div class="post-hd__shade" aria-hidden="true"></div>

    <!-- Centered Title & Metadata (Koharu style) -->
    <div class="post-hd__inner">
      <div class="post-hd__badges">
        <span v-if="categoryTitle" class="hd-pill">📂 {{ categoryTitle }}</span>
        <span v-else-if="node.type === 2" class="hd-pill">📂 分类专栏</span>
        <span v-if="node.is_pinned" class="hd-pill hd-pill--pin">📌 置顶</span>
        <span v-if="node.status === 1" class="hd-pill hd-pill--warn">草稿</span>
        <span v-if="node.visibility === 2" class="hd-pill hd-pill--warn">私密</span>
      </div>

      <h1 class="post-hd__title">{{ node.title }}</h1>

      <div class="post-hd__meta">
        <span>📅 发布于 {{ formatDate(node.created_at) }}</span>
        <span v-if="showUpdated">🔄 更新于 {{ formatDate(node.updated_at) }}</span>
        <template v-if="node.type === 1">
          <span>📝 {{ formatWordCount(wordCount) }}</span>
          <span>⏱ 约 {{ readingMins }} 分钟</span>
          <span>👁 {{ node.view_count || 0 }} 阅读</span>
        </template>
        <span v-else>📚 共 {{ node.children?.length || 0 }} 个子项</span>
      </div>
    </div>

    <Waves height="clamp(42px, 6.5vh, 68px)" />
  </header>
</template>

<script setup>
import { computed } from 'vue'
import Waves from '@/components/hero/Waves.vue'
import CoastalBackdrop from '@/components/hero/CoastalBackdrop.vue'
import {
  estimateReadingMinutes,
  formatDate,
  formatWordCount,
  getWordCount,
  hashToIndex,
} from '@/utils/content'

const props = defineProps({
  node: {
    type: Object,
    required: true,
  },
  categoryTitle: {
    type: String,
    default: '',
  },
})

const wordCount = computed(() => getWordCount(props.node))
const readingMins = computed(() => estimateReadingMinutes(props.node))

const showUpdated = computed(() => {
  if (!props.node.updated_at || !props.node.created_at) return false
  return formatDate(props.node.updated_at) !== formatDate(props.node.created_at)
})

const fallbackGradStyle = computed(() => {
  const palettes = [
    'linear-gradient(135deg, #215766 0%, #2f8f9d 55%, #c86428 100%)',
    'linear-gradient(135deg, #b85821 0%, #d97e43 55%, #2f8f9d 100%)',
    'linear-gradient(135deg, #1b3656 0%, #3a658c 58%, #4da1af 100%)',
    'linear-gradient(135deg, #7c492b 0%, #c86428 52%, #e09f5a 100%)',
  ]
  const idx = hashToIndex(props.node.slug || '', palettes.length)
  return { '--hd-bg': palettes[idx] }
})
</script>

<style scoped>
.post-hd {
  position: relative;
  min-height: 350px;
  padding-top: 84px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  background: var(--hd-bg);
  color: #fff;
  overflow: hidden;
}

.post-hd__cover-wrap {
  position: absolute;
  top: -12%;
  right: -12%;
  width: 68%;
  height: 125%;
  transform: rotate(8deg);
  pointer-events: none;
}

.post-hd__cover {
  width: 100%;
  height: 100%;
  object-fit: cover;
  filter: blur(12px) brightness(0.75);
  opacity: 0.72;
}

.post-hd__shade {
  position: absolute;
  inset: 0;
  background: radial-gradient(circle at 50% 40%, rgba(12, 18, 28, 0.14), rgba(12, 18, 28, 0.45));
  pointer-events: none;
}

.post-hd__inner {
  position: relative;
  z-index: 2;
  max-width: 960px;
  width: 100%;
  margin: auto;
  padding: 24px 24px 20px;
  text-align: center;
  animation: slide-in 0.48s var(--ease-out) backwards;
}

.post-hd__badges {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 14px;
}

.hd-pill {
  padding: 4px 12px;
  border-radius: var(--r-full);
  background: rgba(255, 255, 255, 0.18);
  backdrop-filter: blur(6px);
  font-size: 12px;
  font-weight: 700;
}

.hd-pill--pin {
  background: rgba(200, 100, 40, 0.78);
}

.hd-pill--warn {
  background: rgba(220, 38, 38, 0.75);
}

.post-hd__title {
  font-size: clamp(26px, 3.8vw, 40px);
  font-weight: 800;
  line-height: 1.28;
  text-shadow: 0 2px 16px rgba(0, 0, 0, 0.24);
}

.post-hd__meta {
  margin-top: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 8px 18px;
  font-size: 13px;
  color: rgba(255, 255, 255, 0.9);
}

@media (max-width: 768px) {
  .post-hd {
    min-height: 270px;
    padding-top: 72px;
  }
  .post-hd__inner {
    padding: 18px 16px 14px;
  }
  .post-hd__meta {
    font-size: 12px;
    gap: 6px 12px;
  }
}
</style>
