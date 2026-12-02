<template>
  <section class="page-banner" :style="{ '--banner-grad': bannerGrad }">
    <CoastalBackdrop variant="page" />
    <div class="page-banner__inner">
      <span v-if="kicker" class="page-banner__kicker">{{ kicker }}</span>
      <h1 class="page-banner__title">{{ title }}</h1>
      <p v-if="subtitle" class="page-banner__sub">{{ subtitle }}</p>
    </div>
    <Waves height="clamp(40px, 6vh, 64px)" />
  </section>
</template>

<script setup>
import { computed } from 'vue'
import Waves from '@/components/hero/Waves.vue'
import CoastalBackdrop from '@/components/hero/CoastalBackdrop.vue'

const props = defineProps({
  title: {
    type: String,
    required: true,
  },
  subtitle: {
    type: String,
    default: '',
  },
  kicker: {
    type: String,
    default: '',
  },
  tone: {
    type: String,
    default: 'sea', // 'sea' | 'sunset'
  },
})

const bannerGrad = computed(() => {
  if (props.tone === 'sunset') {
    return 'linear-gradient(135deg, #c96428 0%, #e48f50 55%, #2f8f9d 100%)'
  }
  return 'linear-gradient(135deg, #1f5f6b 0%, #2f8f9d 58%, #68b6c4 100%)'
})
</script>

<style scoped>
.page-banner {
  position: relative;
  min-height: 280px;
  padding-top: 84px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  background: var(--banner-grad);
  color: #fff;
  overflow: hidden;
}

.page-banner__inner {
  position: relative;
  z-index: 2;
  max-width: var(--container);
  width: 100%;
  margin: auto;
  padding: 20px 24px 16px;
  text-align: center;
  animation: slide-in 0.5s var(--ease-out) backwards;
}

.page-banner__kicker {
  display: inline-block;
  padding: 3px 12px;
  border-radius: var(--r-full);
  background: rgba(255, 255, 255, 0.18);
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.06em;
  margin-bottom: 10px;
}

.page-banner__title {
  font-size: clamp(28px, 4vw, 38px);
  font-weight: 800;
  letter-spacing: 0.01em;
  text-shadow: 0 2px 14px rgba(0, 0, 0, 0.18);
}

.page-banner__sub {
  margin-top: 8px;
  font-size: 14.5px;
  color: rgba(255, 255, 255, 0.88);
}

@media (max-width: 768px) {
  .page-banner {
    min-height: 220px;
    padding-top: 72px;
  }
}
</style>
