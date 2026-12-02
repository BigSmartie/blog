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
  const fromRect = originImgEl.getBoundingClientRect()
  currentSrc.value = originImgEl.src
  currentAlt.value = originImgEl.alt || ''
  scale.value = 1
  visible.value = true

  await nextTick()
  if (!imgRef.value || !maskRef.value) return

  const toRect = imgRef.value.getBoundingClientRect()
  if (toRect.width > 0) {
    const dx = fromRect.left + fromRect.width / 2 - (toRect.left + toRect.width / 2)
    const dy = fromRect.top + fromRect.height / 2 - (toRect.top + toRect.height / 2)
    const s = Math.max(0.15, fromRect.width / toRect.width)

    imgRef.value.animate(
      [
        { transform: `translate(${dx}px, ${dy}px) scale(${s})` },
        { transform: 'translate(0, 0) scale(1)' },
      ],
      { duration: 320, easing: 'cubic-bezier(0.22, 1, 0.36, 1)' },
    )
  }
  maskRef.value.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 240 })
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
  background: rgba(10, 14, 22, 0.85);
  backdrop-filter: blur(8px);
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
  border-radius: var(--r-sm);
  object-fit: contain;
  cursor: zoom-in;
  box-shadow: 0 24px 60px rgba(0, 0, 0, 0.5);
  transition: transform 0.22s var(--ease-out);
}

.img-viewer__caption {
  margin-top: 12px;
  font-size: 13px;
  color: rgba(255, 255, 255, 0.78);
}

.img-viewer__close {
  position: fixed;
  top: 20px;
  right: 24px;
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.14);
  color: #fff;
  font-size: 24px;
  display: grid;
  place-items: center;
}
.img-viewer__close:hover {
  background: var(--c-primary);
}
</style>
