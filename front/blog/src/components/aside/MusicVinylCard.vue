<template>
  <div class="audio-strip">
    <div class="audio-head">
      <span class="audio-eyebrow">AUDIO</span>
      <span v-if="vipActive" class="audio-vip mono-num">VIP</span>
    </div>

    <div class="audio-main">
      <img
        :src="currentTrack?.cover || '/favicon.png'"
        alt=""
        class="audio-cover"
      />

      <div class="audio-info">
        <div class="audio-title" :title="displayTitle">{{ displayTitle }}</div>
        <div class="audio-artist">{{ displayArtist }}</div>
      </div>

      <div class="audio-controls">
        <button type="button" title="上一首" aria-label="上一首" @click="prevTrack">
          <svg viewBox="0 0 24 24" width="13" height="13" fill="currentColor">
            <path d="M6 6h2v12H6zm3.5 6 8.5 6V6z" />
          </svg>
        </button>

        <button
          type="button"
          class="audio-play"
          :title="isPlaying ? '暂停' : '播放'"
          :aria-label="isPlaying ? '暂停' : '播放'"
          @click="togglePlay"
        >
          <svg v-if="isPlaying" viewBox="0 0 24 24" width="13" height="13" fill="currentColor">
            <path d="M7 5h3.5v14H7zm6.5 0H17v14h-3.5z" />
          </svg>
          <svg v-else viewBox="0 0 24 24" width="13" height="13" fill="currentColor">
            <path d="M8 5.5v13l11-6.5z" />
          </svg>
        </button>

        <button type="button" title="下一首" aria-label="下一首" @click="nextTrack">
          <svg viewBox="0 0 24 24" width="13" height="13" fill="currentColor">
            <path d="M16 6h2v12h-2zM6 18l8.5-6L6 6z" />
          </svg>
        </button>
      </div>
    </div>

    <!-- Thin Seek Bar -->
    <div v-if="currentTrack && !isAmbientMode" class="audio-seek">
      <div class="audio-track" @click="onSeekClick">
        <div class="audio-fill" :style="{ width: `${progressPercent}%` }"></div>
      </div>
      <div class="audio-time mono-num">
        <span>{{ formatClock(currentTime) }}</span>
        <span>{{ formatClock(duration || currentTrack.duration || 0) }}</span>
      </div>
    </div>

    <div class="audio-foot">
      <button
        type="button"
        class="audio-foot-btn"
        :class="{ 'is-active': isAmbientMode && isPlaying }"
        @click="toggleAmbient"
      >
        白噪音
      </button>
      <span class="audio-dot">·</span>
      <button type="button" class="audio-foot-btn" @click="showDrawer = !showDrawer">
        {{ showDrawer ? '收起歌单' : '歌单' }}
      </button>
      <template v-if="currentTrack?.qq_link">
        <span class="audio-dot">·</span>
        <a :href="currentTrack.qq_link" target="_blank" rel="noopener noreferrer" class="audio-foot-btn">
          原曲 ↗
        </a>
      </template>
    </div>

    <button
      v-if="userStore.isGod && vipExpired"
      type="button"
      class="vip-expired"
      @click="openVipUpdate"
    >
      QQ 音乐 VIP 凭证已过期，点击更新
    </button>

    <p v-if="statusHint" class="audio-hint">{{ statusHint }}</p>

    <!-- Collapsible Playlist & Admin VIP Config -->
    <div v-if="showDrawer" class="audio-drawer">
      <form class="sync-form" @submit.prevent="syncCustomPlaylist">
        <input v-model="customIdInput" placeholder="QQ 音乐歌单 ID" />
        <button type="submit" :disabled="loading">{{ loading ? '...' : '同步' }}</button>
      </form>

      <div v-if="userStore.isGod" class="vip-box">
        <div class="vip-box__hd">
          <span>{{ vipActive ? '已绑定 QQ 音乐 VIP' : '绑定 QQ 音乐 VIP' }}</span>
          <button type="button" @click="showVipForm = !showVipForm">
            {{ showVipForm ? '收起' : '配置' }}
          </button>
        </div>
        <div v-if="showVipForm" class="vip-box__form">
          <textarea
            v-model="vipCookieInput"
            rows="2"
            placeholder="粘贴 y.qq.com 请求头 Cookie..."
          ></textarea>
          <div class="vip-box__btns">
            <button v-if="vipActive" type="button" class="vip-clear" @click="clearVip">清除</button>
            <button type="button" class="vip-save" :disabled="savingVip" @click="saveVip">
              {{ savingVip ? '保存中...' : '保存' }}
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
          <span class="t-idx mono-num">{{ String(idx + 1).padStart(2, '0') }}</span>
          <span class="t-name">{{ t.title }}</span>
          <span v-if="t.is_vip" class="t-vip mono-num">VIP</span>
        </li>
      </ul>
    </div>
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
    proxy?.$toast?.add('VIP 凭证已保存并刷新歌单', 'success')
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
  if (isAmbientMode.value && isPlaying.value) return '白噪音伴读'
  return currentTrack.value?.title || '伴读歌单'
})

const displayArtist = computed(() => {
  if (isAmbientMode.value && isPlaying.value) return 'Web Audio 实时合成'
  return currentTrack.value?.artist || '点击播放或开启白噪音'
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
.audio-strip {
  padding-top: 20px;
  border-top: 1px solid var(--c-border);
}

.audio-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.audio-eyebrow {
  font-family: var(--font-mono);
  font-size: 10.5px;
  letter-spacing: 0.14em;
  color: var(--c-text-3);
}

.audio-vip {
  font-size: 10px;
  color: var(--c-accent);
  letter-spacing: 0.06em;
}

.audio-main {
  display: flex;
  align-items: center;
  gap: 10px;
}

.audio-cover {
  width: 38px;
  height: 38px;
  border-radius: var(--r-xs);
  object-fit: cover;
  border: 1px solid var(--c-border-soft);
  flex-shrink: 0;
}

.audio-info {
  flex: 1;
  min-width: 0;
}

.audio-title {
  font-size: 13px;
  font-weight: 500;
  color: var(--c-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.audio-artist {
  font-size: 11.5px;
  color: var(--c-text-3);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.audio-controls {
  display: flex;
  align-items: center;
  gap: 2px;
  flex-shrink: 0;
}

.audio-controls button {
  width: 26px;
  height: 26px;
  border-radius: var(--r-xs);
  color: var(--c-text-2);
  display: grid;
  place-items: center;
  transition: color var(--dur-fast), background-color var(--dur-fast);
}

.audio-controls button:hover {
  color: var(--c-text);
  background: var(--c-bg-hover);
}

.audio-play {
  border: 1px solid var(--c-border) !important;
  color: var(--c-text) !important;
}

.audio-play:hover {
  border-color: var(--c-accent) !important;
  color: var(--c-accent) !important;
}

.audio-seek {
  margin-top: 10px;
}

.audio-track {
  height: 2px;
  background: var(--c-border);
  cursor: pointer;
  overflow: hidden;
}

.audio-fill {
  height: 100%;
  background: var(--c-accent);
  transition: width 0.2s linear;
}

.audio-time {
  display: flex;
  justify-content: space-between;
  margin-top: 4px;
  font-size: 10.5px;
  color: var(--c-text-3);
}

.audio-foot {
  margin-top: 10px;
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--c-text-3);
}

.audio-foot-btn {
  color: var(--c-text-3);
  transition: color var(--dur-fast);
}

.audio-foot-btn:hover,
.audio-foot-btn.is-active {
  color: var(--c-accent);
}

.audio-dot {
  opacity: 0.45;
}

.vip-expired {
  width: 100%;
  margin-top: 8px;
  padding: 6px 8px;
  border-radius: var(--r-xs);
  background: var(--c-danger-soft);
  color: var(--c-danger);
  font-size: 11.5px;
  text-align: left;
}

.audio-hint {
  margin-top: 6px;
  font-size: 11.5px;
  color: var(--c-text-3);
}

.audio-drawer {
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--c-border-soft);
}

.sync-form {
  display: flex;
  gap: 6px;
  margin-bottom: 10px;
}

.sync-form input {
  flex: 1;
  min-width: 0;
  height: 28px;
  padding: 0 8px;
  border-radius: var(--r-xs);
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  font-family: var(--font-mono);
  font-size: 11.5px;
  outline: none;
}

.sync-form input:focus {
  border-color: var(--c-accent);
}

.sync-form button {
  height: 28px;
  padding: 0 10px;
  border-radius: var(--r-xs);
  border: 1px solid var(--c-border);
  font-size: 11.5px;
  color: var(--c-text-2);
}

.sync-form button:hover {
  border-color: var(--c-text-2);
  color: var(--c-text);
}

.vip-box {
  margin-bottom: 10px;
  padding: 8px 10px;
  border: 1px solid var(--c-border-soft);
  border-radius: var(--r-xs);
  font-size: 11.5px;
}

.vip-box__hd {
  display: flex;
  justify-content: space-between;
  color: var(--c-text-2);
}

.vip-box__hd button {
  color: var(--c-accent);
}

.vip-box__form {
  margin-top: 8px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.vip-box__form textarea {
  width: 100%;
  padding: 6px 8px;
  border-radius: var(--r-xs);
  border: 1px solid var(--c-border);
  background: var(--c-surface);
  font-family: var(--font-mono);
  font-size: 10.5px;
  resize: vertical;
  outline: none;
}

.vip-box__btns {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

.vip-clear {
  color: var(--c-danger);
}

.vip-save {
  color: var(--c-accent);
  font-weight: 500;
}

.track-list {
  list-style: none;
  max-height: 160px;
  overflow-y: auto;
}

.track-list li {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 5px 4px;
  border-bottom: 1px solid var(--c-border-soft);
  font-size: 12px;
  color: var(--c-text-2);
  cursor: pointer;
}

.track-list li:last-child {
  border-bottom: none;
}

.track-list li:hover,
.track-list li.is-active {
  color: var(--c-accent);
}

.t-idx {
  font-size: 10.5px;
  color: var(--c-text-3);
  width: 18px;
  flex-shrink: 0;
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
  color: var(--c-text-3);
}
</style>
