<template>
  <nav v-if="totalPages > 1" class="pagination" aria-label="文章分页">
    <button
      type="button"
      class="page-btn"
      :disabled="currentPage <= 1"
      @click="goPage(currentPage - 1)"
    >
      ‹
    </button>

    <template v-for="(item, idx) in visiblePages" :key="idx">
      <span v-if="item === '...'" class="page-ellipsis">…</span>
      <button
        v-else
        type="button"
        class="page-btn"
        :class="{ 'is-active': item === currentPage }"
        @click="goPage(item)"
      >
        {{ item }}
      </button>
    </template>

    <button
      type="button"
      class="page-btn"
      :disabled="currentPage >= totalPages"
      @click="goPage(currentPage + 1)"
    >
      ›
    </button>

    <div v-if="totalPages > 5" class="page-jump">
      <span>跳至</span>
      <input
        v-model="jumpInput"
        type="number"
        min="1"
        :max="totalPages"
        @keydown.enter="submitJump"
      />
    </div>
  </nav>
</template>

<script setup>
import { computed, ref } from 'vue'

const props = defineProps({
  currentPage: {
    type: Number,
    default: 1,
  },
  totalPages: {
    type: Number,
    default: 1,
  },
})

const emit = defineEmits(['update:currentPage'])
const jumpInput = ref('')

const visiblePages = computed(() => {
  const total = props.totalPages
  const cur = props.currentPage
  if (total <= 7) {
    return Array.from({ length: total }, (_, i) => i + 1)
  }
  const pages = [1]
  if (cur > 3) pages.push('...')
  for (let p = Math.max(2, cur - 1); p <= Math.min(total - 1, cur + 1); p++) {
    pages.push(p)
  }
  if (cur < total - 2) pages.push('...')
  pages.push(total)
  return pages
})

function goPage(p) {
  const clamped = Math.min(props.totalPages, Math.max(1, p))
  if (clamped !== props.currentPage) {
    emit('update:currentPage', clamped)
  }
}

function submitJump() {
  const n = Number.parseInt(jumpInput.value, 10)
  if (Number.isFinite(n)) {
    goPage(n)
    jumpInput.value = ''
  }
}
</script>

<style scoped>
.pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 28px;
}

.page-btn {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: var(--c-bg-soft);
  border: 1px solid var(--c-border-soft);
  font-family: var(--font-mono);
  font-size: 13px;
  font-weight: 700;
  color: var(--c-text-2);
  display: grid;
  place-items: center;
  transition: background-color var(--dur-fast), color var(--dur-fast), transform var(--dur-fast);
}

.page-btn:hover:not(:disabled):not(.is-active) {
  border-color: var(--c-primary);
  color: var(--c-primary);
  transform: translateY(-1px);
}

.page-btn.is-active {
  background: var(--c-primary-grad);
  border-color: transparent;
  color: #fff;
  box-shadow: 0 6px 14px -4px rgba(200, 100, 40, 0.4);
}

.page-btn:disabled {
  opacity: 0.38;
  cursor: not-allowed;
}

.page-ellipsis {
  color: var(--c-text-3);
  padding: 0 4px;
}

.page-jump {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-left: 8px;
  font-size: 12px;
  color: var(--c-text-3);
}

.page-jump input {
  width: 48px;
  height: 32px;
  border-radius: var(--r-sm);
  border: 1px solid var(--c-border);
  background: var(--c-card);
  text-align: center;
  font-family: var(--font-mono);
}
</style>
