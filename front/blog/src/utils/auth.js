const DEFAULT_GITEE_CLIENT_ID = 'd388ee46ffbf32f753d5603ed88240ebf2b383cd300c708f6b09eeb64d4847b6'

export function getOAuthRedirectUri() {
  const configured = import.meta.env.VITE_GITEE_REDIRECT_URI
  if (configured) return configured
  if (typeof window === 'undefined') return '/oauth/callback'
  return `${window.location.origin}/oauth/callback`
}

export function getGiteeAuthUrl() {
  const clientId = import.meta.env.VITE_GITEE_CLIENT_ID || DEFAULT_GITEE_CLIENT_ID
  const redirectUri = encodeURIComponent(getOAuthRedirectUri())
  return `https://gitee.com/oauth/authorize?client_id=${clientId}&redirect_uri=${redirectUri}&response_type=code`
}
