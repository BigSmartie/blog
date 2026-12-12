<template>
  <Teleport to="body">
    <div class="palette-overlay" @click.self="close">
      <div class="palette-modal">
        <div class="palette-header">
          <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.6" class="search-icon">
            <circle cx="11" cy="11" r="7" />
            <path d="M20 20l-3.5-3.5" stroke-linecap="round" />
          </svg>
          <input
            ref="inputRef"
            v-model="query"
            class="palette-input"
            placeholder="搜索文章标题或正文..."
            @input="handleInput"
            @keydown.down.prevent="moveNext"
            @keydown.up.prevent="movePrev"
            @keydown.enter.prevent="handleEnter"
            @keydown.esc="close"
          />
          <button type="button" class="close-btn mono-num" @click="close">ESC</button>
        </div>

        <div class="palette-body">
          <div class="result-list">
            <div v-if="loading" class="state-msg">检索中...</div>
            <div v-else-if="results.length === 0" class="state-msg">
              {{ query ? '未找到匹配的文章' : '输入关键词开始检索' }}
            </div>

            <ul v-else>
              <li
                v-for="(item, index) in results"
                :key="item.id"
                :class="['result-item', { active: index === activeIndex }]"
                @mouseenter="activeIndex = index"
                @click="navigateTo(item)"
              >
                <div class="item-info">
                  <div class="item-title">{{ item.title }}</div>
                  <div class="item-date mono-num">{{ formatDate(item.created_at) }}</div>
                </div>
                <span class="item-jump mono-num">↵</span>
              </li>
            </ul>
          </div>

          <div class="preview-pane">
            <div v-if="activeItem" class="preview-content">
              <div class="preview-head">
                <h2>{{ activeItem.title }}</h2>
                <button type="button" class="btn btn--primary btn--sm" @click="navigateTo(activeItem)">
                  阅读全文
                </button>
              </div>
              <div class="preview-meta mono-num">
                <span>{{ formatDate(activeItem.created_at) }}</span>
                <span>Enter 跳转</span>
              </div>
              <div class="md-prose preview-md" v-html="renderMarkdown(activeItem.content || '')"></div>
            </div>
            <div v-else class="preview-placeholder">选择左侧条目预览正文</div>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup>
import { computed, nextTick, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { searchNodes } from '@/api/node'
import { formatDate } from '@/utils/content'
import { renderMarkdown } from '@/utils/markdown'

const debounce = (fn, delay) => {
  let timeout
  return (...args) => {
    clearTimeout(timeout)
    timeout = setTimeout(() => fn(...args), delay)
  }
}

defineProps({ visible: Boolean })
const emit = defineEmits(['close'])
const router = useRouter()

const query = ref('')
const results = ref([])
const activeIndex = ref(0)
const loading = ref(false)
const inputRef = ref(null)

const activeItem = computed(() => results.value[activeIndex.value] || null)

onMounted(() => {
  nextTick(() => inputRef.value?.focus())
})

const handleInput = debounce(async () => {
  if (!query.value.trim()) {
    results.value = []
    return
  }
  loading.value = true
  activeIndex.value = 0
  try {
    const res = await searchNodes(query.value)
    results.value = res || []
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}, 240)

const moveNext = () => {
  if (activeIndex.value < results.value.length - 1) {
    activeIndex.value++
    document.querySelector('.result-item.active')?.scrollIntoView({ block: 'nearest' })
  }
}

const movePrev = () => {
  if (activeIndex.value > 0) {
    activeIndex.value--
    document.querySelector('.result-item.active')?.scrollIntoView({ block: 'nearest' })
  }
}

const handleEnter = () => {
  if (activeItem.value) navigateTo(activeItem.value)
}

const navigateTo = (item) => {
  router.push(`/n/${item.slug}`)
  close()
}

const close = () => emit('close')
</script>

<style scoped>
.palette-overlay {
  position: fixed;
  inset: 0;
  z-index: 950;
  background: rgba(18, 16, 14, 0.48);
  display: flex;
  justify-content: center;
  align-items: flex-start;
  padding: 9vh 16px 24px;
}

.palette-modal {
  width: min(860px, 96vw);
  height: min(540px, 78vh);
  background: var(--c-surface);
  border: 1px solid var(--c-border);
  border-radius: var(--r-md);
  box-shadow: var(--shadow-popover);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.palette-header {
  height: 54px;
  padding: 0 18px;
  display: flex;
  align-items: center;
  gap: 12px;
  border-bottom: 1px solid var(--c-border);
  background: var(--c-bg);
}

.search-icon {
  color: var(--c-text-3);
  flex-shrink: 0;
}

.palette-input {
  flex: 1;
  border: none;
  outline: none;
  background: transparent;
  font-size: 15px;
  color: var(--c-text);
}

.palette-input::placeholder {
  color: var(--c-text-3);
}

.close-btn {
  padding: 2px 7px;
  border-radius: var(--r-xs);
  border: 1px solid var(--c-border);
  font-size: 10.5px;
  color: var(--c-text-3);
}

.palette-body {
  flex: 1;
  display: flex;
  overflow: hidden;
}

.result-list {
  width: 38%;
  border-right: 1px solid var(--c-border);
  overflow-y: auto;
  background: var(--c-bg);
}

.state-msg {
  padding: 48px 20px;
  text-align: center;
  color: var(--c-text-3);
  font-size: 13px;
}

.result-list ul {
  list-style: none;
}

.result-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--c-border-soft);
  cursor: pointer;
  transition: background-color var(--dur-fast);
}

.result-item:hover,
.result-item.active {
  background: var(--c-bg-soft);
}

.item-info {
  min-width: 0;
}

.item-title {
  font-size: 13.5px;
  font-weight: 500;
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.result-item.active .item-title {
  color: var(--c-accent);
}

.item-date {
  margin-top: 2px;
  font-size: 11px;
  color: var(--c-text-3);
}

.item-jump {
  font-size: 12px;
  color: var(--c-accent);
  opacity: 0;
}

.result-item.active .item-jump {
  opacity: 1;
}

.preview-pane {
  flex: 1;
  overflow-y: auto;
  padding: 24px 28px;
}

.preview-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.preview-head h2 {
  font-family: var(--font-serif);
  font-size: 21px;
  font-weight: 500;
  line-height: 1.3;
}

.preview-meta {
  display: flex;
  justify-content: space-between;
  font-size: 11.5px;
  color: var(--c-text-3);
  margin: 10px 0 18px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--c-border);
}

.preview-md {
  font-size: 14px;
}

.preview-placeholder {
  height: 100%;
  display: grid;
  place-items: center;
  color: var(--c-text-3);
  font-size: 13px;
}

@media (max-width: 700px) {
  .result-list {
    width: 100%;
    border-right: none;
  }
  .preview-pane {
    display: none;
  }
}
</style>
