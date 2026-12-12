<template>
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="visible" class="modal-backdrop" @click="handleBackdropClick">
        <div class="modal-container" @click.stop>
          <header v-if="$slots.header || title" class="modal-header">
            <slot name="header">
              <h3>{{ title }}</h3>
            </slot>
            <button type="button" class="close-btn" aria-label="关闭" @click="close">×</button>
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
  visible: { type: Boolean, default: false },
  title: { type: String, default: '' },
  closeOnBackdrop: { type: Boolean, default: true },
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
  background: rgba(18, 16, 14, 0.45);
  display: grid;
  place-items: center;
  padding: 20px;
  z-index: 950;
}

.modal-container {
  width: min(460px, 94vw);
  background: var(--c-surface);
  border: 1px solid var(--c-border);
  border-radius: var(--r-md);
  box-shadow: var(--shadow-popover);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  color: var(--c-text);
}

.modal-header {
  padding: 14px 20px;
  border-bottom: 1px solid var(--c-border);
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.modal-header h3 {
  font-family: var(--font-serif);
  font-size: 18px;
  font-weight: 500;
}

.close-btn {
  width: 28px;
  height: 28px;
  border-radius: var(--r-sm);
  font-size: 18px;
  color: var(--c-text-3);
  display: grid;
  place-items: center;
}

.close-btn:hover {
  background: var(--c-bg-hover);
  color: var(--c-text);
}

.modal-body {
  padding: 20px;
  overflow-y: auto;
  max-height: 70vh;
}

.modal-footer {
  padding: 12px 20px;
  border-top: 1px solid var(--c-border);
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  background: var(--c-bg);
}
</style>
