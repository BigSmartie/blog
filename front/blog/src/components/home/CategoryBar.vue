<template>
  <div class="cat-bar">
    <div ref="trackRef" class="cat-bar__scroll" @wheel.prevent="handleWheel">
      <span
        v-if="indicator.w > 0"
        class="cat-bar__indicator"
        :style="{
          transform: `translateX(${indicator.x}px)`,
          width: `${indicator.w}px`,
        }"
      ></span>

      <button
        type="button"
        class="cat-pill"
        :class="{ 'is-active': modelValue === 'all' }"
        data-slug="all"
        @click="$emit('update:modelValue', 'all')"
      >
        <span>✦ 全部</span>
      </button>

      <button
        v-for="cat in categories"
        :key="cat.id"
        type="button"
        class="cat-pill"
        :class="{ 'is-active': modelValue === cat.slug }"
        :data-slug="cat.slug"
        @click="$emit('update:modelValue', cat.slug)"
      >
        <span>{{ cat.title }}</span>
        <small>{{ cat.articleCount }}</small>
      </button>
    </div>

    <router-link to="/categories" class="cat-bar__more">
      <span>更多专栏</span>
      <span class="cat-bar__arrow">→</span>
    </router-link>
  </div>
</template>

<script setup>
import { nextTick, onMounted, ref, watch } from 'vue'

const props = defineProps({
  categories: {
    type: Array,
    default: () => [],
  },
  modelValue: {
    type: String,
    default: 'all',
  },
})

defineEmits(['update:modelValue'])

const trackRef = ref(null)
const indicator = ref({ x: 0, w: 0 })

async function syncIndicator() {
  await nextTick()
  if (!trackRef.value) return
  const activeEl = trackRef.value.querySelector('.cat-pill.is-active')
  if (!activeEl) return
  indicator.value = {
    x: activeEl.offsetLeft,
    w: activeEl.offsetWidth,
  }
}

function handleWheel(e) {
  if (trackRef.value) {
    trackRef.value.scrollLeft += e.deltaY
  }
}

watch(() => [props.modelValue, props.categories.length], syncIndicator, { immediate: true })
onMounted(syncIndicator)
</script>

<style scoped>
.cat-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 7px 12px 7px 8px;
  border-radius: var(--r-full);
  background: var(--c-bg-soft);
  border: 1px solid var(--c-border-soft);
  margin-bottom: 8px;
}

.cat-bar__scroll {
  position: relative;
  flex: 1;
  display: flex;
  align-items: center;
  gap: 4px;
  overflow-x: auto;
  scrollbar-width: none;
}
.cat-bar__scroll::-webkit-scrollbar {
  display: none;
}

.cat-bar__indicator {
  position: absolute;
  top: 0;
  bottom: 0;
  left: 0;
  border-radius: var(--r-full);
  background: var(--c-primary-grad);
  box-shadow: 0 4px 12px -2px rgba(200, 100, 40, 0.35);
  transition: transform 0.38s var(--ease-spring), width 0.32s var(--ease-out);
  pointer-events: none;
}

.cat-pill {
  position: relative;
  z-index: 1;
  height: 32px;
  padding: 0 14px;
  border-radius: var(--r-full);
  display: inline-flex;
  align-items: center;
  gap: 6px;
  white-space: nowrap;
  font-size: 13px;
  font-weight: 600;
  color: var(--c-text-2);
  transition: color var(--dur-fast);
}

.cat-pill:hover:not(.is-active) {
  color: var(--c-primary);
}

.cat-pill.is-active {
  color: #fff;
}

.cat-pill small {
  font-family: var(--font-mono);
  font-size: 11px;
  opacity: 0.72;
}

.cat-bar__more {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12.5px;
  font-weight: 700;
  color: var(--c-text-2);
  padding: 0 6px;
}

.cat-bar__more:hover {
  color: var(--c-primary);
}

.cat-bar__more:hover .cat-bar__arrow {
  animation: nudge-right 0.9s infinite;
}

@media (max-width: 640px) {
  .cat-bar__more span:first-child {
    display: none;
  }
}
</style>
