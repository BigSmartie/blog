import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useUserStore = defineStore('user', () => {
  // 1. State
  const token = ref(localStorage.getItem('token') || '')
  const userInfo = ref(JSON.parse(localStorage.getItem('userInfo') || '{}'))

  // 2. Getters
  // 判断是否登录
  const isLoggedIn = computed(() => !!token.value)
  // 判断是否是博主 (God Mode)
  const isGod = computed(() => userInfo.value.role === 1)

  // 3. Actions
  function login(newToken, newUser) {
    token.value = newToken
    userInfo.value = newUser
    // 持久化存储
    localStorage.setItem('token', newToken)
    localStorage.setItem('userInfo', JSON.stringify(newUser))
  }

  function logout() {
    token.value = ''
    userInfo.value = {}
    localStorage.removeItem('token')
    localStorage.removeItem('userInfo')
  }

  return { token, userInfo, isLoggedIn, isGod, login, logout }
})
