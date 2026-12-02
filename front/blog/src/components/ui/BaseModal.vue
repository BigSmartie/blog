<template>
  <Teleport to="body">
    <Transition name="modal-fade">
      <div v-if="visible" class="modal-backdrop" @click="handleBackdropClick">
        <div class="modal-container" @click.stop>
          <header v-if="$slots.header || title" class="modal-header">
            <slot name="header">
              <h3>{{ title }}</h3>
            </slot>
            <button type="button" class="close-btn" @click="close">×</button>
          </header>

          <main class="modal-body">
            <slot></slot>
          </main>

          <footer v-if="$slots.footer" class="modal-footer">
            <slot name="footer"></slot>
          </footer>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
const props = defineProps({
  visible: {
    type: Boolean,
    default: false,
  },
  title: {
    type: String,
    default: '',
  },
  closeOnBackdrop: {
    type: Boolean,
    default: true,
  },
})

const emit = defineEmits(['update:visible', 'close'])

const close = () => {
  emit('update:visible', false)
  emit('close')
}

const handleBackdropClick = () => {
  if (props.closeOnBackdrop) close()
}
</script>

<style scoped>
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(12, 18, 28, 0.48);
  backdrop-filter: blur(4px);
  display: grid;
  place-items: center;
  padding: 16px;
  z-index: 950;
}

.modal-container {
  width: min(460px, 94vw);
  background: var(--c-card);
  border: 1px solid var(--c-border);
  border-radius: var(--r-lg);
  box-shadow: var(--shadow-float);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  color: var(--c-text);
}

.modal-header {
  padding: 14px 18px;
  border-bottom: 1px solid var(--c-border);
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-weight: 700;
  font-size: 16px;
}

.close-btn {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  font-size: 20px;
  color: var(--c-text-3);
  display: grid;
  place-items: center;
}
.close-btn:hover {
  background: var(--c-bg-soft);
  color: var(--c-danger);
}

.modal-body {
  padding: 18px;
  overflow-y: auto;
  max-height: 70vh;
}

.modal-footer {
  padding: 12px 18px;
  border-top: 1px solid var(--c-border);
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  background: var(--c-bg-soft);
}

.modal-fade-enter-from,
.modal-fade-leave-to {
  opacity: 0;
}
.modal-fade-enter-from .modal-container,
.modal-fade-leave-to .modal-container {
  transform: scale(0.92);
  opacity: 0;
}
.modal-fade-enter-active,
.modal-fade-leave-active,
.modal-fade-enter-active .modal-container,
.modal-fade-leave-active .modal-container {
  transition: all 0.22s var(--ease-out);
}
</style>
