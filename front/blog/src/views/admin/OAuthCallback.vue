<template>
  <div class="callback-page">
    <div class="callback-card k-card">
      <span class="k-pill">OAuth 授权中</span>
      <h2>正在完成登录</h2>
      <p>正在与 Gitee 确认你的身份，马上返回岸边…</p>
      <div class="spinner"></div>
    </div>
  </div>
</template>

<script setup>
import { getCurrentInstance, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import request from '@/utils/request'
import { useUserStore } from '@/store/user'
import { usePosts } from '@/composables/usePosts'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const { loadNavTree } = usePosts()
const { proxy } = getCurrentInstance()

onMounted(async () => {
  const code = String(route.query.code || '').trim()
  if (!code) {
    proxy?.$toast?.add('登录失败：未获取到授权 code', 'error')
    router.replace('/')
    return
  }

  try {
    const res = await request.post('/auth/gitee', { code })
    userStore.login(res.token, res.user)
    await loadNavTree(true)
    proxy?.$toast?.add('登录成功，欢迎回来 🐚', 'success')
  } catch (error) {
    console.error(error)
    if (!error?.response) {
      proxy?.$toast?.add('登录失败，请稍后重试', 'error')
    }
  } finally {
    router.replace('/')
  }
})
</script>

<style scoped>
.callback-page {
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 24px;
  background: var(--c-bg);
}

.callback-card {
  width: min(420px, 92vw);
  padding: 32px 28px;
  text-align: center;
}

.callback-card h2 {
  margin: 14px 0 8px;
  font-size: 24px;
  font-weight: 800;
}

.callback-card p {
  font-size: 14px;
  color: var(--c-text-2);
}

.spinner {
  width: 42px;
  height: 42px;
  margin: 22px auto 0;
  border-radius: 50%;
  border: 3px solid var(--c-border);
  border-top-color: var(--c-primary);
  animation: cb-spin 0.85s linear infinite;
}

@keyframes cb-spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
