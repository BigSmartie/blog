<template>
  <div class="margin-decor" aria-hidden="true">
    <!-- Left Full-Height Nautical Chart -->
    <div class="decor-side decor-side--left">
      <svg class="decor-chart" viewBox="0 0 280 960" preserveAspectRatio="xMidYMid slice" fill="none">
        <!-- Outer Latitude Ruler Ticks -->
        <g stroke="currentColor" stroke-width="1" opacity="0.55">
          <line x1="16" y1="20" x2="16" y2="940" />
          <path d="M16 60 H28 M16 120 H24 M16 180 H28 M16 240 H24 M16 300 H28 M16 360 H24 M16 420 H28 M16 480 H24 M16 540 H28 M16 600 H24 M16 660 H28 M16 720 H24 M16 780 H28 M16 840 H24 M16 900 H28" />
        </g>

        <!-- Sweeping Bathymetric Tide Contours -->
        <g stroke="currentColor" fill="none">
          <path d="M-10 30 C 130 90, 50 240, 190 320 C 265 365, 95 490, 220 620 C 275 675, 110 810, 210 950" stroke-width="1.3" stroke-dasharray="6 7" opacity="0.7" />
          <path d="M-30 110 C 100 175, 25 320, 155 405 C 235 455, 70 570, 185 700 C 245 770, 85 880, 165 960" stroke-width="1.1" opacity="0.5" />
          <path d="M20 -10 C 180 75, 90 190, 235 270 C 295 305, 145 435, 260 560" stroke-width="1" stroke-dasharray="3 6" opacity="0.45" />
        </g>

        <!-- Upper: Detailed Nautical Compass Rose -->
        <g transform="translate(148, 155)">
          <circle cx="0" cy="0" r="64" stroke="var(--c-sea)" stroke-width="1.2" stroke-dasharray="4 5" opacity="0.7" />
          <circle cx="0" cy="0" r="46" stroke="var(--c-sea)" stroke-width="1.4" opacity="0.85" />
          <circle cx="0" cy="0" r="22" stroke="currentColor" stroke-width="1" opacity="0.65" />
          <polygon points="0,-58 8,-8 58,0 8,8 0,58 -8,8 -58,0 -8,-8" stroke="var(--c-sea)" stroke-width="1.2" fill="var(--c-primary)" fill-opacity="0.2" />
          <polygon points="36,-36 5,-5 36,36 0,7 -36,36 -5,5 -36,-36 0,-7" stroke="var(--c-primary)" stroke-width="1" fill="var(--c-sea)" fill-opacity="0.14" />
          <text x="-4" y="-68" fill="var(--c-primary)" font-size="11" font-weight="700" font-family="monospace">N</text>
          <text x="68" y="4" fill="currentColor" font-size="10" font-family="monospace">E</text>
          <text x="-3" y="77" fill="currentColor" font-size="10" font-family="monospace">S</text>
          <text x="-77" y="4" fill="currentColor" font-size="10" font-family="monospace">W</text>
        </g>

        <!-- Mid: Vintage Anchor & Rope Loop -->
        <g transform="translate(96, 420)" stroke="var(--c-sea)" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
          <circle cx="28" cy="12" r="8" fill="var(--c-sea)" fill-opacity="0.12" />
          <line x1="28" y1="20" x2="28" y2="74" />
          <line x1="12" y1="32" x2="44" y2="32" />
          <path d="M6 54 C 6 74, 28 80, 28 80 C 28 80, 50 74, 50 54" />
          <polyline points="2,60 6,52 13,58" />
          <polyline points="43,58 50,52 54,60" />
        </g>

        <!-- Mid-Right: Mini Chart Stamp Box -->
        <g transform="translate(166, 515)" stroke="var(--c-primary)" stroke-width="1.2" opacity="0.82">
          <rect x="0" y="0" width="84" height="44" rx="6" stroke-dasharray="3 3" fill="var(--c-primary)" fill-opacity="0.06" />
          <text x="10" y="18" fill="var(--c-primary)" stroke="none" font-size="9.5" font-weight="700" font-family="monospace">TIDE CHART</text>
          <text x="10" y="34" fill="currentColor" stroke="none" font-size="9" font-family="monospace">31°N · 121°E</text>
        </g>

        <!-- Lower: Lighthouse Medallion + Scallop Shell -->
        <g transform="translate(115, 700)">
          <circle cx="34" cy="34" r="42" stroke="var(--c-sea)" stroke-width="1.2" stroke-dasharray="4 4" opacity="0.7" />
          <path d="M6 58 Q20 50 34 58 T62 58" stroke="var(--c-sea)" stroke-width="1.5" />
          <path d="M12 66 Q23 60 34 66 T56 66" stroke="var(--c-sea)" stroke-width="1.2" opacity="0.7" />
          <polygon points="27,54 41,54 38,22 30,22" stroke="var(--c-primary)" stroke-width="1.4" fill="var(--c-primary)" fill-opacity="0.16" />
          <rect x="29" y="14" width="10" height="8" rx="1" stroke="var(--c-primary)" stroke-width="1.3" fill="#ffd875" fill-opacity="0.45" />
          <polygon points="27,15 34,7 41,15" fill="var(--c-primary)" fill-opacity="0.65" />
          <line x1="42" y1="18" x2="68" y2="10" stroke="var(--c-primary)" stroke-width="1.1" stroke-dasharray="3 3" />
          <line x1="42" y1="20" x2="70" y2="22" stroke="var(--c-primary)" stroke-width="1.1" stroke-dasharray="3 3" />
        </g>

        <g transform="translate(54, 835)" stroke="var(--c-primary)" stroke-width="1.5">
          <path d="M0 20 C 0 2, 32 2, 32 20 C 32 28, 24 34, 16 34 C 8 34, 0 28, 0 20 Z" fill="var(--c-primary)" fill-opacity="0.14" />
          <path d="M16 34 L16 6 M16 34 L7 12 M16 34 L25 12" />
        </g>
      </svg>

      <span class="decor-vertical-text">TIDE JOURNAL · COASTAL CHART · EST. 2026</span>
    </div>

    <!-- Right Full-Height Celestial & Coastal Sketch -->
    <div class="decor-side decor-side--right">
      <svg class="decor-chart" viewBox="0 0 280 960" preserveAspectRatio="xMidYMid slice" fill="none">
        <!-- Outer Longitude Ruler Ticks -->
        <g stroke="currentColor" stroke-width="1" opacity="0.55">
          <line x1="264" y1="20" x2="264" y2="940" />
          <path d="M252 60 H264 M256 120 H264 M252 180 H264 M256 240 H264 M252 300 H264 M256 360 H264 M252 420 H264 M256 480 H264 M252 540 H264 M256 600 H264 M252 660 H264 M256 720 H264 M252 780 H264 M256 840 H264 M252 900 H264" />
        </g>

        <!-- Sweeping Coastal Isobars -->
        <g stroke="currentColor" fill="none">
          <path d="M290 40 C 150 115, 225 250, 95 340 C 20 395, 185 510, 65 640 C 10 705, 175 820, 80 955" stroke-width="1.3" stroke-dasharray="6 7" opacity="0.7" />
          <path d="M305 130 C 175 205, 240 340, 120 425 C 45 480, 200 595, 100 725 C 45 795, 195 890, 125 965" stroke-width="1.1" opacity="0.5" />
        </g>

        <!-- Upper: Moon Phases + Navigation Constellation -->
        <g transform="translate(55, 86)">
          <!-- 4 Moon Phases -->
          <circle cx="24" cy="20" r="10" stroke="var(--c-primary)" stroke-width="1.4" fill="var(--c-primary)" fill-opacity="0.12" />
          <path d="M24 10 A10 10 0 0 1 24 30 A6 10 0 0 0 24 10 Z" fill="var(--c-primary)" fill-opacity="0.55" />

          <circle cx="68" cy="20" r="10" stroke="var(--c-sea)" stroke-width="1.4" />
          <path d="M68 10 A10 10 0 0 1 68 30 Z" fill="var(--c-sea)" fill-opacity="0.45" />

          <circle cx="112" cy="20" r="10" stroke="var(--c-primary)" stroke-width="1.4" fill="var(--c-primary)" fill-opacity="0.32" />

          <circle cx="156" cy="20" r="10" stroke="var(--c-sea)" stroke-width="1.4" />
          <path d="M156 10 A10 10 0 0 0 156 30 Z" fill="var(--c-sea)" fill-opacity="0.45" />

          <!-- Dotted Constellation Line -->
          <polyline points="20,76 58,60 98,74 134,54 166,82 142,114 96,104" stroke="var(--c-sea)" stroke-width="1.1" stroke-dasharray="3 4" opacity="0.75" />
          <g fill="var(--c-primary)">
            <circle cx="20" cy="76" r="2.8" />
            <circle cx="58" cy="60" r="3.4" />
            <circle cx="98" cy="74" r="2.6" />
            <circle cx="134" cy="54" r="3.2" />
            <circle cx="166" cy="82" r="2.8" />
            <circle cx="142" cy="114" r="2.5" />
            <circle cx="96" cy="104" r="2.6" />
          </g>
        </g>

        <!-- Mid: Sailing Ship Riding Wave Medallion -->
        <g transform="translate(88, 360)">
          <circle cx="52" cy="52" r="54" stroke="var(--c-sea)" stroke-width="1.3" stroke-dasharray="4 6" opacity="0.75" />
          <circle cx="52" cy="52" r="38" stroke="currentColor" stroke-width="1" opacity="0.45" />
          <!-- Sailboat -->
          <path d="M52 18 L52 58 L28 58 Z" stroke="var(--c-primary)" stroke-width="1.5" fill="var(--c-primary)" fill-opacity="0.2" />
          <path d="M56 25 L78 58 L56 58 Z" stroke="var(--c-sea)" stroke-width="1.5" fill="var(--c-sea)" fill-opacity="0.18" />
          <path d="M22 61 L82 61 L72 72 L32 72 Z" stroke="var(--c-sea)" stroke-width="1.5" fill="var(--c-sea)" fill-opacity="0.16" />
          <!-- Wave Arcs -->
          <path d="M16 78 Q34 70 52 78 T88 78" stroke="var(--c-sea)" stroke-width="1.6" />
          <path d="M24 86 Q38 80 52 86 T80 86" stroke="var(--c-sea)" stroke-width="1.2" opacity="0.65" />
        </g>

        <!-- Mid-Lower: Tide Gauge Scale -->
        <g transform="translate(52, 560)" stroke="var(--c-sea)" stroke-width="1.3" opacity="0.85">
          <rect x="0" y="0" width="96" height="54" rx="8" stroke-dasharray="3 3" fill="var(--c-sea)" fill-opacity="0.06" />
          <text x="12" y="18" fill="var(--c-sea)" stroke="none" font-size="9.5" font-weight="700" font-family="monospace">TIDE LEVEL</text>
          <path d="M12 34 Q22 26 32 34 T52 34 T72 34 T84 34" stroke="var(--c-primary)" stroke-width="1.6" />
          <path d="M12 43 Q22 37 32 43 T52 43 T72 43 T84 43" stroke="var(--c-sea)" stroke-width="1.2" opacity="0.7" />
        </g>

        <!-- Lower: Drift Bottle + Starfish -->
        <g transform="translate(150, 710) rotate(-14)" stroke="var(--c-sea)" stroke-width="1.5">
          <rect x="16" y="2" width="10" height="7" rx="1.5" fill="var(--c-primary)" fill-opacity="0.35" />
          <path d="M15 9 h12 l3 9 c5 5 6 11 6 21 a10 10 0 0 1 -10 12 h-10 a10 10 0 0 1 -10 -12 c0 -10 1 -16 6 -21 z" fill="var(--c-sea)" fill-opacity="0.1" />
          <rect x="16" y="24" width="10" height="16" rx="1.5" stroke="var(--c-primary)" fill="var(--c-primary)" fill-opacity="0.2" />
        </g>

        <g transform="translate(72, 825)" stroke="var(--c-primary)" stroke-width="1.5">
          <polygon
            points="22,0 28,14 44,16 32,26 35,42 22,33 9,42 12,26 0,16 16,14"
            fill="var(--c-primary)"
            fill-opacity="0.18"
          />
        </g>
      </svg>

      <span class="decor-vertical-text">BIGSMARTIE · CODE &amp; LONG-TERMISM · SEA LOG</span>
    </div>
  </div>
</template>

<style scoped>
.margin-decor {
  position: fixed;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  overflow: hidden;
}

.decor-side {
  position: absolute;
  top: 64px;
  bottom: 0;
  width: clamp(160px, calc((100vw - var(--container)) / 2 - 4px), 320px);
  display: flex;
  align-items: stretch;
  justify-content: center;
  color: var(--c-text-2);
  opacity: 0.6;
}

.decor-side--left {
  left: 0;
}

.decor-side--right {
  right: 0;
}

.decor-chart {
  width: 100%;
  height: 100%;
}

.decor-vertical-text {
  position: absolute;
  bottom: 24px;
  font-family: var(--font-mono);
  font-size: 10.5px;
  font-weight: 600;
  letter-spacing: 0.24em;
  writing-mode: vertical-rl;
  opacity: 0.72;
  user-select: none;
}

.decor-side--left .decor-vertical-text {
  left: 24px;
}

.decor-side--right .decor-vertical-text {
  right: 24px;
}

@media (max-width: 1420px) {
  .margin-decor {
    display: none;
  }
}
</style>
