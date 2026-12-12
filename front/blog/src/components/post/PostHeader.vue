<template>
  <header class="article-head">
    <div class="article-head__bar">
      <nav class="breadcrumbs" aria-label="面包屑导航">
        <router-link to="/">首页</router-link>
        <template v-for="crumb in breadcrumbs" :key="crumb.id">
          <span class="crumb-sep">/</span>
          <router-link :to="`/n/${crumb.slug}`">{{ crumb.title }}</router-link>
        </template>
      </nav>

      <div class="article-head__actions">
        <button
          v-if="node.content"
          type="button"
          class="action-link"
          @click="$emit('copy-md')"
        >
          {{ mdCopied ? '已复制 Markdown' : '复制 Markdown' }}
        </button>

        <router-link
          v-if="isGod"
          :to="`/admin/editor/${node.slug}`"
          class="action-link action-link--accent"
        >
          编辑
        </router-link>
      </div>
    </div>

    <div v-if="statusFlags.length" class="article-head__flags">
      <span v-for="flag in statusFlags" :key="flag.label" class="tag-chip" :class="flag.cls">
        {{ flag.label }}
      </span>
    </div>

    <h1 class="article-head__title">{{ node.title }}</h1>

    <p v-if="showSummary" class="article-head__standfirst">{{ cleanSummary }}</p>

    <div class="article-head__meta mono-num">
      <span>{{ formatDate(node.created_at) }}</span>
      <template v-if="showUpdated">
        <span class="meta-sep">·</span>
        <span>更新于 {{ formatDate(node.updated_at) }}</span>
      </template>
      <template v-if="node.type === 1">
        <span class="meta-sep">·</span>
        <span>{{ formatWordCount(wordCount) }}</span>
        <span class="meta-sep">·</span>
        <span>约 {{ readingMins }} 分钟</span>
        <span class="meta-sep">·</span>
        <span>{{ node.view_count || 0 }} 阅读</span>
      </template>
      <template v-else>
        <span class="meta-sep">·</span>
        <span>共 {{ node.children?.length || 0 }} 项</span>
      </template>
    </div>

    <figure v-if="node.cover" class="article-head__cover">
      <img :src="node.cover" :alt="node.title" data-zoomable="1" @click="$emit('zoom-cover', $event.target)" />
    </figure>
  </header>
</template>

<script setup>
import { computed } from 'vue'
import {
  estimateReadingMinutes,
  formatDate,
  formatWordCount,
  getWordCount,
  stripMarkdown,
} from '@/utils/content'

const props = defineProps({
  node: { type: Object, required: true },
  breadcrumbs: { type: Array, default: () => [] },
  isGod: { type: Boolean, default: false },
  mdCopied: { type: Boolean, default: false },
  showSummary: { type: Boolean, default: false },
})

defineEmits(['copy-md', 'zoom-cover'])

const wordCount = computed(() => getWordCount(props.node))
const readingMins = computed(() => estimateReadingMinutes(props.node))
const cleanSummary = computed(() => stripMarkdown(props.node?.summary || ''))

const showUpdated = computed(() => {
  if (!props.node.updated_at || !props.node.created_at) return false
  return formatDate(props.node.updated_at) !== formatDate(props.node.created_at)
})

const statusFlags = computed(() => {
  const flags = []
  if (props.node.is_pinned) flags.push({ label: '置顶', cls: 'tag-chip--accent' })
  if (props.node.status === 1) flags.push({ label: '草稿', cls: '' })
  if (props.node.visibility === 2) flags.push({ label: '私密', cls: '' })
  return flags
})
</script>

<style scoped>
.article-head {
  padding: 4px 0 28px;
  border-bottom: 1px solid var(--c-border);
  margin-bottom: 32px;
}

.article-head__bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 24px;
}

.breadcrumbs {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 13px;
  color: var(--c-text-3);
}

.breadcrumbs a {
  transition: color var(--dur-fast);
}

.breadcrumbs a:hover {
  color: var(--c-accent);
}

.crumb-sep {
  opacity: 0.45;
}

.article-head__actions {
  display: flex;
  align-items: center;
  gap: 14px;
}

.action-link {
  font-size: 12.5px;
  color: var(--c-text-3);
  transition: color var(--dur-fast);
}

.action-link:hover {
  color: var(--c-text);
}

.action-link--accent {
  color: var(--c-accent);
}

.action-link--accent:hover {
  color: var(--c-accent-hover);
}

.article-head__flags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 14px;
}

.article-head__title {
  font-family: var(--font-serif);
  font-size: clamp(28px, 4vw, 40px);
  font-weight: 500;
  line-height: 1.24;
  letter-spacing: -0.02em;
  color: var(--c-text);
}

.article-head__standfirst {
  margin-top: 16px;
  font-size: 16px;
  line-height: 1.75;
  color: var(--c-text-2);
}

.article-head__meta {
  margin-top: 18px;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px 8px;
  font-size: 12.5px;
  color: var(--c-text-3);
}

.meta-sep {
  opacity: 0.45;
}

.article-head__cover {
  margin-top: 28px;
  border-radius: var(--r-sm);
  overflow: hidden;
  border: 1px solid var(--c-border-soft);
  background: var(--c-bg-soft);
}

.article-head__cover img {
  width: 100%;
  max-height: 440px;
  object-fit: cover;
  cursor: zoom-in;
}

@media (max-width: 768px) {
  .article-head {
    padding: 28px 0 24px;
    margin-bottom: 28px;
  }
}
</style>
