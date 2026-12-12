<template>
  <Teleport to="body">
    <div
      v-if="visible"
      ref="maskRef"
      class="img-viewer"
      @click.self="close"
      @wheel.prevent="handleWheel"
    >
      <img
        ref="imgRef"
        :src="currentSrc"
        :alt="currentAlt"
        class="img-viewer__pic"
        :style="{ transform: `scale(${scale})` }"
        @click.stop="toggleZoom"
      />
      <p v-if="currentAlt" class="img-viewer__caption">{{ currentAlt }}</p>
      <button type="button" class="img-viewer__close" aria-label="关闭预览" @click="close">
        ×
      </button>
    </div>
  </Teleport>
</template>

<script setup>
import { nextTick, onMounted, onUnmounted, ref } from 'vue'

const visible = ref(false)
const currentSrc = ref('')
const currentAlt = ref('')
const scale = ref(1)
const imgRef = ref(null)
const maskRef = ref(null)

async function open(originImgEl) {
  if (!originImgEl?.src) return
  currentSrc.value = originImgEl.src
  currentAlt.value = originImgEl.alt || ''
  scale.value = 1
  visible.value = true
  await nextTick()
  maskRef.value?.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 180 })
}

function close() {
  visible.value = false
}

function toggleZoom() {
  scale.value = scale.value > 1 ? 1 : 1.75
}

function handleWheel(e) {
  const next = scale.value + (e.deltaY < 0 ? 0.2 : -0.2)
  scale.value = Math.min(3, Math.max(0.6, Number(next.toFixed(2))))
}

function onKeydown(e) {
  if (e.key === 'Escape' && visible.value) close()
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))

defineExpose({ open, close })
</script>

<style scoped>
.img-viewer {
  position: fixed;
  inset: 0;
  z-index: 600;
  background: rgba(16, 14, 12, 0.88);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 32px;
  cursor: zoom-out;
}

.img-viewer__pic {
  max-width: 92vw;
  max-height: 82vh;
  border-radius: var(--r-xs);
  object-fit: contain;
  cursor: zoom-in;
  transition: transform 0.2s var(--ease);
}

.img-viewer__caption {
  margin-top: 14px;
  font-size: 13px;
  color: rgba(246, 241, 233, 0.78);
}

.img-viewer__close {
  position: fixed;
  top: 20px;
  right: 24px;
  width: 36px;
  height: 36px;
  border-radius: var(--r-sm);
  border: 1px solid rgba(255, 255, 255, 0.16);
  color: #f6f1e9;
  font-size: 20px;
  display: grid;
  place-items: center;
  transition: border-color var(--dur-fast);
}

.img-viewer__close:hover {
  border-color: rgba(255, 255, 255, 0.45);
}
</style>
