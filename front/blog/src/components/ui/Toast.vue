<template>
  <TransitionGroup name="toast" tag="div" class="toast-stack">
    <div
      v-for="item in toasts"
      :key="item.id"
      class="toast-card"
      :class="`is-${item.type}`"
    >
      <span class="toast-dot" aria-hidden="true"></span>
      <span class="toast-msg">{{ item.message }}</span>
    </div>
  </TransitionGroup>
</template>

<script setup>
import { ref } from 'vue'

const toasts = ref([])
let idCounter = 0

const add = (message, type = 'info', duration = 2800) => {
  const id = idCounter++
  toasts.value.push({ id, message, type })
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
  top: 20px;
  right: 24px;
  z-index: 9999;
  display: flex;
  flex-direction: column;
  gap: 8px;
  pointer-events: none;
}

.toast-card {
  min-width: 210px;
  max-width: 360px;
  padding: 10px 15px;
  border-radius: var(--r-sm);
  background: var(--c-surface);
  border: 1px solid var(--c-border);
  box-shadow: var(--shadow-popover);
  display: flex;
  align-items: center;
  gap: 10px;
  pointer-events: auto;
  font-size: 13px;
  color: var(--c-text);
}

.toast-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
  background: var(--c-text-3);
}

.toast-card.is-success .toast-dot {
  background: var(--c-secondary);
}

.toast-card.is-error .toast-dot {
  background: var(--c-danger);
}

.toast-card.is-warning .toast-dot {
  background: var(--c-accent);
}

.toast-enter-active,
.toast-leave-active {
  transition: opacity 0.2s var(--ease), transform 0.2s var(--ease);
}

.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateY(-6px);
}
</style>
