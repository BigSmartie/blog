<template>
  <nav v-if="totalPages > 1" class="pagination" aria-label="文章分页">
    <button
      type="button"
      class="page-step"
      :disabled="currentPage <= 1"
      @click="goPage(currentPage - 1)"
    >
      ← 上一页
    </button>

    <div class="page-nums mono-num">
      <template v-for="(item, idx) in visiblePages" :key="idx">
        <span v-if="item === '...'" class="page-ellipsis">…</span>
        <button
          v-else
          type="button"
          class="page-num"
          :class="{ 'is-active': item === currentPage }"
          @click="goPage(item)"
        >
          {{ String(item).padStart(2, '0') }}
        </button>
      </template>
    </div>

    <button
      type="button"
      class="page-step"
      :disabled="currentPage >= totalPages"
      @click="goPage(currentPage + 1)"
    >
      下一页 →
    </button>
  </nav>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  currentPage: { type: Number, default: 1 },
  totalPages: { type: Number, default: 1 },
})

const emit = defineEmits(['update:currentPage'])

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
</script>

<style scoped>
.pagination {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 28px 0 8px;
}

.page-step {
  font-size: 13px;
  color: var(--c-text-2);
  padding: 4px 2px;
  transition: color var(--dur-fast);
}

.page-step:hover:not(:disabled) {
  color: var(--c-accent);
}

.page-step:disabled {
  opacity: 0.35;
  cursor: not-allowed;
}

.page-nums {
  display: flex;
  align-items: center;
  gap: 6px;
}

.page-num {
  min-width: 28px;
  height: 28px;
  padding: 0 6px;
  font-size: 12.5px;
  color: var(--c-text-3);
  border-bottom: 1.5px solid transparent;
  transition: color var(--dur-fast), border-color var(--dur-fast);
}

.page-num:hover:not(.is-active) {
  color: var(--c-text);
}

.page-num.is-active {
  color: var(--c-text);
  border-bottom-color: var(--c-accent);
}

.page-ellipsis {
  color: var(--c-text-3);
  padding: 0 4px;
}
</style>
