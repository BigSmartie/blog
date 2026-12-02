<template>
  <main class="lost-sea" @pointermove="onMove">
    <div class="lost-sea__sky">
      <div class="lost-code">404</div>
      <h1>这片海域还没有被探索过……</h1>
      <p>你寻找的岛屿可能已随潮水迁徙，不如先回到岸边看看？</p>
      <router-link v-magnetic to="/" class="k-btn k-btn--primary lost-btn">
        🏠 回到岸边
      </router-link>
    </div>

    <div class="lost-sea__water">
      <div class="paper-boat" :style="{ '--boat-x': `${boatOffset}px` }" aria-hidden="true">
        <svg viewBox="0 0 80 54" width="74" height="50">
          <polygon points="40,4 22,34 58,34" fill="#fffdf8" stroke="#d8cbb0" stroke-width="1.5" />
          <polygon points="40,10 58,34 68,34" fill="#f3e7ce" />
          <polygon points="8,34 72,34 58,48 22,48" fill="#faf0dc" stroke="#d8cbb0" stroke-width="1.5" />
        </svg>
      </div>
      <Waves height="clamp(90px, 18vh, 160px)" fill-color="#1d5864" />
      <div class="deep-ocean"></div>
    </div>
  </main>
</template>

<script setup>
import { ref } from 'vue'
import Waves from '@/components/hero/Waves.vue'

const boatOffset = ref(0)

function onMove(e) {
  const ratio = e.clientX / window.innerWidth - 0.5
  boatOffset.value = Math.round(ratio * 140)
}
</script>

<style scoped>
.lost-sea {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  background: linear-gradient(180deg, #78c4dc 0%, #e4f4f6 65%);
  overflow: hidden;
  color: #2c2217;
}

.lost-sea__sky {
  margin: auto;
  padding: 48px 20px 20px;
  text-align: center;
  z-index: 2;
}

.lost-code {
  font-size: clamp(78px, 16vw, 138px);
  font-weight: 900;
  line-height: 1;
  color: var(--c-primary);
  text-shadow: 0 10px 28px rgba(200, 100, 40, 0.2);
  animation: floating 5s ease-in-out infinite;
}

.lost-sea__sky h1 {
  margin-top: 12px;
  font-size: clamp(20px, 3vw, 26px);
  font-weight: 800;
}

.lost-sea__sky p {
  margin-top: 8px;
  font-size: 14.5px;
  color: #5c4d3a;
}

.lost-btn {
  margin-top: 22px;
  min-height: 42px;
  padding: 0 24px;
  font-size: 14px;
}

.lost-sea__water {
  position: relative;
  width: 100%;
}

.paper-boat {
  position: absolute;
  left: 50%;
  bottom: calc(22vh + 30px);
  z-index: 3;
  translate: calc(-50% + var(--boat-x, 0px)) 0;
  transition: translate 1.2s var(--ease-out);
  animation: bottle-bob 3.2s ease-in-out infinite alternate;
}

.deep-ocean {
  height: 22vh;
  background: #1d5864;
}
</style>
