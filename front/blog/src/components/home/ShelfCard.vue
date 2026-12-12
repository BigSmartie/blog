<template>
  <section class="shelf vellum-sheet">
    <div class="shelf-head">
      <span class="section-label__title">SHELF · 书影音与摘录</span>

      <div class="shelf-head__right">
        <div class="shelf-tabs" role="tablist" aria-label="书影音分类">
          <button
            v-for="tab in tabs"
            :key="tab.id"
            type="button"
            role="tab"
            class="shelf-tab"
            :class="{ 'is-active': activeTab === tab.id }"
            @click="activeTab = tab.id"
          >
            {{ tab.label }}
          </button>
        </div>

        <router-link
          v-if="userStore.isGod"
          :to="hasDbNode ? '/admin/editor/shelf' : '/admin/editor/new?preset=shelf'"
          class="shelf-edit"
          :title="hasDbNode ? '编辑书影音与摘录' : '创建并自定义书影音与摘录'"
        >
          编辑
        </router-link>
      </div>
    </div>

    <!-- If blogger wrote custom freeform Markdown in `shelf` node without structured sections -->
    <div v-if="rawCustomHtml" class="shelf-custom md-prose" v-html="rawCustomHtml"></div>

    <template v-else>
      <!-- Books & Films Ledger -->
      <ul v-if="visibleMedia.length" class="shelf-list">
        <li v-for="item in visibleMedia" :key="`${item.kind}-${item.title}`" class="shelf-item">
          <span class="shelf-kind mono-num">{{ item.kind === 'book' ? 'BOOK' : 'FILM' }}</span>

          <div class="shelf-main">
            <div class="shelf-title-row">
              <strong class="shelf-title">《{{ item.title }}》</strong>
              <span v-if="item.creator" class="shelf-creator">{{ item.creator }}</span>
            </div>
            <p v-if="item.note" class="shelf-note">{{ item.note }}</p>
          </div>

          <span v-if="item.status" class="shelf-status mono-num">{{ item.status }}</span>
        </li>
      </ul>

      <!-- Excerpts / Quotes -->
      <div v-if="showExcerpts && visibleExcerpts.length" class="shelf-quotes">
        <template v-if="activeTab === 'excerpt'">
          <blockquote v-for="(q, idx) in visibleExcerpts" :key="idx" class="quote-block">
            <p class="quote-text">{{ q.text }}</p>
            <footer v-if="q.source" class="quote-source">—— {{ q.source }}</footer>
          </blockquote>
        </template>

        <blockquote v-else class="quote-block quote-block--featured">
          <p class="quote-text">{{ currentExcerpt.text }}</p>
          <div class="quote-foot">
            <footer v-if="currentExcerpt.source" class="quote-source">
              —— {{ currentExcerpt.source }}
            </footer>
            <button
              v-if="excerpts.length > 1"
              type="button"
              class="quote-next"
              @click="nextExcerpt"
            >
              换一句
            </button>
          </div>
        </blockquote>
      </div>
    </template>
  </section>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { getNodeDetail } from '@/api/node'
import { renderMarkdown } from '@/utils/markdown'
import { useUserStore } from '@/store/user'

const userStore = useUserStore()

const DEFAULT_BOOKS = [
  {
    kind: 'book',
    title: '数据密集型应用系统设计',
    creator: 'Martin Kleppmann',
    status: '重读',
    note: '每隔一段时间翻开，对分布式一致性与存储引擎都会有新理解。',
  },
  {
    kind: 'book',
    title: '瓦尔登湖',
    creator: '亨利·戴维·梭罗',
    status: '在读',
    note: '在快节奏的工程迭代里，留一点安静观察生活的余地。',
  },
]

const DEFAULT_FILMS = [
  {
    kind: 'film',
    title: '完美的日子',
    creator: '维姆·文德斯 · 2023',
    status: '已看',
    note: '把日常琐碎拍出光线与秩序感，静水深流。',
  },
  {
    kind: 'film',
    title: '葬送的芙莉莲',
    creator: '斋藤圭一郎',
    status: '常驻',
    note: '关于时间、告别与慢慢理解他人的温柔公路片。',
  },
]

const DEFAULT_EXCERPTS = [
  {
    text: '所谓长期主义，并不是宏大的宣言，而是在没有人催促的时候，依然愿意把一件小事打磨干净。',
    source: '读书随记',
  },
  {
    text: 'Simplicity is prerequisite for reliability.',
    source: 'Edsger W. Dijkstra',
  },
  {
    text: '慢下来并非停滞，而是让注意力回到真正值得被记住的细节上。',
    source: '案头摘录',
  },
]

const tabs = [
  { id: 'all', label: '全部' },
  { id: 'book', label: '书' },
  { id: 'film', label: '影' },
  { id: 'excerpt', label: '摘录' },
]

const activeTab = ref('all')
const hasDbNode = ref(false)
const rawCustomHtml = ref('')
const books = ref(DEFAULT_BOOKS)
const films = ref(DEFAULT_FILMS)
const excerpts = ref(DEFAULT_EXCERPTS)
const excerptIdx = ref(0)

const currentExcerpt = computed(() => {
  return excerpts.value[excerptIdx.value % excerpts.value.length] || DEFAULT_EXCERPTS[0]
})

const visibleMedia = computed(() => {
  if (activeTab.value === 'book') return books.value
  if (activeTab.value === 'film') return films.value
  if (activeTab.value === 'excerpt') return []
  return [...books.value.slice(0, 2), ...films.value.slice(0, 2)]
})

const showExcerpts = computed(() => activeTab.value === 'all' || activeTab.value === 'excerpt')
const visibleExcerpts = computed(() => excerpts.value)

function nextExcerpt() {
  if (excerpts.value.length <= 1) return
  excerptIdx.value = (excerptIdx.value + 1) % excerpts.value.length
}

/**
 * Optional structured Markdown parser for a `shelf` node:
 *   ## 书
 *   - 书名 | 作者 | 状态 | 一句话短评
 *   ## 影
 *   - 片名 | 导演/年份 | 状态 | 一句话短评
 *   ## 摘录
 *   > 摘录正文 —— 出处
 */
function parseStructuredShelf(md = '') {
  const lines = md.split(/\r?\n/)
  let section = ''
  const parsedBooks = []
  const parsedFilms = []
  const parsedQuotes = []

  for (const rawLine of lines) {
    const line = rawLine.trim()
    if (!line) continue
    if (/^#{1,3}\s+/.test(line)) {
      const heading = line.replace(/^#{1,3}\s+/, '').toLowerCase()
      if (heading.includes('书') || heading.includes('book') || heading.includes('读')) {
        section = 'book'
      } else if (heading.includes('影') || heading.includes('片') || heading.includes('剧') || heading.includes('film') || heading.includes('番')) {
        section = 'film'
      } else if (heading.includes('摘') || heading.includes('句') || heading.includes('quote') || heading.includes('excerpt')) {
        section = 'excerpt'
      } else {
        section = ''
      }
      continue
    }

    if ((section === 'book' || section === 'film') && /^[-*]\s+/.test(line)) {
      const parts = line
        .replace(/^[-*]\s+/, '')
        .split('|')
        .map((s) => s.trim())
        .filter(Boolean)
      if (!parts.length) continue
      const [title, creator = '', third = '', fourth = ''] = parts
      const status = fourth ? third : third.length <= 6 ? third : ''
      const note = fourth || (status ? '' : third)
      const entry = {
        kind: section,
        title: title.replace(/^[《「]|[》」]$/g, ''),
        creator,
        status,
        note,
      }
      if (section === 'book') parsedBooks.push(entry)
      else parsedFilms.push(entry)
    } else if (section === 'excerpt' && (/^>\s*/.test(line) || /^[-*]\s+/.test(line))) {
      const cleaned = line.replace(/^(?:>|[-*])\s*/, '')
      const [text, source = ''] = cleaned.split(/\s*(?:——|--|—)\s*/)
      if (text) parsedQuotes.push({ text: text.trim(), source: source.trim() })
    }
  }

  const hasAny = parsedBooks.length || parsedFilms.length || parsedQuotes.length
  if (!hasAny) return false

  if (parsedBooks.length) books.value = parsedBooks
  if (parsedFilms.length) films.value = parsedFilms
  if (parsedQuotes.length) excerpts.value = parsedQuotes
  return true
}

onMounted(async () => {
  try {
    const detail = await getNodeDetail('shelf')
    if (detail?.content?.trim()) {
      hasDbNode.value = true
      const ok = parseStructuredShelf(detail.content)
      if (!ok) {
        rawCustomHtml.value = renderMarkdown(detail.content)
      }
    }
  } catch {
    // Optional `shelf` node not created yet — silently keep curated starter shelf
  }
})
</script>

<style scoped>
.shelf {
  padding: 26px 34px 28px;
}

.shelf-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--c-border);
  margin-bottom: 6px;
}

.shelf-head__right {
  display: flex;
  align-items: center;
  gap: 14px;
}

.shelf-tabs {
  display: inline-flex;
  align-items: center;
  gap: 12px;
}

.shelf-tab {
  font-size: 12.5px;
  color: var(--c-text-3);
  padding: 2px 0;
  border-bottom: 1.5px solid transparent;
  transition: color var(--dur-fast), border-color var(--dur-fast);
}

.shelf-tab:hover {
  color: var(--c-text);
}

.shelf-tab.is-active {
  color: var(--c-text);
  border-bottom-color: var(--c-accent);
}

.shelf-edit {
  font-size: 12px;
  color: var(--c-accent);
}

.shelf-custom {
  padding-top: 14px;
  font-size: 14.5px;
}

.shelf-list {
  list-style: none;
}

.shelf-item {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  padding: 14px 0;
  border-bottom: 1px solid var(--c-border-soft);
}

.shelf-item:last-child {
  border-bottom: none;
}

.shelf-kind {
  font-size: 9.5px;
  letter-spacing: 0.1em;
  color: var(--c-text-3);
  padding: 2px 6px;
  border-radius: var(--r-xs);
  border: 1px solid var(--c-border);
  margin-top: 3px;
  flex-shrink: 0;
}

.shelf-main {
  flex: 1;
  min-width: 0;
}

.shelf-title-row {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 8px;
}

.shelf-title {
  font-size: 15px;
  font-weight: 500;
  color: var(--c-text);
}

.shelf-creator {
  font-size: 12.5px;
  color: var(--c-text-3);
}

.shelf-note {
  margin-top: 4px;
  font-size: 13.5px;
  line-height: 1.68;
  color: var(--c-text-2);
}

.shelf-status {
  font-size: 11px;
  color: var(--c-accent);
  flex-shrink: 0;
  margin-top: 3px;
}

/* Excerpts */
.shelf-quotes {
  margin-top: 14px;
  padding-top: 18px;
  border-top: 1px solid var(--c-border-soft);
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.shelf-list:empty + .shelf-quotes,
.shelf-quotes:first-child {
  margin-top: 12px;
  padding-top: 6px;
  border-top: none;
}

.quote-block {
  padding-left: 16px;
  border-left: 1.5px solid var(--c-accent-border);
}

.quote-text {
  font-size: 14.5px;
  line-height: 1.82;
  color: var(--c-text);
}

.quote-foot {
  margin-top: 8px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.quote-source {
  font-size: 12.5px;
  color: var(--c-text-3);
  margin-top: 6px;
}

.quote-foot .quote-source {
  margin-top: 0;
}

.quote-next {
  font-size: 12px;
  color: var(--c-text-3);
  transition: color var(--dur-fast);
}

.quote-next:hover {
  color: var(--c-accent);
}

@media (max-width: 640px) {
  .shelf {
    padding: 22px 20px 24px;
  }

  .shelf-item {
    gap: 10px;
  }
}
</style>
