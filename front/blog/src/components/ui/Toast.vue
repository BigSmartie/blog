<template>
  <TransitionGroup name="toast" tag="div" class="toast-stack">
    <div
      v-for="item in toasts"
      :key="item.id"
      class="toast-card"
      :class="`is-${item.type}`"
      :style="{ '--toast-ms': `${item.duration}ms` }"
    >
      <span class="toast-icon">
        <svg v-if="item.type === 'success'" viewBox="0 0 20 20" width="14" height="14">
          <path
            d="M4 10.5l4 4 8-9"
            fill="none"
            stroke="currentColor"
            stroke-width="2.4"
            stroke-linecap="round"
            stroke-linejoin="round"
            class="check-path"
          />
        </svg>
        <template v-else>{{ getIcon(item.type) }}</template>
      </span>
      <span class="toast-msg">{{ item.message }}</span>
      <span class="toast-bar"></span>
    </div>
  </TransitionGroup>
</template>

<script setup>
import { ref } from 'vue'

const toasts = ref([])
let idCounter = 0

const getIcon = (type) => {
  if (type === 'error') return '!'
  if (type === 'warning') return '△'
  return 'i'
}

const add = (message, type = 'info', duration = 3000) => {
  const id = idCounter++
  toasts.value.push({ id, message, type, duration })
  window.setTimeout(() => remove(id), duration)
}

const remove = (id) => {
  const idx = toasts.value.findIndex((t) => t.id === id)
  if (idx !== -1) toasts.value.splice(idx, 1)
}

defineExpose({ add })
</script>

<style scoped>
.toast-stack {
  position: fixed;
  top: 18px;
  right: 18px;
  z-index: 9999;
  display: flex;
  flex-direction: column;
  gap: 10px;
  pointer-events: none;
}

.toast-card {
  position: relative;
  overflow: hidden;
  min-width: 230px;
  max-width: 380px;
  padding: 12px 16px 14px;
  border-radius: var(--r-md);
  background: var(--c-card);
  border: 1px solid var(--c-border);
  box-shadow: var(--shadow-float);
  display: flex;
  align-items: center;
  gap: 10px;
  pointer-events: auto;
  font-size: 13.5px;
  color: var(--c-text);
}

.toast-icon {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  display: inline-grid;
  place-items: center;
  font-size: 12px;
  font-weight: 800;
  flex-shrink: 0;
  background: var(--c-bg-soft);
}

.toast-card.is-success .toast-icon {
  background: var(--c-sea-soft);
  color: var(--c-sea);
}
.toast-card.is-error .toast-icon {
  background: var(--c-danger-soft);
  color: var(--c-danger);
}
.toast-card.is-warning .toast-icon {
  background: var(--c-primary-soft);
  color: var(--c-primary);
}

.check-path {
  stroke-dasharray: 24;
  stroke-dashoffset: 24;
  animation: draw-check 0.36s 0.08s ease-out forwards;
}

@keyframes draw-check {
  to {
    stroke-dashoffset: 0;
  }
}

.toast-bar {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 2.5px;
  background: var(--c-primary);
  transform-origin: left;
  animation: toast-countdown var(--toast-ms, 3000ms) linear forwards;
}
.toast-card.is-success .toast-bar {
  background: var(--c-sea);
}

@keyframes toast-countdown {
  to {
    transform: scaleX(0);
  }
}

.toast-enter-active,
.toast-leave-active,
.toast-move {
  transition: all 0.28s var(--ease-spring);
}
.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateY(-16px) scale(0.92);
}
</style>
