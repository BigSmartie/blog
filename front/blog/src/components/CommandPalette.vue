<template>
  <Teleport to="body">
    <div class="palette-overlay" @click.self="close">
      <div class="palette-modal">
        <div class="palette-header">
          <span class="search-icon" :class="{ 'is-typing': loading }">🔍</span>
          <input
            ref="inputRef"
            v-model="query"
            class="palette-input"
            placeholder="搜索文章标题或正文内容..."
            @input="handleInput"
            @keydown.down.prevent="moveNext"
            @keydown.up.prevent="movePrev"
            @keydown.enter.prevent="handleEnter"
            @keydown.esc="close"
          />
          <button type="button" class="close-btn" @click="close">ESC</button>
        </div>

        <div class="palette-body">
          <div class="result-list">
            <div v-if="loading" class="state-msg">🌊 正在检索潮汐档案...</div>
            <div v-else-if="results.length === 0" class="state-msg">
              <span>{{ query ? '🍾' : '🐚' }}</span>
              <p>{{ query ? '海里什么也没捞到～' : '输入关键词开始搜索' }}</p>
            </div>

            <ul v-else>
              <li
                v-for="(item, index) in results"
                :key="item.id"
                :class="['result-item', { active: index === activeIndex }]"
                @mouseenter="activeIndex = index"
                @click="navigateTo(item)"
              >
                <span class="item-icon">📄</span>
                <div class="item-info">
                  <div class="item-title">{{ item.title }}</div>
                  <div class="item-date">{{ formatDate(item.created_at) }}</div>
                </div>
                <span class="item-jump">↵</span>
              </li>
            </ul>
          </div>

          <div class="preview-pane">
            <div v-if="activeItem" class="preview-content">
              <div class="preview-head">
                <h2>{{ activeItem.title }}</h2>
                <button type="button" class="k-btn k-btn--primary" @click="navigateTo(activeItem)">
                  阅读全文 →
                </button>
              </div>
              <div class="preview-meta">
                <span>📅 {{ formatDate(activeItem.created_at) }}</span>
                <span>按 Enter 直接跳转</span>
              </div>
              <div class="md-prose preview-md" v-html="renderMarkdown(activeItem.content || '')"></div>
            </div>
            <div v-else class="preview-placeholder">
              选择左侧结果预览正文
            </div>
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

defineProps({
  visible: Boolean,
})
const emit = defineEmits(['close'])
const router = useRouter()

const query = ref('')
const results = ref([])
const activeIndex = ref(0)
const loading = ref(false)
const inputRef = ref(null)

const activeItem = computed(() => results.value[activeIndex.value] || null)

onMounted(() => {
  nextTick(() => {
    inputRef.value?.focus()
  })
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
}, 260)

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

const close = () => {
  emit('close')
}
</script>

<style scoped>
.palette-overlay {
  position: fixed;
  inset: 0;
  z-index: 950;
  background: rgba(12, 18, 28, 0.48);
  backdrop-filter: blur(6px);
  display: flex;
  justify-content: center;
  align-items: flex-start;
  padding: 8vh 16px 24px;
}

.palette-modal {
  width: min(880px, 96vw);
  height: min(560px, 80vh);
  background: var(--c-card);
  border: 1px solid var(--c-border);
  border-radius: var(--r-lg);
  box-shadow: var(--shadow-float);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  animation: slide-in 0.22s var(--ease-out);
}

.palette-header {
  height: 58px;
  padding: 0 18px;
  display: flex;
  align-items: center;
  gap: 12px;
  border-bottom: 1px solid var(--c-border);
  background: var(--c-bg-soft);
}

.search-icon {
  font-size: 18px;
  transition: transform 0.25s;
}
.search-icon.is-typing {
  transform: rotate(-18deg) scale(1.1);
}

.palette-input {
  flex: 1;
  border: none;
  outline: none;
  background: transparent;
  font-size: 16px;
  color: var(--c-text);
}

.close-btn {
  padding: 3px 9px;
  border-radius: 6px;
  border: 1px solid var(--c-border);
  background: var(--c-card);
  font-family: var(--font-mono);
  font-size: 11px;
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
  padding: 48px 16px;
  text-align: center;
  color: var(--c-text-3);
  font-size: 13.5px;
}
.state-msg span {
  display: block;
  font-size: 28px;
  margin-bottom: 8px;
}

.result-list ul {
  list-style: none;
  padding: 6px;
}

.result-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-radius: var(--r-sm);
  cursor: pointer;
  transition: background-color var(--dur-fast);
}

.result-item:hover,
.result-item.active {
  background: var(--c-primary-soft);
}

.item-info {
  flex: 1;
  min-width: 0;
}

.item-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.result-item.active .item-title {
  color: var(--c-primary);
}

.item-date {
  font-size: 11.5px;
  color: var(--c-text-3);
}

.item-jump {
  font-size: 12px;
  color: var(--c-primary);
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
  gap: 12px;
}

.preview-head h2 {
  font-size: 20px;
  font-weight: 800;
}

.preview-meta {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: var(--c-text-3);
  margin: 10px 0 18px;
  padding-bottom: 12px;
  border-bottom: 1px dashed var(--c-border);
}

.preview-md {
  font-size: 14px;
}

.preview-placeholder {
  height: 100%;
  display: grid;
  place-items: center;
  color: var(--c-text-3);
  font-size: 14px;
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
