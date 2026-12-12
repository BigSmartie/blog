<template>
  <div class="cat-bar">
    <div ref="trackRef" class="cat-bar__list" @wheel.prevent="handleWheel">
      <button
        type="button"
        class="cat-tab"
        :class="{ 'is-active': modelValue === 'all' }"
        @click="$emit('update:modelValue', 'all')"
      >
        <span>全部</span>
      </button>

      <button
        v-for="cat in categories"
        :key="cat.id"
        type="button"
        class="cat-tab"
        :class="{ 'is-active': modelValue === cat.slug }"
        @click="$emit('update:modelValue', cat.slug)"
      >
        <span>{{ cat.title }}</span>
        <span class="cat-tab__count mono-num">{{ cat.articleCount }}</span>
      </button>
    </div>

    <router-link to="/categories" class="cat-bar__all">全部专栏 →</router-link>
  </div>
</template>

<script setup>
import { ref } from 'vue'

defineProps({
  categories: { type: Array, default: () => [] },
  modelValue: { type: String, default: 'all' },
})

defineEmits(['update:modelValue'])

const trackRef = ref(null)

function handleWheel(e) {
  if (trackRef.value) {
    trackRef.value.scrollLeft += e.deltaY
  }
}
</script>

<style scoped>
.cat-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  border-bottom: 1px solid var(--c-border);
  margin-bottom: 8px;
}

.cat-bar__list {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 22px;
  overflow-x: auto;
  scrollbar-width: none;
}

.cat-bar__list::-webkit-scrollbar {
  display: none;
}

.cat-tab {
  position: relative;
  display: inline-flex;
  align-items: baseline;
  gap: 5px;
  padding: 12px 0;
  white-space: nowrap;
  font-size: 13.5px;
  color: var(--c-text-2);
  transition: color var(--dur-fast) var(--ease);
}

.cat-tab::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 1.5px;
  background: var(--c-accent);
  transform: scaleX(0);
  transform-origin: left;
  transition: transform 0.22s var(--ease);
}

.cat-tab:hover {
  color: var(--c-text);
}

.cat-tab.is-active {
  color: var(--c-text);
  font-weight: 500;
}

.cat-tab.is-active::after {
  transform: scaleX(1);
}

.cat-tab__count {
  font-size: 11px;
  color: var(--c-text-3);
}

.cat-bar__all {
  flex-shrink: 0;
  font-size: 12.5px;
  color: var(--c-text-3);
  transition: color var(--dur-fast);
}

.cat-bar__all:hover {
  color: var(--c-accent);
}

@media (max-width: 560px) {
  .cat-bar__all {
    display: none;
  }
}
</style>
