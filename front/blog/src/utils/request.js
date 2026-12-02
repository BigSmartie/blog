import axios from 'axios'
import { useUserStore } from '@/store/user'

const service = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api',
  timeout: 200000,
})

function emitAppError(message) {
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent('app-error', { detail: message }))
  }
}

service.interceptors.request.use(
  (config) => {
    const userStore = useUserStore()
    if (userStore.token) {
      config.headers = config.headers || {}
      config.headers.Authorization = `Bearer ${userStore.token}`
    }
    return config
  },
  (error) => Promise.reject(error),
)

service.interceptors.response.use(
  (response) => {
    const res = response.data

    if (res.code === 401) {
      const userStore = useUserStore()
      userStore.logout()
      emitAppError(res.msg || '登录状态已失效，请重新登录')
      return Promise.reject(new Error(res.msg || 'Token expired'))
    }

    if (res.code === 403) {
      emitAppError(res.msg || '当前账号没有访问权限')
      return Promise.reject(new Error(res.msg || 'Permission denied'))
    }

    if (res.code !== 200) {
      return Promise.reject(new Error(res.msg || 'Error'))
    }

    return res.data
  },
  (error) => {
    const userStore = useUserStore()
    const responseCode = error.response?.data?.code
    const responseMessage = error.response?.data?.msg

    if (responseCode === 401 || error.response?.status === 401) {
      userStore.logout()
      emitAppError(responseMessage || '登录状态已失效，请重新登录')
    } else if (responseCode === 403 || error.response?.status === 403) {
      emitAppError(responseMessage || '当前账号没有访问权限')
    } else if (!error.response) {
      emitAppError(responseMessage || error.message || '网络请求失败')
    }

    return Promise.reject(error)
  },
)

export default service
