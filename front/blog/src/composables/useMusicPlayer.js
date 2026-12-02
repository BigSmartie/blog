import { computed, ref } from 'vue'
import { getQQPlaylist, getQQSongURL } from '@/api/music'

const PLAYLIST_STORAGE = 'bigsmartie_qq_playlist_id'
const PLAYBACK_STORAGE = 'bigsmartie_music_playback'

function loadSavedPlayback() {
  try {
    return JSON.parse(localStorage.getItem(PLAYBACK_STORAGE) || '{}')
  } catch {
    return {}
  }
}

const savedState = loadSavedPlayback()

const playlistId = ref(localStorage.getItem(PLAYLIST_STORAGE) || savedState.playlistId || '8882329596')
const playlistName = ref('潮汐电台 · QQ 音乐')
const vipActive = ref(false)
const vipExpired = ref(false)
const tracks = ref([])
const currentIndex = ref(0)
const isPlaying = ref(false)
const isAmbientMode = ref(false)
const loading = ref(false)
const statusHint = ref('')
const currentTime = ref(Number(savedState.currentTime) || 0)
const duration = ref(0)

let audioEl = null
let audioCtx = null
let ambientStopper = null
let pendingSeekTime = Number(savedState.currentTime) || 0
let lastSaveAt = 0

function savePlaybackState(force = false) {
  const now = Date.now()
  if (!force && now - lastSaveAt < 1800) return
  lastSaveAt = now

  const track = tracks.value[currentIndex.value]
  try {
    localStorage.setItem(
      PLAYBACK_STORAGE,
      JSON.stringify({
        playlistId: playlistId.value,
        trackMid: track?.mid || savedState.trackMid || '',
        index: currentIndex.value,
        currentTime: Math.floor(currentTime.value || 0),
      }),
    )
  } catch {}
}

if (typeof window !== 'undefined') {
  window.addEventListener('beforeunload', () => savePlaybackState(true))
}

function stopAmbientOnly() {
  if (ambientStopper) ambientStopper()
  isAmbientMode.value = false
}

function stopAudioOnly() {
  if (audioEl) {
    audioEl.pause()
    savePlaybackState(true)
  }
}

function startAmbientWaves() {
  stopAudioOnly()
  try {
    const Ctx = window.AudioContext || window.webkitAudioContext
    if (!Ctx) return
    if (!audioCtx) audioCtx = new Ctx()
    if (audioCtx.state === 'suspended') audioCtx.resume()

    const bufferSize = audioCtx.sampleRate * 3
    const buffer = audioCtx.createBuffer(1, bufferSize, audioCtx.sampleRate)
    const data = buffer.getChannelData(0)
    let lastOut = 0
    for (let i = 0; i < bufferSize; i++) {
      const white = Math.random() * 2 - 1
      data[i] = (lastOut + 0.02 * white) / 1.02
      lastOut = data[i]
      data[i] *= 2.6
    }

    const noise = audioCtx.createBufferSource()
    noise.buffer = buffer
    noise.loop = true

    const filter = audioCtx.createBiquadFilter()
    filter.type = 'lowpass'
    filter.frequency.value = 420

    const lfo = audioCtx.createOscillator()
    lfo.frequency.value = 0.14
    const lfoGain = audioCtx.createGain()
    lfoGain.gain.value = 260
    lfo.connect(lfoGain)
    lfoGain.connect(filter.frequency)

    const masterGain = audioCtx.createGain()
    masterGain.gain.value = 0.18

    noise.connect(filter)
    filter.connect(masterGain)
    masterGain.connect(audioCtx.destination)

    noise.start()
    lfo.start()

    ambientStopper = () => {
      try {
        noise.stop()
        lfo.stop()
        noise.disconnect()
        masterGain.disconnect()
      } catch {}
      ambientStopper = null
    }
    isAmbientMode.value = true
    isPlaying.value = true
  } catch {
    isPlaying.value = false
  }
}

function findNextPlayableIndex(startIdx, step = 1) {
  const len = tracks.value.length
  if (!len) return -1
  for (let i = 0; i < len; i++) {
    const idx = ((startIdx + i * step) % len + len) % len
    if (tracks.value[idx]?.play_url) return idx
  }
  return -1
}

async function playTrackInternal(idx, stepOnSkip = 1, startAtSeconds = 0) {
  const len = tracks.value.length
  if (!len) {
    startAmbientWaves()
    statusHint.value = '正在播放：潮汐海浪白噪音 🌊'
    return
  }

  const normalized = ((idx % len) + len) % len
  let targetIdx = normalized
  const chosen = tracks.value[targetIdx]

  // On-demand vkey resolution for tracks beyond initial 50 (or expired urls)
  if (chosen && !chosen.play_url && chosen.mid) {
    try {
      const res = await getQQSongURL(chosen.mid)
      if (res?.play_url) {
        chosen.play_url = res.play_url
      }
    } catch {}
  }

  if (!tracks.value[targetIdx]?.play_url) {
    const playable = findNextPlayableIndex(normalized, stepOnSkip)
    if (playable === -1) {
      currentIndex.value = normalized
      statusHint.value = '歌单曲目暂不可直接播放，已切换潮汐海浪伴读 🌊'
      startAmbientWaves()
      return
    }
    targetIdx = playable
  }

  currentIndex.value = targetIdx
  const track = tracks.value[targetIdx]
  stopAmbientOnly()

  const audio = getAudio()
  if (!audio) return
  statusHint.value = ''

  pendingSeekTime = Math.max(0, Number(startAtSeconds) || 0)
  currentTime.value = pendingSeekTime
  duration.value = track.duration || 0

  audio.src = track.play_url
  audio.load()
  savePlaybackState(true)

  audio
    .play()
    .then(() => {
      isPlaying.value = true
    })
    .catch(() => {
      statusHint.value = '播放受限，已切换潮汐海浪伴读 🌊'
      startAmbientWaves()
    })
}

function getAudio() {
  if (!audioEl && typeof Audio !== 'undefined') {
    audioEl = new Audio()
    audioEl.preload = 'auto'

    audioEl.addEventListener('loadedmetadata', () => {
      if (Number.isFinite(audioEl.duration) && audioEl.duration > 0) {
        duration.value = audioEl.duration
      }
      if (pendingSeekTime > 0 && pendingSeekTime < (audioEl.duration || Infinity) - 2) {
        try {
          audioEl.currentTime = pendingSeekTime
        } catch {}
        pendingSeekTime = 0
      }
    })

    audioEl.addEventListener('timeupdate', () => {
      currentTime.value = audioEl.currentTime || 0
      if (Number.isFinite(audioEl.duration) && audioEl.duration > 0) {
        duration.value = audioEl.duration
      }
      savePlaybackState(false)
    })

    audioEl.addEventListener('pause', () => {
      savePlaybackState(true)
    })

    audioEl.addEventListener('ended', () => {
      pendingSeekTime = 0
      currentTime.value = 0
      playTrackInternal(currentIndex.value + 1, 1, 0)
    })

    audioEl.addEventListener('error', () => {
      if (isPlaying.value && !isAmbientMode.value) {
        const nextPlayable = findNextPlayableIndex(currentIndex.value + 1, 1)
        if (nextPlayable !== -1 && nextPlayable !== currentIndex.value) {
          playTrackInternal(nextPlayable, 1, 0)
        } else {
          statusHint.value = '该曲目播放失败，已切换潮汐海浪白噪音 🌊'
          startAmbientWaves()
        }
      }
    })
  }
  return audioEl
}

export function useMusicPlayer() {
  const currentTrack = computed(() => {
    if (isAmbientMode.value && !tracks.value.length) {
      return {
        title: '潮汐白噪音 · 海浪声',
        artist: 'BigSmartie Synth',
        cover: '/favicon.png',
        qq_link: '',
        play_url: '',
      }
    }
    return tracks.value[currentIndex.value] || null
  })

  const progressPercent = computed(() => {
    const total = duration.value || currentTrack.value?.duration || 0
    if (total <= 0) return 0
    return Math.min(100, Math.max(0, (currentTime.value / total) * 100))
  })

  async function loadPlaylist(customId = '') {
    const targetId = (customId || playlistId.value || '').trim()
    if (!targetId) return
    loading.value = true
    statusHint.value = ''
    try {
      const res = await getQQPlaylist(targetId)
      vipActive.value = Boolean(res?.vip_active)
      vipExpired.value = Boolean(res?.vip_expired)
      if (res?.tracks?.length) {
        const isSwitchingPlaylist = Boolean(customId && customId.trim() !== savedState.playlistId)
        playlistId.value = res.playlist_id || targetId
        localStorage.setItem(PLAYLIST_STORAGE, playlistId.value)
        playlistName.value = res.playlist_name || 'QQ 音乐歌单'
        tracks.value = res.tracks

        // Restore last played track & timestamp if same playlist
        if (!isSwitchingPlaylist && (savedState.trackMid || typeof savedState.index === 'number')) {
          let restoredIdx = -1
          if (savedState.trackMid) {
            restoredIdx = res.tracks.findIndex((t) => t.mid === savedState.trackMid)
          }
          if (restoredIdx === -1 && typeof savedState.index === 'number') {
            restoredIdx = Math.min(res.tracks.length - 1, Math.max(0, savedState.index))
          }
          currentIndex.value = restoredIdx >= 0 ? restoredIdx : 0
          duration.value = res.tracks[currentIndex.value]?.duration || 0
          if (pendingSeekTime > 0 && pendingSeekTime < duration.value) {
            currentTime.value = pendingSeekTime
          } else {
            currentTime.value = 0
            pendingSeekTime = 0
          }
        } else {
          currentIndex.value = 0
          currentTime.value = 0
          pendingSeekTime = 0
          duration.value = res.tracks[0]?.duration || 0
        }
      } else {
        statusHint.value = '未能拉取到歌单，已开启潮汐海浪模式 🌊'
      }
    } catch {
      statusHint.value = 'QQ 音乐接口暂不可用，可使用海浪白噪音'
    } finally {
      loading.value = false
    }
  }

  function playTrack(idx = currentIndex.value) {
    playTrackInternal(idx, 1, 0)
  }

  function togglePlay() {
    if (isPlaying.value) {
      stopAudioOnly()
      stopAmbientOnly()
      isPlaying.value = false
      return
    }
    if (isAmbientMode.value) {
      startAmbientWaves()
      return
    }
    const audio = getAudio()
    if (audio && audio.src && !audio.ended) {
      audio
        .play()
        .then(() => {
          isPlaying.value = true
        })
        .catch(() => playTrackInternal(currentIndex.value, 1, pendingSeekTime || currentTime.value))
      return
    }
    // Resume from saved position on first click after reload
    playTrackInternal(currentIndex.value, 1, pendingSeekTime || currentTime.value)
  }

  function seekToRatio(ratio) {
    const clamped = Math.min(1, Math.max(0, ratio))
    const total = duration.value || currentTrack.value?.duration || 0
    if (total <= 0) return
    const targetSec = clamped * total
    currentTime.value = targetSec
    pendingSeekTime = targetSec
    if (audioEl && audioEl.src) {
      try {
        audioEl.currentTime = targetSec
      } catch {}
    }
    savePlaybackState(true)
  }

  function toggleAmbient() {
    if (isAmbientMode.value && isPlaying.value) {
      stopAmbientOnly()
      isPlaying.value = false
      statusHint.value = ''
      return
    }
    statusHint.value = '潮汐海浪白噪音伴读中 🌊'
    startAmbientWaves()
  }

  function nextTrack() {
    if (!tracks.value.length) return
    playTrackInternal(currentIndex.value + 1, 1, 0)
  }

  function prevTrack() {
    if (!tracks.value.length) return
    playTrackInternal(currentIndex.value - 1, -1, 0)
  }

  return {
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
  }
}
