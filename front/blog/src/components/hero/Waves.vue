<template>
  <div
    class="waves-wrap"
    :class="{ 'waves-wrap--inverted': inverted }"
    :style="{ '--wave-h': height, '--wave-base': fillColor }"
    aria-hidden="true"
  >
    <svg class="waves-svg" viewBox="0 24 150 28" preserveAspectRatio="none">
      <defs>
        <path
          id="tide-wave-path"
          d="M-160 44c30 0 58-18 88-18s58 18 88 18 58-18 88-18 58 18 88 18v44h-352z"
        />
      </defs>
      <g class="waves-parallax">
        <use href="#tide-wave-path" x="48" y="0" />
        <use href="#tide-wave-path" x="48" y="3" />
        <use href="#tide-wave-path" x="48" y="5" />
        <use href="#tide-wave-path" x="48" y="7" />
      </g>
    </svg>
  </div>
</template>

<script setup>
defineProps({
  height: {
    type: String,
    default: 'clamp(60px, 10vh, 110px)',
  },
  fillColor: {
    type: String,
    default: 'var(--c-bg)',
  },
  inverted: {
    type: Boolean,
    default: false,
  },
})
</script>

<style scoped>
.waves-wrap {
  width: 100%;
  line-height: 0;
  overflow: hidden;
  pointer-events: none;
}

.waves-wrap--inverted {
  transform: scaleY(-1);
}

.waves-svg {
  display: block;
  width: 100%;
  height: var(--wave-h);
}

.waves-parallax > use {
  animation: wave-move 25s var(--ease-wave) infinite;
}

.waves-parallax > use:nth-child(1) {
  animation-delay: -2s;
  animation-duration: 7s;
  fill: color-mix(in srgb, var(--wave-base) 28%, transparent);
}

.waves-parallax > use:nth-child(2) {
  animation-delay: -3s;
  animation-duration: 10s;
  fill: color-mix(in srgb, var(--wave-base) 48%, transparent);
}

.waves-parallax > use:nth-child(3) {
  animation-delay: -4s;
  animation-duration: 13s;
  fill: color-mix(in srgb, var(--wave-base) 72%, transparent);
}

.waves-parallax > use:nth-child(4) {
  animation-delay: -5s;
  animation-duration: 20s;
  fill: var(--wave-base);
}
</style>
