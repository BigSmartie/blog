import request from '@/utils/request'

export function getQQPlaylist(id = '') {
  return request.get('/music/qq', {
    params: id ? { id } : {},
  })
}

export function getQQSongURL(mid) {
  return request.get('/music/qq/url', {
    params: { mid },
  })
}

export function getQQMusicAuthStatus() {
  return request.get('/admin/music/auth')
}

export function updateQQMusicAuth(data) {
  return request.put('/admin/music/auth', data)
}

export function clearQQMusicAuth() {
  return request.delete('/admin/music/auth')
}

export function refreshQQMusicAuth() {
  return request.post('/admin/music/refresh')
}
