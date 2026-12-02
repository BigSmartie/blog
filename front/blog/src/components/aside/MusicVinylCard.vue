<template>
  <div class="vinyl-card">
    <div class="vinyl-top">
      <div class="vinyl-disc" :class="{ 'is-spinning': isPlaying }">
        <img
          :src="currentTrack?.cover || '/favicon.png'"
          alt="album cover"
          class="vinyl-cover"
        />
        <span class="vinyl-hole"></span>
      </div>

      <div class="vinyl-meta">
        <div class="vinyl-title-row">
          <strong class="vinyl-title" :title="displayTitle">{{ displayTitle }}</strong>
          <div v-if="isPlaying" class="eq-bars" aria-hidden="true">
            <span></span><span></span><span></span>
          </div>
        </div>
        <p class="vinyl-artist">{{ displayArtist }}</p>

        <div class="vinyl-controls">
          <button type="button" title="上一首" @click="prevTrack">⏮</button>
          <button
            type="button"
            class="vinyl-play-btn"
            :title="isPlaying ? '暂停' : '播放'"
            @click="togglePlay"
          >
            {{ isPlaying ? '❚❚' : '▶' }}
          </button>
          <button type="button" title="下一首" @click="nextTrack">⏭</button>
          <button
            type="button"
            class="vinyl-ambient-btn"
            :class="{ 'is-active': isAmbientMode && isPlaying }"
            title="海浪白噪音伴读"
            @click="toggleAmbient"
          >
            🌊
          </button>
          <button
            type="button"
            title="展开歌单 / 更换 QQ 歌单"
            @click="showDrawer = !showDrawer"
          >
            ☰
          </button>
        </div>
      </div>
    </div>

    <!-- Interactive Playback Progress Bar -->
    <div v-if="currentTrack && !isAmbientMode" class="vinyl-progress-wrap">
      <div class="vinyl-progress-bar" @click="onSeekClick">
        <div class="vinyl-progress-fill" :style="{ width: `${progressPercent}%` }"></div>
      </div>
      <div class="vinyl-time-row">
        <span>{{ formatClock(currentTime) }}</span>
        <span>{{ formatClock(duration || currentTrack.duration || 0) }}</span>
      </div>
    </div>

    <button
      v-if="userStore.isGod && vipExpired"
      type="button"
      class="vip-expired-banner"
      @click="openVipUpdate"
    >
      ⚠ QQ 音乐 VIP 凭证已过期，点击更新 Cookie
    </button>

    <p v-if="statusHint" class="vinyl-hint">{{ statusHint }}</p>

    <div v-if="currentTrack?.qq_link || vipActive" class="vinyl-qq-row">
      <span>
        <em v-if="vipActive" class="vip-badge">👑 VIP</em>
        {{ playlistName }}
      </span>
      <a v-if="currentTrack?.qq_link" :href="currentTrack.qq_link" target="_blank" rel="noopener noreferrer">
        QQ 音乐 ↗
      </a>
    </div>

    <Transition name="fade-drop">
      <div v-if="showDrawer" class="vinyl-drawer">
        <form class="qq-sync-form" @submit.prevent="syncCustomPlaylist">
          <input v-model="customIdInput" placeholder="输入 QQ 音乐歌单 ID..." />
          <button type="submit" :disabled="loading">{{ loading ? '...' : '同步' }}</button>
        </form>

        <!-- Admin Only: Bind QQ Music VIP Cookie -->
        <div v-if="userStore.isGod" class="vip-auth-box">
          <div class="vip-auth-hd">
            <span>{{ vipActive ? '👑 已绑定 QQ 音乐会员' : '🔑 绑定我的 QQ 音乐 VIP' }}</span>
            <button type="button" @click="showVipForm = !showVipForm">
              {{ showVipForm ? '收起' : '设置 Cookie' }}
            </button>
          </div>
          <div v-if="showVipForm" class="vip-auth-form">
            <textarea
              v-model="vipCookieInput"
              rows="2"
              placeholder="在 y.qq.com 登录后，F12 复制请求头中的 Cookie 粘贴到此处..."
            ></textarea>
            <div class="vip-auth-btns">
              <button v-if="vipActive" type="button" class="btn-clear" @click="clearVip">清除</button>
              <button type="button" class="btn-save" :disabled="savingVip" @click="saveVip">
                {{ savingVip ? '保存中...' : '保存并解锁 VIP' }}
              </button>
            </div>
          </div>
        </div>

        <ul v-if="tracks.length" class="track-list">
          <li
            v-for="(t, idx) in tracks"
            :key="t.mid"
            :class="{ 'is-active': idx === currentIndex && !isAmbientMode }"
            @click="playTrack(idx)"
          >
            <span class="t-idx">{{ idx + 1 }}</span>
            <span class="t-name">{{ t.title }}</span>
            <span v-if="t.is_vip" class="t-vip">VIP</span>
          </li>
        </ul>
      </div>
    </Transition>
  </div>
</template>

<script setup>
import { computed, getCurrentInstance, onMounted, ref } from 'vue'
import { useMusicPlayer } from '@/composables/useMusicPlayer'
import { useUserStore } from '@/store/user'
import { clearQQMusicAuth, updateQQMusicAuth } from '@/api/music'

const { proxy } = getCurrentInstance()
const userStore = useUserStore()

const {
  playlistId,
  playlistName,
  vipActive,
  vipExpired,
  tracks,
  currentIndex,
  currentTrack,
  isPlaying,
  isAmbientMode,
  loading,
  statusHint,
  currentTime,
  duration,
  progressPercent,
  loadPlaylist,
  playTrack,
  togglePlay,
  seekToRatio,
  toggleAmbient,
  nextTrack,
  prevTrack,
} = useMusicPlayer()

function formatClock(sec = 0) {
  const s = Math.max(0, Math.floor(sec))
  const m = Math.floor(s / 60)
  const rem = s % 60
  return `${String(m).padStart(2, '0')}:${String(rem).padStart(2, '0')}`
}

function onSeekClick(e) {
  const rect = e.currentTarget.getBoundingClientRect()
  if (rect.width <= 0) return
  seekToRatio((e.clientX - rect.left) / rect.width)
}

const showDrawer = ref(false)
const showVipForm = ref(false)
const savingVip = ref(false)
const vipCookieInput = ref('')
const customIdInput = ref(playlistId.value)

function openVipUpdate() {
  showDrawer.value = true
  showVipForm.value = true
}

async function saveVip() {
  if (!vipCookieInput.value.trim()) {
    proxy?.$toast?.add('请先粘贴 QQ 音乐 Cookie', 'warning')
    return
  }
  savingVip.value = true
  try {
    await updateQQMusicAuth({
      cookie: vipCookieInput.value.trim(),
      playlist_id: customIdInput.value.trim(),
    })
    vipCookieInput.value = ''
    showVipForm.value = false
    await loadPlaylist(customIdInput.value.trim())
    proxy?.$toast?.add('QQ 音乐 VIP 凭证已保存并刷新歌单 👑', 'success')
  } catch {
    proxy?.$toast?.add('保存失败，请检查登录状态', 'error')
  } finally {
    savingVip.value = false
  }
}

async function clearVip() {
  try {
    await clearQQMusicAuth()
    await loadPlaylist(customIdInput.value.trim())
    proxy?.$toast?.add('已清除 QQ 音乐凭证', 'info')
  } catch {}
}

const displayTitle = computed(() => {
  if (isAmbientMode.value && isPlaying.value) return '潮汐海浪白噪音'
  return currentTrack.value?.title || 'QQ 音乐 · 潮汐电台'
})

const displayArtist = computed(() => {
  if (isAmbientMode.value && isPlaying.value) return 'Web Audio 实时合成'
  return currentTrack.value?.artist || '点击 ▶ 播放或切换海浪声'
})

function syncCustomPlaylist() {
  if (!customIdInput.value.trim()) return
  loadPlaylist(customIdInput.value)
}

onMounted(() => {
  if (!tracks.value.length) {
    loadPlaylist()
  }
})
</script>

<style scoped>
.vinyl-card {
  width: 100%;
  margin-top: 14px;
  padding: 11px 12px;
  border-radius: var(--r-md);
  background: var(--c-bg-soft);
  border: 1px solid var(--c-border-soft);
  text-align: left;
}

.vinyl-top {
  display: flex;
  align-items: center;
  gap: 11px;
}

.vinyl-disc {
  position: relative;
  width: 50px;
  height: 50px;
  border-radius: 50%;
  flex-shrink: 0;
  background: radial-gradient(circle, #2a241f 45%, #111 100%);
  padding: 6px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.22);
  animation: vinyl-spin 10s linear infinite;
  animation-play-state: paused;
}

.vinyl-disc.is-spinning {
  animation-play-state: running;
}

@keyframes vinyl-spin {
  to {
    transform: rotate(360deg);
  }
}

.vinyl-cover {
  width: 100%;
  height: 100%;
  border-radius: 50%;
  object-fit: cover;
}

.vinyl-hole {
  position: absolute;
  left: 50%;
  top: 50%;
  width: 9px;
  height: 9px;
  border-radius: 50%;
  transform: translate(-50%, -50%);
  background: var(--c-bg-soft);
  border: 2px solid #222;
}

.vinyl-meta {
  flex: 1;
  min-width: 0;
}

.vinyl-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.vinyl-title {
  font-size: 12.5px;
  font-weight: 700;
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.eq-bars {
  display: inline-flex;
  align-items: flex-end;
  gap: 2px;
  height: 12px;
  flex-shrink: 0;
}

.eq-bars span {
  width: 2.5px;
  background: var(--c-primary);
  border-radius: 2px;
  animation: eq-bounce 0.8s ease-in-out infinite alternate;
}
.eq-bars span:nth-child(2) { animation-delay: 0.2s; }
.eq-bars span:nth-child(3) { animation-delay: 0.4s; }

@keyframes eq-bounce {
  from { height: 3px; }
  to   { height: 12px; }
}

.vinyl-artist {
  font-size: 11px;
  color: var(--c-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  margin-top: 1px;
}

.vinyl-controls {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 6px;
}

.vinyl-controls button {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  font-size: 11px;
  color: var(--c-text-2);
  display: grid;
  place-items: center;
  transition: background-color var(--dur-fast), color var(--dur-fast);
}

.vinyl-controls button:hover {
  background: var(--c-primary-soft);
  color: var(--c-primary);
}

.vinyl-play-btn {
  background: var(--c-primary-grad) !important;
  color: #fff !important;
  font-size: 10px !important;
}

.vinyl-ambient-btn.is-active {
  background: var(--c-sea-soft);
  color: var(--c-sea);
}

.vinyl-hint {
  margin-top: 7px;
  font-size: 11px;
  color: var(--c-primary);
  line-height: 1.4;
}

.vinyl-progress-wrap {
  margin-top: 8px;
}

.vinyl-progress-bar {
  height: 4px;
  border-radius: var(--r-full);
  background: var(--c-border);
  overflow: hidden;
  cursor: pointer;
}

.vinyl-progress-fill {
  height: 100%;
  background: var(--c-primary-grad);
  border-radius: var(--r-full);
  transition: width 0.2s linear;
}

.vinyl-time-row {
  display: flex;
  justify-content: space-between;
  margin-top: 3px;
  font-family: var(--font-mono);
  font-size: 10px;
  color: var(--c-text-3);
}

.vinyl-qq-row {
  margin-top: 7px;
  padding-top: 6px;
  border-top: 1px dashed var(--c-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  font-size: 11px;
  color: var(--c-text-3);
}

.vinyl-qq-row span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.vinyl-qq-row a {
  color: var(--c-sea);
  font-weight: 700;
  flex-shrink: 0;
}
.vinyl-qq-row a:hover {
  text-decoration: underline;
}

.vinyl-drawer {
  margin-top: 10px;
  padding-top: 8px;
  border-top: 1px dashed var(--c-border);
}

.qq-sync-form {
  display: flex;
  gap: 5px;
  margin-bottom: 8px;
}

.qq-sync-form input {
  flex: 1;
  min-width: 0;
  height: 26px;
  padding: 0 8px;
  border-radius: 6px;
  border: 1px solid var(--c-border);
  background: var(--c-card);
  font-size: 11.5px;
}

.qq-sync-form button {
  height: 26px;
  padding: 0 9px;
  border-radius: 6px;
  background: var(--c-primary);
  color: #fff;
  font-size: 11px;
  font-weight: 700;
}

.track-list {
  list-style: none;
  max-height: 148px;
  overflow-y: auto;
  display: grid;
  gap: 2px;
}

.track-list li {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 6px;
  border-radius: 6px;
  font-size: 11.5px;
  color: var(--c-text-2);
  cursor: pointer;
}

.track-list li:hover,
.track-list li.is-active {
  background: var(--c-primary-soft);
  color: var(--c-primary);
  font-weight: 700;
}

.t-idx {
  font-family: var(--font-mono);
  font-size: 10.5px;
  opacity: 0.65;
  width: 16px;
}

.t-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.t-vip {
  font-size: 9.5px;
  padding: 1px 4px;
  border-radius: 4px;
  background: rgba(200, 100, 40, 0.15);
  color: var(--c-primary);
}

.vip-badge {
  font-style: normal;
  font-size: 10px;
  font-weight: 800;
  color: var(--c-primary);
  margin-right: 4px;
}

.vip-expired-banner {
  width: 100%;
  margin-top: 7px;
  padding: 5px 8px;
  border-radius: 6px;
  background: var(--c-danger-soft);
  color: var(--c-danger);
  font-size: 11px;
  font-weight: 700;
  text-align: center;
}

.vip-auth-box {
  margin-bottom: 8px;
  padding: 7px 8px;
  border-radius: 6px;
  background: var(--c-card);
  border: 1px dashed var(--c-border);
  font-size: 11px;
}

.vip-auth-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
  color: var(--c-text-2);
  font-weight: 700;
}

.vip-auth-hd button {
  color: var(--c-primary);
  font-weight: 700;
}

.vip-auth-form {
  margin-top: 6px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.vip-auth-form textarea {
  width: 100%;
  padding: 5px 7px;
  border-radius: 6px;
  border: 1px solid var(--c-border);
  background: var(--c-bg);
  font-family: var(--font-mono);
  font-size: 10.5px;
  resize: vertical;
}

.vip-auth-btns {
  display: flex;
  justify-content: flex-end;
  gap: 6px;
}

.btn-clear {
  padding: 3px 8px;
  border-radius: 5px;
  color: var(--c-danger);
}

.btn-save {
  padding: 3px 9px;
  border-radius: 5px;
  background: var(--c-primary);
  color: #fff;
  font-weight: 700;
}
</style>
