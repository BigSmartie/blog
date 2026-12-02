<template>
  <div class="coastal-backdrop" :class="`coastal-backdrop--${variant}`" aria-hidden="true">
    <!-- Subtle Paper Grain -->
    <div class="cb-grain"></div>

    <!-- Soft Atmospheric Halo -->
    <div class="cb-glow"></div>

    <!-- Twinkling Star Specks & Soft Clouds -->
    <div class="cb-sky-accents">
      <span class="cb-cloud cb-cloud--1"></span>
      <span class="cb-cloud cb-cloud--2"></span>
      <svg class="cb-gull cb-gull--1" viewBox="0 0 44 14">
        <path d="M2 11 Q12 1 22 10 Q32 1 42 11" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
      </svg>
      <svg class="cb-gull cb-gull--2" viewBox="0 0 44 14">
        <path d="M2 11 Q12 1 22 10 Q32 1 42 11" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
      </svg>
    </div>

    <!-- Far Misty Island Silhouette -->
    <svg class="cb-islands-far" viewBox="0 0 1440 160" preserveAspectRatio="none">
      <path
        d="M0 160 L0 112 Q120 68 260 95 Q410 124 560 138 Q710 102 880 118 Q1050 132 1190 86 Q1310 56 1440 88 L1440 160 Z"
        fill="rgba(255, 255, 255, 0.14)"
      />
    </svg>

    <!-- Near Flanking Headlands + Mini Lighthouse (Left) & Sailboat (Right) -->
    <div class="cb-flanks">
      <svg class="cb-headland cb-headland--left" viewBox="0 0 320 140" preserveAspectRatio="xMinYMax meet">
        <path d="M0 140 L0 74 Q58 68 122 86 Q192 106 320 140 Z" fill="rgba(14, 24, 38, 0.34)" />
        <polygon points="88,78 100,78 97,36 91,36" fill="rgba(255, 253, 248, 0.72)" />
        <rect x="90" y="29" width="8" height="7" rx="1" fill="#ffe694" />
        <polygon points="88,30 94,22 100,30" fill="rgba(200, 100, 40, 0.85)" />
        <polygon points="44,74 52,50 60,74" fill="rgba(14, 24, 38, 0.45)" />
        <polygon points="58,76 64,58 70,76" fill="rgba(14, 24, 38, 0.45)" />
      </svg>

      <div class="cb-right-group">
        <svg class="cb-boat" viewBox="0 0 64 56" width="38" height="33">
          <path d="M32 6 L32 39 L14 39 Z" fill="rgba(255, 253, 248, 0.78)" />
          <path d="M35 12 L52 39 L35 39 Z" fill="rgba(255, 245, 224, 0.52)" />
          <path d="M8 41 L56 41 L48 49 L16 49 Z" fill="rgba(14, 24, 38, 0.42)" />
        </svg>
        <svg class="cb-headland cb-headland--right" viewBox="0 0 280 120" preserveAspectRatio="xMaxYMax meet">
          <path d="M280 120 L280 58 Q224 54 172 78 Q106 106 0 120 Z" fill="rgba(14, 24, 38, 0.32)" />
          <polygon points="222,62 230,38 238,62" fill="rgba(14, 24, 38, 0.45)" />
          <polygon points="238,60 245,42 252,60" fill="rgba(14, 24, 38, 0.45)" />
        </svg>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  variant: {
    type: String,
    default: 'page', // 'page' | 'post'
  },
})
</script>

<style scoped>
.coastal-backdrop {
  position: absolute;
  inset: 0;
  pointer-events: none;
  overflow: hidden;
  z-index: 1;
}

.cb-grain {
  position: absolute;
  inset: 0;
  opacity: 0.05;
  background-image: radial-gradient(rgba(255, 255, 255, 0.8) 0.6px, transparent 0.6px);
  background-size: 5px 5px;
}

.cb-glow {
  position: absolute;
  inset: 0;
  background: radial-gradient(circle 320px at 78% 24%, rgba(255, 240, 198, 0.28), transparent 72%);
}

.cb-sky-accents {
  position: absolute;
  inset: 0;
  color: rgba(255, 255, 255, 0.42);
}

.cb-cloud {
  position: absolute;
  border-radius: 40px;
  background: rgba(255, 255, 255, 0.16);
}
.cb-cloud::before,
.cb-cloud::after {
  content: '';
  position: absolute;
  border-radius: 50%;
  background: inherit;
}

.cb-cloud--1 {
  width: 118px;
  height: 28px;
  top: 22%;
  left: 12%;
  animation: cloud-drift 110s linear -24s infinite;
}
.cb-cloud--1::before { width: 46px; height: 46px; top: -22px; left: 18px; }
.cb-cloud--1::after  { width: 34px; height: 34px; top: -14px; left: 58px; }

.cb-cloud--2 {
  width: 92px;
  height: 22px;
  top: 34%;
  right: 14%;
  animation: cloud-drift 140s linear -78s infinite;
}
.cb-cloud--2::before { width: 36px; height: 36px; top: -16px; left: 14px; }
.cb-cloud--2::after  { width: 28px; height: 28px; top: -12px; left: 46px; }

.cb-gull {
  position: absolute;
  animation: floating 4.4s ease-in-out infinite;
}
.cb-gull--1 { width: 24px; top: 28%; right: 20%; }
.cb-gull--2 { width: 18px; top: 34%; right: 16%; animation-delay: -1.6s; }

.cb-islands-far {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 24px;
  width: 100%;
  height: 118px;
}

.cb-flanks {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 20px;
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
}

.cb-headland--left {
  width: clamp(160px, 22vw, 300px);
  height: auto;
}

.cb-right-group {
  position: relative;
  display: flex;
  align-items: flex-end;
}

.cb-headland--right {
  width: clamp(140px, 19vw, 260px);
  height: auto;
}

.cb-boat {
  position: absolute;
  left: -18px;
  bottom: 24px;
  animation: bottle-bob 4.2s ease-in-out infinite alternate;
}

@media (max-width: 768px) {
  .cb-boat,
  .cb-gull {
    display: none;
  }
  .cb-headland--left {
    width: 130px;
  }
  .cb-headland--right {
    width: 115px;
  }
}
</style>
